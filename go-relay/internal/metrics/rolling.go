package metrics

import (
	"sort"
	"strings"
	"sync"
	"time"
)

// Rolling counts requests over the current minute, the last 60 minutes and the
// last 24 hours. In-memory by design: a restart clears it. Buckets are
// time-aligned to second 0 and minute 0 UTC.
type Rolling struct {
	mu sync.RWMutex

	// Replaceable, so a test can cross minute and hour boundaries.
	now func() time.Time

	// Last 60 minutes; minuteIdx is the current one.
	minuteBuckets [60]int
	minuteIdx     int
	lastMinute    time.Time

	// Last 24 hours; hourIdx is the current one.
	hourBuckets [24]int
	hourIdx     int
	lastHour    time.Time

	byUser map[int64]int

	byEndpoint map[string]int

	errorsTotal int
}

func NewRolling() *Rolling {
	now := time.Now()
	return &Rolling{
		now:        time.Now,
		lastMinute: now.Truncate(time.Minute),
		lastHour:   now.Truncate(time.Hour),
		byUser:     make(map[int64]int),
		byEndpoint: make(map[string]int),
	}
}

var Global = NewRolling()

func (r *Rolling) Record(userID int64, endpoint string, status int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	r.advance(now)

	r.minuteBuckets[r.minuteIdx]++
	r.hourBuckets[r.hourIdx]++

	if userID > 0 {
		r.byUser[userID]++
	}
	if isFoundryAPIPath(endpoint) {
		r.byEndpoint[endpoint]++
	}
	if status >= 500 {
		r.errorsTotal++
	}
}

// advance zeroes every bucket it skips, keeping stale data out of the window.
func (r *Rolling) advance(now time.Time) {
	currentMinute := now.Truncate(time.Minute)
	minutesElapsed := int(currentMinute.Sub(r.lastMinute) / time.Minute)
	if minutesElapsed > 0 {
		for i := 0; i < minutesElapsed && i < 60; i++ {
			r.minuteIdx = (r.minuteIdx + 1) % 60
			r.minuteBuckets[r.minuteIdx] = 0
		}
		if minutesElapsed >= 60 {
			for i := 0; i < 60; i++ {
				r.minuteBuckets[i] = 0
			}
		}
		r.lastMinute = currentMinute
	}

	currentHour := now.Truncate(time.Hour)
	hoursElapsed := int(currentHour.Sub(r.lastHour) / time.Hour)
	if hoursElapsed > 0 {
		for i := 0; i < hoursElapsed && i < 24; i++ {
			r.hourIdx = (r.hourIdx + 1) % 24
			r.hourBuckets[r.hourIdx] = 0
		}
		if hoursElapsed >= 24 {
			for i := 0; i < 24; i++ {
				r.hourBuckets[i] = 0
			}
		}
		r.lastHour = currentHour
	}
}

// Overview advances the window first, so the numbers self-heal after an idle
// period.
func (r *Rolling) Overview() map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.advance(r.now())
	return map[string]any{
		"requestsPerMinute": r.minuteBuckets[r.minuteIdx],
		"requestsPerHour":   sum(r.minuteBuckets[:]),
		"requestsPerDay":    sum(r.hourBuckets[:]),
		"errorsTotal":       r.errorsTotal,
	}
}

func (r *Rolling) ByEndpoint() []map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]map[string]any, 0, len(r.byEndpoint))
	for ep, count := range r.byEndpoint {
		out = append(out, map[string]any{
			"path":  ep,
			"count": count,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i]["count"].(int) > out[j]["count"].(int)
	})
	return out
}

func (r *Rolling) TopConsumers(n int) []map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	type entry struct {
		userID int64
		count  int
	}
	all := make([]entry, 0, len(r.byUser))
	for id, c := range r.byUser {
		all = append(all, entry{id, c})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].count > all[j].count })
	if n > 0 && len(all) > n {
		all = all[:n]
	}
	out := make([]map[string]any, 0, len(all))
	for _, e := range all {
		out = append(out, map[string]any{
			"userId": e.userID,
			"count":  e.count,
		})
	}
	return out
}

func (r *Rolling) Errors() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.errorsTotal
}

func sum(slice []int) int {
	total := 0
	for _, v := range slice {
		total += v
	}
	return total
}

// isFoundryAPIPath returns true for Foundry VTT API endpoint paths (the routes
// registered in RegisterAPIRoutes that external apps call via API key). It
// excludes dashboard, admin, auth, and WebSocket paths so the endpoint
// breakdown only shows operationally useful API traffic.
func isFoundryAPIPath(path string) bool {
	for _, prefix := range []string{"/api", "/auth", "/admin", "/ws", "/relay", "/_", "/docs", "/privacy", "/static"} {
		if strings.HasPrefix(path, prefix) {
			return false
		}
	}
	return path != "" && path != "unknown"
}

// Export returns a deep copy of the cumulative metrics state for persistence.
// The copy leaves out the rolling time-window buckets on purpose. Those buckets
// are real-time gauges, and a restart clears them by design.
func (r *Rolling) Export() (byEndpoint map[string]int, byUser map[int64]int, errorsTotal int) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ep := make(map[string]int, len(r.byEndpoint))
	for k, v := range r.byEndpoint {
		ep[k] = v
	}
	usr := make(map[int64]int, len(r.byUser))
	for k, v := range r.byUser {
		usr[k] = v
	}
	return ep, usr, r.errorsTotal
}

// ForgetUser removes the request count of one account. Call it when the
// account is deleted. The next snapshot then has no entry for it.
func (r *Rolling) ForgetUser(userID int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byUser, userID)
}

// Import restores cumulative metrics state from a persisted snapshot.
// Call it one time at startup, before the server accepts requests.
func (r *Rolling) Import(byEndpoint map[string]int, byUser map[int64]int, errorsTotal int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.byEndpoint = byEndpoint
	r.byUser = byUser
	r.errorsTotal = errorsTotal
}
