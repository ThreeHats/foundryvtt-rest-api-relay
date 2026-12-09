package ws

import (
	"context"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
)

// TestRemoteRequestFailureLogRowsAreBounded: a world that sends requests which
// the relay refuses at once must not write one log row for each frame. Each
// frame still gets its refusal.
func TestRemoteRequestFailureLogRowsAreBounded(t *testing.T) {
	db := newTunnelDB(t)
	cfg := RemoteRequestConfig{DB: db}
	source := tunnelClient("flood-source", 0)
	other := tunnelClient("quiet-source", 0)

	// A frame with no target and no action is refused before any database read.
	refused := map[string]any{"type": "remote-request", "requestId": "r"}
	const frames = maxRemoteFailureLogRows + 25
	for range frames {
		handleRemoteRequest(cfg, source, refused)
		expectRejection(t, remoteResponse(t, source), "missing required fields")
	}

	countRows := func() int64 {
		_, total, err := db.RemoteRequestLogStore().FindFiltered(context.Background(), model.ActivityFilters{Limit: 1})
		if err != nil {
			t.Fatalf("read the log: %v", err)
		}
		return total
	}
	if got := countRows(); got != maxRemoteFailureLogRows {
		t.Fatalf("%d log rows for %d refused frames, want %d", got, frames, maxRemoteFailureLogRows)
	}

	// The limit is for each source world.
	handleRemoteRequest(cfg, other, refused)
	expectRejection(t, remoteResponse(t, other), "missing required fields")
	if got := countRows(); got != maxRemoteFailureLogRows+1 {
		t.Fatalf("%d log rows after a refusal of a second world, want %d", got, maxRemoteFailureLogRows+1)
	}
}
