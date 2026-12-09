package handler

import (
	"net/http"
	"sync"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	"github.com/go-chi/chi/v5"
)

// FeatureFlags are in-memory behind a global lock, so a multi-instance
// deployment would need them in Redis instead.
var FeatureFlags = &featureFlagsStore{
	flags: map[string]bool{
		"disable_registration": false,
		"maintenance_mode":     false,
	},
}

type featureFlagsStore struct {
	mu    sync.RWMutex
	flags map[string]bool
}

func (f *featureFlagsStore) Get(name string) bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.flags[name]
}

func (f *featureFlagsStore) Set(name string, value bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.flags[name] = value
}

func (f *featureFlagsStore) Snapshot() map[string]bool {
	f.mu.RLock()
	defer f.mu.RUnlock()
	out := make(map[string]bool, len(f.flags))
	for k, v := range f.flags {
		out[k] = v
	}
	return out
}

// MaintenanceModeMiddleware exempts /admin, so an operator can switch it back off.
func MaintenanceModeMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) >= 6 && r.URL.Path[:6] == "/admin" {
			next.ServeHTTP(w, r)
			return
		}
		if r.URL.Path == "/api/health" || r.URL.Path == "/api/status" {
			next.ServeHTTP(w, r)
			return
		}
		if FeatureFlags.Get("maintenance_mode") {
			helpers.WriteError(w, http.StatusServiceUnavailable, "Service is in maintenance mode")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func AdminOpsRouter(db *database.DB, manager *ws.ClientManager) chi.Router {
	r := chi.NewRouter()

	r.Get("/feature-flags", func(w http.ResponseWriter, req *http.Request) {
		helpers.WriteJSON(w, http.StatusOK, FeatureFlags.Snapshot())
	})

	r.Post("/feature-flags", func(w http.ResponseWriter, req *http.Request) {
		body, err := parseBody(req)
		if err != nil {
			helpers.WriteError(w, http.StatusBadRequest, err.Error())
			return
		}
		flag := bodyStr(body, "flag")
		val, ok := body["value"].(bool)
		if flag == "" || !ok {
			helpers.WriteError(w, http.StatusBadRequest, "flag (string) and value (bool) required")
			return
		}
		switch flag {
		case "disable_registration", "maintenance_mode":
			// The known flags.
		default:
			helpers.WriteError(w, http.StatusBadRequest, "Unknown flag")
			return
		}
		FeatureFlags.Set(flag, val)
		auditAdmin(req, db, "ops.feature_flag", "system", flag, "")
		helpers.WriteJSON(w, http.StatusOK, FeatureFlags.Snapshot())
	})

	r.Post("/force-disconnect/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := chi.URLParam(req, "id")
		client := manager.GetClient(id)
		if client == nil {
			helpers.WriteError(w, http.StatusNotFound, "Client not found")
			return
		}
		client.Disconnect()
		manager.RemoveClient(id)
		auditAdmin(req, db, "ops.force_disconnect", "client", id, "")
		helpers.WriteJSON(w, http.StatusOK, map[string]string{"message": "Disconnected"})
	})

	// The relay has no store for a rate limit override of one user. The route
	// stays, with 501, because a 200 tells the operator that the limit changed.
	r.Post("/rate-limit-override", func(w http.ResponseWriter, req *http.Request) {
		helpers.WriteError(w, http.StatusNotImplemented,
			"The rate limit override is not available in this relay. The request changed nothing.")
	})

	return r
}
