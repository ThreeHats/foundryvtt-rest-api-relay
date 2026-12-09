package handler

import (
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/handler/helpers"
)

// TestDocumentWriteRoutesWaitThirtySeconds: a write of a large document can
// need more than the default wait of 10 s.
func TestDocumentWriteRoutesWaitThirtySeconds(t *testing.T) {
	routes := map[string]func() helpers.APIRouteConfig{
		"POST /create":                       entityCreate,
		"PUT /update":                        entityUpdate,
		"DELETE /delete":                     entityDelete,
		"PATCH /patch":                       patchApply,
		"POST /journals/{uuid}/pages":        journalPageCreate,
		"PATCH /journals/{uuid}/pages/{id}":  journalPageUpdate,
		"DELETE /journals/{uuid}/pages/{id}": journalPageDelete,
		"PUT /journals/{uuid}/pages/order":   journalPagesReorder,
	}
	for name, cfg := range routes {
		if got := cfg().Timeout; got != 30*time.Second {
			t.Errorf("%s: timeout = %v, want 30s", name, got)
		}
	}
}
