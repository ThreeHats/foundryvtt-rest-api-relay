package middleware

import (
	"context"
	"strings"
	"sync"
	"time"
)

// Starts at the defaults; InitAdminRateLimiters resets it once .env is loaded.
var AdminLoginRateLimiter *RateLimiter

func init() {
	ctx := context.Background()
	AdminLoginRateLimiter = NewRateLimiter(ctx, 15*time.Minute, getEnvInt("ADMIN_LOGIN_RATE_LIMIT", 10),
		"Too many admin login attempts from this IP, please try again after 15 minutes")
}

func InitAdminRateLimiters(ctx context.Context) {
	AdminLoginRateLimiter = NewRateLimiter(ctx, 15*time.Minute, getEnvInt("ADMIN_LOGIN_RATE_LIMIT", 10),
		"Too many admin login attempts from this IP, please try again after 15 minutes")
}

// AdminSlowDownTracker counts failed admin logins for one account from one
// source address. Past the threshold, each failed login gets 429 until the
// window ends. It never refuses a correct password, and a correct password
// clears the count.
type AdminSlowDownTracker struct {
	mu        sync.Mutex
	state     map[string]*slowDownState
	threshold int
	window    time.Duration
}

type slowDownState struct {
	failures    int
	lastFailure time.Time
	slowedUntil time.Time
}

// NewAdminSlowDownTracker starts a sweep that stops when ctx ends.
func NewAdminSlowDownTracker(ctx context.Context, threshold int, window time.Duration) *AdminSlowDownTracker {
	t := newAdminSlowDownTracker(threshold, window)
	go t.cleanupLoop(ctx)
	return t
}

func newAdminSlowDownTracker(threshold int, window time.Duration) *AdminSlowDownTracker {
	return &AdminSlowDownTracker{
		state:     make(map[string]*slowDownState),
		threshold: threshold,
		window:    window,
	}
}

func (t *AdminSlowDownTracker) IsSlowed(email string) bool {
	if t == nil || t.threshold <= 0 {
		return false
	}
	key := strings.ToLower(email)
	t.mu.Lock()
	defer t.mu.Unlock()
	st, ok := t.state[key]
	if !ok {
		return false
	}
	if !st.slowedUntil.IsZero() && time.Now().Before(st.slowedUntil) {
		return true
	}
	if !st.slowedUntil.IsZero() && time.Now().After(st.slowedUntil) {
		delete(t.state, key)
	}
	return false
}

func (t *AdminSlowDownTracker) RecordFailure(email string) {
	if t == nil || t.threshold <= 0 {
		return
	}
	key := strings.ToLower(email)
	t.mu.Lock()
	defer t.mu.Unlock()
	st, ok := t.state[key]
	if !ok {
		st = &slowDownState{}
		t.state[key] = st
	}
	// The count covers one window. Old failures do not add to a new run.
	now := time.Now()
	if st.slowedUntil.IsZero() && !st.lastFailure.IsZero() && now.Sub(st.lastFailure) > t.window {
		st.failures = 0
	}
	st.lastFailure = now
	st.failures++
	if st.failures >= t.threshold {
		st.slowedUntil = time.Now().Add(t.window)
	}
}

func (t *AdminSlowDownTracker) RecordSuccess(email string) {
	if t == nil {
		return
	}
	key := strings.ToLower(email)
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.state, key)
}

func (t *AdminSlowDownTracker) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			t.sweep(time.Now())
		}
	}
}

// sweep drops each slow-down that has run out, and each count whose last
// failure is older than the window.
func (t *AdminSlowDownTracker) sweep(now time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for k, st := range t.state {
		if !st.slowedUntil.IsZero() && now.After(st.slowedUntil) {
			delete(t.state, k)
			continue
		}
		if st.slowedUntil.IsZero() && now.Sub(st.lastFailure) > t.window {
			delete(t.state, k)
		}
	}
}

// The default has no sweep. InitAdminSlowDown replaces it at startup.
var AdminSlowDown = newAdminSlowDownTracker(10, 30*time.Minute)

func InitAdminSlowDown(ctx context.Context) {
	AdminSlowDown = NewAdminSlowDownTracker(ctx,
		getEnvInt("ADMIN_LOCKOUT_THRESHOLD", 10),
		time.Duration(getEnvInt("ADMIN_LOCKOUT_MINUTES", 30))*time.Minute,
	)
	InitAdminAccountFailures(ctx)
}

