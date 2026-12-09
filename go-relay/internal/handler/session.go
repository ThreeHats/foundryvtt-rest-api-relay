package handler

import (
	"context"
	cryptorand "crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/worker"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/rs/zerolog/log"
)

type PendingHandshake struct {
	PrivateKey   *rsa.PrivateKey
	PublicKeyPEM string
	Nonce        string
	FoundryURL   string
	Username     string
	WorldName    string
	APIKey       string
	InstanceID   string
	ExpiresAt    time.Time
}

const (
	// Each entry holds a 2048-bit RSA private key. The caps bound both the
	// memory an unredeemed handshake holds and the key generation an account
	// can ask for.
	maxPendingHandshakes       = 500
	maxPendingHandshakesPerKey = 20

	handshakeTTL             = 5 * time.Minute
	handshakeCleanupInterval = 60 * time.Second
)

var (
	handshakeMu sync.RWMutex
	handshakes  = make(map[string]*PendingHandshake)
)

// StartHandshakeCleanup drops expired handshakes on a timer until done closes.
// Redemption is the only other way an entry leaves the map, thus a handshake
// that nobody redeems holds its private key for the life of the process.
func StartHandshakeCleanup(done <-chan struct{}) {
	ticker := time.NewTicker(handshakeCleanupInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			CleanupExpiredHandshakes()
		case <-done:
			return
		}
	}
}

// countHandshakes gives the total and the count for one account. The caller
// must hold handshakeMu.
func countHandshakes(apiKey string) (total, forKey int) {
	for _, hs := range handshakes {
		total++
		if hs.APIKey == apiKey {
			forKey++
		}
	}
	return total, forKey
}

// handshakeCapReached reports whether a new handshake would pass a cap. It
// drops expired entries first, so a caller is never refused because of a
// handshake that nobody can redeem any more.
func handshakeCapReached(apiKey string) bool {
	CleanupExpiredHandshakes()
	handshakeMu.RLock()
	total, forKey := countHandshakes(apiKey)
	handshakeMu.RUnlock()
	return total >= maxPendingHandshakes || forKey >= maxPendingHandshakesPerKey
}

// Create a handshake token for secure authentication
//
// The relay opens x-foundry-url from its own host, thus the relay must be able to reach that address. For a relay in
// a container, localhost is the container and not the computer that runs Foundry. Use the LAN address of the Foundry
// host, host.docker.internal, or the service name of Foundry in the same compose file. The relay refuses a loopback
// address, a CGNAT address (100.64.0.0/10) and an IPv6 ULA address unless FOUNDRY_URL_ALLOWLIST permits it. The user
// in x-username must be a Gamemaster (role 4), because the module connects only for a Gamemaster.
//
// @tag Session
// @param {string} x-api-key [header,required] API key header
// @param {string} x-foundry-url [header,required] URL of the Foundry server as the relay reaches it, for example http://192.168.1.42:30000
// @param {string} x-world-name [header] World name header
// @param {string} x-username [header,required] Name of a Foundry user with the Gamemaster role
// @returns Handshake token and encryption details
func sessionHandshakeHandler(db *database.DB, cfg *config.Config) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !cfg.AllowHeadless {
			helpers.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{
				"error":   "Headless sessions are not available on this relay",
				"message": "The operator has disabled headless sessions. To use headless sessions, self-host your own relay instance.",
				"docsUrl": cfg.FrontendURL + "/docs/installation",
			})
			return
		}

		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}
		reqCtx.AuditAction = "session-handshake"

		foundryURL := r.Header.Get("x-foundry-url")
		username := r.Header.Get("x-username")
		worldName := r.Header.Get("x-world-name")

		if foundryURL == "" || username == "" {
			helpers.WriteError(w, http.StatusBadRequest, "x-foundry-url and x-username headers are required")
			return
		}

		// SSRF guard: this URL later reaches chromedp.Navigate.
		if err := urlguard.Validate(r.Context(), foundryURL, cfg.FoundryURLAllowlist); err != nil {
			log.Warn().Err(err).Str("foundryUrl", foundryURL).Msg("Rejected x-foundry-url")
			helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Invalid x-foundry-url: %v", err))
			return
		}

		// Check the cap before the key generation: that is the expensive half,
		// and the caller controls how often it runs.
		if handshakeCapReached(reqCtx.MasterAPIKey) {
			log.Warn().Msg("Session handshake refused: too many handshakes are waiting for redemption")
			helpers.WriteError(w, http.StatusTooManyRequests,
				"Too many handshakes are waiting. Complete or abandon a handshake, then try again")
			return
		}

		privateKey, err := rsa.GenerateKey(cryptorand.Reader, 2048)
		if err != nil {
			log.Error().Err(err).Msg("Failed to generate RSA key pair")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to generate handshake credentials")
			return
		}

		publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
		if err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to marshal public key")
			return
		}

		publicKeyPEM := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: publicKeyBytes}))

		nonceBytes := make([]byte, 16)
		cryptorand.Read(nonceBytes)
		nonce := fmt.Sprintf("%x", nonceBytes)

		tokenBytes := make([]byte, 32)
		cryptorand.Read(tokenBytes)
		handshakeToken := fmt.Sprintf("%x", tokenBytes)

		hs := &PendingHandshake{
			PrivateKey: privateKey, PublicKeyPEM: publicKeyPEM, Nonce: nonce,
			FoundryURL: foundryURL, Username: username, WorldName: worldName,
			APIKey: reqCtx.MasterAPIKey, InstanceID: cfg.InstanceID(),
			ExpiresAt: time.Now().Add(handshakeTTL),
		}

		// The authoritative check: the pre-check above ran before the key
		// generation, thus concurrent callers can both have passed it.
		handshakeMu.Lock()
		total, forKey := countHandshakes(reqCtx.MasterAPIKey)
		if total >= maxPendingHandshakes || forKey >= maxPendingHandshakesPerKey {
			handshakeMu.Unlock()
			helpers.WriteError(w, http.StatusTooManyRequests,
				"Too many handshakes are waiting. Complete or abandon a handshake, then try again")
			return
		}
		handshakes[handshakeToken] = hs
		handshakeMu.Unlock()

		log.Info().Str("foundryUrl", foundryURL).Str("username", username).Msg("Session handshake created")

		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"token": handshakeToken, "publicKey": publicKeyPEM, "nonce": nonce,
			"instanceId": cfg.InstanceID(), "foundryUrl": foundryURL, "username": username,
			"expires": hs.ExpiresAt.Format(time.RFC3339),
		})
	}
}

