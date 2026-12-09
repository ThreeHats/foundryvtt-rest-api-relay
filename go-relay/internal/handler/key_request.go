package handler

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
)

// newStatusPollLimiter builds the per-IP limiter for an unauthenticated status
// poll. Clients poll every 3s (20/min per flow), so the 120/min default leaves
// room for six parallel flows behind one IP. envVar overrides it.
func newStatusPollLimiter(envVar string) *middleware.RateLimiter {
	max := config.EnvInt(envVar, 120)
	if max <= 0 {
		max = 120
	}
	return middleware.NewRateLimiter(context.Background(), time.Minute, max,
		"Too many status requests from this IP, please slow down")
}

func RegisterKeyRequestRoutes(r chi.Router, db *database.DB, cfg *config.Config) {
	statusPollLimiter := newStatusPollLimiter("KEY_REQUEST_STATUS_RATE_LIMIT")

	r.Route("/key-request", func(r chi.Router) {

		// No auth, rate limited.
		r.With(middleware.KeyRequestRateLimiter.Middleware, middleware.BodyLimit(deviceRequestMaxBodyBytes)).Post("/", func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				AppName               string   `json:"appName"`
				AppDescription        string   `json:"appDescription"`
				AppURL                string   `json:"appUrl"`
				Scopes                []string `json:"scopes"`
				ClientIDs             []string `json:"clientIds"`
				CallbackURL           string   `json:"callbackUrl"`
				SuggestedMonthlyLimit *int64   `json:"suggestedMonthlyLimit"`
				SuggestedExpiry       string   `json:"suggestedExpiry"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			if body.AppName == "" || len(body.Scopes) == 0 {
				helpers.WriteError(w, http.StatusBadRequest, "appName and scopes are required")
				return
			}

			if msg := firstTooLong(
				textLimit{"appName", body.AppName, maxDeviceNameLen},
				textLimit{"appDescription", body.AppDescription, maxDeviceDescriptionLen},
				textLimit{"appUrl", body.AppURL, maxDeviceURLLen},
				textLimit{"callbackUrl", body.CallbackURL, maxDeviceURLLen},
				textLimit{"suggestedExpiry", body.SuggestedExpiry, maxDeviceNameLen},
			); msg != "" {
				helpers.WriteError(w, http.StatusBadRequest, msg)
				return
			}
			if msg := listTooLong("clientIds", body.ClientIDs); msg != "" {
				helpers.WriteError(w, http.StatusBadRequest, msg)
				return
			}

			normalizedScopes, invalid := model.ValidateAndNormalizeScopes(body.Scopes)
			if invalid != "" {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid scope: "+invalid)
				return
			}
			body.Scopes = normalizedScopes

			// ~40 bits of entropy: not enumerable inside the 10-minute expiry.
			code, err := generateKeyRequestCode(8)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to generate code")
				return
			}

			expiresAt := time.Now().Add(10 * time.Minute)

			req := &model.KeyRequest{
				Code:            code,
				AppName:         body.AppName,
				AppDescription:  body.AppDescription,
				RequestedScopes: model.ScopesString(body.Scopes),
				Status:          "pending",
				ExpiresAt:       model.NewSQLiteTime(expiresAt),
			}
			if body.AppURL != "" {
				if err := validateWebURL(body.AppURL); err != nil {
					helpers.WriteError(w, http.StatusBadRequest, "Invalid appUrl: "+err.Error())
					return
				}
				req.AppURL = sql.NullString{String: body.AppURL, Valid: true}
			}
			if body.CallbackURL != "" {
				if err := validateWebURL(body.CallbackURL); err != nil {
					helpers.WriteError(w, http.StatusBadRequest, "Invalid callbackUrl: "+err.Error())
					return
				}
				req.CallbackURL = sql.NullString{String: body.CallbackURL, Valid: true}
			}
			if len(body.ClientIDs) > 0 {
				req.RequestedClientIDs = model.ScopesString(body.ClientIDs) // reuse comma-join
			}
			if body.SuggestedMonthlyLimit != nil {
				req.SuggestedMonthlyLimit = sql.NullInt64{Int64: *body.SuggestedMonthlyLimit, Valid: true}
			}
			if body.SuggestedExpiry != "" {
				req.SuggestedExpiry = sql.NullString{String: body.SuggestedExpiry, Valid: true}
			}

			if err := db.KeyRequestStore().Create(r.Context(), req); err != nil {
				log.Error().Err(err).Msg("Failed to create key request")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to create key request")
				return
			}

			approvalURL := requestHTTPBase(r) + "/approve/" + code

			helpers.WriteJSON(w, http.StatusCreated, map[string]any{
				"code":        code,
				"approvalUrl": approvalURL,
				"expiresIn":   600,
				"expiresAt":   expiresAt.Format(time.RFC3339),
			})
		})

		// No auth, per-IP rate limit.
		r.With(statusPollLimiter.Middleware).Get("/{code}/status", func(w http.ResponseWriter, r *http.Request) {
			code := chi.URLParam(r, "code")
			ctx := r.Context()

			req, err := db.KeyRequestStore().FindByCode(ctx, code)
			if err != nil || req == nil {
				helpers.WriteError(w, http.StatusNotFound, "Key request not found")
				return
			}

			if req.ExpiresAt.Time.Before(time.Now()) && req.Status == "pending" {
				helpers.WriteJSON(w, http.StatusGone, map[string]any{
					"status": "expired",
				})
				return
			}

			switch req.Status {
			case "pending":
				helpers.WriteJSON(w, http.StatusOK, map[string]any{"status": "pending"})
			case "approved":
				key, err := db.ApiKeyStore().FindByID(ctx, req.ApprovedKeyID.Int64)
				// A read fault is not "approved, and the key is gone": the app
				// would stop its poll with no key.
				if err != nil {
					log.Error().Err(err).Int64("requestId", req.ID).Msg("Failed to read the key of an approved key request")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to read the key request. Try again.")
					return
				}
				if key == nil {
					helpers.WriteJSON(w, http.StatusOK, map[string]any{"status": "approved"})
					return
				}

				// Read before the claim: a request with an unusable copy must stay
				// approved, or the state flip consumes it and delivers nothing.
				plaintext, err := keyRequestPlaintext(req, key, cfg)
				if err != nil {
					log.Error().Err(err).Int64("requestId", req.ID).Msg("Failed to read the approved API key")
					helpers.WriteError(w, http.StatusInternalServerError, keyPlaintextErrorMessage(err))
					return
				}

				// Claim before returning the key: the guarded UPDATE flips exactly one
				// row and erases the copy, so parallel polls cannot both win.
				if err := db.KeyRequestStore().UpdateStatus(ctx, req.ID,
					model.KeyRequestStatusApproved, model.KeyRequestStatusExchanged, wipeEncryptedKey()); err != nil {
					if errors.Is(err, model.ErrStateConflict) {
						helpers.WriteJSON(w, http.StatusConflict, map[string]any{
							"status":  "exchanged",
							"message": "API key has already been retrieved",
						})
						return
					}
					log.Error().Err(err).Int64("requestId", req.ID).Msg("Failed to mark key request exchanged")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to complete key exchange")
					return
				}

				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"status":    "approved",
					"apiKey":    plaintext,
					"scopes":    key.GetScopes(),
					"clientIds": key.GetScopedClientIDs(),
				})
			case "exchanged":
				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"status":  "exchanged",
					"message": "API key has already been retrieved",
				})
			case "denied":
				helpers.WriteJSON(w, http.StatusOK, map[string]any{"status": "denied"})
			default:
				helpers.WriteJSON(w, http.StatusOK, map[string]any{"status": req.Status})
			}
		})

		r.With(middleware.KeyRequestRateLimiter.Middleware).Post("/exchange", func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				Code string `json:"code"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Code == "" {
				helpers.WriteError(w, http.StatusBadRequest, "Code is required")
				return
			}

			ctx := r.Context()

			req, err := db.KeyRequestStore().FindByExchangeCode(ctx, body.Code)
			if err != nil || req == nil {
				helpers.WriteError(w, http.StatusNotFound, "Invalid exchange code")
				return
			}

			if req.Status != model.KeyRequestStatusApproved {
				helpers.WriteError(w, http.StatusGone, "Exchange code was already used, or the approver denied the request")
				return
			}

			key, err := db.ApiKeyStore().FindByID(ctx, req.ApprovedKeyID.Int64)
			if err != nil {
				log.Error().Err(err).Int64("requestId", req.ID).Msg("Failed to read the key of an approved key request")
			}
			if key == nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to retrieve API key")
				return
			}

			plaintext, err := keyRequestPlaintext(req, key, cfg)
			if err != nil {
				log.Error().Err(err).Int64("requestId", req.ID).Msg("Failed to read the approved API key")
				helpers.WriteError(w, http.StatusInternalServerError, keyPlaintextErrorMessage(err))
				return
			}

			// As in the status route: the loser of a race gets 409, not the key.
			if err := db.KeyRequestStore().UpdateStatus(ctx, req.ID,
				model.KeyRequestStatusApproved, model.KeyRequestStatusExchanged, wipeEncryptedKey()); err != nil {
				if errors.Is(err, model.ErrStateConflict) {
					helpers.WriteError(w, http.StatusConflict, "Exchange code was already used")
					return
				}
				log.Error().Err(err).Int64("requestId", req.ID).Msg("Failed to mark key request exchanged")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to complete key exchange")
				return
			}

			helpers.WriteJSON(w, http.StatusOK, map[string]any{
				"apiKey":    plaintext,
				"scopes":    key.GetScopes(),
				"clientIds": key.GetScopedClientIDs(),
			})
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.SessionOnlyMiddleware(db))

			r.Get("/{code}", func(w http.ResponseWriter, r *http.Request) {
				code := chi.URLParam(r, "code")
				req, err := db.KeyRequestStore().FindByCode(r.Context(), code)
				if err != nil || req == nil {
					helpers.WriteError(w, http.StatusNotFound, "Key request not found")
					return
				}

				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"code":                  req.Code,
					"appName":               req.AppName,
					"appDescription":        req.AppDescription,
					"appUrl":                req.AppURL.String,
					"requestedScopes":       model.ParseScopes(req.RequestedScopes),
					"requestedClientIds":    model.ParseScopes(req.RequestedClientIDs),
					"callbackUrl":           req.CallbackURL.String,
					"suggestedMonthlyLimit": req.SuggestedMonthlyLimit.Int64,
					"suggestedExpiry":       req.SuggestedExpiry.String,
					"status":                req.Status,
					"expiresAt":             req.ExpiresAt,
				})
			})

			r.Post("/{code}/approve", func(w http.ResponseWriter, r *http.Request) {
				reqCtx := helpers.GetRequestContext(r)
				user, ok := reqCtx.User.(*model.User)
				if !ok || user == nil {
					helpers.WriteError(w, http.StatusUnauthorized, "Invalid user")
					return
				}

				code := chi.URLParam(r, "code")
				ctx := r.Context()

				keyReq, err := db.KeyRequestStore().FindByCode(ctx, code)
				if err != nil || keyReq == nil {
					helpers.WriteError(w, http.StatusNotFound, "Key request not found")
					return
				}

				if keyReq.Status != "pending" {
					helpers.WriteError(w, http.StatusBadRequest, "Key request is not pending")
					return
				}

				if keyReq.ExpiresAt.Time.Before(time.Now()) {
					helpers.WriteError(w, http.StatusGone, "Key request expired")
					return
				}

				var body struct {
					Scopes       []string `json:"scopes"`
					ClientIDs    []string `json:"clientIds"`
					MonthlyLimit any      `json:"monthlyLimit"`
					ExpiresAt    string   `json:"expiresAt"`
				}
				if err := decodeOptionalBody(r, &body); err != nil {
					helpers.WriteError(w, http.StatusBadRequest, "Invalid request body")
					return
				}

				scopes := model.NormalizeScopes(body.Scopes)
				if len(scopes) == 0 {
					scopes = model.ParseScopes(keyReq.RequestedScopes)
				}

				// The approver can only narrow the requested scopes.
				requestedScopes := model.ParseScopes(keyReq.RequestedScopes)
				for _, s := range scopes {
					if !model.HasScope(requestedScopes, s) {
						helpers.WriteError(w, http.StatusBadRequest, "Cannot grant scope not in original request: "+s)
						return
					}
				}

				keyStr, err := model.GenerateAPIKey()
				if err != nil {
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to generate API key")
					return
				}

				apiKey := &model.ApiKey{
					UserID:  user.ID,
					Key:     keyStr,
					Name:    keyReq.AppName,
					Scopes:  model.ScopesString(scopes),
					Enabled: true,
				}

				if len(body.ClientIDs) > 0 {
					apiKey.ScopedClientIDs = sql.NullString{
						String: model.ScopesString(body.ClientIDs),
						Valid:  true,
					}
				}

				monthlyLimit, err := parseMonthlyLimit(body.MonthlyLimit)
				if err != nil {
					helpers.WriteError(w, http.StatusBadRequest, err.Error())
					return
				}
				apiKey.MonthlyLimit = monthlyLimit

				exp, err := parseNewExpiresAt(body.ExpiresAt)
				if err != nil {
					helpers.WriteError(w, http.StatusBadRequest, err.Error())
					return
				}
				apiKey.ExpiresAt = exp
				if apiKey.HasUserBoundWebhookScope() {
					helpers.WriteError(w, http.StatusBadRequest, model.WebhooksManageUserBoundError)
					return
				}

				if err := db.ApiKeyStore().Create(ctx, apiKey); err != nil {
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to create API key")
					return
				}

				// From here the key row exists. The claim and each rollback must
				// complete also when the caller closes the connection: a key with
				// no recorded approval would stay, and no page shows where it
				// came from.
				ctx = context.WithoutCancel(ctx)

				updates := map[string]any{
					"approvedKeyId": apiKey.ID,
					"approvedById":  user.ID,
				}

				// The ApiKeys row keeps only the hash, so this encrypted copy is what
				// the one successful exchange returns.
				encKey, err := service.Encrypt(keyStr, cfg.CredentialsEncryptionKey)
				if err != nil {
					log.Error().Err(err).Int64("keyRequestId", keyReq.ID).Msg("Failed to encrypt approved API key")
					_ = db.ApiKeyStore().Delete(ctx, apiKey.ID)
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to record approval")
					return
				}
				updates["encryptedApiKey"] = encKey.Ciphertext
				updates["encryptedApiKeyIv"] = encKey.IV
				updates["encryptedApiKeyTag"] = encKey.AuthTag

				if keyReq.CallbackURL.Valid && keyReq.CallbackURL.String != "" {
					exchangeCode, err := generateExchangeCode()
					if err != nil {
						log.Error().Err(err).Int64("keyRequestId", keyReq.ID).Msg("Failed to generate the exchange code")
						_ = db.ApiKeyStore().Delete(ctx, apiKey.ID)
						helpers.WriteError(w, http.StatusInternalServerError, "Failed to record approval")
						return
					}
					updates["exchangeCode"] = exchangeCode
				}

				if err := db.KeyRequestStore().UpdateStatus(ctx, keyReq.ID,
					model.KeyRequestStatusPending, model.KeyRequestStatusApproved, updates); err != nil {
					// No recorded approval, so a lost race must not orphan the key.
					_ = db.ApiKeyStore().Delete(ctx, apiKey.ID)
					if errors.Is(err, model.ErrStateConflict) {
						helpers.WriteError(w, http.StatusConflict, "Key request was already handled by another request")
						return
					}
					// Without it the request stays pending and the exchange code is lost.
					log.Error().Err(err).Int64("keyRequestId", keyReq.ID).Msg("Failed to mark key request approved")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to record approval")
					return
				}

				response := map[string]any{
					"success": true,
					"keyId":   apiKey.ID,
					"scopes":  apiKey.GetScopes(),
				}

				if ec, ok := updates["exchangeCode"].(string); ok {
					response["exchangeCode"] = ec
				}

				helpers.WriteJSON(w, http.StatusOK, response)

				log.Info().
					Int64("keyRequestId", keyReq.ID).
					Str("appName", keyReq.AppName).
					Int64("userId", user.ID).
					Int64("keyId", apiKey.ID).
					Msg("Key request approved")
			})

			r.Post("/{code}/deny", func(w http.ResponseWriter, r *http.Request) {
				code := chi.URLParam(r, "code")
				keyReq, err := db.KeyRequestStore().FindByCode(r.Context(), code)
				if err != nil || keyReq == nil {
					helpers.WriteError(w, http.StatusNotFound, "Key request not found")
					return
				}

				if keyReq.Status != "pending" {
					helpers.WriteError(w, http.StatusBadRequest, "Key request is not pending")
					return
				}

				if err := db.KeyRequestStore().UpdateStatus(r.Context(), keyReq.ID,
					model.KeyRequestStatusPending, model.KeyRequestStatusDenied, nil); err != nil {
					if errors.Is(err, model.ErrStateConflict) {
						helpers.WriteError(w, http.StatusConflict, "Key request was already handled by another request")
						return
					}
					log.Error().Err(err).Int64("keyRequestId", keyReq.ID).Msg("Failed to mark key request denied")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to record denial")
					return
				}

				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"success": true,
					"message": "Key request denied",
				})
			})
		})
	})
}

