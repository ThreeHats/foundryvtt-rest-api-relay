package cron

import (
	"context"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/worker"
	"github.com/rs/zerolog/log"
)

type Scheduler struct {
	db                      *database.DB
	cfg                     *config.Config
	redis                   *config.RedisClient
	dataDir                 string
	browserLogRetentionDays int
	done                    chan struct{}

	// monthlyMu keeps the run at the start of a month and the hourly check
	// from a reset at the same time.
	monthlyMu sync.Mutex
	// monthly replaces the database in a test.
	monthly monthlyResetStore
	// resetOwed is set when the run at the start of a month failed. With no
	// record in the database, it is the only sign that a reset is necessary.
	resetOwed bool
}

// monthlyResetStore is the record of the monthly reset and the reset. Refer to
// database.DB for the contract of each method.
type monthlyResetStore interface {
	MonthlyResetPeriod(ctx context.Context) (period string, found bool, err error)
	InitMonthlyResetPeriod(ctx context.Context, period string) error
	ResetMonthlyCounters(ctx context.Context, from, to string) (done bool, err error)
}

func NewScheduler(db *database.DB, cfg *config.Config, redis *config.RedisClient, dataDir string, browserLogRetentionDays int) *Scheduler {
	return &Scheduler{
		db:                      db,
		cfg:                     cfg,
		redis:                   redis,
		dataDir:                 dataDir,
		browserLogRetentionDays: browserLogRetentionDays,
		done:                    make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	go s.dailyResetLoop()
	go s.monthlyResetLoop()
	go s.tokenCleanupLoop()
	go s.securityCleanupLoop()
	go s.adminCleanupLoop()
	// Handshakes hold an RSA private key each, thus they need their own loop:
	// redemption is the only other way one leaves the map.
	go handler.StartHandshakeCleanup(s.done)
	log.Info().Msg("Cron jobs started")
}

func (s *Scheduler) Stop() {
	close(s.done)
}

// dailyResetLoop resets daily request counters at midnight UTC.
func (s *Scheduler) dailyResetLoop() {
	for {
		now := time.Now().UTC()
		nextMidnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, time.UTC)
		timer := time.NewTimer(nextMidnight.Sub(now))

		select {
		case <-timer.C:
			s.runDailyReset()
		case <-s.done:
			timer.Stop()
			return
		}
	}
}

// monthlyResetLoop resets monthly request counters on the 1st of each month.
// It also looks for a missed reset when it starts and one time each hour: a
// relay that was down at midnight UTC of the 1st, or whose reset failed, does
// the reset then.
func (s *Scheduler) monthlyResetLoop() {
	s.runMonthlyReset(time.Now().UTC(), false)

	catchUp := time.NewTicker(monthlyCatchUpInterval)
	defer catchUp.Stop()
	for {
		now := time.Now().UTC()
		nextMonth := time.Date(now.Year(), now.Month()+1, 1, 0, 0, 0, 0, time.UTC)
		timer := time.NewTimer(nextMonth.Sub(now))

		// The timer for the start of the month stays through each hourly check.
		// A check a moment before midnight must not stop it: the next timer
		// would then be for the month after.
		waiting := true
		for waiting {
			select {
			case <-timer.C:
				s.runMonthlyReset(time.Now().UTC(), true)
				waiting = false
			case <-catchUp.C:
				s.runMonthlyReset(time.Now().UTC(), false)
			case <-s.done:
				timer.Stop()
				return
			}
		}
	}
}

// tokenCleanupLoop cleans up expired password reset tokens every 6 hours.
func (s *Scheduler) tokenCleanupLoop() {
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.runTokenCleanup()
		case <-s.done:
			return
		}
	}
}

