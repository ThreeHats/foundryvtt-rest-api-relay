package service

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// RemoteRequestBatcher collapses the 20-50 remote-request calls of one entity
// transfer into a single summary notification. Grouped by (userID,
// sourceTokenID, targetClientID) over a window that starts at the first event
// and defaults to 5 minutes.
type RemoteRequestBatcher struct {
	mu         sync.Mutex
	pending    map[batchKey]*batchEntry
	dispatcher *Dispatcher
	window     time.Duration
	done       chan struct{}
	userWindow map[int64]time.Duration
}

type batchKey struct {
	UserID        int64
	SourceTokenID int64
	TargetClient  string
}

type batchEntry struct {
	ScopeCounts map[string]int // scope → count
	FailCount   int
	TotalCount  int
	FirstAt     time.Time
	LastAt      time.Time
	Timer       *time.Timer
	TokenName   string // for the notification body
}

func NewRemoteRequestBatcher(dispatcher *Dispatcher, window time.Duration) *RemoteRequestBatcher {
	if window <= 0 {
		window = 5 * time.Minute
	}
	return &RemoteRequestBatcher{
		pending:    make(map[batchKey]*batchEntry),
		dispatcher: dispatcher,
		window:     window,
		done:       make(chan struct{}),
		userWindow: make(map[int64]time.Duration),
	}
}

// SetUserWindow overrides the global window; 0 reverts to it.
func (b *RemoteRequestBatcher) SetUserWindow(userID int64, d time.Duration) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if d <= 0 {
		delete(b.userWindow, userID)
	} else {
		b.userWindow[userID] = d
	}
}

// Add records an event, starting the flush timer on the first of a batch.
func (b *RemoteRequestBatcher) Add(userID int64, sourceTokenID int64, targetClientID, action, tokenName string, success bool) {
	key := batchKey{
		UserID:        userID,
		SourceTokenID: sourceTokenID,
		TargetClient:  targetClientID,
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	entry, exists := b.pending[key]
	if !exists {
		entry = &batchEntry{
			ScopeCounts: make(map[string]int),
			FirstAt:     time.Now(),
			TokenName:   tokenName,
		}
		window := b.window
		if uw, ok := b.userWindow[userID]; ok && uw > 0 {
			window = uw
		}
		entry.Timer = time.AfterFunc(window, func() {
			b.flush(key)
		})
		b.pending[key] = entry
	}

	// Group by action name: the scope mapping lives in model/scopes.go, which this
	// package cannot import, and the name reads well enough ("create × 12").
	scope := action

	entry.ScopeCounts[scope]++
	entry.TotalCount++
	if !success {
		entry.FailCount++
	}
	entry.LastAt = time.Now()
}

func (b *RemoteRequestBatcher) flush(key batchKey) {
	b.mu.Lock()
	entry, exists := b.pending[key]
	if !exists {
		b.mu.Unlock()
		return
	}
	delete(b.pending, key)
	b.mu.Unlock()

	var lines []string
	for scope, count := range entry.ScopeCounts {
		lines = append(lines, fmt.Sprintf("%s × %d", scope, count))
	}
	failNote := ""
	if entry.FailCount > 0 {
		failNote = fmt.Sprintf(" (%d failed)", entry.FailCount)
	}
	desc := fmt.Sprintf(
		"Cross-world activity: %d action(s)%s in %s\n%s",
		entry.TotalCount,
		failNote,
		time.Since(entry.FirstAt).Round(time.Second),
		strings.Join(lines, "\n"),
	)
	if entry.TokenName != "" {
		desc = fmt.Sprintf("Token \"%s\" → %s\n%s", entry.TokenName, key.TargetClient, desc)
	}

	log.Info().
		Int64("userId", key.UserID).
		Int64("sourceTokenId", key.SourceTokenID).
		Str("targetClient", key.TargetClient).
		Int("totalActions", entry.TotalCount).
		Int("failedActions", entry.FailCount).
		Msg("Flushing batched remote-request notification")

	b.dispatcher.Dispatch(NotificationContext{
		Event:       EventRemoteRequest,
		UserID:      key.UserID,
		ClientID:    key.TargetClient,
		Description: desc,
		Severity:    "info",
	})
}

func (b *RemoteRequestBatcher) Shutdown() {
	close(b.done)
	b.mu.Lock()
	keys := make([]batchKey, 0, len(b.pending))
	for k, entry := range b.pending {
		entry.Timer.Stop()
		keys = append(keys, k)
	}
	b.mu.Unlock()

	for _, k := range keys {
		b.flush(k)
	}
}
