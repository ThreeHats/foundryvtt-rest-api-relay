package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// status runs one request from remoteAddr through the given middleware.
func status(t *testing.T, mw func(http.Handler) http.Handler, path, remoteAddr string) int {
	t.Helper()
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.RemoteAddr = remoteAddr
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec.Code
}

func adminStatus(t *testing.T, csv, remoteAddr string) int {
	t.Helper()
	return status(t, AdminIPAllowlist(csv), "/admin/users", remoteAddr)
}

// TestAdminStaysReachableInProduction: a self-hoster sets APP_ENV=production
// too, thus an unset ADMIN_ALLOWED_IPS must not lock them out of the panel. The
// admin routes keep their JWT session, CSRF, and login slow-down.
func TestAdminStaysReachableInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("NODE_ENV", "")

	if code := adminStatus(t, "", "203.0.113.7:5000"); code != http.StatusOK {
		t.Errorf("an empty allowlist in production gave %d, wanted %d", code, http.StatusOK)
	}
	// A list that is set still applies to /admin.
	if code := adminStatus(t, "203.0.113.7", "203.0.113.7:5000"); code != http.StatusOK {
		t.Errorf("a listed address gave %d, wanted %d", code, http.StatusOK)
	}
	if code := adminStatus(t, "203.0.113.7", "198.51.100.9:5000"); code != http.StatusForbidden {
		t.Errorf("an address that is not listed gave %d, wanted %d", code, http.StatusForbidden)
	}
}

// TestAdminListWithNoValidEntryRefusesAll: the operator asked for a limit. A
// value that has only bad entries must not open the panel to each address.
func TestAdminListWithNoValidEntryRefusesAll(t *testing.T) {
	for _, csv := range []string{"10.0.0.300", "office", "10.0.0.0/40, not-an-ip", "203.0.113.7:5000"} {
		if code := adminStatus(t, csv, "203.0.113.7:5000"); code != http.StatusForbidden {
			t.Errorf("list %q gave %d, wanted %d", csv, code, http.StatusForbidden)
		}
		if code := adminStatus(t, csv, "127.0.0.1:5000"); code != http.StatusForbidden {
			t.Errorf("list %q gave %d for loopback, wanted %d", csv, code, http.StatusForbidden)
		}
	}
}

// TestAdminListKeepsItsValidEntries: one bad entry does not remove the good
// ones, and a value with no entry at all is the same as an unset variable.
func TestAdminListKeepsItsValidEntries(t *testing.T) {
	if code := adminStatus(t, "office, 203.0.113.7", "203.0.113.7:5000"); code != http.StatusOK {
		t.Errorf("a listed address beside a bad entry gave %d, wanted %d", code, http.StatusOK)
	}
	if code := adminStatus(t, "office, 203.0.113.7", "198.51.100.1:5000"); code != http.StatusForbidden {
		t.Errorf("an address that is not listed gave %d, wanted %d", code, http.StatusForbidden)
	}
	for _, csv := range []string{"", " ", " , "} {
		if code := adminStatus(t, csv, "198.51.100.1:5000"); code != http.StatusOK {
			t.Errorf("list %q gave %d, wanted %d", csv, code, http.StatusOK)
		}
	}
}

// TestIPAllowlistOpenInDevelopment keeps the local workflow: an empty list
// outside production lets every address through.
func TestIPAllowlistOpenInDevelopment(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	t.Setenv("NODE_ENV", "")

	if code := adminStatus(t, "", "198.51.100.9:5000"); code != http.StatusOK {
		t.Errorf("an empty allowlist in development gave %d for /admin, wanted %d", code, http.StatusOK)
	}
}

// TestAllowlistMatching covers CIDR entries and the loopback pair.
func TestAllowlistMatching(t *testing.T) {
	if code := adminStatus(t, "10.0.0.0/8", "10.4.2.1:5000"); code != http.StatusOK {
		t.Errorf("an address inside the CIDR gave %d, wanted %d", code, http.StatusOK)
	}
	if code := adminStatus(t, "10.0.0.0/8", "11.4.2.1:5000"); code != http.StatusForbidden {
		t.Errorf("an address outside the CIDR gave %d, wanted %d", code, http.StatusForbidden)
	}
	// One loopback entry must accept both forms.
	if code := adminStatus(t, "127.0.0.1", "[::1]:5000"); code != http.StatusOK {
		t.Errorf("::1 against a 127.0.0.1 list gave %d, wanted %d", code, http.StatusOK)
	}
	// An invalid entry is dropped, thus the list is not empty and still blocks.
	if code := adminStatus(t, "not-an-ip,203.0.113.7", "198.51.100.9:5000"); code != http.StatusForbidden {
		t.Errorf("an address that is not listed gave %d, wanted %d", code, http.StatusForbidden)
	}
}
