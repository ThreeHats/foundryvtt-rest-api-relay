package worker

// Regression tests for the browser-log file name. The name carries the
// x-username request header, and filepath.Join calls Clean, which RESOLVES
// ".." instead of refusing it. An unchecked header therefore creates and
// appends to a file in any directory.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsSafePathElement(t *testing.T) {
	safe := []string{"gamemaster", "GM_1", "player.two", "a-b_c.d", "Ünicode"}
	for _, s := range safe {
		if !isSafePathElement(s) {
			t.Errorf("isSafePathElement(%q) = false, want true", s)
		}
	}

	unsafe := []string{
		"",
		".",
		"..",
		".hidden",
		"../../../../var/www/html/x",
		"a/b",
		`a\b`,
		"C:name",
		"nul\x00byte",
		"line\nbreak",
		strings.Repeat("a", 65),
	}
	for _, s := range unsafe {
		if isSafePathElement(s) {
			t.Errorf("isSafePathElement(%q) = true, want false", s)
		}
	}
}

// A traversal user name must produce no file at all. The check runs before any
// CDP call, thus a plain context is enough here.
func TestSetupBrowserConsoleCaptureRejectsTraversal(t *testing.T) {
	t.Setenv("CAPTURE_BROWSER_CONSOLE", "warn")

	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	outside := filepath.Join(root, "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}

	// browser-logs sits under dataDir, thus "../../outside/x" escapes it.
	got := setupBrowserConsoleCapture(context.Background(), dataDir, "../../outside/pwn", "", "https://example.com")
	if got != "" {
		t.Fatalf("setupBrowserConsoleCapture returned %q, want \"\" for a traversal user name", got)
	}

	entries, err := os.ReadDir(outside)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("a file was created outside the log directory: %v", entries)
	}

	// The Foundry version reaches the same name, thus it gets the same check.
	if got := setupBrowserConsoleCapture(context.Background(), dataDir, "gm", "../../outside/pwn", "https://example.com"); got != "" {
		t.Fatalf("setupBrowserConsoleCapture returned %q for a traversal version", got)
	}
}

// With capture off, the function must do nothing whatever the user name is.
func TestSetupBrowserConsoleCaptureOffByDefault(t *testing.T) {
	t.Setenv("CAPTURE_BROWSER_CONSOLE", "")
	if got := setupBrowserConsoleCapture(context.Background(), t.TempDir(), "gm", "", "https://example.com"); got != "" {
		t.Fatalf("setupBrowserConsoleCapture returned %q with capture off", got)
	}
}
