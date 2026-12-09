package middleware

// The admin cookie must carry Secure whenever the request itself came over TLS,
// and the reader must accept either cookie name: the name follows that flag.

import (
	"crypto/tls"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecureFlagFollowsTheRequestScheme(t *testing.T) {
	cfg := &AdminAuthConfig{}

	plain := httptest.NewRequest(http.MethodPost, "http://relay.test/admin/auth/login", nil)
	if secureForRequest(plain, cfg) {
		t.Fatal("a plain HTTP request must not get a Secure cookie: it would break a LAN install")
	}

	overTLS := httptest.NewRequest(http.MethodPost, "https://relay.test/admin/auth/login", nil)
	overTLS.TLS = &tls.ConnectionState{}
	if !secureForRequest(overTLS, cfg) {
		t.Fatal("a TLS request must get a Secure cookie")
	}

	behindProxy := httptest.NewRequest(http.MethodPost, "http://relay.test/admin/auth/login", nil)
	behindProxy.Header.Set("X-Forwarded-Proto", "https")
	if !secureForRequest(behindProxy, cfg) {
		t.Fatal("X-Forwarded-Proto: https must get a Secure cookie")
	}

	forced := httptest.NewRequest(http.MethodPost, "http://relay.test/admin/auth/login", nil)
	if !secureForRequest(forced, &AdminAuthConfig{SecureCookies: true}) {
		t.Fatal("ADMIN_SECURE_COOKIES must still force the flag on")
	}
}

func TestAdminCookieReadsEitherName(t *testing.T) {
	for _, name := range []string{AdminCookieNameSecure, AdminCookieNameInsecure} {
		r := httptest.NewRequest(http.MethodGet, "/admin/api/users", nil)
		r.AddCookie(&http.Cookie{Name: name, Value: "token-value"})
		c, err := adminCookie(r)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if c.Value != "token-value" {
			t.Fatalf("%s: value = %q", name, c.Value)
		}
	}

	if _, err := adminCookie(httptest.NewRequest(http.MethodGet, "/admin/api/users", nil)); err == nil {
		t.Fatal("a request with no cookie must fail")
	}
}

func TestClearAdminCookieClearsBothNames(t *testing.T) {
	w := httptest.NewRecorder()
	ClearAdminCookie(w)

	got := map[string]bool{}
	for _, c := range w.Result().Cookies() {
		if c.MaxAge >= 0 {
			t.Fatalf("%s: MaxAge = %d, want a negative value", c.Name, c.MaxAge)
		}
		got[c.Name] = true
	}
	for _, name := range []string{AdminCookieNameSecure, AdminCookieNameInsecure} {
		if !got[name] {
			t.Fatalf("%s was not cleared", name)
		}
	}
}
