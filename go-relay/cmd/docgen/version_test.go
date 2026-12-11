package main

import "testing"

func TestVersionFromEnv(t *testing.T) {
	for in, want := range map[string]string{"": "dev", "  ": "dev", "4.0.1": "4.0.1", " 4.0.1\n": "4.0.1"} {
		if got := versionFromEnv(in); got != want {
			t.Errorf("versionFromEnv(%q) = %q, want %q", in, got, want)
		}
	}
}

// The release workflow sets the version one time, and each of the three
// generated files must hold it.
func TestEachSpecHoldsTheAPIVersion(t *testing.T) {
	old := apiVersion
	apiVersion = "9.8.7"
	defer func() { apiVersion = old }()

	if got := buildAPIDocs(nil)["version"]; got != "9.8.7" {
		t.Errorf("api-docs.json version = %v, want 9.8.7", got)
	}
	if got := buildOpenAPI(nil)["info"].(map[string]any)["version"]; got != "9.8.7" {
		t.Errorf("openapi.json info.version = %v, want 9.8.7", got)
	}
	if got := buildAsyncAPI(nil, nil)["info"].(map[string]any)["version"]; got != "9.8.7" {
		t.Errorf("asyncapi.json info.version = %v, want 9.8.7", got)
	}
}
