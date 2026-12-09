package service

import (
	"context"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/rs/zerolog/log"
)

// AuditRecorder writes audit entries asynchronously. Record never blocks and
// drops on a full queue: a slow audit must never slow an API call.
type AuditRecorder struct {
	store model.ApiAuditLogStore
	ch    chan *model.ApiAuditLog
	wg    sync.WaitGroup

	mu      sync.Mutex
	stopped bool
	dropped int64
}

// queueSize <= 0 uses 1024.
func NewAuditRecorder(store model.ApiAuditLogStore, queueSize int) *AuditRecorder {
	if queueSize <= 0 {
		queueSize = 1024
	}
	a := &AuditRecorder{
		store: store,
		ch:    make(chan *model.ApiAuditLog, queueSize),
	}
	a.wg.Add(1)
	go a.run()
	return a
}

func (a *AuditRecorder) Record(entry *model.ApiAuditLog) {
	if a == nil || entry == nil {
		return
	}
	a.mu.Lock()
	if a.stopped {
		a.mu.Unlock()
		return
	}
	select {
	case a.ch <- entry:
	default:
		a.dropped++
		if a.dropped%1000 == 1 {
			log.Warn().Int64("dropped", a.dropped).Msg("audit log: queue full, dropping entries")
		}
	}
	a.mu.Unlock()
}

// Stop drains the queue and stops the writer.
func (a *AuditRecorder) Stop() {
	if a == nil {
		return
	}
	a.mu.Lock()
	if a.stopped {
		a.mu.Unlock()
		return
	}
	a.stopped = true
	a.mu.Unlock()
	close(a.ch)
	a.wg.Wait()
}

func (a *AuditRecorder) run() {
	defer a.wg.Done()
	for entry := range a.ch {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := a.store.Create(ctx, entry); err != nil {
			// Debug level, so a broken table cannot flood the logs.
			log.Debug().Err(err).Msg("audit log: failed to persist entry")
		}
		cancel()
	}
}