// Start a headless Foundry session
//
// The relay opens the Foundry world in a headless Chrome browser and logs in. Only the account that made the handshake
// can use its token. The relay answers 408 when the session did not start, 503 when headless sessions are off or the
// relay could not make the connection token for the session. The Foundry user must be a Gamemaster (role 4). For a
// different user, the start fails, because the module does not connect.
//
// @tag Session
// @param {string} handshakeToken [body,required] The token received from session-handshake
// @param {string} encryptedPassword [body,required] Password encrypted with the public key
// @param {string} x-api-key [header,required] API key header
// @returns Session information including sessionId and clientId
func sessionStartHandler(db *database.DB, cfg *config.Config, headless *worker.HeadlessManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := parseBody(r)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		handshakeToken := bodyStr(body, "handshakeToken")
		encryptedPassword := bodyStr(body, "encryptedPassword")

		if handshakeToken == "" || encryptedPassword == "" {
			helpers.WriteError(w, http.StatusBadRequest, "handshakeToken and encryptedPassword are required")
			return
		}

		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}
		reqCtx.AuditAction = "start-session"

		// Only the account that made the handshake can redeem it. A token of
		// a different account gets the answer of an unknown token and stays
		// valid for its owner.
		handshakeMu.Lock()
		hs, exists := handshakes[handshakeToken]
		if exists && hs.APIKey != reqCtx.MasterAPIKey {
			exists = false
		}
		if exists {
			delete(handshakes, handshakeToken)
		}
		handshakeMu.Unlock()

		if !exists || hs.ExpiresAt.Before(time.Now()) {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid or expired handshake token")
			return
		}

		encBytes, err := base64.StdEncoding.DecodeString(encryptedPassword)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid encrypted password encoding")
			return
		}

		decrypted, err := rsa.DecryptOAEP(sha256.New(), cryptorand.Reader, hs.PrivateKey, encBytes, nil)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, "Failed to decrypt password")
			return
		}

		var creds struct {
			Password string `json:"password"`
			Nonce    string `json:"nonce"`
		}
		if err := json.Unmarshal(decrypted, &creds); err != nil {
			helpers.WriteError(w, http.StatusBadRequest, "Invalid decrypted credential format")
			return
		}

		if creds.Nonce != hs.Nonce {
			helpers.WriteError(w, http.StatusUnauthorized, "Nonce mismatch")
			return
		}

		worldName := hs.WorldName
		if wn := bodyStr(body, "worldName"); wn != "" {
			worldName = wn
		}

		if headless == nil {
			helpers.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{
				"error":   "Headless sessions are not available on this relay",
				"message": "The operator has disabled headless sessions. To use headless sessions, self-host your own relay instance.",
				"docsUrl": cfg.FrontendURL + "/docs/installation",
			})
			return
		}

		// Seeded into localStorage, so the module skips manual pairing. Each
		// session has a new browser context, thus the module has no other
		// token. Without one the launch can only wait for its full timeout.
		rawToken := ""
		if db != nil {
			var mintErr error
			rawToken, mintErr = mintHeadlessToken(r.Context(), db, hs.APIKey)
			if mintErr != nil {
				log.Error().Err(mintErr).Msg("Failed to mint the headless connection token. The session was not started")
				helpers.WriteJSON(w, http.StatusServiceUnavailable, map[string]any{
					"error":   "Failed to start headless session",
					"message": "The relay could not make the connection token for the session. Try again later.",
				})
				return
			}
		}

		sessionID, clientID, err := headless.LaunchSession(hs.APIKey, hs.FoundryURL, hs.Username, creds.Password, worldName, rawToken)
		if err != nil {
			// The launch chain reports the local Chrome path and the profile
			// directory. Keep that in the log, and not in the response.
			log.Error().Err(err).Msg("Headless session launch failed")
			helpers.WriteJSON(w, http.StatusRequestTimeout, map[string]any{
				"error":   "Failed to start headless session",
				"message": "Failed to start headless session. This may happen if another GM is already connected.",
			})
			return
		}

		reqCtx.AuditClientID = clientID
		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"success":   true,
			"sessionId": sessionID,
			"clientId":  clientID,
		})
	}
}

