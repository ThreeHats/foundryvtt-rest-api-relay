package helpers

import (
	"net/http"
)

// ApplyUserBinding gives the Foundry user ID that this request must run as.
//
// A key that is bound to a Foundry user always overrides the userId of the
// caller. The module runs a request with no userId at GM level, so a caller
// that omits the parameter must not get more than the key holds.
//
// bound is true when the binding supplies the ID. Use it to drop the other
// caller inputs that select a different identity. When the key has no binding
// for this client, the caller value stays. Refer to
// ScopedKeyInfo.UserIDForClient.
//
// A bespoke handler that sends a userId to the module MUST call this function.
// CreateAPIRoute does the same for every route that it builds.
func ApplyUserBinding(r *http.Request, clientID, requestedUserID string) (userID string, bound bool) {
	reqCtx := GetRequestContext(r)
	if reqCtx == nil || reqCtx.ScopedKey == nil {
		return requestedUserID, false
	}
	if uid := reqCtx.ScopedKey.UserIDForClient(clientID); uid != "" {
		return uid, true
	}
	return requestedUserID, false
}
