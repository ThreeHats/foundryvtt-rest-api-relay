package handler

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
)

// The system-aware item/resource route configs must forward the right action
// type and must never declare a param named "type": the WS message envelope
// carries its own "type" field and would clobber it (a live-only footgun that
// unit tests otherwise miss).
func TestItemRouteConfigs(t *testing.T) {
	cases := []struct {
		name    string
		cfg     helpers.APIRouteConfig
		reqType string
	}{
		{"add-item", itemAdd(), "add-item"},
		{"add-resource", resourceAdd(), "add-resource"},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.cfg.Type != c.reqType {
				t.Errorf("Type = %q, want %q", c.cfg.Type, c.reqType)
			}
			for _, p := range append(c.cfg.RequiredParams, c.cfg.OptionalParams...) {
				if p.Name == "type" {
					t.Errorf("%s declares a forbidden 'type' param — the WS envelope clobbers it", c.name)
				}
			}
		})
	}
}
