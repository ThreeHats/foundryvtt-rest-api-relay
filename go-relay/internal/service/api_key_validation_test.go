package service

// Tests for the WebSocket-side credential checks. /relay and /ws/api do not
// pass through the HTTP auth middleware, thus these validators carry the same
// gates: a master key is not a credential, and a disabled, unverified, or
// rotation-flagged account authenticates nothing.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

func newValidationTestDB(t *testing.T) *database.DB {
	t.Helper()
	t.Setenv("SQLITE_PATH", filepath.Join(t.TempDir(), "validation.db"))
	db, err := database.New(&config.Config{DBType: "sqlite"})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := db.Migrate(); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

// seedAccount stores one verified, enabled account with one scoped key and one
// connection token, and returns the plaintext of each.
func seedAccount(t *testing.T, db *database.DB) (user *model.User, masterKey, scopedKey, connToken string) {
	t.Helper()
	ctx := context.Background()

	masterKey = "master-plaintext-key"
	user = &model.User{Email: "ws@example.com", Password: "x", APIKey: masterKey, EmailVerified: true}
	if err := db.UserStore().Create(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	scopedKey = "scoped-plaintext-key"
	key := &model.ApiKey{
		UserID: user.ID, Key: scopedKey, Name: "test",
		Scopes: model.ScopesString(model.DefaultScopes), Enabled: true,
	}
	if err := db.ApiKeyStore().Create(ctx, key); err != nil {
		t.Fatalf("create scoped key: %v", err)
	}

	connToken = "connection-token-plaintext"
	sum := sha256.Sum256([]byte(connToken))
	token := &model.ConnectionToken{UserID: user.ID, TokenHash: hex.EncodeToString(sum[:]), Name: "world"}
	if err := db.ConnectionTokenStore().Create(ctx, token); err != nil {
		t.Fatalf("create connection token: %v", err)
	}
	return user, masterKey, scopedKey, connToken
}

// TestValidateAPIKeyDetailedRefusesTheMasterKey is the H1 regression guard: a
// master key must not authenticate /ws/api or produce an unrestricted policy.
func TestValidateAPIKeyDetailedRefusesTheMasterKey(t *testing.T) {
	db := newValidationTestDB(t)
	_, masterKey, scopedKey, _ := seedAccount(t, db)
	ctx := context.Background()

	if got := ValidateAPIKeyDetailed(ctx, db, masterKey); got.Valid {
		t.Fatal("the master key authenticated; it is not a credential")
	}
	if got := ValidateAPIKeyDetailed(ctx, db, model.HashAPIKey(masterKey)); got.Valid {
		t.Fatal("the master key hash authenticated")
	}
	if got := ValidateAPIKeyDetailed(ctx, db, scopedKey); !got.Valid {
		t.Fatal("the scoped key must still authenticate")
	}
}

// TestValidateAPIKeyDetailedStampsTheScopedPrincipal proves the /ws/api policy
// gets an explicit principal, never an absent one.
func TestValidateAPIKeyDetailedStampsTheScopedPrincipal(t *testing.T) {
	db := newValidationTestDB(t)
	_, _, scopedKey, _ := seedAccount(t, db)

	v, err := MakeWSValidateAPIKey(db)(scopedKey)
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if !v.Valid || v.Principal != ws.PrincipalScopedKey {
		t.Fatalf("got valid=%v principal=%v, want a valid scoped principal", v.Valid, v.Principal)
	}

	bad, err := MakeWSValidateAPIKey(db)("no-such-key")
	if err != nil {
		t.Fatalf("validate: %v", err)
	}
	if bad.Valid || bad.Principal != ws.PrincipalUnknown {
		t.Fatalf("got valid=%v principal=%v, want an unknown principal", bad.Valid, bad.Principal)
	}
}

// TestWSValidatorsCheckAccountState is the H2 regression: both validators used
// to read the key only, thus disabling an account left its whole WebSocket
// surface working.
func TestWSValidatorsCheckAccountState(t *testing.T) {
	cases := []struct {
		name  string
		apply func(u *model.User)
	}{
		{"a disabled account", func(u *model.User) { u.Disabled = true }},
		{"an unverified email", func(u *model.User) { u.EmailVerified = false }},
		{"a required key rotation", func(u *model.User) { u.APIKeyRotationRequired = true }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := newValidationTestDB(t)
			user, _, scopedKey, connToken := seedAccount(t, db)
			ctx := context.Background()

			// Both credentials work while the account is in good standing.
			if !ValidateAPIKeyDetailed(ctx, db, scopedKey).Valid {
				t.Fatal("the scoped key does not authenticate before the change")
			}
			if _, _, _, _, _, err := MakeWSValidateConnectionToken(db)(connToken); err != nil {
				t.Fatalf("the connection token does not authenticate before the change: %v", err)
			}

			tc.apply(user)
			if err := db.UserStore().Update(ctx, user); err != nil {
				t.Fatalf("update user: %v", err)
			}

			if ValidateAPIKeyDetailed(ctx, db, scopedKey).Valid {
				t.Errorf("%s still authenticates a scoped key on /ws/api", tc.name)
			}
			if _, _, _, _, _, err := MakeWSValidateConnectionToken(db)(connToken); err == nil {
				t.Errorf("%s still authenticates a connection token on /relay", tc.name)
			}
		})
	}
}

// TestConnectionTokenBindWindow covers the pairing window. An unbound token
// takes the id of the first world that uses it, thus until it binds it can claim
// ANY world of the account and the cross-world tunnel reads that world's
// permissions. Every real flow uses a token within seconds of minting, so an
// older unbound token is an abandoned one.
func TestConnectionTokenBindWindow(t *testing.T) {
	db := newValidationTestDB(t)
	_, _, _, connToken := seedAccount(t, db)
	validate := MakeWSValidateConnectionToken(db)

	// A fresh unbound token still pairs: this is how a headless world connects.
	_, _, _, tokenID, boundClientID, err := validate(connToken)
	if err != nil {
		t.Fatalf("a fresh unbound token was refused: %v", err)
	}
	if boundClientID != "" {
		t.Fatalf("boundClientId = %q, want the token to be unbound", boundClientID)
	}

	original := connectionTokenBindGrace
	t.Cleanup(func() { connectionTokenBindGrace = original })
	connectionTokenBindGrace = func() time.Duration { return time.Nanosecond }

	if _, _, _, _, _, err := validate(connToken); err == nil {
		t.Fatal("an abandoned unbound token can still claim any world of the account")
	}

	// A bound token is never refused by the window: a paired world keeps working
	// for as long as the operator keeps the pairing.
	if _, bindErr := db.ConnectionTokenStore().BindClientID(context.Background(), tokenID, "fvtt_owner"); bindErr != nil {
		t.Fatalf("bind: %v", bindErr)
	}
	_, _, _, _, boundClientID, err = validate(connToken)
	if err != nil {
		t.Fatalf("a bound token was refused by the pairing window: %v", err)
	}
	if boundClientID != "fvtt_owner" {
		t.Fatalf("boundClientId = %q, want fvtt_owner", boundClientID)
	}
}

// TestBindConnectionTokenClientIDReportsTheOwner covers the bind race. Two
// worlds can present ONE unbound token at the same moment: both read it as
// unbound, and only one write lands. The loser is already connected by then,
// thus the bind must report that it owns nothing and the relay must refuse it.
// A world that races ITSELF, however, is a correct result and must stay online.
func TestBindConnectionTokenClientIDReportsTheOwner(t *testing.T) {
	ctx := context.Background()

	t.Run("an unbound token binds", func(t *testing.T) {
		db := newValidationTestDB(t)
		_, _, _, connToken := seedAccount(t, db)
		_, _, _, tokenID, _, err := MakeWSValidateConnectionToken(db)(connToken)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		if owned, err := MakeBindConnectionTokenClientID(db)(tokenID, "fvtt_first"); err != nil || !owned {
			t.Fatal("the first world did not take the token")
		}
		ct, err := db.ConnectionTokenStore().FindByID(ctx, tokenID)
		if err != nil || ct == nil || ct.ClientID != "fvtt_first" {
			t.Fatalf("clientId = %v, want fvtt_first", ct)
		}
	})

	t.Run("the loser of a race owns nothing", func(t *testing.T) {
		db := newValidationTestDB(t)
		_, _, _, connToken := seedAccount(t, db)
		_, _, _, tokenID, _, err := MakeWSValidateConnectionToken(db)(connToken)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		// The rival world writes between the read above and the bind below.
		if _, err := db.ConnectionTokenStore().BindClientID(ctx, tokenID, "fvtt_winner"); err != nil {
			t.Fatalf("bind: %v", err)
		}
		if owned, err := MakeBindConnectionTokenClientID(db)(tokenID, "fvtt_loser"); err != nil || owned {
			t.Fatal("the loser kept a claim on a token bound to fvtt_winner")
		}
		ct, err := db.ConnectionTokenStore().FindByID(ctx, tokenID)
		if err != nil || ct == nil || ct.ClientID != "fvtt_winner" {
			t.Fatalf("clientId = %v, want the winner to keep the token", ct)
		}
	})

	t.Run("one world that races itself stays online", func(t *testing.T) {
		db := newValidationTestDB(t)
		_, _, _, connToken := seedAccount(t, db)
		_, _, _, tokenID, _, err := MakeWSValidateConnectionToken(db)(connToken)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		// Two connects of one world: a reconnect that overlaps the first connect.
		if _, err := db.ConnectionTokenStore().BindClientID(ctx, tokenID, "fvtt_same"); err != nil {
			t.Fatalf("bind: %v", err)
		}
		if owned, err := MakeBindConnectionTokenClientID(db)(tokenID, "fvtt_same"); err != nil || !owned {
			t.Fatal("a world was refused its own token")
		}
	})

	t.Run("a deleted token owns nothing", func(t *testing.T) {
		db := newValidationTestDB(t)
		user, _, _, connToken := seedAccount(t, db)
		_, _, _, tokenID, _, err := MakeWSValidateConnectionToken(db)(connToken)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		if err := db.ConnectionTokenStore().Delete(ctx, tokenID, user.ID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if owned, err := MakeBindConnectionTokenClientID(db)(tokenID, "fvtt_gone"); err != nil || owned {
			t.Fatal("a deleted token still gave a claim")
		}
	})

	t.Run("a failed write owns nothing", func(t *testing.T) {
		db := newValidationTestDB(t)
		_, _, _, connToken := seedAccount(t, db)
		_, _, _, tokenID, _, err := MakeWSValidateConnectionToken(db)(connToken)
		if err != nil {
			t.Fatalf("validate: %v", err)
		}
		db.Close()
		owned, err := MakeBindConnectionTokenClientID(db)(tokenID, "fvtt_unbound")
		if owned {
			t.Fatal("a connect kept a token that the bind did not write")
		}
		if err == nil {
			t.Fatal("a failed write did not report its error, thus the relay cannot tell it from a lost race")
		}
	})
}

// A database error is not a bad token: the relay must tell the module to retry.
func TestConnectionTokenLookupDBErrorIsUnavailable(t *testing.T) {
	db := newValidationTestDB(t)
	_, _, _, connToken := seedAccount(t, db)
	validate := MakeWSValidateConnectionToken(db)
	db.Close()

	_, _, _, _, _, err := validate(connToken)
	if !errors.Is(err, ws.ErrAuthUnavailable) {
		t.Fatalf("err = %v, want ws.ErrAuthUnavailable", err)
	}
}

// TestValidationReportsAFaultAsUnavailable: when the database cannot answer,
// the WebSocket validator gives ErrAuthUnavailable, not an invalid key.
func TestValidationReportsAFaultAsUnavailable(t *testing.T) {
	db := newValidationTestDB(t)
	db.Close()

	if r := ValidateAPIKeyDetailed(context.Background(), db, "any-key"); r.Valid || !r.Unavailable {
		t.Fatalf("a closed database gave %+v, want Valid false and Unavailable true", r)
	}
	if _, err := MakeWSValidateAPIKey(db)("any-key"); !errors.Is(err, ws.ErrAuthUnavailable) {
		t.Fatalf("the WebSocket validator gave %v, want ErrAuthUnavailable", err)
	}
}

// TestValidatorsRefuseAKeyPlaceholder: a value that starts with the placeholder
// prefix is never a key. The stored row here has the hash of such a value,
// which is the state a 3.x binary leaves after it accepts the value. The
// validators must still refuse it.
func TestValidatorsRefuseAKeyPlaceholder(t *testing.T) {
	db := newValidationTestDB(t)
	user, _, _, _ := seedAccount(t, db)
	ctx := context.Background()

	presented := model.KeyPlaceholderPrefix + "5"
	taken := &model.ApiKey{
		UserID: user.ID, Key: presented, Name: "taken",
		Scopes: model.ScopesString(model.DefaultScopes), Enabled: true,
	}
	if err := db.ApiKeyStore().Create(ctx, taken); err != nil {
		t.Fatalf("create the row: %v", err)
	}

	if got := ValidateAPIKeyDetailed(ctx, db, presented); got.Valid || got.Unavailable {
		t.Fatalf("ValidateAPIKeyDetailed: valid=%v unavailable=%v, want a refusal", got.Valid, got.Unavailable)
	}
	if ValidateAPIKey(ctx, db, presented) {
		t.Fatal("ValidateAPIKey accepted a placeholder")
	}
	v, err := MakeWSValidateAPIKey(db)(presented)
	if err != nil {
		t.Fatalf("MakeWSValidateAPIKey: %v", err)
	}
	if v.Valid || v.Principal != ws.PrincipalUnknown || v.ScopedKeyID != 0 {
		t.Fatalf("MakeWSValidateAPIKey: valid=%v principal=%v keyID=%d, want a refusal", v.Valid, v.Principal, v.ScopedKeyID)
	}
}

// TestValidatorsRefuseAKeyPlaceholderBeforeTheLookup: the database is nil, thus
// a lookup would panic.
func TestValidatorsRefuseAKeyPlaceholderBeforeTheLookup(t *testing.T) {
	presented := model.KeyPlaceholderPrefix + "0123456789abcdef0123456789abcdef"
	if got := ValidateAPIKeyDetailed(context.Background(), nil, presented); got.Valid || got.Unavailable {
		t.Fatalf("ValidateAPIKeyDetailed: valid=%v unavailable=%v, want a refusal", got.Valid, got.Unavailable)
	}
	if _, _, _, _, _, err := MakeWSValidateConnectionToken(nil)(presented); err == nil || errors.Is(err, ws.ErrAuthUnavailable) {
		t.Fatalf("MakeWSValidateConnectionToken: err=%v, want a plain refusal", err)
	}
}
