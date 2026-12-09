package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

type APIKeyValidationResult struct {
	Valid bool
	// Unavailable means that the check could not run, for example on a
	// database fault. The key can still be valid.
	Unavailable  bool
	UserID       int64 // relay DB user ID. It is 0 when the lookup failed
	MasterAPIKey string
	// The client allowlist of the key. The dashboard writes the plural list, thus
	// a transport that reads only the singular field enforces nothing. Nil means
	// no restriction.
	ScopedClientIDs []string
	ScopedClientID  string
	ScopedUserID    string
	// ScopedKeyID is the ApiKeys row. A delete or a disable of that row closes
	// the live /ws/api sessions it authenticated.
	ScopedKeyID int64

	// An empty Scopes means "deny all", never "unrestricted".
	Scopes            []string
	EndpointAllowlist []string
	EndpointDenylist  []string

	// clientId -> userId. Once non-empty, a client with no entry has no identity
	// for this key and the transport MUST refuse the request.
	ScopedUserIDs map[string]string
}

// accountUsable applies the account checks of the HTTP auth middleware. A
// transport that skips them keeps a disabled account working.
func accountUsable(user *model.User) bool {
	return user != nil && user.EmailVerified && !user.APIKeyRotationRequired && !user.Disabled
}

// ValidateAPIKeyDetailed accepts a scoped API key only. A master key is not a
// credential: it identifies the account, and its plaintext never returns.
func ValidateAPIKeyDetailed(ctx context.Context, db *database.DB, apiKey string) *APIKeyValidationResult {
	// No real key has the placeholder form. A 3.x binary on the same database
	// can store the hash of a placeholder as the hash of a key, thus the
	// refusal comes before the lookup.
	if model.IsKeyPlaceholder(apiKey) {
		return &APIKeyValidationResult{Valid: false}
	}
	scopedKey, err := db.ApiKeyStore().FindByKey(ctx, apiKey)
	if err != nil {
		log.Error().Err(err).Msg("Error looking up scoped key")
		return &APIKeyValidationResult{Valid: false, Unavailable: true}
	}
	if scopedKey == nil {
		return &APIKeyValidationResult{Valid: false}
	}

	if !scopedKey.Enabled {
		return &APIKeyValidationResult{Valid: false}
	}

	if scopedKey.IsExpired() {
		return &APIKeyValidationResult{Valid: false}
	}

	parentUser, err := db.UserStore().FindByID(ctx, scopedKey.UserID)
	if err != nil {
		log.Error().Err(err).Msg("Error looking up the account of a scoped key")
		return &APIKeyValidationResult{Valid: false, Unavailable: true}
	}
	if !accountUsable(parentUser) {
		return &APIKeyValidationResult{Valid: false}
	}

	// MasterAPIKey is the SHA-256 hash, used as the opaque account identifier.
	// The relay never returns the plaintext, thus nobody can present one.
	return &APIKeyValidationResult{
		Valid:           true,
		UserID:          parentUser.ID,
		MasterAPIKey:    parentUser.APIKeyHash.String,
		ScopedClientIDs: scopedKey.GetScopedClientIDs(),
		ScopedClientID:  scopedKey.ScopedClientID.String,
		ScopedUserID:    scopedKey.ScopedUserID.String,
		ScopedKeyID:     scopedKey.ID,
		// The policy travels with the result, so a transport that bypasses the HTTP
		// auth middleware still applies the same checks.
		Scopes:            scopedKey.GetScopes(),
		EndpointAllowlist: scopedKey.GetEndpointAllowlist(),
		EndpointDenylist:  scopedKey.GetEndpointDenylist(),
		ScopedUserIDs:     scopedKey.GetScopedUserIDs(),
	}
}

func ValidateAPIKey(ctx context.Context, db *database.DB, apiKey string) bool {
	return ValidateAPIKeyDetailed(ctx, db, apiKey).Valid
}

// connectionTokenBindGrace bounds how long a token can stay unbound. An unbound
// token takes the id of the first world that uses it. Until it binds, it can
// claim ANY world of the account, and the cross-world tunnel then reads that
// world's permissions. Every flow that mints a token uses it at once: the
// pairing flow binds at mint time, and a headless token reaches its world in
// seconds. An older unbound token is therefore abandoned. It must be paired
// again. 0 turns the check off.
var connectionTokenBindGrace = sync.OnceValue(func() time.Duration {
	minutes := config.EnvInt("CONNECTION_TOKEN_BIND_GRACE_MINUTES", 60)
	if minutes < 0 {
		minutes = 60
	}
	return time.Duration(minutes) * time.Minute
})