// AdminAccountFailureTracker counts failed admin logins for one account across
// every source address. AdminSlowDown is keyed on the address as well as the
// email, thus a caller can slow down only itself. That key gives no view of one
// account guessed from many addresses. This tracker gives it back.
//
// It NEVER refuses a request. It reports, and it delays the failure response.
// A correct password does not reach the failure path. A caller who cannot
// authenticate thus cannot deny service to the account.
type AdminAccountFailureTracker struct {
	mu        sync.Mutex
	state     map[string]*accountFailureState
	threshold int
	window    time.Duration
}

type accountFailureState struct {
	count       int
	sources     map[string]struct{}
	windowStart time.Time
}

const (
	// The delay grows with the count above the threshold. The cap keeps it an
	// inconvenience, never an outage.
	adminAccountDelayStep = 250 * time.Millisecond
	adminAccountMaxDelay  = 2 * time.Second
	// Caps on the tracked accounts and on the addresses counted per account. A
	// flood of made-up emails thus cannot grow the map without limit.
	adminAccountMaxKeys    = 4096
	adminAccountMaxSources = 64
)

// NewAdminAccountFailureTracker starts a sweep that stops when ctx ends.
func NewAdminAccountFailureTracker(ctx context.Context, threshold int, window time.Duration) *AdminAccountFailureTracker {
	t := newAdminAccountFailureTracker(threshold, window)
	go t.cleanupLoop(ctx)
	return t
}

func newAdminAccountFailureTracker(threshold int, window time.Duration) *AdminAccountFailureTracker {
	return &AdminAccountFailureTracker{
		state:     make(map[string]*accountFailureState),
		threshold: threshold,
		window:    window,
	}
}

func (t *AdminAccountFailureTracker) Threshold() int        { return t.threshold }
func (t *AdminAccountFailureTracker) Window() time.Duration { return t.window }

// RecordFailure counts one failure. It returns the count in the window, the
// number of distinct source addresses, and how long to hold the failure
// response. The delay is 0 below the threshold.
func (t *AdminAccountFailureTracker) RecordFailure(email, sourceIP string) (failures, sources int, delay time.Duration) {
	if t == nil || t.threshold <= 0 {
		return 0, 0, 0
	}
	key := strings.ToLower(email)
	now := time.Now()

	t.mu.Lock()
	defer t.mu.Unlock()

	st, ok := t.state[key]
	if ok && now.Sub(st.windowStart) > t.window {
		delete(t.state, key)
		st, ok = nil, false
	}
	if !ok {
		if len(t.state) >= adminAccountMaxKeys {
			t.pruneLocked(now)
		}
		if len(t.state) >= adminAccountMaxKeys {
			// The map is full of live windows. Counting stops, and the per-address
			// slow-down and the rate limiter still hold.
			return 0, 0, 0
		}
		st = &accountFailureState{sources: make(map[string]struct{}), windowStart: now}
		t.state[key] = st
	}

	st.count++
	if sourceIP != "" && len(st.sources) < adminAccountMaxSources {
		st.sources[sourceIP] = struct{}{}
	}

	if st.count > t.threshold {
		delay = time.Duration(st.count-t.threshold) * adminAccountDelayStep
		delay = min(delay, adminAccountMaxDelay)
	}
	return st.count, len(st.sources), delay
}

// RecordSuccess clears the count: the account holder is present.
func (t *AdminAccountFailureTracker) RecordSuccess(email string) {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.state, strings.ToLower(email))
}

// pruneLocked drops every window that has run out. Call with t.mu held.
func (t *AdminAccountFailureTracker) pruneLocked(now time.Time) {
	for k, st := range t.state {
		if now.Sub(st.windowStart) > t.window {
			delete(t.state, k)
		}
	}
}

func (t *AdminAccountFailureTracker) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			t.mu.Lock()
			t.pruneLocked(time.Now())
			t.mu.Unlock()
		}
	}
}

// The default has no sweep. InitAdminAccountFailures replaces it at startup.
var AdminAccountFailures = newAdminAccountFailureTracker(10, 15*time.Minute)

func InitAdminAccountFailures(ctx context.Context) {
	AdminAccountFailures = NewAdminAccountFailureTracker(ctx,
		getEnvInt("ADMIN_ACCOUNT_FAILURE_THRESHOLD", 10),
		time.Duration(getEnvInt("ADMIN_ACCOUNT_FAILURE_WINDOW_MINUTES", 15))*time.Minute,
	)
}
