package handler

// A password change ends every other session of the account and keeps the one
// that made the request. A refused change ends nothing: a weak-password attempt
// must not sign the caller out.

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

const pwTestPassword = "CorrectHorse1"

// seedPasswordUser creates an account whose stored hash matches pwTestPassword.
func seedPasswordUser(t *testing.T, db *database.DB) *model.User {
	t.Helper()
	masterKey, err := model.GenerateAPIKey()
	if err != nil {
		t.Fatalf("generate master key: %v", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(pwTestPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	user := &model.User{
		Email:              "pwchange-" + masterKey[:8] + "@example.com",
		Password:           string(hash),
		APIKey:             masterKey,
		SubscriptionStatus: sql.NullString{String: "free", Valid: true},
		EmailVerified:      true,
	}
	if err := db.UserStore().Create(context.Background(), user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	return user
}

// sessionAlive reports whether the token still authenticates.
func sessionAlive(t *testing.T, db *database.DB, raw string) bool {
	t.Helper()
	s, err := db.SessionStore().FindByTokenHash(context.Background(), model.HashSessionToken(raw))
	if err != nil {
		t.Fatalf("find session: %v", err)
	}
	return s != nil
}

func passwordTestRouter(t *testing.T, db *database.DB) chi.Router {
	t.Helper()
	root := chi.NewRouter()
	root.Mount("/auth", AuthRouter(db, &config.Config{}, nil))
	return root
}

// changePassword sends one /auth/change-password request. Each caller uses its
// own address, because the account-management limiter counts by address.
func changePassword(t *testing.T, router chi.Router, token, body, remote string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/auth/change-password", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.RemoteAddr = remote
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

func TestPasswordChangeKeepsTheCallerSession(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedPasswordUser(t, db)
	caller := seedSession(t, db, user)
	other := seedSession(t, db, user)
	router := passwordTestRouter(t, db)

	rec := changePassword(t, router, caller,
		`{"currentPassword":"`+pwTestPassword+`","newPassword":"NewPassword9"}`,
		"198.51.100.10:5000")
	if rec.Code != http.StatusOK {
		t.Fatalf("change password: want 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !sessionAlive(t, db, caller) {
		t.Error("the session that changed the password must stay usable")
	}
	if sessionAlive(t, db, other) {
		t.Error("every other session must end after a password change")
	}
}

func TestRefusedPasswordChangeKeepsEverySession(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedPasswordUser(t, db)
	caller := seedSession(t, db, user)
	other := seedSession(t, db, user)
	router := passwordTestRouter(t, db)

	rec := changePassword(t, router, caller,
		`{"currentPassword":"`+pwTestPassword+`","newPassword":"weak"}`,
		"198.51.100.11:5000")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("weak password: want 400, got %d: %s", rec.Code, rec.Body.String())
	}
	rec = changePassword(t, router, caller,
		`{"currentPassword":"WrongCurrent1","newPassword":"NewPassword9"}`,
		"198.51.100.11:5000")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("wrong current password: want 401, got %d: %s", rec.Code, rec.Body.String())
	}
	if !sessionAlive(t, db, caller) || !sessionAlive(t, db, other) {
		t.Error("a refused password change must end no session")
	}

	// The caller can still change the password, thus nothing was revoked early.
	rec = changePassword(t, router, caller,
		`{"currentPassword":"`+pwTestPassword+`","newPassword":"NewPassword9"}`,
		"198.51.100.11:5000")
	if rec.Code != http.StatusOK {
		t.Fatalf("change after two refusals: want 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteAllByUserExceptKeepsOneSession(t *testing.T) {
	db := newRevocationTestDB(t)
	user := seedPasswordUser(t, db)
	keep := seedSession(t, db, user)
	drop := seedSession(t, db, user)
	ctx := context.Background()

	n, err := db.SessionStore().DeleteAllByUserExcept(ctx, user.ID, model.HashSessionToken(keep))
	if err != nil {
		t.Fatalf("delete all but one: %v", err)
	}
	if n != 1 {
		t.Errorf("want 1 session deleted, got %d", n)
	}
	if !sessionAlive(t, db, keep) || sessionAlive(t, db, drop) {
		t.Error("only the named session must survive")
	}

	// An empty hash means keep nothing.
	if _, err := db.SessionStore().DeleteAllByUserExcept(ctx, user.ID, ""); err != nil {
		t.Fatalf("delete all: %v", err)
	}
	if sessionAlive(t, db, keep) {
		t.Error("an empty keep hash must end every session")
	}
}
