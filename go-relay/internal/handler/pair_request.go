package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/middleware"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog/log"
)

// Device-flow world pairing: the module posts world metadata for a code, the
// user approves it in the web UI, the module polls until approved, then
// exchanges the pairing code at POST /auth/pair.
//
// upgradeOnly skips that last exchange and mints no token: the approval handler
// updates the paired world's KnownClient directly, and the poll answers
// {status:"approved", upgraded:true} with no pairingCode.
func RegisterPairRequestRoutes(r chi.Router, db *database.DB, cfg *config.Config, manager *ws.ClientManager) {
	statusPollLimiter := newStatusPollLimiter("PAIR_REQUEST_STATUS_RATE_LIMIT")

	r.Route("/pair-request", func(r chi.Router) {

		// No auth, rate limited.
		r.With(middleware.KeyRequestRateLimiter.Middleware, middleware.BodyLimit(deviceRequestMaxBodyBytes)).Post("/", func(w http.ResponseWriter, r *http.Request) {
			var body struct {
				ClientID               string   `json:"clientId"`
				WorldID                string   `json:"worldId"`
				WorldTitle             string   `json:"worldTitle"`
				SystemID               string   `json:"systemId"`
				SystemTitle            string   `json:"systemTitle"`
				SystemVersion          string   `json:"systemVersion"`
				FoundryVersion         string   `json:"foundryVersion"`
				RequestedRemoteScopes  []string `json:"requestedRemoteScopes"`
				RequestedTargetClients []string `json:"requestedTargetClients"`
				UpgradeOnly            bool     `json:"upgradeOnly"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid request body")
				return
			}
			if body.WorldID == "" {
				helpers.WriteError(w, http.StatusBadRequest, "worldId is required")
				return
			}

			if msg := firstTooLong(
				textLimit{"clientId", body.ClientID, maxDeviceNameLen},
				textLimit{"worldId", body.WorldID, maxDeviceNameLen},
				textLimit{"worldTitle", body.WorldTitle, maxDeviceNameLen},
				textLimit{"systemId", body.SystemID, maxDeviceNameLen},
				textLimit{"systemTitle", body.SystemTitle, maxDeviceNameLen},
				textLimit{"systemVersion", body.SystemVersion, maxDeviceNameLen},
				textLimit{"foundryVersion", body.FoundryVersion, maxDeviceNameLen},
			); msg != "" {
				helpers.WriteError(w, http.StatusBadRequest, msg)
				return
			}
			if msg := listTooLong("requestedTargetClients", body.RequestedTargetClients); msg != "" {
				helpers.WriteError(w, http.StatusBadRequest, msg)
				return
			}

			normalizedScopes, invalid := model.ValidateAndNormalizeScopes(body.RequestedRemoteScopes)
			if invalid != "" {
				helpers.WriteError(w, http.StatusBadRequest, "Invalid scope: "+invalid)
				return
			}
			body.RequestedRemoteScopes = normalizedScopes
			// A pairing module must never pre-select "all worlds": only the account
			// owner grants the wildcard, in the dashboard settings editor.
			{
				filtered := body.RequestedTargetClients[:0]
				for _, t := range body.RequestedTargetClients {
					if t != "*" {
						filtered = append(filtered, t)
					}
				}
				body.RequestedTargetClients = filtered
			}

			code, err := generateKeyRequestCode(8)
			if err != nil {
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to generate code")
				return
			}

			expiresAt := time.Now().Add(10 * time.Minute)
			req := &model.PairRequest{
				Code:           code,
				ClientID:       body.ClientID,
				WorldID:        body.WorldID,
				WorldTitle:     body.WorldTitle,
				SystemID:       body.SystemID,
				SystemTitle:    body.SystemTitle,
				SystemVersion:  body.SystemVersion,
				FoundryVersion: body.FoundryVersion,
				UpgradeOnly:    body.UpgradeOnly,
				Status:         model.PairRequestStatusPending,
				ExpiresAt:      model.NewSQLiteTime(expiresAt),
			}
			if len(body.RequestedRemoteScopes) > 0 {
				req.RequestedRemoteScopes = sql.NullString{
					String: model.ScopesString(body.RequestedRemoteScopes), Valid: true,
				}
			}
			if len(body.RequestedTargetClients) > 0 {
				req.RequestedTargetClients = sql.NullString{
					String: model.ScopesString(body.RequestedTargetClients), Valid: true,
				}
			}
			if err := db.PairRequestStore().Create(r.Context(), req); err != nil {
				log.Error().Err(err).Msg("Failed to create pair request")
				helpers.WriteError(w, http.StatusInternalServerError, "Failed to create pair request")
				return
			}

			pairURL := requestHTTPBase(r) + "/pair/" + code
			helpers.WriteJSON(w, http.StatusCreated, map[string]any{
				"code":        code,
				"pairUrl":     pairURL,
				"upgradeOnly": body.UpgradeOnly,
				"expiresIn":   600,
				"expiresAt":   expiresAt.Format(time.RFC3339),
			})
		})

		// No auth, per-IP rate limit. The module polls every 3s (20/min per flow)
		// and aborts on any non-OK response, so the 120/min default stays six times
		// above one flow and never breaks pairing. It caps the free unauthenticated
		// traffic an IP can drive here.
		r.With(statusPollLimiter.Middleware).Get("/{code}/status", func(w http.ResponseWriter, r *http.Request) {
			code := chi.URLParam(r, "code")
			ctx := r.Context()

			req, err := db.PairRequestStore().FindByCode(ctx, code)
			if err != nil || req == nil {
				helpers.WriteError(w, http.StatusNotFound, "Pair request not found")
				return
			}

			if req.ExpiresAt.Time.Before(time.Now()) && req.Status == model.PairRequestStatusPending {
				helpers.WriteJSON(w, http.StatusGone, map[string]any{"status": "expired"})
				return
			}

			switch req.Status {
			case model.PairRequestStatusPending:
				helpers.WriteJSON(w, http.StatusOK, map[string]any{"status": "pending"})
			case model.PairRequestStatusApproved:
				// Claim first: the guarded UPDATE flips exactly one row, so parallel
				// polls cannot both receive the code.
				if err := db.PairRequestStore().SetStatus(ctx, req.ID,
					model.PairRequestStatusApproved, model.PairRequestStatusExchanged); err != nil {
					if errors.Is(err, model.ErrStateConflict) {
						helpers.WriteJSON(w, http.StatusConflict, map[string]any{
							"status":  "exchanged",
							"message": "Pairing code has already been retrieved",
						})
						return
					}
					log.Error().Err(err).Int64("requestId", req.ID).Msg("Failed to mark pair request exchanged")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to complete pairing")
					return
				}
				if req.UpgradeOnly || !req.PairingCode.Valid {
					helpers.WriteJSON(w, http.StatusOK, map[string]any{
						"status":   "approved",
						"upgraded": req.UpgradeOnly,
					})
					return
				}
				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"status":      "approved",
					"pairingCode": req.PairingCode.String,
				})
			case model.PairRequestStatusExchanged:
				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"status":  "exchanged",
					"message": "Pairing code has already been retrieved",
				})
			case model.PairRequestStatusDenied:
				helpers.WriteJSON(w, http.StatusOK, map[string]any{"status": "denied"})
			case model.PairRequestStatusExpired:
				helpers.WriteJSON(w, http.StatusGone, map[string]any{"status": "expired"})
			default:
				helpers.WriteJSON(w, http.StatusOK, map[string]any{"status": req.Status})
			}
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.SessionOnlyMiddleware(db))

			r.Get("/{code}", func(w http.ResponseWriter, r *http.Request) {
				reqCtx := helpers.GetRequestContext(r)
				user, _ := reqCtx.User.(*model.User)

				code := chi.URLParam(r, "code")
				req, err := db.PairRequestStore().FindByCode(r.Context(), code)
				if err != nil || req == nil {
					helpers.WriteError(w, http.StatusNotFound, "Pair request not found")
					return
				}

				// Flattened so the frontend receives plain strings.
				knownClients := make([]map[string]any, 0)
				var currentAllowedTargetClients []string
				var currentRemoteScopes []string
				var currentRemoteRequestsPerHour int
				// The upgrade flow sends worldId only, so resolve the clientId from the
				// matching KnownClient. The approval UI needs it to exclude this world
				// from its own target list.
				var resolvedClientID string
				if user != nil {
					if clients, err := db.KnownClientStore().FindAllByUser(r.Context(), user.ID); err == nil {
						// The same lookup as the approve route: the clientId of the
						// request when it has one, else, for an upgrade only, the
						// worldId when exactly one world of the account has it. A new
						// pairing with no clientId is a new world: it gets no grants
						// of a world that has the same worldId.
						var current *model.KnownClient
						worldMatches := 0
						for i := range clients {
							c := clients[i]
							knownClients = append(knownClients, map[string]any{
								"id":         c.ID,
								"clientId":   c.ClientID,
								"worldId":    c.WorldID.String,
								"worldTitle": c.WorldTitle.String,
								"customName": c.CustomName.String,
								"isOnline":   manager.IsClientOnlineAnywhere(r.Context(), c.ClientID),
							})
							if req.ClientID != "" {
								if c.ClientID == req.ClientID {
									current = c
								}
							} else if c.WorldID.String == req.WorldID {
								worldMatches++
								current = c
							}
						}
						if req.ClientID == "" && (worldMatches != 1 || !req.UpgradeOnly) {
							current = nil
						}
						if current != nil {
							currentAllowedTargetClients = current.GetAllowedTargets()
							currentRemoteScopes = current.GetRemoteScopes()
							currentRemoteRequestsPerHour = current.RemoteRequestsPerHour
							resolvedClientID = current.ClientID
						}
					}
				}
				if resolvedClientID == "" {
					resolvedClientID = req.ClientID
				}

				// A world cannot target itself, so the UI must never offer it.
				if resolvedClientID != "" && len(currentAllowedTargetClients) > 0 {
					filtered := currentAllowedTargetClients[:0]
					for _, t := range currentAllowedTargetClients {
						if t != resolvedClientID {
							filtered = append(filtered, t)
						}
					}
					currentAllowedTargetClients = filtered
				}

				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"code":                         req.Code,
					"clientId":                     resolvedClientID,
					"worldId":                      req.WorldID,
					"worldTitle":                   req.WorldTitle,
					"systemId":                     req.SystemID,
					"systemTitle":                  req.SystemTitle,
					"systemVersion":                req.SystemVersion,
					"foundryVersion":               req.FoundryVersion,
					"requestedRemoteScopes":        model.ParseScopes(req.RequestedRemoteScopes.String),
					"requestedTargetClients":       model.ParseScopes(req.RequestedTargetClients.String),
					"currentAllowedTargetClients":  currentAllowedTargetClients,
					"currentRemoteScopes":          currentRemoteScopes,
					"currentRemoteRequestsPerHour": currentRemoteRequestsPerHour,
					"upgradeOnly":                  req.UpgradeOnly,
					"status":                       req.Status,
					"expiresAt":                    req.ExpiresAt,
					"knownClients":                 knownClients,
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

				pairReq, err := db.PairRequestStore().FindByCode(ctx, code)
				if err != nil || pairReq == nil {
					helpers.WriteError(w, http.StatusNotFound, "Pair request not found")
					return
				}
				if pairReq.Status != model.PairRequestStatusPending {
					helpers.WriteError(w, http.StatusBadRequest, "Pair request is not pending")
					return
				}
				if pairReq.ExpiresAt.Time.Before(time.Now()) {
					helpers.WriteError(w, http.StatusGone, "Pair request expired")
					return
				}

				var approveBody struct {
					RemoteScopes          []string `json:"remoteScopes"`
					AllowedTargetClients  []string `json:"allowedTargetClients"`
					RemoteRequestsPerHour int      `json:"remoteRequestsPerHour"`
				}
				if err := decodeOptionalBody(r, &approveBody); err != nil {
					helpers.WriteError(w, http.StatusBadRequest, "Invalid request body")
					return
				}

				// The clientId names one world. The worldId is a slug that two
				// servers of one account can share, thus it never finds the world
				// of a request that has a clientId: the grants of an upgrade would
				// go to the wrong server. It finds the world only for an upgrade
				// from a module that sent no clientId, and only when one world of
				// the account has that worldId.
				var existing *model.KnownClient
				var lookupErr error
				ambiguousWorld := false
				if pairReq.ClientID != "" {
					existing, lookupErr = db.KnownClientStore().FindByClientID(ctx, user.ID, pairReq.ClientID)
				} else if pairReq.UpgradeOnly {
					existing, ambiguousWorld, lookupErr = findOnlyWorldByWorldID(ctx, db, user.ID, pairReq.WorldID)
				}
				// A database fault is not "this world is not paired".
				if lookupErr != nil {
					log.Error().Err(lookupErr).Int64("pairRequestId", pairReq.ID).Msg("Failed to look up the world of a pair request")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to approve pair request")
					return
				}

				if ambiguousWorld {
					helpers.WriteError(w, http.StatusBadRequest, "More than one paired world of this account has this world ID, thus the relay cannot tell which world to upgrade. Update the Foundry module, then send the upgrade request again.")
					return
				}

				// Strip any self-reference before the write: this covers direct API calls
				// and legacy data. An upgrade from a module that sent no clientId gets
				// the self id from the resolved KnownClient. A fresh pair does not use
				// that row. The exchange removes the self id for a fresh pair.
				selfIDs := map[string]bool{}
				if pairReq.ClientID != "" {
					selfIDs[pairReq.ClientID] = true
				}
				if existing != nil && pairReq.UpgradeOnly {
					selfIDs[existing.ClientID] = true
				}
				if len(selfIDs) > 0 {
					filtered := approveBody.AllowedTargetClients[:0]
					for _, t := range approveBody.AllowedTargetClients {
						if !selfIDs[t] {
							filtered = append(filtered, t)
						}
					}
					approveBody.AllowedTargetClients = filtered
				}

				// Each target must be a world of the account, as on the connection
				// page. "*" is the all-worlds wildcard, thus it needs no lookup.
				for _, tcid := range approveBody.AllowedTargetClients {
					if tcid == "*" {
						continue
					}
					kc, err := db.KnownClientStore().FindByClientID(ctx, user.ID, tcid)
					if err != nil || kc == nil {
						helpers.WriteError(w, http.StatusBadRequest, fmt.Sprintf("allowedTargetClient %q not found in your known clients", tcid))
						return
					}
				}

				approvedScopes := model.ScopesString(model.NormalizeScopes(approveBody.RemoteScopes))
				approvedTargets := model.ScopesString(approveBody.AllowedTargetClients)

				// Upgrade-only: already paired, so just update the settings.
				if pairReq.UpgradeOnly {
					if existing == nil {
						helpers.WriteError(w, http.StatusBadRequest, "World is not yet paired, thus the upgrade cannot run. Pair first.")
						return
					}
					// The claim and the grant write are one transaction. A parallel
					// deny that wins leaves no grants behind, and no status poll can
					// read the claim of an upgrade whose grant write then fails.
					var grantErr error
					err := db.WithTx(ctx, func(tx *sqlx.Tx) error {
						clients := db.TxKnownClientStore(tx)
						if err := db.TxPairRequestStore(tx).SetApproved(ctx, pairReq.ID, "", user.ID); err != nil {
							return err
						}
						grantErr = clients.SetCrossWorldSettings(ctx, existing.ID,
							sql.NullString{String: approvedTargets, Valid: approvedTargets != ""},
							sql.NullString{String: approvedScopes, Valid: approvedScopes != ""},
							approveBody.RemoteRequestsPerHour,
						)
						if grantErr != nil {
							return grantErr
						}
						// The update changes no row when the user deleted the world
						// after the lookup. The claim must not commit then: the
						// module would read "upgraded" for grants that no row holds.
						still, err := clients.FindByClientID(ctx, user.ID, existing.ClientID)
						if err != nil {
							return err
						}
						if still == nil {
							return errUpgradeWorldGone
						}
						return nil
					})
					if err != nil {
						if errors.Is(err, model.ErrStateConflict) {
							helpers.WriteError(w, http.StatusConflict, "Pair request was already handled by another request")
							return
						}
						if errors.Is(err, errUpgradeWorldGone) {
							helpers.WriteError(w, http.StatusBadRequest, "World is not yet paired, thus the upgrade cannot run. Pair first.")
							return
						}
						if grantErr != nil {
							log.Error().Err(err).Msg("Failed to apply cross-world settings during upgrade")
							helpers.WriteError(w, http.StatusInternalServerError, "Failed to apply settings. Try again.")
							return
						}
						log.Error().Err(err).Msg("Failed to update pair request")
						helpers.WriteError(w, http.StatusInternalServerError, "Failed to approve pair request")
						return
					}
					log.Info().Int64("pairRequestId", pairReq.ID).Str("worldId", pairReq.WorldID).Int64("userId", user.ID).
						Msg("Pair request upgrade approved")
					helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true, "upgraded": true})
					return
				}

				// Do NOT pre-bind a clientId from the KnownClient here. The module sends
				// its own at exchange time, which is the real "re-pair same server"
				// signal; binding by worldId would hand one clientId to two servers that
				// happen to share a slug. For the same reason this step writes no
				// grants to a KnownClient: the pairing code carries them to the
				// exchange, which knows the world.
				var clientID sql.NullString

				pCode, err := generatePairingCode(6)
				if err != nil {
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to generate pairing code")
					return
				}

				pairingCode := &model.PairingCode{
					UserID:   user.ID,
					Code:     pCode,
					ClientID: clientID,
					AllowedTargetClients: sql.NullString{
						String: approvedTargets, Valid: approvedTargets != "",
					},
					RemoteScopes: sql.NullString{
						String: approvedScopes, Valid: approvedScopes != "",
					},
					RemoteRequestsPerHour: approveBody.RemoteRequestsPerHour,
					ExpiresAt:             model.NewSQLiteTime(time.Now().Add(5 * time.Minute)),
				}
				if err := db.PairingCodeStore().Create(ctx, pairingCode); err != nil {
					log.Error().Err(err).Msg("Failed to create pairing code for pair request")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to create pairing code")
					return
				}

				if err := db.PairRequestStore().SetApproved(ctx, pairReq.ID, pCode, user.ID); err != nil {
					// The PairingCode above is orphaned; it reaches nobody and expires.
					if errors.Is(err, model.ErrStateConflict) {
						helpers.WriteError(w, http.StatusConflict, "Pair request was already handled by another request")
						return
					}
					log.Error().Err(err).Msg("Failed to update pair request")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to approve pair request")
					return
				}

				// The code is a one-time credential: it exchanges for a connection
				// token, thus it never goes to the log.
				log.Info().Int64("pairRequestId", pairReq.ID).Str("worldId", pairReq.WorldID).Int64("userId", user.ID).
					Msg("Pair request approved")

				helpers.WriteJSON(w, http.StatusOK, map[string]any{"success": true})
			})

			r.Post("/{code}/deny", func(w http.ResponseWriter, r *http.Request) {
				code := chi.URLParam(r, "code")
				pairReq, err := db.PairRequestStore().FindByCode(r.Context(), code)
				if err != nil || pairReq == nil {
					helpers.WriteError(w, http.StatusNotFound, "Pair request not found")
					return
				}
				if pairReq.Status != model.PairRequestStatusPending {
					helpers.WriteError(w, http.StatusBadRequest, "Pair request is not pending")
					return
				}
				if err := db.PairRequestStore().SetStatus(r.Context(), pairReq.ID,
					model.PairRequestStatusPending, model.PairRequestStatusDenied); err != nil {
					if errors.Is(err, model.ErrStateConflict) {
						helpers.WriteError(w, http.StatusConflict, "Pair request was already handled by another request")
						return
					}
					log.Error().Err(err).Msg("Failed to mark pair request denied")
					helpers.WriteError(w, http.StatusInternalServerError, "Failed to record denial")
					return
				}
				helpers.WriteJSON(w, http.StatusOK, map[string]any{
					"success": true,
					"message": "Pair request denied",
				})
			})
		})
	})
}

var errUpgradeWorldGone = errors.New("the world of the upgrade has no row")

// findOnlyWorldByWorldID gives the world of the account with this worldId when
// there is one such world. With two or more, ambiguous is true and the world
// is nil: the worldId alone cannot tell which server asks.
func findOnlyWorldByWorldID(ctx context.Context, db *database.DB, userID int64, worldID string) (world *model.KnownClient, ambiguous bool, err error) {
	if worldID == "" {
		return nil, false, nil
	}
	all, err := db.KnownClientStore().FindAllByUser(ctx, userID)
	if err != nil {
		return nil, false, err
	}
	for _, kc := range all {
		if kc.WorldID.String != worldID {
			continue
		}
		if world != nil {
			return nil, true, nil
		}
		world = kc
	}
	return world, false, nil
}
