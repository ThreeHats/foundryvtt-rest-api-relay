package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

// GET /compendium (exact) is registered beside
// GET /compendium/index and GET /compendium/{pack}/{id}. Chi must route the
// exact path to the list handler and the longer paths to their own handlers,
// no shadowing in either direction. This mirrors the registrations in
// RegisterAPIRoutes (routes.go).
func TestCompendiumRouteCoexistence(t *testing.T) {
	r := chi.NewRouter()
	mark := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-Handler", name)
		}
	}
	r.Get("/compendium", mark("list"))
	r.Get("/compendium/index", mark("index"))
	r.Get("/compendium/{pack}/{id}", mark("doc"))

	cases := []struct {
		path string
		want string
	}{
		{"/compendium", "list"},
		{"/compendium/index", "index"},
		{"/compendium/dnd5e.monsters/abc123", "doc"},
	}
	for _, c := range cases {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest("GET", c.path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s: status = %d, want 200", c.path, rec.Code)
		}
		if got := rec.Header().Get("X-Handler"); got != c.want {
			t.Errorf("GET %s routed to %q, want %q", c.path, got, c.want)
		}
	}
}
