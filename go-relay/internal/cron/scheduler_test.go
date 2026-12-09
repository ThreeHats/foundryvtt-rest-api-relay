package cron

import (
	"testing"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
)

func TestAdminAuditRetentionFollowsTheConfig(t *testing.T) {
	cases := []struct {
		cfg  *config.Config
		want int
	}{
		{nil, 90},
		{&config.Config{}, 90},
		{&config.Config{AdminAuditLogRetentionDays: 30}, 30},
		{&config.Config{AdminAuditLogRetentionDays: 365}, 365},
	}
	for _, c := range cases {
		s := &Scheduler{cfg: c.cfg}
		if got := s.adminAuditRetentionDays(); got != c.want {
			t.Errorf("adminAuditRetentionDays() = %d, want %d (cfg %+v)", got, c.want, c.cfg)
		}
	}
}