// mintHeadlessToken makes and stores the connection token that the module of
// a new headless session connects with. It gives the raw token.
func mintHeadlessToken(ctx context.Context, db *database.DB, account string) (string, error) {
	user, err := db.UserStore().FindByAPIKeyHash(ctx, account)
	if err != nil {
		return "", fmt.Errorf("find the account: %w", err)
	}
	if user == nil {
		return "", errors.New("no account has this identifier")
	}
	raw, hash, err := worker.GenerateHeadlessToken()
	if err != nil {
		return "", fmt.Errorf("generate the token: %w", err)
	}
	ct := &model.ConnectionToken{
		UserID:    user.ID,
		TokenHash: hash,
		Name:      fmt.Sprintf("headless session %s", time.Now().Format("2006-01-02 15:04")),
		Source:    model.TokenSourceHeadless,
	}
	if err := db.ConnectionTokenStore().Create(ctx, ct); err != nil {
		return "", fmt.Errorf("store the token: %w", err)
	}
	return raw, nil
}

// Stop a headless Foundry session
//
// Only the account that started the session can stop it. An unknown session
// and a session of another account both give 404.
// @tag Session
// @param {string} sessionId [query,required] The ID of the session to end
// @param {string} x-api-key [header,required] API key header
// @returns Status of the operation
func sessionEndHandler(headless *worker.HeadlessManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}
		reqCtx.AuditAction = "end-session"

		sessionID := r.URL.Query().Get("sessionId")
		if sessionID == "" {
			body, err := parseBody(r)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, err.Error())
				return
			}
			sessionID = bodyStr(body, "sessionId")
		}

		if sessionID == "" {
			helpers.WriteError(w, http.StatusBadRequest, "sessionId is required")
			return
		}

		if headless == nil {
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok"})
			return
		}

		// ListSessions gives only the sessions of this account, thus the
		// audit row never gets the client of a different account.
		for _, info := range headless.ListSessions(reqCtx.MasterAPIKey) {
			if info.SessionID == sessionID {
				reqCtx.AuditClientID = info.ClientID
				break
			}
		}

		// The account that started the session is the only one that may end it.
		// A session of another account gives the same answer as an absent one.
		if err := headless.EndSessionForKey(sessionID, reqCtx.MasterAPIKey); err != nil {
			helpers.WriteError(w, http.StatusNotFound, "Session not found")
			return
		}

		helpers.WriteJSON(w, http.StatusOK, map[string]any{"status": "ok", "message": "Session ended"})
	}
}

// Get all active headless Foundry sessions
//
// @tag Session
// @param {string} x-api-key [header,required] API key header
// @returns List of active sessions for the current API key
func sessionListHandler(headless *worker.HeadlessManager, mgr *ws.ClientManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		reqCtx := helpers.GetRequestContext(r)
		if reqCtx == nil {
			helpers.WriteError(w, http.StatusUnauthorized, "Authentication required")
			return
		}
		reqCtx.AuditAction = "list-sessions"
		if headless == nil {
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"activeSessions": []any{}})
			return
		}

		// The sessions of this account only: a session shows the Foundry URL and
		// the login name that started it.
		sessions := headless.ListSessions(reqCtx.MasterAPIKey)
		var activeSessions []map[string]any
		for _, s := range sessions {
			info := map[string]any{
				"sessionId":    s.SessionID,
				"clientId":     s.ClientID,
				"foundryUrl":   s.FoundryURL,
				"username":     s.Username,
				"worldName":    s.WorldName,
				"startedAt":    s.StartedAt,
				"lastActivity": s.LastActivity,
			}
			if client := mgr.GetClient(s.ClientID); client != nil {
				info["worldId"] = client.WorldID()
				info["worldTitle"] = client.WorldTitle()
				info["foundryVersion"] = client.FoundryVersion()
				info["systemId"] = client.SystemID()
				info["systemTitle"] = client.SystemTitle()
				info["systemVersion"] = client.SystemVersion()
			}
			activeSessions = append(activeSessions, info)
		}
		if activeSessions == nil {
			activeSessions = []map[string]any{}
		}
		helpers.WriteJSON(w, http.StatusOK, map[string]any{"activeSessions": activeSessions})
	}
}

// CleanupExpiredHandshakes drops every handshake past its expiry, which
// releases its RSA private key. StartHandshakeCleanup calls it on a timer.
func CleanupExpiredHandshakes() int {
	handshakeMu.Lock()
	defer handshakeMu.Unlock()
	now := time.Now()
	removed := 0
	for token, hs := range handshakes {
		if hs.ExpiresAt.Before(now) {
			delete(handshakes, token)
			removed++
		}
	}
	return removed
}
