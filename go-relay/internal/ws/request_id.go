package ws

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync/atomic"
	"time"
)

// Keeps IDs unique within a process even if crypto/rand fails.
var requestIDCounter atomic.Uint64

// NewRequestID builds "<type>_<unixMilli>_<counter>-<random>". The module
// sends requestId back unchanged.
func NewRequestID(reqType string) string {
	var b [4]byte
	_, _ = rand.Read(b[:]) // on failure the counter alone still guarantees uniqueness
	return fmt.Sprintf("%s_%d_%d-%s", reqType, time.Now().UnixMilli(), requestIDCounter.Add(1), hex.EncodeToString(b[:]))
}
