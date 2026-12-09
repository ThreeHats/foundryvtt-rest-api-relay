package worker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

// The module connects only for a full Gamemaster (Foundry role 4). A session
// with a different user can thus never get its client. The checks here stop
// such a launch with a clear error. A page that does not give the role is
// inconclusive, and the launch continues.

const foundryRoleGamemaster = 4

const gmRoleReadTimeout = 5 * time.Second

// notGamemasterHint goes into the timeout error when the page gave no role.
const notGamemasterHint = "If the Foundry user is not a Gamemaster (role 4), the module does not connect"

// foundryUserRole is the answer of the page. Known is false when game.user is
// not ready.
type foundryUserRole struct {
	Known bool   `json:"known"`
	Role  int    `json:"role"`
	Name  string `json:"name"`
}

const readUserRoleJS = `
	(function() {
		try {
			const u = (typeof game !== 'undefined' && game) ? game.user : null;
			if (!u || typeof u.role !== 'number') return { known: false, role: 0, name: '' };
			return { known: true, role: u.role, name: String(u.name || '') };
		} catch (e) { return { known: false, role: 0, name: '' }; }
	})()
`

// readFoundryUserRole asks the page one time and does not wait for game.user.
func readFoundryUserRole(tabCtx context.Context) foundryUserRole {
	ctx, cancel := context.WithTimeout(tabCtx, gmRoleReadTimeout)
	defer cancel()
	var got foundryUserRole
	if err := chromedp.Run(ctx, chromedp.Evaluate(readUserRoleJS, &got)); err != nil {
		return foundryUserRole{}
	}
	return got
}

// gamemasterRoleError returns an error only when the page gave a role that is
// not the Gamemaster role. fallbackName is the login name of the session.
func gamemasterRoleError(got foundryUserRole, fallbackName string) error {
	if !got.Known || got.Role == foundryRoleGamemaster {
		return nil
	}
	name := got.Name
	if name == "" {
		name = fallbackName
	}
	return fmt.Errorf(
		"the Foundry user %q is not a Gamemaster (role %d). A headless session needs a Gamemaster user (role %d). "+
			"An Assistant Gamemaster is not sufficient",
		name, got.Role, foundryRoleGamemaster,
	)
}

// clientTimeoutError is the result of a launch whose client did not connect.
// timeoutText is the error text for a user that is a Gamemaster.
func clientTimeoutError(got foundryUserRole, fallbackName, timeoutText string) error {
	if err := gamemasterRoleError(got, fallbackName); err != nil {
		return err
	}
	if got.Known {
		return errors.New(timeoutText)
	}
	return fmt.Errorf("%s. %s", timeoutText, notGamemasterHint)
}
