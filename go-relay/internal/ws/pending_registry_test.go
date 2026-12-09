package ws

// Every tunneled HTTP route names a WS action, and only actions in
// PendingRequestTypes get an "<action>-result" handler. A missing entry is
// silent everywhere except a 408 at runtime.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Actions whose replies are handled somewhere other than the generic
// "<type>-result" path; see RegisterMessageHandlers.
var specialResponseHandlers = map[string]bool{
	"download-file":    true,
	"sheet-screenshot": true,
	"scene-screenshot": true,
}

// Actions that are sent without anyone waiting on a reply.
var fireAndForget = map[string]bool{
	"event-subscription-update": true,
}

// Anchored to the route literal: a bare `Type:` field also appears on
// unrelated structs (model.ActivityEvent, for one).
var routeTypeRe = regexp.MustCompile(`(?s)helpers\.APIRouteConfig\{[^{}]*?Type:\s+"([a-z0-9-]+)"`)

func TestRouteActionsAreRegisteredAsPending(t *testing.T) {
	handlerDir := filepath.Join("..", "handler")
	entries, err := os.ReadDir(handlerDir)
	if err != nil {
		t.Fatalf("read handler dir: %v", err)
	}

	seen := map[string]string{} // action -> file that declares it
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		source, err := os.ReadFile(filepath.Join(handlerDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		for _, m := range routeTypeRe.FindAllSubmatch(source, -1) {
			action := string(m[1])
			if _, ok := seen[action]; !ok {
				seen[action] = name
			}
		}
	}

	// Fail closed: if the source regex degrades, this must not pass quietly.
	// Route actions and PendingRequestTypes track each other, so finding far
	// fewer actions than registered types means the parse broke.
	if len(seen) < len(PendingRequestTypes)/2 {
		t.Fatalf("found %d route actions against %d registered types; the parse is broken",
			len(seen), len(PendingRequestTypes))
	}

	var missing []string
	for action, file := range seen {
		if specialResponseHandlers[action] || fireAndForget[action] {
			continue
		}
		if !PendingRequestTypes[action] {
			missing = append(missing, action+" (declared in "+file+")")
		}
	}
	if len(missing) > 0 {
		t.Errorf("routes whose action is not in PendingRequestTypes — their callers will time out with 408:\n  %s",
			strings.Join(missing, "\n  "))
	}
}
