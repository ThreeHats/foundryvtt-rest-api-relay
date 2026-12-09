package handler

import (
	"context"
	"strconv"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"golang.org/x/crypto/bcrypt"
)

func passwordIs(t *testing.T, db *database.DB, userID int64, password string) bool {
	t.Helper()
	user, err := db.UserStore().FindByID(context.Background(), userID)
	if err != nil || user == nil {
		t.Fatalf("find user: %v", err)
	}
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) == nil
}

// setPassword does what a password change in the dashboard does to the row.
func setPassword(t *testing.T, db *database.DB, userID int64, password string) {
	t.Helper()
	ctx := context.Background()
	user, err := db.UserStore().FindByID(ctx, userID)
	if err != nil || user == nil {
		t.Fatalf("find user: %v", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	user.Password = string(hash)
	if err := db.UserStore().Update(ctx, user); err != nil {
		t.Fatalf("update user: %v", err)
	}
}

func seedAdmin(t *testing.T, db *database.DB) *model.User {
	t.Helper()
	user := seedPasswordUser(t, db)
	if err := db.UserStore().SetRole(context.Background(), user.ID, "admin"); err != nil {
		t.Fatalf("set role: %v", err)
	}
	return user
}

func TestAdminPasswordResetSetsThePasswordAndEndsTheSessions(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	admin := seedAdmin(t, db)
	session := seedSession(t, db, admin)

	if err := ApplyAdminPasswordReset(ctx, db, admin.Email, "Recovered1pass", 8); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if !passwordIs(t, db, admin.ID, "Recovered1pass") {
		t.Error("the account does not have the new password")
	}
	if passwordIs(t, db, admin.ID, pwTestPassword) {
		t.Error("the old password still works")
	}
	if sessionAlive(t, db, session) {
		t.Error("a dashboard session of the account is still alive")
	}
	entry, err := db.JWTDenylistStore().FindEntry(ctx, model.AdminBlanketDenyKey(strconv.FormatInt(admin.ID, 10)))
	if err != nil || entry == nil {
		t.Errorf("the admin sessions of the account are not denied: %v (%v)", entry, err)
	}
}

// TestAdminPasswordResetAppliesOneValueOneTime: the variable can stay set
// across restarts. A second apply of the same value must not undo a password
// change from the dashboard.
func TestAdminPasswordResetAppliesOneValueOneTime(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	admin := seedAdmin(t, db)

	if err := ApplyAdminPasswordReset(ctx, db, admin.Email, "Recovered1pass", 8); err != nil {
		t.Fatalf("first apply: %v", err)
	}
	setPassword(t, db, admin.ID, "Dashboard2pass")
	session := seedSession(t, db, admin)

	if err := ApplyAdminPasswordReset(ctx, db, admin.Email, "Recovered1pass", 8); err != nil {
		t.Fatalf("second apply: %v", err)
	}
	if !passwordIs(t, db, admin.ID, "Dashboard2pass") {
		t.Fatal("a restart with the same value replaced the password from the dashboard")
	}
	if !sessionAlive(t, db, session) {
		t.Error("a restart with the same value ended a session")
	}

	// A new value applies.
	if err := ApplyAdminPasswordReset(ctx, db, admin.Email, "Recovered3pass", 8); err != nil {
		t.Fatalf("apply of a new value: %v", err)
	}
	if !passwordIs(t, db, admin.ID, "Recovered3pass") {
		t.Fatal("a new value did not apply")
	}
	// The record holds the last value only, thus the first value applies again.
	if err := ApplyAdminPasswordReset(ctx, db, admin.Email, "Recovered1pass", 8); err != nil {
		t.Fatalf("apply of the first value again: %v", err)
	}
	if !passwordIs(t, db, admin.ID, "Recovered1pass") {
		t.Fatal("the first value did not apply after a different value")
	}

	// The record never holds the value.
	hash, err := db.AdminPasswordResetStore().AppliedHash(ctx, admin.ID)
	if err != nil || hash == "" || hash == "Recovered1pass" {
		t.Fatalf("applied hash = %q (%v)", hash, err)
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte("Recovered1pass")) != nil {
		t.Error("the record is not a bcrypt hash of the applied value")
	}
}

func TestAdminPasswordResetRefusals(t *testing.T) {
	db := newRevocationTestDB(t)
	ctx := context.Background()
	admin := seedAdmin(t, db)
	plain := seedPasswordUser(t, db)

	if err := ApplyAdminPasswordReset(ctx, db, admin.Email, "", 8); err != nil {
		t.Errorf("an unset variable gave an error: %v", err)
	}
	for name, tc := range map[string]struct{ email, password string }{
		"no ADMIN_EMAIL":            {"", "Recovered1pass"},
		"an unknown email":          {"nobody@example.com", "Recovered1pass"},
		"an account with no admin":  {plain.Email, "Recovered1pass"},
		"a short password":          {admin.Email, "Ab1"},
		"a password with no number": {admin.Email, "NoNumberHere"},
	} {
		if err := ApplyAdminPasswordReset(ctx, db, tc.email, tc.password, 8); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if !passwordIs(t, db, admin.ID, pwTestPassword) || !passwordIs(t, db, plain.ID, pwTestPassword) {
		t.Error("a refused reset changed a password")
	}
}
