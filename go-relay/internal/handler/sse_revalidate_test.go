package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	appmw "github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

func TestSSEAuthorityChange(t *testing.T) {
	base := func() *helpers.RequestContext {
		rc := scopedTestCtx("master1", "world-a")
		rc.ScopedKey.ID = 7
		rc.ScopedKey.Scopes = []string{model.ScopeRollRead}
		return rc
	}
	if got := sseAuthorityChange(base(), nil); got == "" {
		t.Error("a credential that no longer authenticates did not end the stream")
	}
	if got := sseAuthorityChange(base(), base()); got != "" {
		t.Errorf("the same authority ended the stream: %q", got)
	}

	counted := base()
	counted.ScopedKey.RequestsThisMonth = 99
	counted.ScopedKey.MonthlyLimit = 5000
	if got := sseAuthorityChange(base(), counted); got != "" {
		t.Errorf("a new request count ended the stream: %q", got)
	}

	changes := map[string]func(*helpers.RequestContext){
		"scopes":    func(rc *helpers.RequestContext) { rc.ScopedKey.Scopes = []string{model.ScopeWorldInfo} },
		"clients":   func(rc *helpers.RequestContext) { rc.ScopedKey.ScopedClientIDs = []string{"world-b"} },
		"binding":   func(rc *helpers.RequestContext) { rc.ScopedKey.ScopedUserID = "player-1" },
		"denylist":  func(rc *helpers.RequestContext) { rc.ScopedKey.EndpointDenylist = []string{"/rolls/subscribe"} },
		"key":       func(rc *helpers.RequestContext) { rc.ScopedKey.ID = 8 },
		"account":   func(rc *helpers.RequestContext) { rc.MasterAPIKey = "master2" },
		"no scoped": func(rc *helpers.RequestContext) { rc.ScopedKey = nil },
	}
	for name, change := range changes {
		now := base()
		change(now)
		if got := sseAuthorityChange(base(), now); got == "" {
			t.Errorf("a change of the %s did not end the stream", name)
		}
	}
}

// TestSSEAuthRecheckUsesTheAuthMiddleware runs the recheck through the real
// auth middleware and database: a scope edit changes the authority, and a
// delete makes the credential fail.
func TestSSEAuthRecheckUsesTheAuthMiddleware(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	user := seedUser(t, db)
	key, plaintext := seedScopedKey(t, db, user)
	recheck := newSSEAuthRecheck(appmw.AuthMiddleware(db, nil), 0)

	req := httptest.NewRequest(http.MethodGet, "/rolls/subscribe", nil)
	req.Header.Set("x-api-key", plaintext)

	before, _ := recheck(req)
	if before == nil || before.ScopedKey == nil || before.ScopedKey.ID != key.ID {
		t.Fatalf("the recheck of a valid key gave %+v", before)
	}
	if now, _ := recheck(req); sseAuthorityChange(before, now) != "" {
		t.Fatal("an unchanged key ended the stream")
	}

	key.Scopes = model.ScopeRollRead
	if err := db.ApiKeyStore().Update(ctx, key); err != nil {
		t.Fatalf("update key: %v", err)
	}
	appmw.InvalidateCachedAuthForUser(user.ID)
	if now, _ := recheck(req); sseAuthorityChange(before, now) != "API key permissions changed" {
		t.Error("a scope edit did not give the permissions reason")
	}

	if err := db.ApiKeyStore().Delete(ctx, key.ID); err != nil {
		t.Fatalf("delete key: %v", err)
	}
	appmw.InvalidateCachedAuthForUser(user.ID)
	if got, status := recheck(req); got != nil || status != http.StatusUnauthorized {
		t.Errorf("the recheck of a deleted key gave %+v and %d, want nil and 401", got, status)
	}
}

// TestSSEStreamEndsWhenTheCredentialFails drives the stream handler: a failed
// recheck ends an open stream, and a recheck that holds keeps it open.
func TestSSEStreamEndsWhenTheCredentialFails(t *testing.T) {
	prev := sseRevalidateInterval
	sseRevalidateInterval = 20 * time.Millisecond
	t.Cleanup(func() { sseRevalidateInterval = prev })

	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	rig.connect(t, "reval-world", "master1")
	sseMgr := helpers.NewSSEManager()

	stream := func(recheck sseAuthRecheck, timeout time.Duration) (time.Duration, string) {
		rc := scopedTestCtx("master1", "reval-world")
		r := withReqCtx(httptest.NewRequest(http.MethodGet, "/rolls/subscribe?clientId=reval-world", nil), rc)
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		w := httptest.NewRecorder()
		start := time.Now()
		sseSubscribeHandler(w, r.WithContext(ctx), mgr, sseMgr, "roll", recheck)
		return time.Since(start), w.Body.String()
	}

	took, body := stream(func(*http.Request) (*helpers.RequestContext, int) { return nil, http.StatusUnauthorized }, 5*time.Second)
	if !strings.Contains(body, "event: connected") {
		t.Fatalf("the stream did not open: %q", body)
	}
	if took > 2*time.Second {
		t.Errorf("the stream stayed open %v after the credential failed", took)
	}

	same := func(*http.Request) (*helpers.RequestContext, int) {
		return scopedTestCtx("master1", "reval-world"), http.StatusOK
	}
	if took, _ := stream(same, 300*time.Millisecond); took < 250*time.Millisecond {
		t.Errorf("a credential that holds ended the stream after %v", took)
	}

	// A fault of the check is not a refusal: the stream stays open.
	for _, status := range []int{http.StatusInternalServerError, http.StatusServiceUnavailable} {
		fault := func(*http.Request) (*helpers.RequestContext, int) { return nil, status }
		if took, _ := stream(fault, 300*time.Millisecond); took < 250*time.Millisecond {
			t.Errorf("a check that failed with %d ended the stream after %v", status, took)
		}
	}
}

// TestSSEStreamEndsAtTheMonthlyLimit: a key at its monthly limit gets 429 from
// the recheck, and 429 ends the stream.
func TestSSEStreamEndsAtTheMonthlyLimit(t *testing.T) {
	if !sseRefusalEndsStream(http.StatusTooManyRequests) {
		t.Fatal("429 does not end the stream")
	}

	// The account is at its free-tier limit of 5.
	user := &model.User{ID: 3, RequestsThisMonth: 5}
	authMw := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rc := &helpers.RequestContext{User: user, SubscriptionStatus: "free",
				ScopedKey: &helpers.ScopedKeyInfo{ID: 7}}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), helpers.RequestContextKey, rc)))
		})
	}
	req := httptest.NewRequest(http.MethodGet, "/rolls/subscribe", nil)

	if got, status := newSSEAuthRecheck(authMw, 5)(req); got != nil || status != http.StatusTooManyRequests {
		t.Errorf("an account at its limit gave %v and %d, want nil and 429", got, status)
	}
	if got, _ := newSSEAuthRecheck(authMw, 0)(req); got == nil {
		t.Error("an account with no limit was refused")
	}
	user.RequestsThisMonth = 4
	if got, _ := newSSEAuthRecheck(authMw, 5)(req); got == nil {
		t.Error("an account below its limit was refused")
	}
}
