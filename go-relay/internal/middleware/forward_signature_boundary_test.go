package middleware

import (
	"testing"
	"time"
)

// TestForwardSignatureAgeLimits covers each side of the age window. The time
// stamp of a signature has a resolution of one second.
func TestForwardSignatureAgeLimits(t *testing.T) {
	SetForwardSecret("fleet-secret")
	t.Cleanup(func() { SetForwardSecret("") })
	signedAt := time.Unix(1_900_000_000, 0)
	sig := signForwardedIP("203.0.113.7", signedAt)

	cases := []struct {
		name string
		age  time.Duration
		want bool
	}{
		{"at the age limit", forwardSigMaxAge, true},
		{"one second after the age limit", forwardSigMaxAge + time.Second, false},
		{"from the future, at the limit", -forwardSigMaxAge, true},
		{"from the future, one second more than the limit", -forwardSigMaxAge - time.Second, false},
	}
	for _, c := range cases {
		if got := forwardedIPSigned("203.0.113.7", sig, signedAt.Add(c.age)); got != c.want {
			t.Errorf("%s: accepted = %v, want %v", c.name, got, c.want)
		}
	}
}
