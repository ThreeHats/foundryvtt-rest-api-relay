package helpers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// fakeLister is a ClientLister backed by a static map of apiKey → clientIDs.
type fakeLister struct {
	clients map[string][]string
	// owners maps a clientId to the account that owns it, standing in for a
	// client connected to this relay instance. An id that is absent reads as
	// "no local record", which is how an offline or remote client looks.
	owners map[string]string
}

func (f fakeLister) GetConnectedClients(apiKey string) []string {
	return f.clients[apiKey]
}

func (f fakeLister) ClientAPIKey(id string) string {
	return f.owners[id]
}

func reqWithCtx(rc *RequestContext) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/test", nil)
	if rc == nil {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), RequestContextKey, rc))
}

// scopedCtx builds a RequestContext the way the auth middleware does: the
// plural list always mirrors the singular field (see ApiKey.GetScopedClientIDs).
func scopedCtx(masterKey string, scopedClients ...string) *RequestContext {
	rc := &RequestContext{MasterAPIKey: masterKey}
	if len(scopedClients) > 0 {
		rc.ScopedKey = &ScopedKeyInfo{
			KeyPrefix:       "testpref",
			ScopedClientIDs: scopedClients,
			Scopes:          []string{"*"},
		}
		if len(scopedClients) == 1 {
			rc.ScopedKey.ScopedClientID = scopedClients[0]
		}
	}
	return rc
}

func TestResolveClientID(t *testing.T) {
	// Ensure no headless auto-start interferes with the zero-clients cases.
	saved := AutoStartFunc
	AutoStartFunc = nil
	t.Cleanup(func() { AutoStartFunc = saved })

	lister := fakeLister{clients: map[string][]string{
		"master-two":  {"world-a", "world-b"},
		"master-one":  {"world-a"},
		"master-none": {},
	}}

	type want struct {
		clientID string
		ok       bool
		status   int    // checked when !ok
		errMsg   string // substring match on the "error" field when !ok
	}

	tests := []struct {
		name      string
		ctx       *RequestContext
		requested string
		want      want
	}{
		// ── master (unscoped) keys ──
		{"master key, explicit clientId passes through",
			scopedCtx("master-two"), "world-b", want{clientID: "world-b", ok: true}},
		{"master key, no clientId, one connected → auto-resolve",
			scopedCtx("master-one"), "", want{clientID: "world-a", ok: true}},
		{"master key, no clientId, two connected → 400 multiple",
			scopedCtx("master-two"), "", want{ok: false, status: http.StatusBadRequest, errMsg: "Multiple clients connected"}},
		{"master key, no clientId, none connected → 404",
			scopedCtx("master-none"), "", want{ok: false, status: http.StatusNotFound, errMsg: "No connected Foundry clients found"}},
		{"no auth context, no clientId → 400 required",
			nil, "", want{ok: false, status: http.StatusBadRequest, errMsg: "'clientId' is required"}},
		{"no auth context, explicit clientId passes through",
			nil, "world-a", want{clientID: "world-a", ok: true}},

		// ── multi-client scoped keys ──
		{"multi-scope key, explicit in-scope clientId allowed",
			scopedCtx("master-two", "world-a", "world-b"), "world-a", want{clientID: "world-a", ok: true}},
		{"multi-scope key, explicit out-of-scope clientId → 403",
			scopedCtx("master-two", "world-a", "world-x"), "world-b", want{ok: false, status: http.StatusForbidden, errMsg: "not authorized for this client"}},
		{"multi-scope key, no clientId, auto-resolve filtered to single in-scope client",
			scopedCtx("master-two", "world-a", "world-x"), "", want{clientID: "world-a", ok: true}},
		{"multi-scope key, no clientId, several in-scope connected → 400 multiple",
			scopedCtx("master-two", "world-a", "world-b"), "", want{ok: false, status: http.StatusBadRequest, errMsg: "Multiple clients connected"}},
		{"multi-scope key, no clientId, no in-scope client connected → 404",
			scopedCtx("master-two", "world-x", "world-y"), "", want{ok: false, status: http.StatusNotFound, errMsg: "No connected Foundry clients found"}},

		// ── single-client scoped keys (singular mirrored into plural) ──
		{"single-scope key, no clientId → bound client auto-selected",
			scopedCtx("master-two", "world-a"), "", want{clientID: "world-a", ok: true}},
		{"single-scope key, explicit matching clientId allowed",
			scopedCtx("master-two", "world-a"), "world-a", want{clientID: "world-a", ok: true}},
		{"single-scope key, explicit other clientId → 403",
			scopedCtx("master-two", "world-a"), "world-b", want{ok: false, status: http.StatusForbidden, errMsg: "not authorized for this client"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			got, ok := ResolveClientID(w, reqWithCtx(tc.ctx), lister, tc.requested)
			if ok != tc.want.ok {
				t.Fatalf("ok = %v, want %v (status=%d body=%s)", ok, tc.want.ok, w.Code, w.Body.String())
			}
			if tc.want.ok {
				if got != tc.want.clientID {
					t.Fatalf("clientID = %q, want %q", got, tc.want.clientID)
				}
				return
			}
			if w.Code != tc.want.status {
				t.Fatalf("status = %d, want %d (body=%s)", w.Code, tc.want.status, w.Body.String())
			}
			var body map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("response is not JSON: %v (%s)", err, w.Body.String())
			}
			errStr, _ := body["error"].(string)
			if tc.want.errMsg != "" && !strings.Contains(errStr, tc.want.errMsg) {
				t.Fatalf("error = %q, want it to contain %q", errStr, tc.want.errMsg)
			}
		})
	}
}

