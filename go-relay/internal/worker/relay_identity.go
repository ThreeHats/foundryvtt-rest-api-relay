package worker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/chromedp/chromedp"
	"github.com/rs/zerolog/log"
)

// Fast-fail check for a world paired to a different relay. The seeded launch
// injects only the client-scoped token; the world-scoped relay URL decides where
// the module connects, so a world paired elsewhere silently burns the full
// 5-minute poll timeout. After canvas load this probes the world's stored relay
// URL at /api/health and compares the per-process bootId reported there.
//
// Deliberately conservative: no setting, an unreachable probe, a malformed
// reply, or a Fly sibling answering all fall through to the normal poll.

const relayIdentityProbeTimeout = 5 * time.Second

// readPairedRelayURL prefers pairedRelayUrl (set on first successful connect)
// over the configured wsRelayUrl, and returns "" when neither exists.
func readPairedRelayURL(tabCtx context.Context) string {
	var pairedURL string
	err := chromedp.Run(tabCtx, chromedp.Evaluate(`
		(function() {
			try {
				return game?.settings?.get('foundry-rest-api', 'pairedRelayUrl')
					|| game?.settings?.get('foundry-rest-api', 'wsRelayUrl')
					|| '';
			} catch (e) { return ''; }
		})()
	`, &pairedURL))
	if err != nil {
		log.Warn().Err(err).Msg("Could not read the paired relay URL from the world settings. Skipping the identity check")
		return ""
	}
	return strings.TrimSpace(pairedURL)
}

// probeRelayBootID reads the bootId from <pairedURL host>/api/health, using the
// scheme and host only. An error means inconclusive, never a mismatch.
//
// Any GM can point a world at any host, so this URL takes the same SSRF path as
// every user-influenced URL: guard first, then a client that re-checks each
// redirect hop and pins DNS. Without both, a host could pass the guard and then
// 302 (or re-resolve) to 169.254.169.254 or an internal service.
func probeRelayBootID(pairedURL string, timeout time.Duration, allowlist urlguard.Allowlist) (string, error) {
	u, err := url.Parse(pairedURL)
	if err != nil {
		return "", fmt.Errorf("cannot parse the paired relay URL: %w", err)
	}
	if u.Host == "" {
		return "", fmt.Errorf("the paired relay URL %q has no host", pairedURL)
	}
	scheme := "http"
	if u.Scheme == "wss" || u.Scheme == "https" {
		scheme = "https"
	}
	healthURL := fmt.Sprintf("%s://%s/api/health", scheme, u.Host)

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	if err := urlguard.Validate(ctx, healthURL, allowlist); err != nil {
		return "", fmt.Errorf("the relay refused the health URL of the paired relay: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := urlguard.NewSafeHTTPClient(allowlist, timeout).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the health check of the paired relay gave HTTP %d", resp.StatusCode)
	}
	var body struct {
		BootID string `json:"bootId"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body); err != nil {
		return "", fmt.Errorf("cannot read the health response of the paired relay: %w", err)
	}
	if body.BootID == "" {
		return "", errors.New("the health response of the paired relay has no bootId. The paired relay can be an old version")
	}
	return body.BootID, nil
}

// verifyWorldPairedRelay errors only when the world is provably paired to
// another relay; anything inconclusive returns nil and lets the poll proceed.
func (m *HeadlessManager) verifyWorldPairedRelay(tabCtx context.Context) error {
	if m.bootID == "" {
		return nil
	}
	// On Fly, or on replicas that share Redis, the balancer can send the probe
	// to a sibling. Its bootId then looks like a mismatch.
	if m.flyAllocID != "" && m.flyAllocID != "local" {
		return nil
	}
	if m.redis.IsConnected() {
		return nil
	}

	pairedURL := readPairedRelayURL(tabCtx)
	if pairedURL == "" {
		return nil
	}

	remoteBootID, err := probeRelayBootID(pairedURL, relayIdentityProbeTimeout, m.urlAllowlist)
	if err != nil {
		log.Warn().Err(err).Str("pairedRelayUrl", pairedURL).
			Msg("Paired-relay identity probe inconclusive; continuing with normal connect poll")
		return nil
	}
	if remoteBootID != m.bootID {
		return fmt.Errorf(
			"the world is paired to a different relay (%s). The module connects to that relay, not to this relay. "+
				"Set the REST API relay URL of the world to this relay, or pair the world with this relay again. Then try again",
			pairedURL,
		)
	}
	log.Debug().Str("pairedRelayUrl", pairedURL).Msg("The paired relay of the world is this relay")
	return nil
}
