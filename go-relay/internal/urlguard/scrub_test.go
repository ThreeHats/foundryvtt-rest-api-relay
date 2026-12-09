package urlguard

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"
)

func TestScrubURLErrorDropsTheURL(t *testing.T) {
	const secret = "https://discord.com/api/webhooks/123/secret-token"
	inner := errors.New("connection refused")
	wrapped := fmt.Errorf("discord webhook request: %w", &url.Error{Op: "Post", URL: secret, Err: inner})

	got := ScrubURLError(wrapped)
	if strings.Contains(got.Error(), "secret-token") {
		t.Fatalf("the scrubbed error still holds the URL: %v", got)
	}
	if !errors.Is(got, inner) {
		t.Errorf("the scrubbed error lost its cause: %v", got)
	}
}

func TestScrubURLErrorKeepsOtherErrors(t *testing.T) {
	plain := errors.New("discord webhook returned status 500")
	if got := ScrubURLError(plain); got != plain {
		t.Errorf("ScrubURLError changed an error with no URL: %v", got)
	}
}