// The create routes of the key request and the pair request need no auth and
// store their text as sent, thus each field has a limit. The name limit is the
// VARCHAR(255) of the Postgres columns.
const (
	deviceRequestMaxBodyBytes = 64 << 10
	maxDeviceNameLen          = 255
	maxDeviceDescriptionLen   = 2000
	maxDeviceURLLen           = 2048
	maxDeviceListEntries      = 100
)

type textLimit struct {
	field string
	value string
	max   int
}

// firstTooLong gives the error text for the first field that is longer than
// its limit, or "" when each field is in its limit.
func firstTooLong(fields ...textLimit) string {
	for _, f := range fields {
		if utf8.RuneCountInString(f.value) > f.max {
			return fmt.Sprintf("%s is too long. The maximum is %d characters.", f.field, f.max)
		}
	}
	return ""
}

// listTooLong does the same for a list of ids.
func listTooLong(field string, entries []string) string {
	if len(entries) > maxDeviceListEntries {
		return fmt.Sprintf("%s has too many entries. The maximum is %d.", field, maxDeviceListEntries)
	}
	for _, e := range entries {
		if utf8.RuneCountInString(e) > maxDeviceNameLen {
			return fmt.Sprintf("An entry of %s is too long. The maximum is %d characters.", field, maxDeviceNameLen)
		}
	}
	return ""
}

