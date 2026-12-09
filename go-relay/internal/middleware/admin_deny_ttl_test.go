package middleware

import (
	"testing"
	"time"
)

func TestAdminBlanketDenyTTLOutlivesTheLongestSession(t *testing.T) {
	cases := []struct {
		hours int
		want  time.Duration
	}{
		{0, 72 * time.Hour},
		{8, 72 * time.Hour},
		{71, 72 * time.Hour},
		{72, 73 * time.Hour},
		{168, 169 * time.Hour},
	}
	for _, c := range cases {
		if got := adminBlanketDenyTTL(c.hours); got != c.want {
			t.Errorf("adminBlanketDenyTTL(%d) = %v, want %v", c.hours, got, c.want)
		}
	}
}
