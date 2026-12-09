package handler

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
)

func TestAdminSessionMaxHours(t *testing.T) {
	cases := []struct {
		configured int
		want       int
	}{
		{0, 8},
		{-3, 8},
		{12, 12},
	}
	for _, c := range cases {
		got := AdminSessionMaxHours(&config.Config{AdminSessionMaxHours: c.configured})
		if got != c.want {
			t.Errorf("AdminSessionMaxHours(%d) = %d, want %d", c.configured, got, c.want)
		}
	}
}
