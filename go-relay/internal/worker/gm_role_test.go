package worker

import (
	"strings"
	"testing"
)

// TestGamemasterRoleError: only a known role that is not 4 stops a launch.
func TestGamemasterRoleError(t *testing.T) {
	tests := []struct {
		name    string
		got     foundryUserRole
		wantErr string
	}{
		{"role not known", foundryUserRole{}, ""},
		{"gamemaster", foundryUserRole{Known: true, Role: 4, Name: "Gamemaster"}, ""},
		{"assistant", foundryUserRole{Known: true, Role: 3, Name: "Helper"}, `the Foundry user "Helper" is not a Gamemaster (role 3)`},
		{"player", foundryUserRole{Known: true, Role: 1, Name: "Player One"}, `the Foundry user "Player One" is not a Gamemaster (role 1)`},
		{"player with no name", foundryUserRole{Known: true, Role: 1}, `the Foundry user "login-name" is not a Gamemaster (role 1)`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := gamemasterRoleError(tt.got, "login-name")
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("error = %v, want none", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
			}
			if !strings.Contains(err.Error(), "A headless session needs a Gamemaster user") {
				t.Errorf("error = %v, want the text that names the necessary role", err)
			}
		})
	}
}

// TestClientTimeoutError: the timeout names the role when the page gave it,
// and gives the hint when the page did not.
func TestClientTimeoutError(t *testing.T) {
	player := clientTimeoutError(foundryUserRole{Known: true, Role: 2, Name: "Trusted"}, "x", "client connection timed out after 5m0s")
	if !strings.Contains(player.Error(), `"Trusted" is not a Gamemaster`) {
		t.Errorf("player: error = %v, want the role error", player)
	}

	gm := clientTimeoutError(foundryUserRole{Known: true, Role: 4, Name: "GM"}, "x", "client connection timed out after 5m0s")
	if gm.Error() != "client connection timed out after 5m0s" {
		t.Errorf("gamemaster: error = %q, want the timeout with no hint", gm.Error())
	}

	unknown := clientTimeoutError(foundryUserRole{}, "x", "client connection timed out after 5m0s")
	if !strings.HasPrefix(unknown.Error(), "client connection timed out after 5m0s. ") ||
		!strings.Contains(unknown.Error(), "the module does not connect") {
		t.Errorf("role not known: error = %q, want the timeout with the hint", unknown.Error())
	}
}