// decodeOptionalBody reads a JSON body that the caller can leave out. An empty
// body is not an error. A body that does not decode is, and the caller must
// then change nothing. Go skips a field of the wrong type and decodes the
// other fields, thus without the error an approve would run with the zero
// value of that field: no expiry, or no client limit.
func decodeOptionalBody(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// parseExpiresAt accepts RFC3339 and the dashboard's datetime-local format
// "2006-01-02T15:04", read as UTC. "" means no expiry; an unparseable value is an
// error, so it can never silently become a key that never expires.
func parseExpiresAt(s string) (*model.SQLiteTime, error) {
	if s == "" {
		return nil, nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04"} {
		if t, err := time.Parse(layout, s); err == nil {
			return &model.SQLiteTime{Time: t, Valid: true}, nil
		}
	}
	return nil, fmt.Errorf("invalid expiresAt: must be RFC3339 or YYYY-MM-DDTHH:MM")
}

// parseNewExpiresAt reads the expiry of a key that starts its life now. A time
// that is not in the future is an error: the key would never work, and the
// caller gets no sign of it.
func parseNewExpiresAt(s string) (*model.SQLiteTime, error) {
	exp, err := parseExpiresAt(s)
	if err != nil || exp == nil {
		return exp, err
	}
	if !exp.Time.After(time.Now()) {
		return nil, errors.New("expiresAt must be a time in the future")
	}
	return exp, nil
}

// maxMonthlyLimit is the largest value of the Postgres INTEGER column.
const maxMonthlyLimit = math.MaxInt32

var errMonthlyLimit = fmt.Errorf("monthlyLimit must be a whole number from 0 to %d. Use 0 or null for no limit", maxMonthlyLimit)

// parseMonthlyLimit reads the monthlyLimit value of a decoded JSON body. A JSON
// number and a string of digits are both correct, because the callers of
// release 3 send one or the other. An absent value, null, "" and 0 all mean no
// limit, which the row stores as NULL.
func parseMonthlyLimit(raw any) (sql.NullInt64, error) {
	var limit int64
	switch v := raw.(type) {
	case nil:
		return sql.NullInt64{}, nil
	case float64:
		if v < 0 || v != math.Trunc(v) || v > maxMonthlyLimit {
			return sql.NullInt64{}, errMonthlyLimit
		}
		limit = int64(v)
	case string:
		v = strings.TrimSpace(v)
		if v == "" {
			return sql.NullInt64{}, nil
		}
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 0 || n > maxMonthlyLimit {
			return sql.NullInt64{}, errMonthlyLimit
		}
		limit = n
	default:
		return sql.NullInt64{}, errMonthlyLimit
	}
	if limit == 0 {
		return sql.NullInt64{}, nil
	}
	return sql.NullInt64{Int64: limit, Valid: true}, nil
}

// validateWebURL permits http and https URLs only, and refuses an IP literal
// in a private or loopback range. It does not resolve a host name. The relay
// never fetches these URLs: the dashboard shows them as links.
func validateWebURL(raw string) error {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return fmt.Errorf("invalid URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("URL must use http or https scheme")
	}
	host := u.Hostname()
	if host == "" {
		return fmt.Errorf("URL must have a non-empty host")
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() {
			return fmt.Errorf("URL must not target a private or loopback address")
		}
	}
	return nil
}

// wipeEncryptedKey rides along with the claim UPDATE, so the flip to
// "exchanged" and the wipe are one statement.
func wipeEncryptedKey() map[string]any {
	return map[string]any{
		"encryptedApiKey":    nil,
		"encryptedApiKeyIv":  nil,
		"encryptedApiKeyTag": nil,
	}
}

var errKeyPlaintextGone = errors.New("the one-time copy of this API key is gone")

// Both causes are terminal: the caller must request a new key, not retry.
func keyPlaintextErrorMessage(err error) string {
	if errors.Is(err, errKeyPlaintextGone) {
		return "This key request can no longer deliver a key. Make a new key request."
	}
	return "Failed to retrieve API key"
}

// keyRequestPlaintext reads the encrypted copy on the request row. Without it,
// it reads the ApiKeys `key` column. A placeholder or a copy of the hash in that
// column cannot authenticate, so the caller gets an error and not a dead
// credential.
func keyRequestPlaintext(req *model.KeyRequest, key *model.ApiKey, cfg *config.Config) (string, error) {
	if req.EncryptedApiKey.Valid && req.EncryptedApiKey.String != "" {
		return service.Decrypt(req.EncryptedApiKey.String, req.EncryptedApiKeyIv.String,
			req.EncryptedApiKeyTag.String, cfg.CredentialsEncryptionKey)
	}
	if key.Key == "" || key.Key == key.KeyHash || model.IsKeyPlaceholder(key.Key) {
		return "", errKeyPlaintextGone
	}
	return key.Key, nil
}

func generateKeyRequestCode(length int) (string, error) {
	return generatePairingCode(length) // Reuse the same code generator
}

func generateExchangeCode() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
