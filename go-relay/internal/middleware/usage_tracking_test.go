package middleware

// Tests for the batched-usage helpers: RecordBatchedCalls (POST /batch
// counts each executed operation) and the per-minute bucket debit.

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

type fakeUserStore struct{ counts map[int64]int }

func (f *fakeUserStore) IncrementRequestsBy(_ context.Context, id int64, count int) error {
	f.counts[id] += count
	return nil
}

func TestRecordBatchedCallsCountsUser(t *testing.T) {
	// Drain counts other tests may have left behind.
	RequestCounts.Flush(context.Background(), &fakeUserStore{counts: map[int64]int{}})

	rc := &helpers.RequestContext{
		User:      &model.User{ID: 4242},
		ScopedKey: &helpers.ScopedKeyInfo{ID: 7},
	}
	r := httptest.NewRequest("POST", "/batch", nil)
	r = r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey, rc))

	RecordBatchedCalls(r, nil, 3)
	RecordBatchedCalls(r, nil, 0)  // no-op
	RecordBatchedCalls(r, nil, -2) // no-op

	store := &fakeUserStore{counts: map[int64]int{}}
	RequestCounts.Flush(context.Background(), store)
	if store.counts[4242] != 3 {
		t.Fatalf("user count = %d, want 3", store.counts[4242])
	}
}

func TestRecordBatchedCallsWithoutContext(t *testing.T) {
	// No request context: must not panic, must count nothing.
	RecordBatchedCalls(httptest.NewRequest("POST", "/batch", nil), nil, 5)
}

func TestDebitRateTokens(t *testing.T) {
	rl := NewRateLimiter(context.Background(), time.Minute, 5, "slow down")

	rl.debitRateTokens("key-a", 3)
	if !rl.allow("key-a") || !rl.allow("key-a") {
		t.Fatal("two tokens must remain after a 3-token debit from a burst of 5")
	}
	if rl.allow("key-a") {
		t.Fatal("bucket must be empty after 3 debited + 2 used")
	}

	// A debit above the burst clamps to the burst instead of doing nothing.
	rl.debitRateTokens("key-b", 50)
	if rl.allow("key-b") {
		t.Fatal("a full-burst debit must empty the bucket")
	}

	// Guard paths: nil receiver, empty key, and n <= 0 must not panic.
	var nilRL *RateLimiter
	nilRL.debitRateTokens("x", 1)
	rl.debitRateTokens("", 1)
	rl.debitRateTokens("key-a", 0)
}