func (s *Scheduler) runDailyReset() {
	ctx := context.Background()

	// The browser logs are files of this instance, thus each instance cleans
	// its own. The lock below is for the database work only.
	worker.CleanBrowserLogs(s.dataDir, s.browserLogRetentionDays)

	if s.redis != nil && s.redis.IsConnected() {
		locked, err := s.redis.Client().SetNX(ctx, "cron:daily_reset_lock", "1", 5*time.Minute).Result()
		if err != nil || !locked {
			log.Debug().Msg("Daily reset already running on another instance")
			return
		}
		defer s.redis.SafeDel(ctx, "cron:daily_reset_lock")
	}

	log.Info().Msg("Running daily request counter reset")

	if err := s.db.UserStore().ResetDailyRequests(ctx); err != nil {
		log.Error().Err(err).Msg("Failed to reset daily user counters")
	}

	log.Info().Msg("Daily reset completed")
}

// monthlyCatchUpInterval is the time between two checks for a missed monthly
// reset.
const monthlyCatchUpInterval = time.Hour

// monthPeriod gives the month of t in UTC, in the form of the record. Two
// values compare as text in the order of time.
func monthPeriod(t time.Time) string {
	return t.UTC().Format("2006-01")
}

// runMonthlyReset resets the monthly counters when the record in the database
// is from a month before now. The record is the month that the counters
// belong to. It is a database row, thus every instance reads the same record
// and a restore of a backup brings the record that agrees with its counters.
//
// A record from this month or from a later month means no reset. A clock that
// goes back across the start of a month thus causes no reset, and no second
// reset when the clock is correct again.
//
// scheduled is true for the run at the start of a month. That run also resets
// when there is no record. A check with no record does not reset, because it
// cannot know that a reset was missed: a relay that starts for the first time
// with this table must keep its counters. It writes the record, thus the next
// month has one.
//
// A reset that fails changes no record, thus the next check does it again.
func (s *Scheduler) runMonthlyReset(now time.Time, scheduled bool) {
	s.monthlyMu.Lock()
	defer s.monthlyMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	store := s.monthly
	if store == nil {
		store = s.db
	}
	current := monthPeriod(now)

	period, found, err := store.MonthlyResetPeriod(ctx)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to read the record of the last monthly reset. The next hourly check tries again")
		s.resetOwed = s.resetOwed || scheduled
		return
	}
	if found && period >= current {
		s.resetOwed = false
		return
	}
	if !found && !scheduled && !s.resetOwed {
		if err := store.InitMonthlyResetPeriod(ctx, current); err != nil {
			log.Warn().Err(err).Msg("Failed to write the record of the last monthly reset")
		}
		return
	}

	if scheduled {
		log.Info().Msg("Running monthly request counter reset")
	} else {
		log.Warn().Str("lastPeriod", period).Msg("The monthly request counter reset was missed. Running it now")
	}

	done, err := store.ResetMonthlyCounters(ctx, period, current)
	if err != nil {
		log.Error().Err(err).Msg("Monthly reset failed. The next hourly check does it again")
		s.resetOwed = s.resetOwed || scheduled
		return
	}
	s.resetOwed = false
	if !done {
		log.Debug().Msg("Monthly reset already done by another instance")
		return
	}
	log.Info().Msg("Monthly reset completed")
}

func (s *Scheduler) runTokenCleanup() {
	ctx := context.Background()
	count, err := s.db.PasswordResetTokenStore().CleanupExpired(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup expired tokens")
	} else if count > 0 {
		log.Info().Int64("count", count).Msg("Cleaned up expired password reset tokens")
	}

	sessionCount, err := s.db.SessionStore().CleanupExpired(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup expired sessions")
	} else if sessionCount > 0 {
		log.Info().Int64("count", sessionCount).Msg("Cleaned up expired dashboard sessions")
	}
}

// securityCleanupLoop cleans up expired pairing codes, key requests, and old connection logs every hour.
func (s *Scheduler) securityCleanupLoop() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.runSecurityCleanup()
		case <-s.done:
			return
		}
	}
}

