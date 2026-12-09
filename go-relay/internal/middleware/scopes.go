package middleware

import (
	"fmt"
	"net/http"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
)

// RequireScope refuses a request that carries no scoped key. Every API call
// authenticates with a scoped key.
func RequireScope(scope string) func(http.Handler) http.Handler {
	return RequireScopeFor(func(*http.Request) string { return scope })
}

// RequireScopeFor gates a group whose required scope depends on the request,
// such as the /dnd5e mount, where a read route and a write route share one
// chi mount point.
func RequireScopeFor(pick func(r *http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			reqCtx := helpers.GetRequestContext(r)
			if reqCtx == nil || reqCtx.ScopedKey == nil {
				helpers.WriteError(w, http.StatusUnauthorized, "Authentication with a scoped API key is required")
				return
			}

			scope := pick(r)
			if !reqCtx.ScopedKey.HasScope(scope) {
				helpers.WriteError(w, http.StatusForbidden,
					fmt.Sprintf("API key lacks required scope: %s", scope))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
