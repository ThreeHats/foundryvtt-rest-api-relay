package handler

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/worker"
)

// A 2048-bit key takes a noticeable time to make, thus the tests share one.
var sessionTestKey = sync.OnceValue(func() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return key
})

// startSessionBody adds a live handshake of the account and gives the request
// body that redeems it.
func startSessionBody(t *testing.T, token, account string) string {
	t.Helper()
	key := sessionTestKey()
	handshakeMu.Lock()
	handshakes[token] = &PendingHandshake{
		PrivateKey: key,
		Nonce:      "nonce-1",
		FoundryURL: "https://foundry.example.com",
		Username:   "Gamemaster",
		APIKey:     account,
		ExpiresAt:  time.Now().Add(handshakeTTL),
	}
	handshakeMu.Unlock()

	plain, _ := json.Marshal(map[string]string{"password": "pw", "nonce": "nonce-1"})
	enc, err := rsa.EncryptOAEP(sha256.New(), rand.Reader, &key.PublicKey, plain, nil)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	body, _ := json.Marshal(map[string]string{
		"handshakeToken":    token,
		"encryptedPassword": base64.StdEncoding.EncodeToString(enc),
	})
	return string(body)
}

func postStartSession(h http.HandlerFunc, body, account string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/start-session", strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h(w, withReqCtx(r, &helpers.RequestContext{MasterAPIKey: account}))
	return w
}

func hasHandshake(token string) bool {
	handshakeMu.RLock()
	defer handshakeMu.RUnlock()
	_, ok := handshakes[token]
	return ok
}

// The handshake holds the Foundry URL and the login name of one account. A
// key of a different account must not redeem it, and must not use it up.
func TestStartSessionRefusesTheHandshakeOfAnotherAccount(t *testing.T) {
	resetHandshakes(t)
	headless := worker.NewHeadlessManager(nil, nil, &config.Config{MaxHeadlessSessions: 5})
	h := sessionStartHandler(nil, &config.Config{}, headless)
	body := startSessionBody(t, "hs-a", "acct-a")

	w := postStartSession(h, body, "acct-b")

	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Invalid or expired handshake token") {
		t.Fatalf("status = %d, want the 400 of an unknown token (body=%s)", w.Code, w.Body.String())
	}
	if !hasHandshake("hs-a") {
		t.Error("the request of a different account used up the handshake")
	}
}

// Without a connection token the module in the new browser context cannot
// connect. The launch would start Chrome, log in and wait for the full poll
// time. The caller must get an answer at once.
func TestStartSessionStopsWhenTheTokenMintFails(t *testing.T) {
	resetHandshakes(t)
	t.Setenv("SQLITE_PATH", filepath.Join(t.TempDir(), "session.db"))
	db, err := database.New(&config.Config{DBType: "sqlite"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	headless := worker.NewHeadlessManager(nil, nil, &config.Config{MaxHeadlessSessions: 5})
	h := sessionStartHandler(db, &config.Config{}, headless)
	// The database has no account with this hash, thus no token can be made.
	body := startSessionBody(t, "hs-a", "acct-a")

	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- postStartSession(h, body, "acct-a") }()
	select {
	case w := <-done:
		if w.Code != http.StatusServiceUnavailable {
			t.Fatalf("status = %d, want 503 (body=%s)", w.Code, w.Body.String())
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the handler started a launch with no connection token")
	}
	if got := len(headless.ListAllSessions()); got != 0 {
		t.Errorf("sessions = %d, want 0", got)
	}
}
