package handler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
)

func registrationSpikes(network string) int {
	n := 0
	for _, ev := range alerts.RecentEvents() {
		if ev.Type != alerts.TypeRegistrationSpike {
			continue
		}
		if ip, _ := ev.Details["ip"].(string); strings.HasPrefix(ip, network) {
			n++
		}
	}
	return n
}

// TestRegistrationSpikeCountsOneIPv6NetworkAsOneSource: one IPv6 customer holds
// a /64 network. A caller that uses a new address of its network for each
// account must still reach the count of the alert.
func TestRegistrationSpikeCountsOneIPv6NetworkAsOneSource(t *testing.T) {
	db := newRevocationTestDB(t)
	router := authRouter(t, db)
	const network = "2001:db8:51:7::"

	for i := 1; i <= 3; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(
			fmt.Sprintf(`{"email":"spike-%d@relay-test.dev","password":"CorrectHorse1"}`, i)))
		req.Header.Set("Content-Type", "application/json")
		req.RemoteAddr = fmt.Sprintf("[%s%d]:5000", network, i)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated && rec.Code != http.StatusOK {
			t.Fatalf("register %d: status = %d: %s", i, rec.Code, rec.Body.String())
		}
	}
	if got := registrationSpikes(network); got != 1 {
		t.Errorf("registration spike alerts for the network = %d, want 1", got)
	}
}

// TestAdminSlowDownCountsOneIPv6NetworkAsOneSource: the slow-down of the admin
// login counts by address. A new address of the same /64 must not get a new
// count.
func TestAdminSlowDownCountsOneIPv6NetworkAsOneSource(t *testing.T) {
	key := func(remote string) string {
		req := httptest.NewRequest(http.MethodPost, "/admin/api/auth/login", nil)
		req.RemoteAddr = remote
		return adminSlowDownKey("Admin@Example.com", req)
	}
	if a, b := key("[2001:db8:51:8::1]:5000"), key("[2001:db8:51:8:aaaa::2]:6000"); a != b {
		t.Errorf("two addresses of one /64 have the keys %q and %q", a, b)
	}
	if a, b := key("[2001:db8:51:8::1]:5000"), key("[2001:db8:51:9::1]:5000"); a == b {
		t.Errorf("two /64 networks share the key %q", a)
	}
	if a, b := key("198.51.100.1:5000"), key("198.51.100.2:5000"); a == b {
		t.Errorf("two IPv4 addresses share the key %q", a)
	}
}
