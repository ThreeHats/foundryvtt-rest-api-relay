package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// runBatchWithKeyChange sends a batch of three world-info operations through
// the real auth middleware. change runs when the world has the first
// operation, before its answer. It gives the three results and the number of
// operations that the world got.
func runBatchWithKeyChange(t *testing.T, change func(keys model.ApiKeyStore, key *model.ApiKey)) ([]any, int) {
	t.Helper()
	return runBatchWithKeyChangeAndSetup(t, func(model.ApiKeyStore, *model.ApiKey) {}, change)
}

// runBatchWithKeyChangeAndSetup is runBatchWithKeyChange, with a setup that
// changes the key before the batch starts.
func runBatchWithKeyChangeAndSetup(t *testing.T, setup, change func(keys model.ApiKeyStore, key *model.ApiKey)) ([]any, int) {
	t.Helper()
	db := newRevocationTestDB(t)
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)
	setup(db.ApiKeyStore(), key)

	mgr := ws.NewClientManager(nil, "test-instance")
	pending := ws.NewPendingRequests()
	rig := newWSRig(t, mgr)
	world := rig.connect(t, "fvtt_batch_recheck", user.APIKeyHash.String)

	got := make(chan int, 8)
	go func() {
		n := 0
		for m := range world.msgs {
			n++
			if n == 1 {
				change(db.ApiKeyStore(), key)
				appmw.InvalidateCachedAuthForUser(user.ID)
			}
			got <- n
			reqID, _ := m["requestId"].(string)
			pending.Resolve(reqID, http.StatusOK, map[string]any{"ok": true})
		}
	}()

	authMw := appmw.AuthMiddleware(db, mgr)
	handler := authMw(batchHandler(mgr, pending, db, nil, newSSEAuthRecheck(authMw, 0)))
	r := batchReq(t, world.clientID, map[string]any{
		"operations": []map[string]any{{"type": "world-info"}, {"type": "world-info"}, {"type": "world-info"}},
	})
	r.Header.Set("x-api-key", plaintext)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d (body=%s)", w.Code, w.Body.String())
	}
	assertNoMessage(t, world)
	sent := 0
	for len(got) > 0 {
		sent = <-got
	}
	return decodeBatch(t, w.Body.Bytes())["results"].([]any), sent
}

func assertBatchStoppedAfterTheFirst(t *testing.T, results []any, sent int, reason string) {
	t.Helper()
	if sent != 1 {
		t.Fatalf("the world got %d operations, want 1", sent)
	}
	if first := results[0].(map[string]any); first["success"] != true {
		t.Fatalf("op 0 ran before the change and must succeed: %v", first)
	}
	for i := 1; i < 3; i++ {
		res := results[i].(map[string]any)
		msg, _ := res["error"].(string)
		if res["skipped"] != true || !strings.Contains(msg, reason) {
			t.Fatalf("op %d: want skipped with %q, got %v", i, reason, res)
		}
	}
}

func TestBatchStopsWhenItsKeyIsDeleted(t *testing.T) {
	results, sent := runBatchWithKeyChange(t, func(keys model.ApiKeyStore, key *model.ApiKey) {
		if err := keys.Delete(context.Background(), key.ID); err != nil {
			t.Errorf("delete key: %v", err)
		}
	})
	assertBatchStoppedAfterTheFirst(t, results, sent, "no longer valid")
}

func TestBatchStopsWhenItsKeyIsDisabled(t *testing.T) {
	results, sent := runBatchWithKeyChange(t, func(keys model.ApiKeyStore, key *model.ApiKey) {
		key.Enabled = false
		if err := keys.Update(context.Background(), key); err != nil {
			t.Errorf("update key: %v", err)
		}
	})
	assertBatchStoppedAfterTheFirst(t, results, sent, "no longer valid")
}

func TestBatchStopsWhenItsKeyLosesAScope(t *testing.T) {
	results, sent := runBatchWithKeyChange(t, func(keys model.ApiKeyStore, key *model.ApiKey) {
		key.Scopes = model.ScopeRollRead
		if err := keys.Update(context.Background(), key); err != nil {
			t.Errorf("update key: %v", err)
		}
	})
	assertBatchStoppedAfterTheFirst(t, results, sent, "permissions")
}

// A batch whose key does not change runs to its end.
func TestBatchRunsToItsEndWithAnUnchangedKey(t *testing.T) {
	results, sent := runBatchWithKeyChange(t, func(model.ApiKeyStore, *model.ApiKey) {})
	if sent != 3 {
		t.Fatalf("the world got %d operations, want 3", sent)
	}
	for i, raw := range results {
		if res := raw.(map[string]any); res["success"] != true {
			t.Fatalf("op %d should succeed: %v", i, res)
		}
	}
}

// putKeyAtItsMonthlyLimit gives the key a limit of 2 and one counted request.
// The auth then admits the batch request. The count that the test adds while
// the batch runs is the batch request itself, which the usage middleware counts
// in production. After it, the auth answers 429 for the key.
func putKeyAtItsMonthlyLimit(t *testing.T, keys model.ApiKeyStore, key *model.ApiKey) {
	t.Helper()
	key.MonthlyLimit.Int64, key.MonthlyLimit.Valid = 2, true
	if err := keys.Update(context.Background(), key); err != nil {
		t.Fatalf("set the limit: %v", err)
	}
	countOneRequest(t, keys, key)
}

func countOneRequest(t *testing.T, keys model.ApiKeyStore, key *model.ApiKey) {
	t.Helper()
	if err := keys.IncrementMonthlyRequests(context.Background(), key.ID); err != nil {
		t.Errorf("count a request: %v", err)
	}
}

// The auth refuses a key at its monthly limit with 429 and gives no key state.
// A scope that the owner removes must still stop the batch.
func TestBatchStopsWhenAKeyAtItsLimitLosesAScope(t *testing.T) {
	results, sent := runBatchWithKeyChangeAndSetup(t,
		func(keys model.ApiKeyStore, key *model.ApiKey) { putKeyAtItsMonthlyLimit(t, keys, key) },
		func(keys model.ApiKeyStore, key *model.ApiKey) {
			countOneRequest(t, keys, key)
			key.Scopes = model.ScopeRollRead
			if err := keys.Update(context.Background(), key); err != nil {
				t.Errorf("update key: %v", err)
			}
		})
	assertBatchStoppedAfterTheFirst(t, results, sent, "permissions")
}

// The limit alone does not stop a batch in progress: it gates the requests
// that follow.
func TestBatchRunsToItsEndWithAnUnchangedKeyAtItsLimit(t *testing.T) {
	results, sent := runBatchWithKeyChangeAndSetup(t,
		func(keys model.ApiKeyStore, key *model.ApiKey) { putKeyAtItsMonthlyLimit(t, keys, key) },
		func(keys model.ApiKeyStore, key *model.ApiKey) { countOneRequest(t, keys, key) })
	if sent != 3 {
		t.Fatalf("the world got %d operations, want 3", sent)
	}
	for i, raw := range results {
		if res := raw.(map[string]any); res["success"] != true {
			t.Fatalf("op %d should succeed: %v", i, res)
		}
	}
}
