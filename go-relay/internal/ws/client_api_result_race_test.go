package ws

import (
	"net/http"
	"testing"
	"time"
)

// TestClientAPIResultWinsOverTheModuleDisconnect: the module answers a request
// and then disconnects. The answer and the disconnect are both ready when the
// wait runs. The consumer must get the answer each time.
func TestClientAPIResultWinsOverTheModuleDisconnect(t *testing.T) {
	for round := range 200 {
		responseCh := make(chan *WSResponse, 1)
		responseCh <- &WSResponse{StatusCode: http.StatusOK, Data: map[string]any{"deleted": true}}
		moduleDone := make(chan struct{})
		close(moduleDone)

		resp, outcome := awaitClientAPIResult(responseCh, moduleDone, make(chan struct{}), time.Minute)
		if outcome != clientAPIAnswered || resp == nil {
			t.Fatalf("round %d: outcome %d with response %v, want the answer of the module", round, outcome, resp)
		}
	}
}

// TestClientAPIWaitEndsWithNoAnswer covers the three ends that have no answer.
func TestClientAPIWaitEndsWithNoAnswer(t *testing.T) {
	closed := make(chan struct{})
	close(closed)
	open := make(chan struct{})
	empty := make(chan *WSResponse, 1)

	if _, outcome := awaitClientAPIResult(empty, closed, open, time.Minute); outcome != clientAPIModuleGone {
		t.Errorf("module disconnect: outcome %d, want clientAPIModuleGone", outcome)
	}
	if _, outcome := awaitClientAPIResult(empty, open, closed, time.Minute); outcome != clientAPIConsumerGone {
		t.Errorf("consumer disconnect: outcome %d, want clientAPIConsumerGone", outcome)
	}
	if _, outcome := awaitClientAPIResult(empty, open, open, time.Millisecond); outcome != clientAPITimedOut {
		t.Errorf("no answer: outcome %d, want clientAPITimedOut", outcome)
	}
}