// TestResolveClientIDSingularOnlyKey covers the defensive branch for a
// hand-built context where only the singular field is populated (the auth
// middleware always mirrors it into the plural list).
func TestResolveClientIDSingularOnlyKey(t *testing.T) {
	lister := fakeLister{clients: map[string][]string{"master": {"world-a", "world-b"}}}
	rc := &RequestContext{
		MasterAPIKey: "master",
		ScopedKey:    &ScopedKeyInfo{ScopedClientID: "world-a", Scopes: []string{"*"}},
	}

	// No clientId → pinned to the bound client.
	w := httptest.NewRecorder()
	got, ok := ResolveClientID(w, reqWithCtx(rc), lister, "")
	if !ok || got != "world-a" {
		t.Fatalf("got (%q, %v), want (world-a, true)", got, ok)
	}

	// Explicit other clientId → overridden to the bound client, matching the
	// generic path's historical behavior for singular-only keys.
	w = httptest.NewRecorder()
	got, ok = ResolveClientID(w, reqWithCtx(rc), lister, "world-b")
	if !ok || got != "world-a" {
		t.Fatalf("got (%q, %v), want (world-a, true)", got, ok)
	}
}

func TestResolveClientIDMultipleClientsListsOnlyInScope(t *testing.T) {
	lister := fakeLister{clients: map[string][]string{"master": {"world-a", "world-b", "world-c"}}}
	rc := scopedCtx("master", "world-a", "world-b")

	w := httptest.NewRecorder()
	_, ok := ResolveClientID(w, reqWithCtx(rc), lister, "")
	if ok {
		t.Fatal("expected resolution to fail with multiple in-scope clients")
	}
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
	var body struct {
		ConnectedClients []string `json:"connectedClients"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("bad JSON: %v", err)
	}
	slices.Sort(body.ConnectedClients)
	if !slices.Equal(body.ConnectedClients, []string{"world-a", "world-b"}) {
		t.Fatalf("connectedClients = %v, must list only in-scope clients", body.ConnectedClients)
	}
}

func TestCanAccessClient(t *testing.T) {
	unrestricted := &ScopedKeyInfo{}
	if !unrestricted.CanAccessClient("anything") {
		t.Fatal("unrestricted key must access any client")
	}
	if unrestricted.HasClientRestrictions() {
		t.Fatal("unrestricted key must report no client restrictions")
	}

	plural := &ScopedKeyInfo{ScopedClientIDs: []string{"a", "b"}}
	if !plural.CanAccessClient("a") || !plural.CanAccessClient("b") {
		t.Fatal("plural key must access listed clients")
	}
	if plural.CanAccessClient("c") {
		t.Fatal("plural key must not access unlisted clients")
	}
	if !plural.HasClientRestrictions() {
		t.Fatal("plural key must report client restrictions")
	}

	singular := &ScopedKeyInfo{ScopedClientID: "a"}
	if !singular.CanAccessClient("a") {
		t.Fatal("singular key must access its bound client")
	}
	if singular.CanAccessClient("b") {
		t.Fatal("singular key must not access other clients")
	}
	if !singular.HasClientRestrictions() {
		t.Fatal("singular key must report client restrictions")
	}
}
