package main

import (
	"path/filepath"
	"testing"
)

func TestRequiredScopeInSpecs(t *testing.T) {
	routes, wsChannels := collectRoutes(filepath.Join("..", ".."))

	paths := buildOpenAPI(routes)["paths"].(map[string]any)
	operation := func(path, method string) map[string]any {
		t.Helper()
		item, ok := paths[path].(map[string]any)
		if !ok {
			t.Fatalf("openapi has no path %s", path)
		}
		op, ok := item[method].(map[string]any)
		if !ok {
			t.Fatalf("openapi has no %s %s", method, path)
		}
		return op
	}

	if got := operation("/get", "get")["x-required-scope"]; got != "entity:read" {
		t.Errorf("openapi GET /get x-required-scope = %v, want entity:read", got)
	}
	if got := operation("/canvas/{documentType}", "post")["x-required-scope"]; got != "canvas:write" {
		t.Errorf("openapi POST /canvas/{documentType} x-required-scope = %v, want canvas:write", got)
	}
	if got, ok := operation("/key", "get")["x-required-scope"]; ok {
		t.Errorf("openapi GET /key has x-required-scope %v, want none", got)
	}
	if item, ok := paths["/api/status"].(map[string]any); ok {
		if got, ok := item["get"].(map[string]any)["x-required-scope"]; ok {
			t.Errorf("openapi GET /api/status has x-required-scope %v, want none", got)
		}
	}

	endpoints := buildAPIDocs(routes)["endpoints"].([]map[string]any)
	endpoint := func(method, path string) map[string]any {
		t.Helper()
		for _, ep := range endpoints {
			if ep["method"] == method && ep["path"] == path {
				return ep
			}
		}
		t.Fatalf("api-docs has no %s %s", method, path)
		return nil
	}

	if got := endpoint("GET", "/get")["x-required-scope"]; got != "entity:read" {
		t.Errorf("api-docs GET /get x-required-scope = %v, want entity:read", got)
	}
	if got := endpoint("GET", "/canvas/tokens")["x-required-scope"]; got != "canvas:read" {
		t.Errorf("api-docs GET /canvas/tokens x-required-scope = %v, want canvas:read", got)
	}
	if got, ok := endpoint("GET", "/key")["x-required-scope"]; ok {
		t.Errorf("api-docs GET /key has x-required-scope %v, want none", got)
	}
	for _, ep := range endpoints {
		if ep["path"] == "/api/status" {
			if got, ok := ep["x-required-scope"]; ok {
				t.Errorf("api-docs %s /api/status has x-required-scope %v, want none", ep["method"], got)
			}
		}
	}

	var getMsgType string
	for _, r := range routes {
		if r.Method == "GET" && r.Path == "/get" {
			getMsgType = r.MsgType
		}
	}
	channels := buildAsyncAPI(routes, wsChannels)["channels"].(map[string]any)
	ch, ok := channels["request/"+getMsgType].(map[string]any)
	if !ok {
		t.Fatalf("asyncapi has no channel request/%s", getMsgType)
	}
	if got := ch["publish"].(map[string]any)["x-required-scope"]; got != "entity:read" {
		t.Errorf("asyncapi request/%s publish x-required-scope = %v, want entity:read", getMsgType, got)
	}
}
