package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// RegisterConnectionTokenRoutes needs the ClientManager so a DELETE can
// force-disconnect clients that authenticated with the revoked token.
func RegisterConnectionTokenRoutes(r chi.Router, db *database.DB, cfg *config.Config, manager *ws.ClientManager) {
	r.Route("/connection-tokens", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		// Generate a pairing code. An optional clientId must already exist in this
		// user's KnownClients; the pair reuses it (the "add this browser" flow).
		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			var body struct {
				ClientID string `json:"clientId"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)

			var boundClientID sql.NullString
			if body.ClientID != "" {
				kc, err := db.KnownClientStore().FindByClientID(r.Context(), user.ID, body.ClientID)
				if err != nil {
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to validate clientId")
					return
				}
				if kc == nil {
					helpers.WriteError(w, http.StatusNotFound, "clientId not found in your known clients")
					return
				}
				boundClientID = sql.NullString{String: body.ClientID, Valid: true}
			}

			code, err := generatePairingCode(6)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to generate pairing code")
				return
			}

			pairingCode := &model.PairingCode{
				UserID:    user.ID,
				Code:      code,
				ClientID:  boundClientID,
				ExpiresAt: model.NewSQLiteTime(time.Now().Add(10 * time.Minute)),
			}

			if err := db.PairingCodeStore().Create(r.Context(), pairingCode); err != nil {
				log.Error().Err(err).Msg("Failed to create pairing code")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to create pairing code")
				return
			}

			helpers.WriteJSON(w, http.StatusCreated, map[string]any{
				"code":      code,
				"expiresAt": pairingCode.ExpiresAt.Time.Format(time.RFC3339),
				"expiresIn": 600, // seconds
			})
		})

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			tokens, err := db.ConnectionTokenStore().FindAllByUser(r.Context(), user.ID)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to list connection tokens")
				return
			}

			limit := 50
			if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 {
				if l > 200 {
					l = 200
				}
				limit = l
			}
			offset := 0
			if o, err := strconv.Atoi(r.URL.Query().Get("offset")); err == nil && o > 0 {
				offset = o
			}
			total := len(tokens)
			if offset < total {
				tokens = tokens[offset:]
			} else {
				tokens = nil
			}
			if limit > 0 && len(tokens) > limit {
				tokens = tokens[:limit]
			}

			var result []map[string]any
			for _, t := range tokens {
				result = append(result, map[string]any{
					"id":                    t.ID,
					"name":                  t.Name,
					"clientId":              t.ClientID,
					"source":                t.Source,
					"allowedIps":            t.AllowedIPs.String,
					"allowedTargetClients":  t.GetAllowedTargets(),
					"remoteScopes":          t.GetRemoteScopes(),
					"remoteRequestsPerHour": t.RemoteRequestsPerHour,
					"lastUsedAt":            t.LastUsedAt,
					"createdAt":             t.CreatedAt,
				})
			}
			if result == nil {
				result = []map[string]any{}
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"tokens": result,
				"total":  total,
			})
		})

		r.Patch("/{id}", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}
			tokenID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid token ID")
				return
			}

			existing, err := db.ConnectionTokenStore().FindByID(r.Context(), tokenID)
			if err != nil || existing == nil || existing.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "Token not found")
				return
			}

			var body struct {
				Name       string  `json:"name"`
				AllowedIPs *string `json:"allowedIps"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
				return
			}

			name := body.Name
			if name == "" {
				name = existing.Name
			}

			allowedIPs := existing.AllowedIPs
			if body.AllowedIPs != nil {
				normalized := strings.TrimSpace(*body.AllowedIPs)
				if msg := validateIPAllowlist(normalized); msg != "" {
					helpers.WriteError(w, http.StatusBadRequest, "Invalid allowedIps: "+msg)
					return
				}
				if normalized == "" {
					allowedIPs = sql.NullString{Valid: false}
				} else {
					allowedIPs = sql.NullString{String: normalized, Valid: true}
				}
			}

			if err := db.ConnectionTokenStore().UpdatePermissions(
				r.Context(), tokenID, name,
				allowedIPs,
				existing.AllowedTargetClients,
				existing.RemoteScopes,
				existing.RemoteRequestsPerHour,
			); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update token")
				return
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
		})

		r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}
			tokenID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid token ID")
				return
			}

			// Token ids are sequential, so the delete must carry the owner id or any
			// account could revoke another's token and drop a live world.
			if err := db.ConnectionTokenStore().Delete(r.Context(), tokenID, user.ID); err != nil {
				if errors.Is(err, model.ErrConnectionTokenNotFound) {
					helpers.WriteError(w, http.StatusNotFound, "Token not found")
					return
				}
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete connection token")
				return
			}

			// Broadcast, so sessions pinned to other instances also stop.
			disconnected := 0
			if manager != nil {
				disconnected = manager.BroadcastDisconnectByConnectionToken(r.Context(), tokenID, "Connection token revoked")
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"success":             true,
				"message":             "Connection token revoked",
				"disconnectedClients": disconnected,
			})
		})
	})

	// Exchange a pairing code for a connection token. No auth, rate limited.
	r.With(middleware.PairingRateLimiter.Middleware).Post("/pair", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Code              string `json:"code"`
			WorldID           string `json:"worldId"`
			WorldTitle        string `json:"worldTitle"`
			ServerFingerprint string `json:"serverFingerprint"`
			// The primary re-pair signal; reused when this user owns it.
			ExistingClientID string `json:"existingClientId"`
			// window.location.origin. It separates instances sharing a worldId on
			// different ports.
			ServerOrigin string `json:"serverOrigin"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Code == "" {
			helpers.WriteError(w, http.StatusBadRequest, "Code is required")
			return
		}

		ctx := r.Context()
		pairingCode, err := db.PairingCodeStore().FindByCode(ctx, body.Code)
		if err != nil || pairingCode == nil {
			helpers.WriteError(w, http.StatusNotFound, "Invalid pairing code")
			return
		}

		if pairingCode.Used {
			helpers.WriteError(w, http.StatusGone, "Pairing code was already used")
			return
		}

		if pairingCode.ExpiresAt.Time.Before(time.Now()) {
			helpers.WriteError(w, http.StatusGone, "Pairing code expired")
			return
		}

		isAddBrowser := pairingCode.ClientID.Valid && pairingCode.ClientID.String != ""
		if !isAddBrowser && body.WorldID == "" {
			helpers.WriteError(w, http.StatusBadRequest, "worldId is required")
			return
		}

		tokenBytes := make([]byte, 32)
		if _, err := rand.Read(tokenBytes); err != nil {
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to generate token")
			return
		}
		rawToken := hex.EncodeToString(tokenBytes)

		hash := sha256.Sum256([]byte(rawToken))
		tokenHash := hex.EncodeToString(hash[:])

		// clientId priority: code-bound ("add browser"), module-supplied,
		// serverFingerprint, worldId(+origin), then a fresh random ID. The middle
		// three reuse a candidate only when originConsistent agrees, so two
		// instances sharing a worldId on different ports never collapse onto one
		// ID, and a mis-merged ID heals on the next re-pair.
		var clientID string
		if isAddBrowser {
			clientID = pairingCode.ClientID.String
		} else if body.ExistingClientID != "" {
			existing, lookupErr := db.KnownClientStore().FindByClientID(ctx, pairingCode.UserID, body.ExistingClientID)
			if lookupErr != nil {
				log.Warn().Err(lookupErr).Msg("Failed to validate existing clientId on re-pair")
			}
			if existing != nil && originConsistent(existing, body.ServerOrigin) {
				clientID = existing.ClientID
				log.Info().Str("clientId", clientID).Msg("Re-pair: reusing the existing clientId that the module sent")
			} else if existing != nil {
				log.Warn().Str("requestedClientId", body.ExistingClientID).
					Str("storedOrigin", existing.PublicUrl.String).Str("requestOrigin", body.ServerOrigin).
					Msg("Re-pair: existing clientId belongs to a different server origin — minting fresh ID")
			}
		}
		if clientID == "" && body.ServerFingerprint != "" {
			existing, lookupErr := db.KnownClientStore().FindByServerFingerprint(ctx, pairingCode.UserID, body.ServerFingerprint)
			if lookupErr != nil {
				log.Warn().Err(lookupErr).Msg("Failed to look up known client by server fingerprint")
			}
			if existing != nil && originConsistent(existing, body.ServerOrigin) {
				clientID = existing.ClientID
				log.Info().Str("clientId", clientID).Msg("Re-pair: reusing clientId via server fingerprint")
			}
		}
		if clientID == "" && body.WorldID != "" {
			var existing *model.KnownClient
			var lookupErr error
			if body.ServerOrigin != "" {
				existing, lookupErr = db.KnownClientStore().FindByWorldIDAndPublicUrl(ctx, pairingCode.UserID, body.WorldID, body.ServerOrigin)
				if lookupErr != nil {
					log.Warn().Err(lookupErr).Msg("Failed to look up known client by worldId+origin")
				}
			}
			if existing == nil && lookupErr == nil {
				// Origin-blind lookup, guarded by originConsistent below. A row with
				// an unknown stored origin (legacy, pre-publicUrl) is reusable:
				// otherwise every legacy world would mint a new clientId on re-pair
				// and orphan its settings. A different stored origin never is.
				existing, lookupErr = db.KnownClientStore().FindByWorldID(ctx, pairingCode.UserID, body.WorldID)
				if lookupErr != nil {
					log.Warn().Err(lookupErr).Msg("Failed to look up known client by worldId (fingerprint absent)")
				}
				if existing != nil && !originConsistent(existing, body.ServerOrigin) {
					log.Info().Str("candidateClientId", existing.ClientID).
						Str("storedOrigin", existing.PublicUrl.String).Str("requestOrigin", body.ServerOrigin).
						Msg("Re-pair: worldId match belongs to a different server origin — minting fresh ID")
					existing = nil
				}
			}
			if existing != nil {
				clientID = existing.ClientID
				log.Info().Str("clientId", clientID).Str("origin", body.ServerOrigin).Msg("Re-pair: reusing clientId via worldId fallback")
			}
		}
		if clientID == "" {
			clientID = randomClientID()
			log.Info().Str("clientId", clientID).Str("worldId", body.WorldID).Str("origin", body.ServerOrigin).Msg("Pair: minting new clientId")
		}

		// Cross-world permissions are world-level, so they are not copied here.
		connToken := &model.ConnectionToken{
			UserID:    pairingCode.UserID,
			TokenHash: tokenHash,
			Name:      parseUAName(r.Header.Get("User-Agent")),
			ClientID:  clientID,
			Source:    model.TokenSourceDashboard,
		}

		knownClient := &model.KnownClient{
			UserID:   pairingCode.UserID,
			ClientID: clientID,
		}
		if !isAddBrowser {
			knownClient.WorldID = sql.NullString{String: body.WorldID, Valid: true}
			knownClient.WorldTitle = sql.NullString{String: body.WorldTitle, Valid: body.WorldTitle != ""}
		}
		if body.ServerFingerprint != "" {
			knownClient.ServerFingerprint = sql.NullString{String: body.ServerFingerprint, Valid: true}
		}
		// Stored now, so the worldId+origin fallback works on a later re-pair
		// before the WS connection opens.
		if body.ServerOrigin != "" {
			knownClient.PublicUrl = sql.NullString{String: body.ServerOrigin, Valid: true}
		}

		// The claim of the code, the token, the world row and the grants are one
		// transaction. This is the only step that writes the grants of a fresh
		// pair, thus a failed write must not leave a paired world without them:
		// it puts the code back, and the module can send the exchange again.
		//
		// MarkUsed is a guarded UPDATE (WHERE used = FALSE), so exactly one racer
		// wins and the loser gets 409.
		err = db.WithTx(ctx, func(tx *sqlx.Tx) error {
			if err := db.TxPairingCodeStore(tx).MarkUsed(ctx, pairingCode.ID); err != nil {
				return err
			}
			if err := db.TxConnectionTokenStore(tx).Create(ctx, connToken); err != nil {
				return fmt.Errorf("create the connection token: %w", err)
			}
			clients := db.TxKnownClientStore(tx)
			if err := clients.Upsert(ctx, knownClient); err != nil {
				return fmt.Errorf("write the world row: %w", err)
			}
			if !pairingCode.AllowedTargetClients.Valid && !pairingCode.RemoteScopes.Valid {
				return nil
			}
			kc, err := clients.FindByClientID(ctx, pairingCode.UserID, clientID)
			if err != nil {
				return fmt.Errorf("read the world row: %w", err)
			}
			if kc == nil {
				return errors.New("the world row is absent after its write")
			}
			if err := clients.SetCrossWorldSettings(ctx, kc.ID,
				withoutTarget(pairingCode.AllowedTargetClients, clientID),
				pairingCode.RemoteScopes, pairingCode.RemoteRequestsPerHour); err != nil {
				return fmt.Errorf("write the cross-world grants: %w", err)
			}
			return nil
		})
		if err != nil {
			if errors.Is(err, model.ErrStateConflict) {
				helpers.WriteError(w, http.StatusConflict, "Pairing code was already claimed by another request")
				return
			}
			log.Error().Err(err).Str("clientId", clientID).Msg("Pairing: the exchange failed. The pairing code is not used")
			helpers.WriteError(w, http.StatusInternalServerError, "Failed to complete the pairing. The pairing code is still valid. Try again.")
			return
		}

		relayURL := buildRelayWSURL(r)

		helpers.WriteJSON(w, http.StatusOK, map[string]any{
			"token":    rawToken,
			"clientId": clientID,
			"relayUrl": relayURL,
		})

		log.Info().Int64("userId", pairingCode.UserID).Str("clientId", clientID).Str("worldId", body.WorldID).Int64("tokenId", connToken.ID).Str("tokenHashPrefix", tokenHash[:8]+"…").Msg("Pairing completed")
	})

	r.Route("/remote-request-logs", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			limit := 50
			offset := 0
			if l := r.URL.Query().Get("limit"); l != "" {
				if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 200 {
					limit = v
				}
			}
			if o := r.URL.Query().Get("offset"); o != "" {
				if v, err := strconv.Atoi(o); err == nil && v >= 0 {
					offset = v
				}
			}

			logs, total, err := db.RemoteRequestLogStore().FindRecentByUser(r.Context(), user.ID, limit, offset)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to list remote request logs")
				return
			}

			result := make([]map[string]any, 0, len(logs))
			for _, l := range logs {
				result = append(result, map[string]any{
					"id":             l.ID,
					"sourceClientId": l.SourceClientID,
					"sourceTokenId":  l.SourceTokenID,
					"targetClientId": l.TargetClientID,
					"action":         l.Action,
					"success":        bool(l.Success),
					"errorMessage":   l.ErrorMessage.String,
					"sourceIp":       l.SourceIP.String,
					"createdAt":      l.CreatedAt,
				})
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"logs":   result,
				"limit":  limit,
				"offset": offset,
				"total":  total,
			})
		})
	})

	r.Route("/connection-logs", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			limit := 50
			offset := 0
			if l := r.URL.Query().Get("limit"); l != "" {
				if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 200 {
					limit = v
				}
			}
			if o := r.URL.Query().Get("offset"); o != "" {
				if v, err := strconv.Atoi(o); err == nil && v >= 0 {
					offset = v
				}
			}

			logs, err := db.ConnectionLogStore().FindByUser(r.Context(), user.ID, limit, offset)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to list connection logs")
				return
			}

			result := make([]map[string]any, 0, len(logs))
			for _, log := range logs {
				result = append(result, map[string]any{
					"id":             log.ID,
					"clientId":       log.ClientID,
					"tokenName":      log.TokenName.String,
					"ipAddress":      log.IPAddress.String,
					"userAgent":      log.UserAgent.String,
					"worldId":        log.WorldID.String,
					"worldTitle":     log.WorldTitle.String,
					"systemId":       log.SystemID.String,
					"foundryVersion": log.FoundryVersion.String,
					"metadataMatch":  log.MetadataMatch,
					"flagged":        log.Flagged,
					"flagReason":     log.FlagReason.String,
					"createdAt":      log.CreatedAt,
				})
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"logs":   result,
				"limit":  limit,
				"offset": offset,
				"total":  len(result), // Note: this is the page size, not the absolute total. Pagination should use Has Next.
			})
		})
	})
}

// csvNullString joins a slice into a sql.NullString. An empty slice yields a
// real NULL, which some queries distinguish from an empty string.
func csvNullString(values []string) sql.NullString {
	if len(values) == 0 {
		return sql.NullString{}
	}
	clean := make([]string, 0, len(values))
	for _, v := range values {
		v = strings.TrimSpace(v)
		if v != "" {
			clean = append(clean, v)
		}
	}
	if len(clean) == 0 {
		return sql.NullString{}
	}
	return sql.NullString{String: strings.Join(clean, ","), Valid: true}
}

func generatePairingCode(length int) (string, error) {
	const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789" // Removed ambiguous chars: 0OI1
	code := make([]byte, length)
	for i := range code {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(chars))))
		if err != nil {
			return "", err
		}
		code[i] = chars[n.Int64()]
	}
	return string(code), nil
}

// withoutTarget removes one clientId from a stored target list. A world cannot
// be a target of itself, and only the exchange knows the clientId of a fresh
// pair.
func withoutTarget(targets sql.NullString, clientID string) sql.NullString {
	if !targets.Valid {
		return targets
	}
	kept := make([]string, 0)
	for _, t := range model.ParseScopes(targets.String) {
		if t != clientID {
			kept = append(kept, t)
		}
	}
	out := model.ScopesString(kept)
	return sql.NullString{String: out, Valid: out != ""}
}

// originConsistent is false only when both origins are known and differ, which
// means the candidate belongs to an instance on another server or port.
func originConsistent(candidate *model.KnownClient, serverOrigin string) bool {
	if serverOrigin == "" {
		return true
	}
	stored := strings.TrimSpace(candidate.PublicUrl.String)
	if !candidate.PublicUrl.Valid || stored == "" {
		return true
	}
	return stored == serverOrigin
}

// randomClientID avoids collisions between two Foundry servers that share a
// worldId under one relay account.
func randomClientID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("fvtt_%d", time.Now().UnixNano())
	}
	return "fvtt_" + hex.EncodeToString(b)
}

// parseUAName builds a "Browser on OS" string, the default connection token name.
func parseUAName(ua string) string {
	lower := strings.ToLower(ua)
	// Order matters: Edge before Chrome, OPR before Chrome.
	browser := ""
	switch {
	case strings.Contains(lower, "edg/") || strings.Contains(lower, "edge/"):
		browser = "Edge"
	case strings.Contains(lower, "opr/") || strings.Contains(lower, "opera"):
		browser = "Opera"
	case strings.Contains(lower, "firefox"):
		browser = "Firefox"
	case strings.Contains(lower, "chrome"):
		browser = "Chrome"
	case strings.Contains(lower, "safari"):
		browser = "Safari"
	}
	os := ""
	switch {
	case strings.Contains(lower, "windows"):
		os = "Windows"
	case strings.Contains(lower, "android"):
		os = "Android"
	case strings.Contains(lower, "iphone") || strings.Contains(lower, "ipad"):
		os = "iOS"
	case strings.Contains(lower, "mac os x") || strings.Contains(lower, "macos"):
		os = "macOS"
	case strings.Contains(lower, "linux"):
		os = "Linux"
	}
	switch {
	case browser != "" && os != "":
		return browser + " on " + os
	case browser != "":
		return browser
	case os != "":
		return "Browser on " + os
	default:
		return fmt.Sprintf("Paired %s", time.Now().Format("2006-01-02 15:04"))
	}
}

// buildRelayWSURL derives the /relay URL from r.Host, the host the client just
// reached. Not cfg.FrontendURL: that is the dashboard, which can sit on another
// domain and defaults to the production site in local dev.
func buildRelayWSURL(r *http.Request) string {
	host := r.Host
	if host == "" {
		host = "localhost:3010"
	}

	scheme := "ws"
	if r.TLS != nil {
		scheme = "wss"
	}
	if proto := r.Header.Get("X-Forwarded-Proto"); proto == "https" {
		scheme = "wss"
	}

	return scheme + "://" + host + "/relay"
}

// requestHTTPBase returns the origin for an approval link. An explicit
// FRONTEND_URL wins, as in 3.4.1: a proxy that does not pass Host or
// X-Forwarded-Proto then still gives a correct link. With no FRONTEND_URL, the
// origin is the one that the client used: the default of cfg.FrontendURL is the
// public site and would misdirect a self-hoster.
func requestHTTPBase(r *http.Request) string {
	if explicit := strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/"); explicit != "" {
		return explicit
	}
	host := r.Host
	if host == "" {
		host = "localhost:3010"
	}
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + host
}

// RegisterCredentialRoutes needs the ClientManager so a known-client DELETE can
// force-disconnect that client's WebSocket.
func RegisterCredentialRoutes(r chi.Router, db *database.DB, cfg *config.Config, manager *ws.ClientManager) {
	r.Route("/credentials", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		r.Post("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			var body struct {
				Name            string `json:"name"`
				FoundryURL      string `json:"foundryUrl"`
				FoundryUsername string `json:"foundryUsername"`
				FoundryPassword string `json:"foundryPassword"`
				World           string `json:"world"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			if body.Name == "" || body.FoundryURL == "" || body.FoundryUsername == "" || body.FoundryPassword == "" {
				helpers.WriteError(w, http.StatusBadRequest, "name, foundryUrl, foundryUsername, and foundryPassword are all required")
				return
			}

			// SSRF guard: these URLs are later handed to a headless Chrome.
			if err := urlguard.Validate(r.Context(), body.FoundryURL, cfg.FoundryURLAllowlist); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Invalid foundryUrl: %v", err))
				return
			}

			if !service.IsEncryptionAvailable(cfg.CredentialsEncryptionKey) {
				helpers.WriteError(w, http.StatusBadRequest, "Credential storage is not available. CREDENTIALS_ENCRYPTION_KEY is not configured.")
				return
			}

			encrypted, err := service.Encrypt(body.FoundryPassword, cfg.CredentialsEncryptionKey)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to encrypt credentials")
				return
			}

			cred := &model.Credential{
				UserID:                   user.ID,
				Name:                     body.Name,
				FoundryURL:               body.FoundryURL,
				FoundryUsername:          body.FoundryUsername,
				EncryptedFoundryPassword: encrypted.Ciphertext,
				PasswordIV:               encrypted.IV,
				PasswordAuthTag:          encrypted.AuthTag,
				World:                    strings.TrimSpace(body.World),
			}

			if err := db.CredentialStore().Create(r.Context(), cred); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to create credential")
				return
			}

			helpers.WriteJSON(w, http.StatusCreated, map[string]any{
				"id":              cred.ID,
				"name":            cred.Name,
				"foundryUrl":      cred.FoundryURL,
				"foundryUsername": cred.FoundryUsername,
				"world":           cred.World,
				"createdAt":       cred.CreatedAt,
			})
		})

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			creds, err := db.CredentialStore().FindAllByUser(r.Context(), user.ID)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to list credentials")
				return
			}

			var result []map[string]any
			for _, c := range creds {
				result = append(result, map[string]any{
					"id":              c.ID,
					"name":            c.Name,
					"foundryUrl":      c.FoundryURL,
					"foundryUsername": c.FoundryUsername,
					"world":           c.World,
					"createdAt":       c.CreatedAt,
					"updatedAt":       c.UpdatedAt,
				})
			}
			if result == nil {
				result = []map[string]any{}
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{"credentials": result})
		})

		r.Patch("/{id}", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			credID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid credential ID")
				return
			}

			ctx := r.Context()
			cred, _ := db.CredentialStore().FindByID(ctx, credID)
			if cred == nil || cred.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "Credential not found")
				return
			}

			var body map[string]any
			json.NewDecoder(r.Body).Decode(&body)

			if name, ok := body["name"].(string); ok && name != "" {
				cred.Name = name
			}
			if url, ok := body["foundryUrl"].(string); ok {
				if err := urlguard.Validate(ctx, url, cfg.FoundryURLAllowlist); err != nil {
					helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("Invalid foundryUrl: %v", err))
					return
				}
				cred.FoundryURL = url
			}
			if username, ok := body["foundryUsername"].(string); ok {
				cred.FoundryUsername = username
			}
			if world, ok := body["world"].(string); ok {
				cred.World = strings.TrimSpace(world)
			}
			pw, hasPw := body["foundryPassword"].(string)
			if !hasPw || pw == "" {
				helpers.WriteError(w, http.StatusBadRequest, "Password is required when updating a credential.")
				return
			}
			if !service.IsEncryptionAvailable(cfg.CredentialsEncryptionKey) {
				helpers.WriteError(w, http.StatusBadRequest, "Credential storage is not available.")
				return
			}
			encrypted, err := service.Encrypt(pw, cfg.CredentialsEncryptionKey)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to encrypt credentials")
				return
			}
			cred.EncryptedFoundryPassword = encrypted.Ciphertext
			cred.PasswordIV = encrypted.IV
			cred.PasswordAuthTag = encrypted.AuthTag

			if err := db.CredentialStore().Update(ctx, cred); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update credential")
				return
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"id":              cred.ID,
				"name":            cred.Name,
				"foundryUrl":      cred.FoundryURL,
				"foundryUsername": cred.FoundryUsername,
				"world":           cred.World,
				"updatedAt":       cred.UpdatedAt,
			})
		})

		r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			credID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid credential ID")
				return
			}

			ctx := r.Context()
			cred, _ := db.CredentialStore().FindByID(ctx, credID)
			if cred == nil || cred.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "Credential not found")
				return
			}

			if err := db.CredentialStore().Delete(ctx, credID); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete credential")
				return
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"success": true,
				"message": "Credential deleted",
			})
		})
	})

	r.Route("/known-clients", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			clients, err := db.KnownClientStore().FindAllByUser(r.Context(), user.ID)
			if err != nil {
				log.Error().Err(err).Int64("userId", user.ID).Msg("FindAllByUser(KnownClients) failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to list known clients")
				return
			}

			allTokens, err := db.ConnectionTokenStore().FindAllByUser(r.Context(), user.ID)
			if err != nil {
				log.Error().Err(err).Int64("userId", user.ID).Msg("FindAllByUser(ConnectionTokens) failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to list connection tokens")
				return
			}
			tokensByClient := make(map[string][]*model.ConnectionToken, len(clients))
			for _, t := range allTokens {
				tokensByClient[t.ClientID] = append(tokensByClient[t.ClientID], t)
			}

			result := make([]map[string]any, 0, len(clients))
			for _, c := range clients {
				activeTokenID := manager.LookupClientConnectionTokenID(r.Context(), c.ClientID)

				tokens := tokensByClient[c.ClientID]
				if tokens == nil {
					tokens = []*model.ConnectionToken{}
				}
				// A token with clientId="" is found by its ID.
				if activeTokenID != 0 {
					found := false
					for _, t := range tokens {
						if t.ID == activeTokenID {
							found = true
							break
						}
					}
					if !found {
						for _, t := range tokensByClient[""] {
							if t.ID == activeTokenID {
								tokens = append(tokens, t)
								break
							}
						}
					}
				}

				tokenViews := make([]map[string]any, 0, len(tokens))
				for _, t := range tokens {
					tokenViews = append(tokenViews, map[string]any{
						"id":         t.ID,
						"name":       t.Name,
						"clientId":   t.ClientID,
						"source":     t.Source,
						"allowedIps": t.AllowedIPs.String,
						"lastUsedAt": t.LastUsedAt,
						"createdAt":  t.CreatedAt,
					})
				}

				row := map[string]any{
					"id":                       c.ID,
					"clientId":                 c.ClientID,
					"worldId":                  c.WorldID.String,
					"worldTitle":               c.WorldTitle.String,
					"systemId":                 c.SystemID.String,
					"systemTitle":              c.SystemTitle.String,
					"systemVersion":            c.SystemVersion.String,
					"foundryVersion":           c.FoundryVersion.String,
					"customName":               c.CustomName.String,
					"lastSeenAt":               c.LastSeenAt,
					"isOnline":                 manager.IsClientOnlineAnywhere(r.Context(), c.ClientID),
					"autoStartOnRemoteRequest": bool(c.AutoStartOnRemoteRequest),
					"allowedTargetClients":     c.GetAllowedTargets(),
					"remoteScopes":             c.GetRemoteScopes(),
					"remoteRequestsPerHour":    c.RemoteRequestsPerHour,
					"createdAt":                c.CreatedAt,
					"updatedAt":                c.UpdatedAt,
					"tokens":                   tokenViews,
					"activeTokenId":            activeTokenID,
				}
				if c.CredentialID.Valid {
					row["credentialId"] = c.CredentialID.Int64
				} else {
					row["credentialId"] = nil
				}
				result = append(result, row)
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{"clients": result})
		})

		// Sets the Credential link AutoStartForKnownClient uses. Required once a
		// user has more than one credential: without it the auto-start path takes
		// the first credential, which suits only a single-Foundry-server setup.
		r.Patch("/{id}/credential", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}
			rowID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid client ID")
				return
			}

			known, err := db.KnownClientStore().FindByID(r.Context(), rowID)
			if err != nil || known == nil || known.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "Known client not found")
				return
			}

			var body struct {
				CredentialID *int64 `json:"credentialId"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
				return
			}

			var credID sql.NullInt64
			if body.CredentialID != nil {
				cred, err := db.CredentialStore().FindByID(r.Context(), *body.CredentialID)
				if err != nil || cred == nil || cred.UserID != user.ID {
					helpers.WriteError(w, http.StatusNotFound, "Credential not found")
					return
				}
				credID = sql.NullInt64{Int64: *body.CredentialID, Valid: true}
			}

			if err := db.KnownClientStore().SetCredentialID(r.Context(), rowID, credID); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to set credential")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
		})

		// Cross-world tunneling settings. They apply to every browser paired to
		// this world.
		r.Patch("/{id}", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}
			rowID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid client ID")
				return
			}

			known, err := db.KnownClientStore().FindByID(r.Context(), rowID)
			if err != nil || known == nil || known.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "Known client not found")
				return
			}

			var body struct {
				AllowedTargetClients  []string `json:"allowedTargetClients"`
				RemoteScopes          []string `json:"remoteScopes"`
				RemoteRequestsPerHour *int     `json:"remoteRequestsPerHour"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
				return
			}

			// A world is never its own cross-world target. Stripped before the write,
			// which covers direct API calls and heals a legacy row on the next edit.
			if body.AllowedTargetClients != nil {
				cleaned := make([]string, 0, len(body.AllowedTargetClients))
				for _, tcid := range body.AllowedTargetClients {
					if tcid != known.ClientID {
						cleaned = append(cleaned, tcid)
					}
				}
				body.AllowedTargetClients = cleaned
			}

			// "*" is the all-worlds wildcard, so it needs no lookup.
			for _, tcid := range body.AllowedTargetClients {
				if tcid == "*" {
					continue
				}
				kc, err := db.KnownClientStore().FindByClientID(r.Context(), user.ID, tcid)
				if err != nil || kc == nil {
					helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("allowedTargetClient %q not found in your known clients", tcid))
					return
				}
			}

			for _, sc := range body.RemoteScopes {
				if !model.IsAcceptedScope(sc) {
					helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("unknown scope %q", sc))
					return
				}
			}
			// An empty (non-nil) list clears the scopes, thus only a filled list
			// goes through the normalizer, which returns nil for an empty one.
			if len(body.RemoteScopes) > 0 {
				body.RemoteScopes = model.NormalizeScopes(body.RemoteScopes)
			}

			allowedTargets := known.AllowedTargetClients
			if body.AllowedTargetClients != nil {
				allowedTargets = csvNullString(body.AllowedTargetClients)
			}
			remoteScopes := known.RemoteScopes
			if body.RemoteScopes != nil {
				remoteScopes = csvNullString(body.RemoteScopes)
			}
			rateLimit := known.RemoteRequestsPerHour
			if body.RemoteRequestsPerHour != nil {
				rateLimit = *body.RemoteRequestsPerHour
			}

			if err := db.KnownClientStore().SetCrossWorldSettings(r.Context(), rowID, allowedTargets, remoteScopes, rateLimit); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update cross-world settings")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
		})

		// Toggle headless auto-start when a sibling's remote-request finds this
		// client offline.
		r.Patch("/{id}/auto-start", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}
			rowID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid client ID")
				return
			}

			known, err := db.KnownClientStore().FindByID(r.Context(), rowID)
			if err != nil || known == nil || known.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "Known client not found")
				return
			}

			var body struct {
				Enabled bool `json:"enabled"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
				return
			}

			if err := db.KnownClientStore().SetAutoStartOnRemoteRequest(r.Context(), rowID, body.Enabled); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update auto-start setting")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
		})

		r.Delete("/{id}", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			rowID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid client ID")
				return
			}

			ctx := r.Context()
			known, err := db.KnownClientStore().FindByID(ctx, rowID)
			if err != nil {
				log.Error().Err(err).Int64("rowId", rowID).Msg("FindByID(KnownClient) failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to look up known client")
				return
			}
			if known == nil || known.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "Known client not found")
				return
			}

			// The token rows go first: a module that connects again at once
			// after the disconnect must find no token.
			if _, err := db.ConnectionTokenStore().DeleteAllByClientID(ctx, user.ID, known.ClientID); err != nil {
				log.Warn().Err(err).Str("clientId", known.ClientID).Msg("Failed to delete connection tokens on known-client delete")
			}

			disconnected := false
			if manager != nil {
				tokenID := manager.LookupClientConnectionTokenID(ctx, known.ClientID)
				if tokenID != 0 {
					n := manager.BroadcastDisconnectByConnectionToken(ctx, tokenID, "Client removed by owner")
					disconnected = n > 0
				} else {
					n := manager.BroadcastDisconnectByClientID(ctx, known.ClientID, "Client removed by owner")
					disconnected = n > 0
				}
			}

			if err := db.KnownClientStore().Delete(ctx, rowID); err != nil {
				log.Error().Err(err).Int64("rowId", rowID).Msg("Delete(KnownClient) failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete known client")
				return
			}

			// Strip references to the deleted client from sibling worlds. A wildcard
			// ("*") allow-list is deliberately unrestricted and stays untouched.
			if siblings, sibErr := db.KnownClientStore().FindAllByUser(ctx, user.ID); sibErr != nil {
				log.Warn().Err(sibErr).Str("deletedClientId", known.ClientID).Msg("Failed to fetch sibling clients for permission cleanup")
			} else {
				for _, sibling := range siblings {
					targets := sibling.GetAllowedTargets()
					if len(targets) == 0 {
						continue
					}
					if slices.Contains(targets, "*") {
						continue
					}
					filtered := targets[:0]
					for _, t := range targets {
						if t != known.ClientID {
							filtered = append(filtered, t)
						}
					}
					if len(filtered) == len(targets) {
						continue // this sibling did not reference the deleted client
					}
					var newTargets sql.NullString
					if len(filtered) > 0 {
						newTargets = sql.NullString{String: strings.Join(filtered, ","), Valid: true}
					}
					if cleanErr := db.KnownClientStore().SetCrossWorldSettings(ctx, sibling.ID, newTargets, sibling.RemoteScopes, sibling.RemoteRequestsPerHour); cleanErr != nil {
						log.Warn().Err(cleanErr).Int64("siblingId", sibling.ID).Str("deletedClientId", known.ClientID).Msg("Failed to clean up cross-world permission reference")
					} else {
						log.Info().Int64("siblingId", sibling.ID).Str("deletedClientId", known.ClientID).Msg("Removed cross-world permission reference to deleted client")
					}
				}
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"success":      true,
				"message":      "Known client removed",
				"disconnected": disconnected,
			})
		})
	})

	r.Route("/notification-settings", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			settings, err := db.NotificationSettingsStore().FindByUser(r.Context(), user.ID)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to get notification settings")
				return
			}

			if settings == nil {
				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"discordWebhookUrl":              "",
					"notifyEmail":                    "",
					"notifyOnConnect":                true,
					"notifyOnDisconnect":             true,
					"notifyOnMetadataMismatch":       true,
					"notifyOnSettingsChange":         true,
					"notifyOnExecuteJs":              true,
					"notifyOnMacroExecute":           false,
					"notifyOnNewClientConnect":       true,
					"notificationDebounceWindowSecs": 0,
					"remoteRequestBatchWindowSecs":   300,
					"logCrossWorldRequests":          true,
					"notifyOnCrossWorldRequests":     true,
					"smtpAvailable":                  cfg.SMTPHost != "",
				})
				return
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"discordWebhookUrl":              settings.DiscordWebhookURL.String,
				"notifyEmail":                    settings.NotifyEmail.String,
				"notifyOnConnect":                settings.NotifyOnConnect,
				"notifyOnDisconnect":             settings.NotifyOnDisconnect,
				"notifyOnMetadataMismatch":       settings.NotifyOnMetadataMismatch,
				"notifyOnSettingsChange":         settings.NotifyOnSettingsChange,
				"notifyOnExecuteJs":              settings.NotifyOnExecuteJs,
				"notifyOnMacroExecute":           settings.NotifyOnMacroExecute,
				"notifyOnNewClientConnect":       settings.NotifyOnNewClientConnect,
				"notificationDebounceWindowSecs": settings.NotificationDebounceWindowSecs,
				"remoteRequestBatchWindowSecs":   settings.RemoteRequestBatchWindowSecs,
				"logCrossWorldRequests":          settings.LogCrossWorldRequests,
				"notifyOnCrossWorldRequests":     settings.NotifyOnCrossWorldRequests,
				"smtpAvailable":                  cfg.SMTPHost != "",
			})
		})

		r.Put("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			var body struct {
				DiscordWebhookURL              string `json:"discordWebhookUrl"`
				NotifyEmail                    string `json:"notifyEmail"`
				NotifyOnConnect                *bool  `json:"notifyOnConnect"`
				NotifyOnDisconnect             *bool  `json:"notifyOnDisconnect"`
				NotifyOnMetadataMismatch       *bool  `json:"notifyOnMetadataMismatch"`
				NotifyOnSettingsChange         *bool  `json:"notifyOnSettingsChange"`
				NotifyOnExecuteJs              *bool  `json:"notifyOnExecuteJs"`
				NotifyOnMacroExecute           *bool  `json:"notifyOnMacroExecute"`
				NotifyOnNewClientConnect       *bool  `json:"notifyOnNewClientConnect"`
				NotificationDebounceWindowSecs *int   `json:"notificationDebounceWindowSecs"`
				RemoteRequestBatchWindowSecs   *int   `json:"remoteRequestBatchWindowSecs"`
				LogCrossWorldRequests          *bool  `json:"logCrossWorldRequests"`
				NotifyOnCrossWorldRequests     *bool  `json:"notifyOnCrossWorldRequests"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid request body")
				return
			}

			boolPtrOr := func(p *bool, def bool) bool {
				if p == nil {
					return def
				}
				return *p
			}
			intPtrOr := func(p *int, def int) int {
				if p == nil {
					return def
				}
				return *p
			}

			settings := &model.NotificationSettings{
				UserID:                         user.ID,
				DiscordWebhookURL:              sql.NullString{String: body.DiscordWebhookURL, Valid: body.DiscordWebhookURL != ""},
				NotifyEmail:                    sql.NullString{String: body.NotifyEmail, Valid: body.NotifyEmail != ""},
				NotifyOnConnect:                boolPtrOr(body.NotifyOnConnect, true),
				NotifyOnDisconnect:             boolPtrOr(body.NotifyOnDisconnect, true),
				NotifyOnMetadataMismatch:       boolPtrOr(body.NotifyOnMetadataMismatch, true),
				NotifyOnSettingsChange:         boolPtrOr(body.NotifyOnSettingsChange, true),
				NotifyOnExecuteJs:              boolPtrOr(body.NotifyOnExecuteJs, true),
				NotifyOnMacroExecute:           boolPtrOr(body.NotifyOnMacroExecute, false),
				NotifyOnNewClientConnect:       boolPtrOr(body.NotifyOnNewClientConnect, true),
				NotificationDebounceWindowSecs: intPtrOr(body.NotificationDebounceWindowSecs, 0),
				RemoteRequestBatchWindowSecs:   intPtrOr(body.RemoteRequestBatchWindowSecs, 300),
				LogCrossWorldRequests:          boolPtrOr(body.LogCrossWorldRequests, true),
				NotifyOnCrossWorldRequests:     boolPtrOr(body.NotifyOnCrossWorldRequests, true),
			}

			if err := db.NotificationSettingsStore().Upsert(r.Context(), settings); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update notification settings")
				return
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"discordWebhookUrl":              settings.DiscordWebhookURL.String,
				"notifyEmail":                    settings.NotifyEmail.String,
				"notifyOnConnect":                settings.NotifyOnConnect,
				"notifyOnDisconnect":             settings.NotifyOnDisconnect,
				"notifyOnMetadataMismatch":       settings.NotifyOnMetadataMismatch,
				"notifyOnSettingsChange":         settings.NotifyOnSettingsChange,
				"notifyOnExecuteJs":              settings.NotifyOnExecuteJs,
				"notifyOnMacroExecute":           settings.NotifyOnMacroExecute,
				"notifyOnNewClientConnect":       settings.NotifyOnNewClientConnect,
				"notificationDebounceWindowSecs": settings.NotificationDebounceWindowSecs,
				"remoteRequestBatchWindowSecs":   settings.RemoteRequestBatchWindowSecs,
				"logCrossWorldRequests":          settings.LogCrossWorldRequests,
				"notifyOnCrossWorldRequests":     settings.NotifyOnCrossWorldRequests,
			})
		})

		// An optional body lets the dashboard test unsaved form values; empty or
		// absent fields fall back to the saved settings.
		r.Post("/test", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}

			var body struct {
				DiscordWebhookURL string `json:"discordWebhookUrl"`
				NotifyEmail       string `json:"notifyEmail"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body) // ignore parse errors, the body is optional

			webhookURL := body.DiscordWebhookURL
			notifyEmail := body.NotifyEmail

			if webhookURL == "" || notifyEmail == "" {
				settings, _ := db.NotificationSettingsStore().FindByUser(r.Context(), user.ID)
				if settings != nil {
					if webhookURL == "" {
						webhookURL = settings.DiscordWebhookURL.String
					}
					if notifyEmail == "" {
						notifyEmail = settings.NotifyEmail.String
					}
				}
			}

			if webhookURL == "" && notifyEmail == "" {
				helpers.WriteError(w, http.StatusBadRequest, "No notification destination configured")
				return
			}

			notifCfg := &service.NotificationConfig{
				SMTPHost:    cfg.SMTPHost,
				SMTPPort:    cfg.SMTPPort,
				SMTPUser:    cfg.SMTPUser,
				SMTPPass:    cfg.SMTPPass,
				SMTPFrom:    cfg.SMTPFrom,
				FrontendURL: cfg.FrontendURL,
			}

			if err := service.SendTestNotification(webhookURL, notifyEmail, notifCfg); err != nil {
				log.Warn().Err(urlguard.ScrubURLError(err)).Msg("Test notification failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Test notification failed. Check the destination and try again.")
				return
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"success": true,
				"message": "Test notification sent",
			})
		})
	})

	// Per-scoped-key notification settings
	r.Route("/api-keys/{id}/notification-settings", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		lookupKey := func(w http.ResponseWriter, r *http.Request) (*model.User, *model.ApiKey, bool) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return nil, nil, false
			}
			keyID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid key ID")
				return nil, nil, false
			}
			key, _ := db.ApiKeyStore().FindByID(r.Context(), keyID)
			if key == nil || key.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "API key not found")
				return nil, nil, false
			}
			return user, key, true
		}

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			_, key, ok := lookupKey(w, r)
			if !ok {
				return
			}
			settings, err := db.ApiKeyNotificationSettingsStore().FindByApiKey(r.Context(), key.ID)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to get key notification settings")
				return
			}
			if settings == nil {
				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"apiKeyId":             key.ID,
					"discordWebhookUrl":    "",
					"notifyEmail":          "",
					"notifyOnExecuteJs":    false,
					"notifyOnMacroExecute": false,
					"notifyOnRateLimit":    false,
					"notifyOnError":        false,
					"smtpAvailable":        cfg.SMTPHost != "",
				})
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"apiKeyId":             settings.ApiKeyID,
				"discordWebhookUrl":    settings.DiscordWebhookURL.String,
				"notifyEmail":          settings.NotifyEmail.String,
				"notifyOnExecuteJs":    settings.NotifyOnExecuteJs,
				"notifyOnMacroExecute": settings.NotifyOnMacroExecute,
				"notifyOnRateLimit":    settings.NotifyOnRateLimit,
				"notifyOnError":        settings.NotifyOnError,
				"smtpAvailable":        cfg.SMTPHost != "",
			})
		})

		r.Put("/", func(w http.ResponseWriter, r *http.Request) {
			_, key, ok := lookupKey(w, r)
			if !ok {
				return
			}
			var body struct {
				DiscordWebhookURL    string `json:"discordWebhookUrl"`
				NotifyEmail          string `json:"notifyEmail"`
				NotifyOnExecuteJs    *bool  `json:"notifyOnExecuteJs"`
				NotifyOnMacroExecute *bool  `json:"notifyOnMacroExecute"`
				NotifyOnRateLimit    *bool  `json:"notifyOnRateLimit"`
				NotifyOnError        *bool  `json:"notifyOnError"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			boolPtrOr := func(p *bool, def bool) bool {
				if p == nil {
					return def
				}
				return *p
			}
			settings := &model.ApiKeyNotificationSettings{
				ApiKeyID:             key.ID,
				DiscordWebhookURL:    sql.NullString{String: body.DiscordWebhookURL, Valid: body.DiscordWebhookURL != ""},
				NotifyEmail:          sql.NullString{String: body.NotifyEmail, Valid: body.NotifyEmail != ""},
				NotifyOnExecuteJs:    boolPtrOr(body.NotifyOnExecuteJs, false),
				NotifyOnMacroExecute: boolPtrOr(body.NotifyOnMacroExecute, false),
				NotifyOnRateLimit:    boolPtrOr(body.NotifyOnRateLimit, false),
				NotifyOnError:        boolPtrOr(body.NotifyOnError, false),
			}
			if err := db.ApiKeyNotificationSettingsStore().Upsert(r.Context(), settings); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update key notification settings")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"apiKeyId":             settings.ApiKeyID,
				"discordWebhookUrl":    settings.DiscordWebhookURL.String,
				"notifyEmail":          settings.NotifyEmail.String,
				"notifyOnExecuteJs":    settings.NotifyOnExecuteJs,
				"notifyOnMacroExecute": settings.NotifyOnMacroExecute,
				"notifyOnRateLimit":    settings.NotifyOnRateLimit,
				"notifyOnError":        settings.NotifyOnError,
			})
		})

		r.Delete("/", func(w http.ResponseWriter, r *http.Request) {
			_, key, ok := lookupKey(w, r)
			if !ok {
				return
			}
			if err := db.ApiKeyNotificationSettingsStore().Delete(r.Context(), key.ID); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete key notification settings")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
		})

		r.Post("/test", func(w http.ResponseWriter, r *http.Request) {
			_, key, ok := lookupKey(w, r)
			if !ok {
				return
			}
			settings, err := db.ApiKeyNotificationSettingsStore().FindByApiKey(r.Context(), key.ID)
			if err != nil || settings == nil {
				helpers.WriteError(w, http.StatusBadRequest, "No notification settings configured for this key")
				return
			}
			notifCfg := &service.NotificationConfig{
				SMTPHost:    cfg.SMTPHost,
				SMTPPort:    cfg.SMTPPort,
				SMTPUser:    cfg.SMTPUser,
				SMTPPass:    cfg.SMTPPass,
				SMTPFrom:    cfg.SMTPFrom,
				FrontendURL: cfg.FrontendURL,
			}
			if err := service.SendTestNotification(
				settings.DiscordWebhookURL.String,
				settings.NotifyEmail.String,
				notifCfg,
			); err != nil {
				log.Warn().Err(urlguard.ScrubURLError(err)).Msg("Test notification failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Test notification failed. Check the destination and try again.")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"success": true,
				"message": "Test notification sent",
			})
		})
	})

	// Stored Foundry users for this world.
	r.Route("/known-clients/{id}/users", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return
			}
			rowID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid client ID")
				return
			}
			known, err := db.KnownClientStore().FindByID(r.Context(), rowID)
			if err != nil || known == nil || known.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "Known client not found")
				return
			}
			users, err := db.KnownUserStore().FindAllByKnownClient(r.Context(), rowID)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to list known users")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"users": users})
		})
	})

	// Per-world notification settings
	r.Route("/known-clients/{id}/notification-settings", func(r chi.Router) {
		r.Use(middleware.SessionOnlyMiddleware(db))

		lookupWorld := func(w http.ResponseWriter, r *http.Request) (*model.User, *model.KnownClient, bool) {
			reqCtx := helpers.GetRequestContext(r)
			user, ok := reqCtx.User.(*model.User)
			if !ok || user == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
				return nil, nil, false
			}
			rowID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
			if err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid known client ID")
				return nil, nil, false
			}
			kc, _ := db.KnownClientStore().FindByID(r.Context(), rowID)
			if kc == nil || kc.UserID != user.ID {
				helpers.WriteError(w, http.StatusNotFound, "World not found")
				return nil, nil, false
			}
			return user, kc, true
		}

		r.Get("/", func(w http.ResponseWriter, r *http.Request) {
			_, kc, ok := lookupWorld(w, r)
			if !ok {
				return
			}
			settings, err := db.KnownClientNotificationSettingsStore().FindByKnownClient(r.Context(), kc.ID)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to get world notification settings")
				return
			}
			if settings == nil {
				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"knownClientId":        kc.ID,
					"discordWebhookUrl":    "",
					"notifyEmail":          "",
					"notifyOnConnect":      false,
					"notifyOnDisconnect":   false,
					"notifyOnExecuteJs":    false,
					"notifyOnMacroExecute": false,
					"smtpAvailable":        cfg.SMTPHost != "",
				})
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"knownClientId":        settings.KnownClientID,
				"discordWebhookUrl":    settings.DiscordWebhookURL.String,
				"notifyEmail":          settings.NotifyEmail.String,
				"notifyOnConnect":      settings.NotifyOnConnect,
				"notifyOnDisconnect":   settings.NotifyOnDisconnect,
				"notifyOnExecuteJs":    settings.NotifyOnExecuteJs,
				"notifyOnMacroExecute": settings.NotifyOnMacroExecute,
				"smtpAvailable":        cfg.SMTPHost != "",
			})
		})

		r.Put("/", func(w http.ResponseWriter, r *http.Request) {
			user, kc, ok := lookupWorld(w, r)
			if !ok {
				return
			}
			var body struct {
				DiscordWebhookURL    string `json:"discordWebhookUrl"`
				NotifyEmail          string `json:"notifyEmail"`
				NotifyOnConnect      *bool  `json:"notifyOnConnect"`
				NotifyOnDisconnect   *bool  `json:"notifyOnDisconnect"`
				NotifyOnExecuteJs    *bool  `json:"notifyOnExecuteJs"`
				NotifyOnMacroExecute *bool  `json:"notifyOnMacroExecute"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			boolPtrOr := func(p *bool, def bool) bool {
				if p == nil {
					return def
				}
				return *p
			}
			settings := &model.KnownClientNotificationSettings{
				KnownClientID:        kc.ID,
				UserID:               user.ID,
				DiscordWebhookURL:    sql.NullString{String: body.DiscordWebhookURL, Valid: body.DiscordWebhookURL != ""},
				NotifyEmail:          sql.NullString{String: body.NotifyEmail, Valid: body.NotifyEmail != ""},
				NotifyOnConnect:      boolPtrOr(body.NotifyOnConnect, false),
				NotifyOnDisconnect:   boolPtrOr(body.NotifyOnDisconnect, false),
				NotifyOnExecuteJs:    boolPtrOr(body.NotifyOnExecuteJs, false),
				NotifyOnMacroExecute: boolPtrOr(body.NotifyOnMacroExecute, false),
			}
			if err := db.KnownClientNotificationSettingsStore().Upsert(r.Context(), settings); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to update world notification settings")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"knownClientId":        settings.KnownClientID,
				"discordWebhookUrl":    settings.DiscordWebhookURL.String,
				"notifyEmail":          settings.NotifyEmail.String,
				"notifyOnConnect":      settings.NotifyOnConnect,
				"notifyOnDisconnect":   settings.NotifyOnDisconnect,
				"notifyOnExecuteJs":    settings.NotifyOnExecuteJs,
				"notifyOnMacroExecute": settings.NotifyOnMacroExecute,
				"smtpAvailable":        cfg.SMTPHost != "",
			})
		})

		r.Delete("/", func(w http.ResponseWriter, r *http.Request) {
			_, kc, ok := lookupWorld(w, r)
			if !ok {
				return
			}
			if err := db.KnownClientNotificationSettingsStore().Delete(r.Context(), kc.ID); err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to delete world notification settings")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
		})

		r.Post("/test", func(w http.ResponseWriter, r *http.Request) {
			_, kc, ok := lookupWorld(w, r)
			if !ok {
				return
			}
			settings, err := db.KnownClientNotificationSettingsStore().FindByKnownClient(r.Context(), kc.ID)
			if err != nil || settings == nil {
				helpers.WriteError(w, http.StatusBadRequest, "No notification settings configured for this world")
				return
			}
			notifCfg := &service.NotificationConfig{
				SMTPHost:    cfg.SMTPHost,
				SMTPPort:    cfg.SMTPPort,
				SMTPUser:    cfg.SMTPUser,
				SMTPPass:    cfg.SMTPPass,
				SMTPFrom:    cfg.SMTPFrom,
				FrontendURL: cfg.FrontendURL,
			}
			if err := service.SendTestNotification(
				settings.DiscordWebhookURL.String,
				settings.NotifyEmail.String,
				notifCfg,
			); err != nil {
				log.Warn().Err(urlguard.ScrubURLError(err)).Msg("Test notification failed")
				helpers.WriteError(w, http.StatusInternalServerError, "Test notification failed. Check the destination and try again.")
				return
			}
			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"success": true,
				"message": "Test notification sent",
			})
		})
	})
}

// validateIPAllowlist returns a description of the first bad entry, or "".
func validateIPAllowlist(raw string) string {
	if raw == "" {
		return ""
	}
	for entry := range strings.SplitSeq(raw, ",") {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if net.ParseIP(entry) != nil {
			continue
		}
		if _, _, err := net.ParseCIDR(entry); err == nil {
			continue
		}
		return fmt.Sprintf("invalid IP or CIDR: %q", entry)
	}
	return ""
}