// MakeWSValidateConnectionToken hashes the raw token and looks it up, returning
// the user's master key, the token's IP allowlist, its name, its id, and the
// clientId it is bound to. The relay stores the id on the Client so revoking the
// token disconnects exactly that client, and the name so connection logs can
// show it. An empty boundClientID means the token is not bound yet.
func MakeWSValidateConnectionToken(db *database.DB) func(token string) (masterAPIKey, allowedIPs, tokenName string, tokenID int64, boundClientID string, err error) {
	return func(token string) (string, string, string, int64, string, error) {
		// A connection token has its own table and never has the form of a key
		// placeholder. The refusal keeps one rule for every credential.
		if model.IsKeyPlaceholder(token) {
			return "", "", "", 0, "", fmt.Errorf("invalid connection token")
		}
		hash := sha256.Sum256([]byte(token))
		tokenHash := hex.EncodeToString(hash[:])

		ctx := context.Background()
		ct, err := db.ConnectionTokenStore().FindByTokenHash(ctx, tokenHash)
		if err != nil {
			log.Warn().Err(err).Str("hash", tokenHash[:8]+"…").Msg("Connection token lookup DB error")
			return "", "", "", 0, "", fmt.Errorf("connection token lookup: %w", ws.ErrAuthUnavailable)
		}
		if ct == nil {
			log.Warn().Str("hash", tokenHash[:8]+"…").Msg("Connection token not found in DB")
			return "", "", "", 0, "", fmt.Errorf("invalid connection token")
		}

		user, err := db.UserStore().FindByID(ctx, ct.UserID)
		if err != nil {
			log.Warn().Err(err).Int64("tokenId", ct.ID).Msg("Connection token user lookup DB error")
			return "", "", "", 0, "", fmt.Errorf("connection token user lookup: %w", ws.ErrAuthUnavailable)
		}
		if !accountUsable(user) {
			return "", "", "", 0, "", fmt.Errorf("invalid user for connection token")
		}

		if grace := connectionTokenBindGrace(); grace > 0 && ct.ClientID == "" &&
			ct.CreatedAt.Valid && time.Since(ct.CreatedAt.Time) > grace {
			log.Warn().Int64("tokenId", ct.ID).Str("source", ct.Source).Time("createdAt", ct.CreatedAt.Time).
				Msg("Refusing an unbound connection token past its pairing window. Pair the world again")
			return "", "", "", 0, "", fmt.Errorf("connection token was never paired to a world")
		}

		go db.ConnectionTokenStore().UpdateLastUsed(context.Background(), ct.ID)

		allowedIPs := ""
		if ct.AllowedIPs.Valid {
			allowedIPs = ct.AllowedIPs.String
		}

		// The hash is the only stable account identifier: the relay never stores
		// the plaintext master key.
		return user.APIKeyHash.String, allowedIPs, ct.Name, ct.ID, ct.ClientID, nil
	}
}

// MakeBindConnectionTokenClientID binds a token to the first clientId that uses
// it. Only the manual /session/start flow needs it: that flow gets its clientId
// from the launch, thus the token has none at mint. Pairing and headless
// auto-start bind at mint. After the bind, every later connect must match.
//
// It reports whether the token belongs to clientID after the write. A false
// result means another world owns the token. An error means the write failed,
// thus nothing shows who owns the token. In both cases the caller must refuse
// the connect: a connect with no claim on its token still holds the
// cross-world permissions of a world it does not own.
func MakeBindConnectionTokenClientID(db *database.DB) func(tokenID int64, clientID string) (bool, error) {
	return func(tokenID int64, clientID string) (bool, error) {
		if tokenID == 0 || clientID == "" {
			// There is no token, thus no rival claim on one.
			return true, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		bound, err := db.ConnectionTokenStore().BindClientID(ctx, tokenID, clientID)
		if err != nil {
			// The row stays unbound, thus the next connect tries the bind again.
			return false, fmt.Errorf("bind connection token %d: %w", tokenID, err)
		}
		if bound {
			log.Info().Int64("tokenId", tokenID).Str("clientId", clientID).
				Msg("Connection token bound to its client")
			return true, nil
		}
		// The row was unbound at validation time. Thus the write matched no row
		// for only two reasons: another connect wrote first, or an operator
		// deleted the token. Read the winner. Two connects of ONE world can race,
		// and that result is correct.
		ct, findErr := db.ConnectionTokenStore().FindByID(ctx, tokenID)
		if findErr == nil && ct != nil && ct.ClientID == clientID {
			log.Debug().Int64("tokenId", tokenID).Str("clientId", clientID).
				Msg("Connection token was bound to this same client by a parallel connect")
			return true, nil
		}
		winner := ""
		if findErr == nil && ct != nil {
			winner = ct.ClientID
		}
		log.Warn().Err(findErr).Int64("tokenId", tokenID).Str("clientId", clientID).Str("boundClientId", winner).
			Msg("Refusing the connect: this world does not own the connection token. Another world bound it first, or an operator deleted it. Pair this world again")
		return false, nil
	}
}

func MakeWSValidateAPIKey(db *database.DB) func(token string) (*ws.APIKeyValidation, error) {
	return func(token string) (*ws.APIKeyValidation, error) {
		result := ValidateAPIKeyDetailed(context.Background(), db, token)
		if result.Unavailable {
			return nil, ws.ErrAuthUnavailable
		}
		// This validator accepts scoped keys only, thus a valid result is always
		// a scoped principal.
		principal := ws.PrincipalUnknown
		if result.Valid {
			principal = ws.PrincipalScopedKey
		}
		return &ws.APIKeyValidation{
			Valid:             result.Valid,
			UserID:            result.UserID,
			MasterAPIKey:      result.MasterAPIKey,
			ScopedClientIDs:   result.ScopedClientIDs,
			ScopedClientID:    result.ScopedClientID,
			ScopedUserID:      result.ScopedUserID,
			ScopedKeyID:       result.ScopedKeyID,
			Principal:         principal,
			Scopes:            result.Scopes,
			EndpointAllowlist: result.EndpointAllowlist,
			EndpointDenylist:  result.EndpointDenylist,
			ScopedUserIDs:     result.ScopedUserIDs,
		}, nil
	}
}
