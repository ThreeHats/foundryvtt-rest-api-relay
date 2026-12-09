package ws

import (
	"testing"
	"time"
)

// resetRateBuckets empties the remote-request rate buckets before the test and
// after it. The buckets are package state with the token id as key, and each
// test database starts its ids at 1. Without the reset, the count of one test
// reaches the next test, and the second run of -count=2.
func resetRateBuckets(t *testing.T) {
	t.Helper()
	clear := func() {
		rateBucketsMu.Lock()
		defer rateBucketsMu.Unlock()
		for id := range rateBuckets {
			delete(rateBuckets, id)
		}
		rateBucketsSweptAt = time.Time{}
		remoteFailureLogMu.Lock()
		defer remoteFailureLogMu.Unlock()
		for key := range remoteFailureLog {
			delete(remoteFailureLog, key)
		}
	}
	clear()
	t.Cleanup(clear)
}