func (s *Scheduler) runSecurityCleanup() {
	ctx := context.Background()

	pairingCount, err := s.db.PairingCodeStore().CleanupExpired(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup expired pairing codes")
	} else if pairingCount > 0 {
		log.Info().Int64("count", pairingCount).Msg("Cleaned up expired pairing codes")
	}

	keyReqCount, err := s.db.KeyRequestStore().CleanupExpired(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup expired key requests")
	} else if keyReqCount > 0 {
		log.Info().Int64("count", keyReqCount).Msg("Cleaned up expired key requests")
	}

	pairReqCount, err := s.db.PairRequestStore().CleanupExpired(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup expired pair requests")
	} else if pairReqCount > 0 {
		log.Info().Int64("count", pairReqCount).Msg("Cleaned up expired pair requests")
	}

	connRetention := 90
	if s.cfg != nil && s.cfg.ConnectionLogRetentionDays > 0 {
		connRetention = s.cfg.ConnectionLogRetentionDays
	}
	logCount, err := s.db.ConnectionLogStore().CleanupOlderThan(ctx, connRetention)
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup old connection logs")
	} else if logCount > 0 {
		log.Info().Int64("count", logCount).Msg("Cleaned up old connection logs")
	}

	rrRetention := 30
	if s.cfg != nil && s.cfg.RemoteRequestLogRetentionDays > 0 {
		rrRetention = s.cfg.RemoteRequestLogRetentionDays
	}
	cutoffRR := time.Now().AddDate(0, 0, -rrRetention)
	rrCount, err := s.db.RemoteRequestLogStore().CleanupOlderThan(ctx, cutoffRR)
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup old remote request logs")
	} else if rrCount > 0 {
		log.Info().Int64("count", rrCount).Msg("Cleaned up old remote request logs")
	}

	meRetention := 7
	if s.cfg != nil && s.cfg.ModuleEventLogRetentionDays > 0 {
		meRetention = s.cfg.ModuleEventLogRetentionDays
	}
	cutoffME := time.Now().AddDate(0, 0, -meRetention)
	meCount, err := s.db.ModuleEventLogStore().CleanupOlderThan(ctx, cutoffME)
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup old module event logs")
	} else if meCount > 0 {
		log.Info().Int64("count", meCount).Msg("Cleaned up old module event logs")
	}

	// Capped by row count, not age, to keep the table and its index small.
	auditCap := 50000
	if s.cfg != nil && s.cfg.ApiAuditLogMaxRows > 0 {
		auditCap = s.cfg.ApiAuditLogMaxRows
	}
	prunedAudit, err := s.db.ApiAuditLogStore().PruneToCap(ctx, auditCap)
	if err != nil {
		log.Error().Err(err).Msg("Failed to prune the API audit log")
	} else if prunedAudit > 0 {
		log.Info().Int64("count", prunedAudit).Msg("Pruned API audit log to its row cap")
	}
}

func (s *Scheduler) adminCleanupLoop() {
	ticker := time.NewTicker(1 * time.Hour)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			s.runAdminCleanup()
		case <-s.done:
			return
		}
	}
}

func (s *Scheduler) runAdminCleanup() {
	ctx := context.Background()

	if s.redis != nil && s.redis.IsConnected() {
		locked, err := s.redis.Client().SetNX(ctx, "cron:admin_cleanup_lock", "1", 5*time.Minute).Result()
		if err != nil || !locked {
			return
		}
		defer s.redis.SafeDel(ctx, "cron:admin_cleanup_lock")
	}

	jwtCount, err := s.db.JWTDenylistStore().CleanupExpired(ctx)
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup expired JWT denylist entries")
	} else if jwtCount > 0 {
		log.Info().Int64("count", jwtCount).Msg("Cleaned up expired JWT denylist entries")
	}

	auditCount, err := s.db.AuditLogStore().CleanupOlderThan(ctx, s.adminAuditRetentionDays())
	if err != nil {
		log.Error().Err(err).Msg("Failed to cleanup old admin audit logs")
	} else if auditCount > 0 {
		log.Info().Int64("count", auditCount).Msg("Cleaned up old admin audit logs")
	}
}

func (s *Scheduler) adminAuditRetentionDays() int {
	if s.cfg != nil && s.cfg.AdminAuditLogRetentionDays > 0 {
		return s.cfg.AdminAuditLogRetentionDays
	}
	return 90
}
