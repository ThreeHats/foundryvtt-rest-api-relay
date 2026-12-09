package model

// Unit tests for scoped-key endpoint allowlist/denylist patterns: validation,
// exact vs prefix matching, deny-wins policy, and CSV parsing.

import (
	"database/sql"
	"strings"
	"testing"
)

func TestValidateEndpointPattern(t *testing.T) {
	valid := []string{"/get", "/tables/*", "/tables*", "/*", "/dnd5e/*", "/a/b/c"}
	for _, p := range valid {
		if msg := ValidateEndpointPattern(p); msg != "" {
			t.Errorf("ValidateEndpointPattern(%q) = %q, want valid", p, msg)
		}
	}
	invalid := map[string]string{
		"":          "empty",
		"get":       "must start with '/'",
		"/a b":      "whitespace",
		"/a,b":      "commas",
		"/a*b":      "final character",
		"*/tables":  "must start with '/'",
		"/ta*bles*": "final character",
	}
	for p, wantFragment := range invalid {
		msg := ValidateEndpointPattern(p)
		if msg == "" {
			t.Errorf("ValidateEndpointPattern(%q) should be invalid", p)
		} else if !strings.Contains(msg, wantFragment) {
			t.Errorf("ValidateEndpointPattern(%q) = %q, want mention of %q", p, msg, wantFragment)
		}
	}
}

func TestMatchesEndpointPattern(t *testing.T) {
	cases := []struct {
		path, pattern string
		want          bool
	}{
		{"/get", "/get", true},
		{"/get", "/gets", false},
		{"/gets", "/get", false},
		{"/tables/abc", "/tables", false},  // exact patterns do not cover subpaths
		{"/tables/abc", "/tables/*", true}, // prefix
		{"/tables", "/tables/*", false},    // prefix includes the slash
		{"/tables", "/tables*", true},      // bare prefix matches itself
		{"/tablesque", "/tables*", true},   // bare prefix is a raw prefix
		{"/tables/x/roll", "/tables/*", true},
		{"/anything", "/*", true},
		{"/", "/*", true},
	}
	for _, tc := range cases {
		if got := MatchesEndpointPattern(tc.path, tc.pattern); got != tc.want {
			t.Errorf("MatchesEndpointPattern(%q, %q) = %v, want %v", tc.path, tc.pattern, got, tc.want)
		}
	}
}

func TestEndpointPermitted(t *testing.T) {
	t.Run("no lists = unrestricted", func(t *testing.T) {
		if !EndpointPermitted("/anything", nil, nil) {
			t.Fatal("empty lists must permit everything")
		}
	})
	t.Run("allowlist only", func(t *testing.T) {
		allow := []string{"/get", "/tables/*"}
		if !EndpointPermitted("/get", allow, nil) {
			t.Fatal("/get should be allowed")
		}
		if !EndpointPermitted("/tables/x/results", allow, nil) {
			t.Fatal("/tables/x/results should be allowed by prefix")
		}
		if EndpointPermitted("/roll", allow, nil) {
			t.Fatal("/roll is not on the allowlist")
		}
	})
	t.Run("denylist only", func(t *testing.T) {
		deny := []string{"/execute-js", "/upload"}
		if EndpointPermitted("/execute-js", nil, deny) {
			t.Fatal("denied path must be rejected")
		}
		if !EndpointPermitted("/get", nil, deny) {
			t.Fatal("undenied path must pass with no allowlist")
		}
	})
	t.Run("deny wins over allow", func(t *testing.T) {
		allow := []string{"/tables/*"}
		deny := []string{"/tables/secret/*"}
		if EndpointPermitted("/tables/secret/roll", allow, deny) {
			t.Fatal("deny must win over a matching allow")
		}
		if !EndpointPermitted("/tables/public", allow, deny) {
			t.Fatal("non-denied allowlisted path must pass")
		}
	})
}

func TestGetEndpointLists(t *testing.T) {
	k := &ApiKey{}
	if k.GetEndpointAllowlist() != nil || k.GetEndpointDenylist() != nil {
		t.Fatal("unset columns must return nil")
	}
	k.EndpointAllowlist = sql.NullString{String: "/get, /tables/*,,", Valid: true}
	got := k.GetEndpointAllowlist()
	if len(got) != 2 || got[0] != "/get" || got[1] != "/tables/*" {
		t.Fatalf("GetEndpointAllowlist() = %v", got)
	}
	k.EndpointDenylist = sql.NullString{String: "", Valid: true}
	if k.GetEndpointDenylist() != nil {
		t.Fatal("empty string denylist must return nil")
	}
}
