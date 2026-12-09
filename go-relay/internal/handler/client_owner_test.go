package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

// TestConnectedClientOfCaller: the upload, sheet and scene image handlers get
// their client from this helper. A client of a different account gets 403 and
// is not given to the handler.
func TestConnectedClientOfCaller(t *testing.T) {
	mgr := ws.NewClientManager(nil, "test-instance")
	rig := newWSRig(t, mgr)
	rig.connect(t, "mine", "master1")
	rig.connect(t, "foreign", "master2")

	cases := []struct {
		name, clientID string
		withCtx        bool
		wantOK         bool
		wantStatus     int
	}{
		{"own client", "mine", true, true, http.StatusOK},
		{"client of a different account", "foreign", true, false, http.StatusForbidden},
		{"no client", "absent", true, false, http.StatusNotFound},
		{"no request context", "mine", false, false, http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, "/sheet?clientId="+c.clientID, nil)
			if c.withCtx {
				r = withReqCtx(r, scopedTestCtx("master1"))
			}
			w := httptest.NewRecorder()
			client, ok := connectedClientOfCaller(w, r, mgr, c.clientID)
			if ok != c.wantOK || w.Code != c.wantStatus {
				t.Fatalf("ok = %v, status = %d, want %v and %d (body=%s)", ok, w.Code, c.wantOK, c.wantStatus, w.Body.String())
			}
			if (client != nil) != c.wantOK {
				t.Fatalf("client = %v, want a client only when ok", client)
			}
		})
	}
}
