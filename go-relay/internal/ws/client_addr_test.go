package ws

import "testing"

// TestAddrHost: the proxy middlewares write the request address with no port,
// and a socket address has one. The reconnect rule compares the hosts.
func TestAddrHost(t *testing.T) {
	for in, want := range map[string]string{
		"203.0.113.7:51000":   "203.0.113.7",
		"203.0.113.7":         "203.0.113.7",
		"[2001:db8::1]:51000": "2001:db8::1",
		"2001:db8::1":         "2001:db8::1",
		"":                    "",
	} {
		if got := addrHost(in); got != want {
			t.Errorf("addrHost(%q) = %q, want %q", in, got, want)
		}
	}
}
