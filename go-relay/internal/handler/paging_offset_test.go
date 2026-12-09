package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

func TestPagedListRoutesForwardOffset(t *testing.T) {
	cases := []struct {
		name   string
		route  helpers.APIRouteConfig
		method string
		query  string
		body   string
	}{
		{"compendium index", compendiumIndexGet(), http.MethodGet, "&offset=200", ""},
		{"filter body", documentsFilter(), http.MethodPost, "", `{"documentType":"Actor","offset":200}`},
		{"filter query", documentsFilter(), http.MethodPost, "&offset=200", `{"documentType":"Actor"}`},
	}
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mgr := ws.NewClientManager(nil, "test-instance")
			pending := ws.NewPendingRequests()
			rig := newWSRig(t, mgr)
			world := rig.connectModule4(t, "paging-world-"+string(rune('a'+i)), "master-paging")
			captured := captureAndResolve(pending, world)

			handler := helpers.CreateAPIRoute(mgr, pending, c.route)
			r := httptest.NewRequest(c.method, "/x?clientId="+world.clientID+c.query, strings.NewReader(c.body))
			if c.body != "" {
				r.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			handler(w, withReqCtx(r, scopedTestCtx("master-paging", world.clientID)))
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body=%s)", w.Code, w.Body.String())
			}

			var m map[string]any
			select {
			case m = <-captured:
			case <-time.After(3 * time.Second):
				t.Fatal("no payload forwarded to the world")
			}
			if m["offset"] != float64(200) {
				t.Fatalf("payload offset = %v (%T), want 200", m["offset"], m["offset"])
			}
		})
	}
}
