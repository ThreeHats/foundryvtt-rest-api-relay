package worker

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/alerts"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/database"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/service"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/urlguard"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
	cdp "github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/fetch"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

const (
	pendingSessionTimeout   = 5 * time.Minute
	clientPollInterval      = 500 * time.Millisecond
	clientPollTimeout       = 5 * time.Minute
	autoStartPollTimeout    = 60 * time.Second // tighter poll for auto-start path
	autoStartCooldownOnFail = 2 * time.Minute  // backoff after a failed auto-start
	browserNavigateTimeout  = 180 * time.Second
	gameLoadTimeout         = 30 * time.Second

	// One Redis sorted set for each account, which counts that account's
	// sessions across every relay instance. The score is the time of the last
	// sign of life. MAX_HEADLESS_SESSIONS is a per-account number, thus one
	// set for the whole deployment would let the first account fill it and
	// refuse every other tenant.
	globalSessionsKeyPrefix = "headless:global_sessions:"

	// The deployment-wide set. It counts every account together, and only
	// MAX_HEADLESS_SESSIONS_FLEET limits it. No variable means no such limit.
	fleetSessionsKey = "headless:fleet_sessions"

	globalSessionsTTL = 3 * time.Hour

	// A member older than this belongs to an instance that stopped without
	// releasing it. Every live session gets a new score each cleanup pass,
	// thus only an abandoned member ages out.
	globalSessionMaxAge = 30 * time.Minute
)

// reserveGlobalSlotScript drops abandoned members, then adds one only while the
// set is below the cap. Count-then-add is two round trips, thus concurrent
// instances all read the same count and all pass. Redis runs this as one step.
//
// ARGV: 1 member, 2 cap, 3 key TTL in seconds, 4 oldest acceptable score,
// 5 the score to give the new member.
const reserveGlobalSlotScript = `
redis.call('ZREMRANGEBYSCORE', KEYS[1], '-inf', ARGV[4])
if tonumber(ARGV[2]) > 0 and redis.call('ZCARD', KEYS[1]) >= tonumber(ARGV[2]) then
	return 0
end
redis.call('ZADD', KEYS[1], ARGV[5], ARGV[1])
redis.call('EXPIRE', KEYS[1], ARGV[3])
return 1
`

// webGLSpoof is injected before Foundry loads. It rewrites the renderer strings
// Foundry inspects for its hardware-acceleration check, gl.RENDERER (0x1F01),
// gl.VENDOR (0x1F00) and the WEBGL_debug_renderer_info unmasked values (0x9246 /
// 0x9245), and returns a stub context where the container has no WebGL at all,
// so PIXI.js does not crash before the login form renders.
const webGLSpoof = `
	(function() {
		const origGetContext = HTMLCanvasElement.prototype.getContext;
		HTMLCanvasElement.prototype.getContext = function(type, attrs) {
			var ctx = origGetContext.call(this, type, attrs);
			if (type === 'webgl' || type === 'webgl2') {
				if (!ctx) {
					ctx = {
						canvas: this,
						drawingBufferWidth: this.width || 1280,
						drawingBufferHeight: this.height || 720,
						getParameter: function(p) {
							switch (p) {
								case 0x9246: return 'ANGLE (Intel, Intel(R) UHD Graphics 620 Direct3D11 vs_5_0 ps_5_0, D3D11-27.20.100.8681)';
								case 0x9245: return 'Google Inc. (Intel)';
								case 0x1F01: return 'ANGLE (Intel, Intel(R) UHD Graphics 620)';
								case 0x1F00: return 'Intel';
								case 0x8B8C: return 16; // MAX_VERTEX_ATTRIBS
								case 0x8869: return 16; // MAX_VERTEX_UNIFORM_VECTORS
								case 0x8872: return 16; // MAX_TEXTURE_IMAGE_UNITS
								case 0x8B8D: return 16; // MAX_FRAGMENT_UNIFORM_VECTORS
							}
							return null;
						},
						getExtension: function() { return null; },
						getShaderPrecisionFormat: function() { return { rangeMin: 127, rangeMax: 127, precision: 23 }; },
						getSupportedExtensions: function() { return []; },
						createShader: function() { return {}; },
						shaderSource: function() {}, compileShader: function() {},
						getShaderParameter: function() { return true; },
						getShaderInfoLog: function() { return ''; },
						createProgram: function() { return {}; },
						attachShader: function() {}, linkProgram: function() {},
						getProgramParameter: function() { return true; },
						getProgramInfoLog: function() { return ''; },
						useProgram: function() {},
						getAttribLocation: function() { return 0; },
						getUniformLocation: function() { return {}; },
						uniform1f: function() {}, uniform2f: function() {}, uniform3f: function() {}, uniform4f: function() {},
						uniform1i: function() {}, uniform2i: function() {}, uniform3i: function() {}, uniform4i: function() {},
						uniformMatrix2fv: function() {}, uniformMatrix3fv: function() {}, uniformMatrix4fv: function() {},
						bindBuffer: function() {}, bufferData: function() {}, bufferSubData: function() {},
						enableVertexAttribArray: function() {}, disableVertexAttribArray: function() {},
						vertexAttribPointer: function() {},
						drawArrays: function() {}, drawElements: function() {},
						enable: function() {}, disable: function() {}, blendFunc: function() {},
						clearColor: function() {}, clear: function() {},
						viewport: function() {}, scissor: function() {},
						createTexture: function() { return {}; }, deleteTexture: function() {},
						bindTexture: function() {}, texImage2D: function() {},
						texParameteri: function() {}, pixelStorei: function() {},
						createFramebuffer: function() { return {}; }, bindFramebuffer: function() {},
						framebufferTexture2D: function() {},
						checkFramebufferStatus: function() { return 0x8CD5; }, // FRAMEBUFFER_COMPLETE
						readPixels: function() {}, getError: function() { return 0; },
						activeTexture: function() {}, generateMipmap: function() {},
						createBuffer: function() { return {}; }, deleteBuffer: function() {},
						createRenderbuffer: function() { return {}; }, bindRenderbuffer: function() {},
						renderbufferStorage: function() {}, framebufferRenderbuffer: function() {},
						deleteFramebuffer: function() {}, deleteRenderbuffer: function() {},
						deleteShader: function() {}, deleteProgram: function() {},
						depthMask: function() {}, depthFunc: function() {}, cullFace: function() {},
						stencilFunc: function() {}, stencilOp: function() {}, colorMask: function() {},
						lineWidth: function() {}, polygonOffset: function() {},
						isContextLost: function() { return false; },
					};
					if (type === 'webgl2') {
						ctx.UNSIGNED_INT_24_8 = 0x84FA;
						ctx.READ_FRAMEBUFFER = 0x8CA8;
						ctx.DRAW_FRAMEBUFFER = 0x8CA9;
						ctx.DEPTH_COMPONENT24 = 0x81A6;
						ctx.DEPTH_STENCIL = 0x84F9;
						ctx.blitFramebuffer = function() {};
						ctx.renderbufferStorageMultisample = function() {};
						ctx.bindVertexArray = function() {};
						ctx.createVertexArray = function() { return {}; };
						ctx.deleteVertexArray = function() {};
					}
				} else {
					const origGetParam = ctx.getParameter.bind(ctx);
					ctx.getParameter = function(param) {
						switch (param) {
							case 0x9246: return 'ANGLE (Intel, Intel(R) UHD Graphics 620 Direct3D11 vs_5_0 ps_5_0, D3D11-27.20.100.8681)'; // UNMASKED_RENDERER_WEBGL
							case 0x9245: return 'Google Inc. (Intel)';                          // UNMASKED_VENDOR_WEBGL
							case 0x1F01: return 'ANGLE (Intel, Intel(R) UHD Graphics 620)';    // RENDERER
							case 0x1F00: return 'Intel';                                        // VENDOR
						}
						return origGetParam(param);
					};
				}
			}
			return ctx;
		};
	})();
`

type HeadlessSession struct {
	SessionID     string
	ClientID      string
	APIKey        string
	FoundryURL    string
	Username      string
	WorldName     string
	ContextCancel context.CancelFunc // Cancels the browser context (tab), not the whole browser
	StartedAt     time.Time
	LastActivity  time.Time
}

type PendingHeadless struct {
	SessionID        string
	ExpectedClientID string
	APIKey           string
	ContextCancel    context.CancelFunc
	StartTime        time.Time
}

// sessionReservation holds a session slot from the cap check until the launch
// reaches m.pending. Without it the count check and the browser start are two
// steps, thus concurrent launches all read the same pre-launch count and all
// pass.
type sessionReservation struct {
	APIKey    string
	StartedAt time.Time
}

type SessionInfo struct {
	SessionID    string `json:"sessionId"`
	ClientID     string `json:"clientId"`
	FoundryURL   string `json:"foundryUrl"`
	Username     string `json:"username"`
	WorldName    string `json:"worldName,omitempty"`
	StartedAt    int64  `json:"startedAt"`
	LastActivity int64  `json:"lastActivity"`
}

// Chrome 146 refuses CreateTarget with an extra field (forTab, hidden) once
// browserContextId is set, so send only the essentials.
type minCreateTarget struct {
	URL string               `json:"url"`
	BCI cdp.BrowserContextID `json:"browserContextId,omitempty"`
}

func (p *minCreateTarget) Do(ctx context.Context) (target.ID, error) {
	var res struct {
		TargetID target.ID `json:"targetId"`
	}
	err := cdp.Execute(ctx, "Target.createTarget", p, &res)
	return res.TargetID, err
}

// HeadlessDeps is wired after construction: importing database at the
// constructor level would make an import cycle.
type HeadlessDeps struct {
	DB  *database.DB
	Cfg *config.Config
}

type HeadlessManager struct {
	mu              sync.RWMutex
	sessions        map[string]*HeadlessSession    // sessionID -> session
	pending         map[string]*PendingHeadless    // sessionID -> pending
	reservations    map[string]*sessionReservation // sessionID -> slot held during launch
	holds           map[string]int                 // clientID -> open uploads and streams. Under mu
	clientManager   *ws.ClientManager
	redis           *config.RedisClient
	maxSessions     int // per account, local and fleet-wide, unless the user has its own cap
	fleetSessions   int // total for the deployment, 0 = no such limit
	inactiveTimeout time.Duration
	chromePath      string
	resolvedChrome  string
	dataDir         string             // absolute path to the data directory (for browser logs)
	userDataDir     string             // persistent Chrome profile dir (V8 bytecode + HTTP cache)
	jsHeapMB        int                // max V8 old-space heap in MB
	windowWidth     int                // viewport width
	windowHeight    int                // viewport height
	enableSHM       bool               // allow Chrome to use /dev/shm
	renderMode      string             // configured render mode (auto|gpu|xvfb|swiftshader)
	renderOnDemand  bool               // render scenes explicitly for the technical GM
	bootID          string             // the per-process identity of this relay (cfg.BootID)
	flyAllocID      string             // multi-instance marker: skip self-identity probe on Fly
	urlAllowlist    urlguard.Allowlist // SSRF allowlist for user-influenced URLs (cfg.FoundryURLAllowlist)

	headlessDeps *HeadlessDeps

	// browserMu guards the five fields below. A launch, the warm-up at boot and
	// Shutdown can all reach them at one time.
	browserMu     sync.Mutex
	browserCtx    context.Context
	browserCancel context.CancelFunc
	allocCancel   context.CancelFunc
	browserReady  bool
	xvfbCmd       *exec.Cmd
	// startBrowser replaces startBrowserWithMode in a test. nil in production.
	startBrowser func(mode string) error
	// lifeCtx is the parent of each Chrome that the manager starts. Shutdown
	// cancels it, which also ends a start that is in progress. nil in a test
	// that builds the manager by hand.
	lifeCtx    context.Context
	lifeCancel context.CancelFunc

	launchQueues   map[launchKey]*launchQueue
	launchQueuesMu sync.Mutex

	// sessionID -> the account that holds the fleet-wide slot. The release and
	// refresh paths know the ID only, and the account names the Redis set.
	// Keep Redis calls outside both this lock and the session mutex.
	globalSlots   map[string]string
	globalSlotsMu sync.Mutex

	failureCooldowns   map[launchKey]autoStartCooldown
	failureCooldownsMu sync.Mutex
}

// launchKey names one auto-start. A client ID is not a secret and is not
// unique to one account. With the account in the key, a caller can join only a
// launch of its own account, and a failure of one account sets no cooldown
// for a different account.
type launchKey struct {
	userID   int64
	clientID string
}

type autoStartCooldown struct {
	Until  time.Time
	Reason string // original failure message, surfaced in subsequent "on cooldown" errors
}

func (m *HeadlessManager) SetDeps(deps *HeadlessDeps) {
	m.headlessDeps = deps
}

type launchQueue struct {
	done     chan string // closed when the launch resolves (success or failure)
	errVal   error       // the code sets it before it closes done on a failure. Every waiter can read it after <-done
	clientID string      // the code sets it before it closes done on a success
}

// validateBeforeNavigate is the last-line SSRF check before chromedp.Navigate.
// Stored legacy-credential URLs predate the request-time guard and would
// otherwise reach Chrome unchecked.
func (m *HeadlessManager) validateBeforeNavigate(ctx context.Context, foundryURL string) error {
	if err := urlguard.Validate(ctx, foundryURL, m.urlAllowlist); err != nil {
		return fmt.Errorf("foundry URL rejected: %w", err)
	}
	return nil
}

// tabNavGuard applies the SSRF policy inside Chrome. validateBeforeNavigate
// sees the entry URL only: the browser follows redirects and resolves DNS on
// its own, thus a Go-side check cannot see either one. The guard has two parts.
//
//   - The CDP Fetch domain pauses every document request, redirect hops
//     included. Each URL goes through urlguard before Chrome may continue, and
//     a denied hop gets Fetch.failRequest.
//   - The CDP Network domain reports the remote address of each response. A URL
//     check cannot see a DNS rebind, because the name resolves twice: once in
//     the relay, then again in Chrome. The address check sees it. The response
//     is already in the renderer at that point, thus the guard cancels the tab.
//
// Only a host that Chrome loaded as a document gets the full address check.
// Every other host the page reaches (the relay itself, a font CDN, a module
// manifest) stays out of it, because a rebind that reads a response must first own the
// document origin. The always-blocked check (urlguard.AlwaysBlocked) applies
// to every response.
type tabNavGuard struct {
	allowlist urlguard.Allowlist
	cancelTab context.CancelFunc

	mu sync.Mutex
	// host -> whether its responses get the address check. A host the
	// allowlist blessed resolves to an address the policy denies, thus an
	// address check on it would tear down a deliberate self-hosted setup.
	guardedHosts map[string]bool
	violation    string
}

func newTabNavGuard(allowlist urlguard.Allowlist, cancelTab context.CancelFunc) *tabNavGuard {
	return &tabNavGuard{
		allowlist:    allowlist,
		cancelTab:    cancelTab,
		guardedHosts: make(map[string]bool),
	}
}

// Violation reports the first denial, or "" when there was none.
func (g *tabNavGuard) Violation() string {
	if g == nil {
		return ""
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.violation
}

func (g *tabNavGuard) record(msg string) {
	g.mu.Lock()
	if g.violation == "" {
		g.violation = msg
	}
	g.mu.Unlock()
}

// markDocumentHost decides once per host whether its responses get the address
// check. urlguard.Validate admits a host in one of two ways: the allowlist
// names it, or every address it resolved to passed the policy. Only the first
// needs the exemption, because an allowlisted name is the documented way to
// point the relay at loopback. Everything else gets the check.
//
// The decision takes no lookup of its own. A second lookup answers to whoever
// owns the record, thus it cannot say why Validate passed, and a resolver
// failure would turn the check off.
func (g *tabNavGuard) markDocumentHost(host string) {
	if host == "" {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, known := g.guardedHosts[host]; known {
		return
	}
	g.guardedHosts[host] = !g.allowlist.PermitsHost(host)
}

// checkResponseAddress tears the tab down when a guarded host answered from an
// address the policy denies. That is a DNS rebind: the name passed the URL
// check, then Chrome resolved it to somewhere else. A response from an
// always-blocked address tears the tab down for every host, the exempt ones
// and those that never loaded a document included.
func (g *tabNavGuard) checkResponseAddress(rawURL, remoteIP string) {
	if remoteIP == "" || rawURL == "" {
		return
	}
	host := hostOfURL(rawURL)
	if host == "" {
		return
	}
	ip, err := netip.ParseAddr(strings.Trim(remoteIP, "[]"))
	if err != nil {
		return
	}
	if urlguard.AlwaysBlocked(ip) {
		g.block(host, ip, urlguard.CheckIP(ip, g.allowlist))
		return
	}

	g.mu.Lock()
	enforce, known := g.guardedHosts[host]
	g.mu.Unlock()
	if !known || !enforce {
		return
	}
	if err := urlguard.CheckIP(ip, g.allowlist); err != nil {
		g.block(host, ip, fmt.Errorf("%w (DNS rebinding)", err))
	}
}

func (g *tabNavGuard) block(host string, ip netip.Addr, err error) {
	msg := fmt.Sprintf("host %s answered from %s: %v", host, ip, err)
	g.record(msg)
	log.Warn().Str("host", host).Str("remoteIp", ip.String()).
		Msg("Headless tab cancelled: a host answered from a blocked address")
	// In a goroutine: this runs on the CDP event loop, and the cancel
	// sends a CDP command of its own.
	go g.cancelTab()
}

func hostOfURL(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// installNavGuard arms the guard on one isolated tab. chromedp already enables
// the Network domain on every target, thus the address listener adds no
// protocol traffic. Only Fetch is new, and its pattern pauses document
// requests only, thus page assets keep their normal path.
func (m *HeadlessManager) installNavGuard(tabCtx context.Context, cancelTab context.CancelFunc) (*tabNavGuard, error) {
	g := newTabNavGuard(m.urlAllowlist, cancelTab)

	chromedp.ListenTarget(tabCtx, func(ev any) {
		switch e := ev.(type) {
		case *fetch.EventRequestPaused:
			// A CDP command inside the listener deadlocks the event loop.
			go g.handlePausedRequest(tabCtx, e)
		case *network.EventResponseReceived:
			if e.Response != nil {
				g.checkResponseAddress(e.Response.URL, e.Response.RemoteIPAddress)
			}
		case *network.EventRequestWillBeSent:
			if e.RedirectResponse != nil {
				g.checkResponseAddress(e.RedirectResponse.URL, e.RedirectResponse.RemoteIPAddress)
			}
		}
	})

	err := chromedp.Run(tabCtx, fetch.Enable().WithPatterns([]*fetch.RequestPattern{{
		URLPattern:   "*",
		ResourceType: network.ResourceTypeDocument,
		RequestStage: fetch.RequestStageRequest,
	}}))
	if err != nil {
		return nil, fmt.Errorf("enable navigation guard: %w", err)
	}
	return g, nil
}

// handlePausedRequest validates one paused document request and then continues
// or fails it. Every paused request must get one of the two, or the navigation
// hangs until the navigate timeout.
func (g *tabNavGuard) handlePausedRequest(tabCtx context.Context, ev *fetch.EventRequestPaused) {
	// This goroutine is detached, thus a panic here would end the process.
	defer func() {
		if p := recover(); p != nil {
			log.Error().Interface("panic", p).Msg("Headless navigation guard panicked")
		}
	}()

	c := chromedp.FromContext(tabCtx)
	if c == nil || c.Target == nil {
		return
	}
	execCtx := cdp.WithExecutor(tabCtx, c.Target)

	rawURL := ""
	if ev.Request != nil {
		rawURL = ev.Request.URL
	}

	// about:, data: and blob: documents reach no host, thus the SSRF policy
	// has nothing to say about them. Refusing them would break a page that
	// builds a frame from its own bytes.
	if u, parseErr := url.Parse(rawURL); parseErr == nil {
		scheme := strings.ToLower(u.Scheme)
		if scheme != "http" && scheme != "https" {
			if err := fetch.ContinueRequest(ev.RequestID).Do(execCtx); err != nil {
				log.Debug().Err(err).Str("url", rawURL).Msg("Fetch.continueRequest did not apply")
			}
			return
		}
	}

	if err := urlguard.Validate(tabCtx, rawURL, g.allowlist); err != nil {
		msg := fmt.Sprintf("navigation to %s blocked: %v", rawURL, err)
		g.record(msg)
		log.Warn().Str("url", rawURL).Err(err).Msg("Headless navigation blocked by the SSRF policy")
		if failErr := fetch.FailRequest(ev.RequestID, network.ErrorReasonAccessDenied).Do(execCtx); failErr != nil {
			log.Debug().Err(failErr).Msg("Fetch.failRequest did not apply")
		}
		return
	}

	g.markDocumentHost(hostOfURL(rawURL))

	if err := fetch.ContinueRequest(ev.RequestID).Do(execCtx); err != nil {
		log.Debug().Err(err).Str("url", rawURL).Msg("Fetch.continueRequest did not apply")
	}
}

// effectiveMaxSessions gives the headless session cap of one account. The
// per-user value from the admin panel wins over MAX_HEADLESS_SESSIONS. 0 or
// less means no limit.
func effectiveMaxSessions(override sql.NullInt64, configured int) int {
	if override.Valid {
		return int(override.Int64)
	}
	return configured
}

// maxSessionsFor reads the per-user override of the account. A missing DB, an
// unknown account or a failed read gives the configured cap.
func (m *HeadlessManager) maxSessionsFor(account string) int {
	if m.headlessDeps == nil || m.headlessDeps.DB == nil || account == "" {
		return m.maxSessions
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	user, err := m.headlessDeps.DB.UserStore().FindByAPIKeyHash(ctx, account)
	if err != nil {
		log.Warn().Err(err).Msg("Could not read the per-user headless session limit. The configured limit applies")
		return m.maxSessions
	}
	if user == nil {
		return m.maxSessions
	}
	return effectiveMaxSessions(user.MaxHeadlessSessions, m.maxSessions)
}

// effectiveFleetSessions reads MAX_HEADLESS_SESSIONS_FLEET: the number of
// headless sessions the whole deployment may run at one time, every account
// together. Absent, 0 or malformed means no such limit, and
// MAX_HEADLESS_SESSIONS then applies to each account only. It needs Redis,
// because one instance cannot count the sessions of another.
func effectiveFleetSessions() int {
	raw := strings.TrimSpace(os.Getenv("MAX_HEADLESS_SESSIONS_FLEET"))
	if raw == "" {
		return 0
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 0 {
		log.Warn().Str("value", raw).Msg("MAX_HEADLESS_SESSIONS_FLEET is not a number. No deployment-wide limit applies")
		return 0
	}
	if n > 0 {
		log.Info().Int("maxHeadlessSessionsFleet", n).Msg("A deployment-wide headless session limit applies")
	}
	return n
}

func NewHeadlessManager(clientManager *ws.ClientManager, redis *config.RedisClient, cfg *config.Config) *HeadlessManager {
	userDataDir := cfg.ChromeUserDataDir
	if userDataDir == "" {
		userDataDir = filepath.Join(cfg.DataDir, "chrome-profile")
	}
	var inactiveTimeout time.Duration
	if cfg.HeadlessInactiveTimeoutSecs > 0 {
		inactiveTimeout = time.Duration(cfg.HeadlessInactiveTimeoutSecs) * time.Second
	}
	if cfg.MaxHeadlessSessions <= 0 {
		log.Warn().Msg("MAX_HEADLESS_SESSIONS=0: headless sessions have no limit")
	}
	lifeCtx, lifeCancel := context.WithCancel(context.Background())
	return &HeadlessManager{
		sessions:         make(map[string]*HeadlessSession),
		pending:          make(map[string]*PendingHeadless),
		reservations:     make(map[string]*sessionReservation),
		holds:            make(map[string]int),
		clientManager:    clientManager,
		redis:            redis,
		maxSessions:      cfg.MaxHeadlessSessions,
		fleetSessions:    effectiveFleetSessions(),
		inactiveTimeout:  inactiveTimeout,
		chromePath:       cfg.ChromePath,
		dataDir:          cfg.DataDir,
		userDataDir:      userDataDir,
		jsHeapMB:         cfg.ChromeJSHeapMB,
		windowWidth:      cfg.ChromeWindowWidth,
		windowHeight:     cfg.ChromeWindowHeight,
		enableSHM:        cfg.ChromeEnableSHM,
		renderMode:       cfg.ChromeGPUMode,
		renderOnDemand:   cfg.HeadlessRenderMode == "ondemand",
		bootID:           cfg.BootID,
		flyAllocID:       cfg.FlyAllocID,
		urlAllowlist:     cfg.FoundryURLAllowlist,
		launchQueues:     make(map[launchKey]*launchQueue),
		failureCooldowns: make(map[launchKey]autoStartCooldown),
		globalSlots:      make(map[string]string),
		lifeCtx:          lifeCtx,
		lifeCancel:       lifeCancel,
	}
}

// IsLaunching tells if this account has a launch in flight for clientID.
func (m *HeadlessManager) IsLaunching(userID int64, clientID string) bool {
	m.launchQueuesMu.Lock()
	defer m.launchQueuesMu.Unlock()
	_, exists := m.launchQueues[launchKey{userID, clientID}]
	return exists
}

// tryRegisterLaunch claims the launch slot of this account for clientID. On
// (false, q) a launch of the same account is already in flight and the caller
// must wait on q.done.
func (m *HeadlessManager) tryRegisterLaunch(userID int64, clientID string) (bool, *launchQueue) {
	key := launchKey{userID, clientID}
	m.launchQueuesMu.Lock()
	defer m.launchQueuesMu.Unlock()
	if q, exists := m.launchQueues[key]; exists {
		return false, q
	}
	q := &launchQueue{
		done: make(chan string, 1),
	}
	m.launchQueues[key] = q
	return true, nil
}

func (m *HeadlessManager) CompleteLaunch(userID int64, clientID string, resultClientID string) {
	key := launchKey{userID, clientID}
	m.launchQueuesMu.Lock()
	q, exists := m.launchQueues[key]
	if exists {
		q.clientID = resultClientID
		close(q.done) // unblock all waiters
		delete(m.launchQueues, key)
	}
	m.launchQueuesMu.Unlock()
}

func (m *HeadlessManager) FailLaunch(userID int64, clientID string, err error) {
	key := launchKey{userID, clientID}
	m.launchQueuesMu.Lock()
	q, exists := m.launchQueues[key]
	if exists {
		q.errVal = err // set before close so every waiter sees it
		close(q.done)
		delete(m.launchQueues, key)
	}
	m.launchQueuesMu.Unlock()
}

// WaitForLaunch blocks until the in-flight launch of this account completes,
// up to the timeout.
func (m *HeadlessManager) WaitForLaunch(userID int64, clientID string, timeout time.Duration) (string, error) {
	m.launchQueuesMu.Lock()
	q, exists := m.launchQueues[launchKey{userID, clientID}]
	m.launchQueuesMu.Unlock()

	if !exists {
		return "", fmt.Errorf("no pending launch for client %s", clientID)
	}

	select {
	case <-q.done:
		if q.clientID != "" {
			return q.clientID, nil
		}
		if q.errVal != nil {
			return "", q.errVal
		}
		return "", fmt.Errorf("launch failed for client %s", clientID)
	case <-time.After(timeout):
		return "", fmt.Errorf("timed out waiting for headless session (client %s)", clientID)
	}
}

func (m *HeadlessManager) getChromePath() string {
	if m.resolvedChrome != "" {
		return m.resolvedChrome
	}
	p := m.chromePath
	if p == "" {
		p = findChromeBinary()
	}
	m.resolvedChrome = p
	return p
}

// startXvfb gives Chrome a non-headless display, but renders through Mesa
// software (llvmpipe/softpipe): it does NOT reach the real GPU.
func startXvfb(width, height int) (string, *exec.Cmd, error) {
	for display := 99; display < 120; display++ {
		displayStr := fmt.Sprintf(":%d", display)
		if _, err := os.Stat(fmt.Sprintf("/tmp/.X11-unix/X%d", display)); err == nil {
			continue // already in use
		}
		screenArg := fmt.Sprintf("%dx%dx24", width, height) // 24-bit required for OpenGL/GLX contexts
		cmd := exec.Command("Xvfb", displayStr, "-screen", "0", screenArg, "-ac", "-nolisten", "tcp", "-dpi", "96")
		if err := cmd.Start(); err != nil {
			continue
		}
		socketPath := fmt.Sprintf("/tmp/.X11-unix/X%d", display)
		started := false
		for range 10 {
			if _, err := os.Stat(socketPath); err == nil {
				started = true
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !started {
			cmd.Process.Kill()
			continue
		}
		log.Info().Str("display", displayStr).Msg("Xvfb virtual display started")
		return displayStr, cmd, nil
	}
	return "", nil, fmt.Errorf("could not find available display for Xvfb")
}

// findNvidiaVulkanICD returns NVIDIA's Vulkan ICD JSON path, or "". Set as
// VK_ICD_FILENAMES it pins the loader to the GPU, hiding Mesa software devices.
func findNvidiaVulkanICD() string {
	for _, p := range []string{
		"/etc/vulkan/icd.d/nvidia_icd.json",
		"/usr/share/vulkan/icd.d/nvidia_icd.json",
	} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func hasDRIAccess() bool {
	matches, _ := filepath.Glob("/dev/dri/renderD*")
	for _, path := range matches {
		if f, err := os.Open(path); err == nil {
			f.Close()
			return true
		}
	}
	return false
}

// hasNvidiaAccess: /dev/nvidiactl exists only once nvidia-container-toolkit has
// granted this container GPU access.
func hasNvidiaAccess() bool {
	_, err := os.Stat("/dev/nvidiactl")
	return err == nil
}

// resolveRenderMode picks nvidia, then gpu, then xvfb, then swiftshader.
// NVIDIA must be tried before DRI: a modern NVIDIA driver also creates
// /dev/dri/renderD* nodes, which Mesa cannot drive, so a DRI-first check would
// select gpu mode, fail, and fall back to SwiftShader.
func resolveRenderMode(configured string) string {
	if configured != "" && configured != "auto" {
		return configured
	}
	if goruntime.GOOS == "linux" && hasNvidiaAccess() {
		return "nvidia"
	}
	if goruntime.GOOS == "linux" && hasDRIAccess() {
		return "gpu"
	}
	if _, err := exec.LookPath("Xvfb"); err == nil {
		return "xvfb"
	}
	return "swiftshader"
}

// ensureBrowser gives the context of the shared browser, and starts the
// browser when there is none. chromedp cancels the browser context when Chrome
// exits or the connection to it drops. A cancelled context can make no tab,
// thus the relay must start a new browser then.
func (m *HeadlessManager) ensureBrowser() (context.Context, error) {
	m.browserMu.Lock()
	defer m.browserMu.Unlock()
	if m.browserReady {
		if m.browserCtx.Err() == nil {
			return m.browserCtx, nil
		}
		log.Warn().Msg("The shared Chrome browser stopped. Starting a new one")
		m.stopBrowserLocked()
	}
	if err := m.browserParent().Err(); err != nil {
		return nil, fmt.Errorf("the headless manager stopped: %w", err)
	}
	start := m.startBrowserWithMode
	if m.startBrowser != nil {
		start = m.startBrowser
	}
	mode := resolveRenderMode(m.renderMode)
	if err := start(mode); err != nil {
		// A second start after Shutdown would hold the browser lock again.
		if mode == "swiftshader" || m.browserParent().Err() != nil {
			return nil, fmt.Errorf("start browser: %w", err)
		}
		log.Warn().Err(err).Str("attempted", mode).
			Msg("Browser failed to start, falling back to SwiftShader")
		if err := start("swiftshader"); err != nil {
			return nil, err
		}
	}
	return m.browserCtx, nil
}

// browserStopWait is the longest time that Shutdown waits for the browser
// lock. A Chrome start holds the lock, and the cancel of lifeCtx ends the
// start in a short time.
var browserStopWait = 3 * time.Second

// browserParent gives the context that each Chrome start has as its parent.
func (m *HeadlessManager) browserParent() context.Context {
	if m.lifeCtx == nil {
		return context.Background()
	}
	return m.lifeCtx
}

// stopBrowserLocked releases the browser, its allocator and Xvfb. The caller
// holds browserMu.
func (m *HeadlessManager) stopBrowserLocked() {
	if m.browserReady {
		m.browserCancel()
		m.allocCancel()
		m.browserReady = false
	}
	if m.xvfbCmd != nil {
		m.xvfbCmd.Process.Kill()
		m.xvfbCmd = nil
	}
}

// WarmUpBrowser takes the 1-3s cold start off the first session request. A
// failure only warns: every non-headless request still works.
func (m *HeadlessManager) WarmUpBrowser() {
	if _, err := m.ensureBrowser(); err != nil {
		log.Warn().Err(err).Msg("Chrome pre-launch failed. A headless session will cold-start on the first request")
	} else {
		log.Info().Msg("Chrome browser pre-launched successfully")
	}
}

// disabledChromeFeatures is the value of --disable-features.
//
// BackForwardCache must stay in the list. With the cache on, Chrome keeps the
// Foundry page when the tab goes to a different document, for example to /no
// after Foundry starts again. The page is frozen, but its WebSocket to the
// relay stays open and Chrome still answers each ping. The relay then lists a
// client that answers no request.
const disabledChromeFeatures = "MediaRouter,DialMediaRouteProvider,Translate,OptimizationHints,InterestCohortAPI,BackForwardCache"

func (m *HeadlessManager) buildBaseOpts() []chromedp.ExecAllocatorOption {
	opts := []chromedp.ExecAllocatorOption{
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
		// Sandbox off: the container drops to non-root and grants no user
		// namespace. Same-origin policy stays ON. The session logs in with
		// stored credentials, thus a hostile foundryUrl must not read
		// cross-origin data.
		chromedp.NoSandbox,
		chromedp.Flag("disable-setuid-sandbox", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-background-networking", true),
		chromedp.Flag("disable-background-timer-throttling", true),
		chromedp.Flag("disable-backgrounding-occluded-windows", true),
		chromedp.Flag("disable-renderer-backgrounding", true),
		chromedp.Flag("disable-sync", true),
		chromedp.Flag("disable-breakpad", true),
		chromedp.Flag("disable-default-apps", true),
		chromedp.Flag("disable-infobars", true),
		// Chrome refuses every window the page opens. The SSRF guard enables
		// the CDP Fetch domain on one session, thus a popup gets a session of
		// its own and its requests reach no check. A headless session drives
		// one Foundry world in one page and opens no window of its own.
		chromedp.Flag("block-new-web-contents", true),
		chromedp.Flag("disable-translate", true),
		chromedp.Flag("metrics-recording-only", true),
		chromedp.Flag("mute-audio", true),
		chromedp.Flag("autoplay-policy", "no-user-gesture-required"),
		chromedp.Flag("window-size", fmt.Sprintf("%d,%d", m.windowWidth, m.windowHeight)),
		chromedp.WindowSize(m.windowWidth, m.windowHeight),
		chromedp.UserDataDir(m.userDataDir),
		chromedp.Flag("js-flags", fmt.Sprintf("--max-old-space-size=%d", m.jsHeapMB)),
		chromedp.Flag("disk-cache-size", "209715200"),
		chromedp.Flag("no-zygote", true),
		chromedp.Flag("renderer-process-limit", "4"),
		chromedp.Flag("bwsi", true),
		chromedp.Flag("disable-features", disabledChromeFeatures),
	}
	if !m.enableSHM {
		opts = append(opts, chromedp.Flag("disable-dev-shm-usage", true))
	}
	return opts
}

func (m *HeadlessManager) startBrowserWithMode(mode string) error {
	opts := m.buildBaseOpts()

	switch mode {
	case "nvidia":
		// Hardware NVIDIA: ANGLE on the system Vulkan loader (libvulkan.so.1)
		// rather than Chrome's bundled SwiftShader Vulkan, surfaceless so no X11 is
		// needed. VK_ICD_FILENAMES pins the loader to nvidia_icd.json so no Mesa
		// software device appears beside it. Needs NVIDIA_DRIVER_CAPABILITIES=graphics
		// (Dockerfile ENV) for libGLX_nvidia.so.0 to export vk_icdGetInstanceProcAddr.
		if icd := findNvidiaVulkanICD(); icd != "" {
			os.Setenv("VK_ICD_FILENAMES", icd)
		}
		opts = append(opts,
			chromedp.Headless,
			chromedp.Flag("ozone-platform", "headless"),
			chromedp.Flag("use-gl", "angle"),
			chromedp.Flag("use-angle", "vulkan"),
			chromedp.Flag("use-vulkan", "native"),
			chromedp.Flag("ignore-gpu-blocklist", true),
			chromedp.Flag("enable-gpu-rasterization", true),
			chromedp.Flag("enable-oop-rasterization", true),
			chromedp.Flag("enable-webgl", true),
			chromedp.Flag("enable-zero-copy", true),
		)
		log.Info().Str("vk_icd", os.Getenv("VK_ICD_FILENAMES")).
			Msg("NVIDIA GPU mode: ANGLE Vulkan + native Vulkan ICD (hardware NVIDIA rendering)")

	case "gpu":
		// Real GPU via Mesa/DRI with no display server: surfaceless EGL through
		// ANGLE. Stay on old headless, because --headless=new changes page-lifecycle
		// behavior that ChromeDP automation depends on.
		opts = append(opts,
			chromedp.Headless,
			chromedp.Flag("ozone-platform", "headless"),
			chromedp.Flag("use-gl", "angle"),
			chromedp.Flag("use-angle", "gl"),
			chromedp.Flag("enable-gpu-rasterization", true),
			chromedp.Flag("enable-oop-rasterization", true),
			chromedp.Flag("enable-webgl", true),
			chromedp.Flag("ignore-gpu-blocklist", true),
			chromedp.Flag("enable-zero-copy", true),
		)
		log.Info().Msg("GPU mode: Ozone headless + ANGLE GL (Mesa/DRI)")

	case "xvfb":
		display, cmd, err := startXvfb(m.windowWidth, m.windowHeight)
		if err != nil {
			return err
		}
		os.Setenv("DISPLAY", display)
		m.xvfbCmd = cmd
		opts = append(opts,
			chromedp.Flag("headless", false),
			chromedp.Flag("disable-gpu", false),
			chromedp.Flag("enable-gpu-rasterization", true),
			chromedp.Flag("enable-oop-rasterization", true),
			chromedp.Flag("enable-webgl", true),
			chromedp.Flag("ignore-gpu-blocklist", true),
		)
		log.Info().Str("display", display).Msg("Xvfb mode: Mesa software rendering")

	default: // swiftshader
		opts = append(opts,
			chromedp.Headless,
			chromedp.Flag("enable-gpu-rasterization", true),
			chromedp.Flag("enable-oop-rasterization", true),
			chromedp.Flag("use-gl", "swiftshader"),
			chromedp.Flag("use-angle", "swiftshader"),
			chromedp.Flag("enable-unsafe-swiftshader", true),
			chromedp.Flag("enable-webgl", true),
			chromedp.Flag("ignore-gpu-blocklist", true),
		)
		log.Info().Msg("SwiftShader mode: software WebGL")
	}

	chromePath := m.getChromePath()
	if chromePath != "" {
		opts = append(opts, chromedp.ExecPath(chromePath))
	}

	allocCtx, allocCancel := chromedp.NewExecAllocator(m.browserParent(), opts...)
	browserCtx, browserCancel := chromedp.NewContext(allocCtx)

	if err := chromedp.Run(browserCtx, chromedp.Navigate("about:blank")); err != nil {
		browserCancel()
		allocCancel()
		if m.xvfbCmd != nil {
			m.xvfbCmd.Process.Kill()
			m.xvfbCmd = nil
		}
		return err
	}

	m.browserCtx = browserCtx
	m.browserCancel = browserCancel
	m.allocCancel = allocCancel
	m.browserReady = true
	m.watchForOpenedWindows(browserCtx)

	log.Info().Str("chrome", chromePath).Str("mode", mode).Msg("Shared Chrome browser started")
	return nil
}

// watchForOpenedWindows closes every page the renderer opens, in any browser
// context. The block-new-web-contents flag stops these at the source; this is
// the backstop if a Chrome release drops the flag, and it names the page in
// the log. The SSRF guard arms one CDP session, thus a second page runs with
// no guard at all. A tab the relay creates has no opener, thus it stays.
func (m *HeadlessManager) watchForOpenedWindows(browserCtx context.Context) {
	chromedp.ListenBrowser(browserCtx, func(ev any) {
		e, ok := ev.(*target.EventTargetCreated)
		if !ok || e.TargetInfo == nil {
			return
		}
		if e.TargetInfo.Type != "page" || e.TargetInfo.OpenerID == "" {
			return
		}
		tid := e.TargetInfo.TargetID
		openedURL := e.TargetInfo.URL
		// A CDP command inside the listener deadlocks the event loop.
		go func() {
			c := chromedp.FromContext(browserCtx)
			if c == nil || c.Browser == nil {
				return
			}
			err := target.CloseTarget(tid).Do(cdp.WithExecutor(browserCtx, c.Browser))
			log.Warn().Err(err).Str("url", openedURL).
				Msg("A headless page opened a window. The SSRF guard does not reach it, thus the relay closed it")
		}()
	})
}

func (m *HeadlessManager) newIsolatedTab() (ctx context.Context, cancel context.CancelFunc, err error) {
	browserCtx, err := m.ensureBrowser()
	if err != nil {
		return nil, nil, err
	}

	c := chromedp.FromContext(browserCtx)
	browserExec := cdp.WithExecutor(browserCtx, c.Browser)

	bcID, err := target.CreateBrowserContext().WithDisposeOnDetach(true).Do(browserExec)
	if err != nil {
		return nil, nil, fmt.Errorf("create browser context: %w", err)
	}

	tid, err := (&minCreateTarget{URL: "about:blank", BCI: bcID}).Do(browserExec)
	if err != nil {
		target.DisposeBrowserContext(bcID).Do(browserExec)
		return nil, nil, fmt.Errorf("create target: %w", err)
	}

	tabCtx, tabCancel := chromedp.NewContext(browserCtx, chromedp.WithTargetID(tid))

	combinedCancel := func() {
		tabCancel()
		target.DisposeBrowserContext(bcID).Do(browserExec)
	}

	return tabCtx, combinedCancel, nil
}

// watchTabNavigation ends the session of a tab when the top frame of the tab
// loads a new document. The module of the session lived in the old document,
// thus the session has no module after that. Foundry sends the page to /no
// when its server starts again, and to /join when the login is gone. The
// check does not depend on Chrome to close the WebSocket of the old document.
// Before the session is live, the launch itself navigates, and the listener
// does nothing.
func (m *HeadlessManager) watchTabNavigation(tabCtx context.Context, sessionID string) {
	chromedp.ListenTarget(tabCtx, func(ev any) {
		e, ok := ev.(*page.EventFrameNavigated)
		if !ok || e.Frame == nil || e.Frame.ParentID != "" {
			return
		}
		if !m.isLiveSession(sessionID) {
			return
		}
		// EndSession closes the tab. A CDP command inside the listener
		// deadlocks the event loop.
		go m.endSessionAfterNavigation(sessionID, e.Frame.URL)
	})
}

func (m *HeadlessManager) isLiveSession(sessionID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.sessions[sessionID]
	return ok
}

// endSessionAfterNavigation ends a live session whose page left its document.
// It removes the client, thus the next request for the world starts a new
// session. It gives false, and ends nothing, when the session is not live.
func (m *HeadlessManager) endSessionAfterNavigation(sessionID, rawURL string) bool {
	m.mu.RLock()
	s, ok := m.sessions[sessionID]
	clientID := ""
	if ok {
		clientID = s.ClientID
	}
	m.mu.RUnlock()
	if !ok {
		return false
	}
	// No query in the log: it can hold data of the page.
	shown := ""
	if u, err := url.Parse(rawURL); err == nil {
		shown = u.Host + u.Path
	}
	log.Warn().Str("sessionId", sessionID).Str("clientId", clientID).Str("page", shown).
		Msg("The page of a headless session left the game. Ending the session")
	return m.EndSession(sessionID) == nil
}

// OnClientDisconnected closes the tab and talks to Redis only after it releases
// m.mu, thus a slow Chrome or a slow Redis cannot hold up a launch or
// GET /session.
func (m *HeadlessManager) OnClientDisconnected(clientID string) {
	var removed []string
	var cancels []context.CancelFunc
	m.mu.Lock()
	for id, s := range m.sessions {
		if s.ClientID == clientID {
			log.Info().Str("sessionId", id).Str("clientId", clientID).Msg("Cleaning up headless session for disconnected client")
			cancels = append(cancels, s.ContextCancel)
			delete(m.sessions, id)
			removed = append(removed, id)
		}
	}
	m.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}

	ctx := context.Background()
	for _, id := range removed {
		if m.redis.IsConnected() {
			m.redis.SafeDel(ctx, fmt.Sprintf("headless_session:%s", id))
			m.redis.SafeDel(ctx, fmt.Sprintf("headless_client:%s", clientID))
		}
		// Also with Redis down: the local entry of the slot must go, or it
		// stays for the life of the process.
		m.releaseGlobalSlot(id)
	}
}

// injectConnectionTokenSeed writes the module's connection token to
// localStorage before any page script runs, so the module's init hook finds it
// instead of reporting "not paired". Key `foundry-rest-api.connectionToken`,
// value JSON.stringify(rawToken), the Foundry v13 client-settings format
// (client/helpers/client-settings.mjs:266 and :349).
//
// Call after creating the isolated tab, before navigating.
func injectConnectionTokenSeed(tabCtx context.Context, rawToken string) error {
	if rawToken == "" {
		return nil
	}
	tokenJSON, err := json.Marshal(rawToken)
	if err != nil {
		return fmt.Errorf("marshal seed token: %w", err)
	}
	seedScript := fmt.Sprintf(`
		try {
			window.localStorage.setItem("foundry-rest-api.connectionToken", JSON.stringify(%s));
		} catch (e) {
			console.error("[REST API headless] failed to seed connection token:", e);
		}
	`, string(tokenJSON))
	return chromedp.Run(tabCtx, chromedp.ActionFunc(func(ctx context.Context) error {
		p := page.AddScriptToEvaluateOnNewDocument(seedScript)
		_, err := p.Do(ctx)
		return err
	}))
}

// LaunchSession launches a headless Foundry session. A non-empty seedToken is
// injected into localStorage before navigation, skipping the pairing flow.
func (m *HeadlessManager) LaunchSession(apiKey, foundryURL, username, password, worldName, seedToken string) (sessionID, clientID string, err error) {
	// The reservation holds the slot from the cap check to m.pending, so
	// concurrent launches cannot all pass one pre-launch count.
	reservedID, resErr := m.reserveSessionSlot(apiKey)
	if resErr != nil {
		return "", "", resErr
	}
	established := false
	var navGuard *tabNavGuard
	defer func() {
		m.releaseSessionSlot(reservedID, established)
		// The guard fails a request or cancels the tab, thus Chrome reports
		// only an aborted load. Its own reason is the useful one.
		if err != nil {
			if v := navGuard.Violation(); v != "" {
				err = fmt.Errorf("%w (SSRF guard: %s)", err, v)
			}
		}
	}()

	tabCtx, tabCancel, err := m.newIsolatedTab()
	if err != nil {
		return "", "", fmt.Errorf("create isolated tab: %w", err)
	}

	// Arm the in-browser SSRF guard before anything navigates.
	navGuard, err = m.installNavGuard(tabCtx, tabCancel)
	if err != nil {
		tabCancel()
		return "", "", err
	}
	m.watchTabNavigation(tabCtx, reservedID)

	logFile := setupBrowserConsoleCapture(tabCtx, m.dataDir, username, "", foundryURL)
	if logFile != "" {
		log.Info().Str("logFile", logFile).Msg("Browser console logging enabled")
	}

	log.Info().Str("url", foundryURL).Str("username", username).Msg("Launching headless session (new browser context)")

	if err := m.installPageScripts(tabCtx); err != nil {
		tabCancel()
		return "", "", err
	}

	if seedToken != "" {
		if err := injectConnectionTokenSeed(tabCtx, seedToken); err != nil {
			tabCancel()
			return "", "", fmt.Errorf("inject connection token seed: %w", err)
		}
		log.Info().Msg("Seeded connection token into headless browser localStorage")
	}

	chromedp.Run(tabCtx, chromedp.EmulateViewport(int64(m.windowWidth), int64(m.windowHeight)))

	// Re-check SSRF: stored legacy-credential URLs predate the request-time guard.
	navCtx, navCancel := context.WithTimeout(tabCtx, browserNavigateTimeout)
	defer navCancel()

	if err := m.validateBeforeNavigate(navCtx, foundryURL); err != nil {
		tabCancel()
		return "", "", err
	}
	if err := chromedp.Run(navCtx, chromedp.Navigate(foundryURL)); err != nil {
		tabCancel()
		return "", "", fmt.Errorf("navigate to Foundry: %w", err)
	}

	chromedp.Run(tabCtx, chromedp.Evaluate(`
		document.querySelectorAll('.notification .close, .notification a.close, #notifications .notification .close, .notification-pip, .notification .notification-close').forEach(el => el.click());
	`, nil))

	if worldName != "" {
		pageType := detectPage(tabCtx)
		if pageType == "worldList" {
			log.Info().Str("world", worldName).Msg("Selecting world")
			if err := selectWorld(tabCtx, worldName); err != nil {
				log.Warn().Err(err).Msg("World selection failed, continuing")
			}
		} else {
			log.Info().Str("pageType", pageType).Msg("Already past world selection, skipping")
		}
	}

	existingClients := make(map[string]bool)
	for _, cid := range m.clientManager.GetConnectedClients(apiKey) {
		existingClients[cid] = true
	}

	log.Info().Str("username", username).Msg("Logging in")
	_, err = loginToFoundry(tabCtx, username, password)
	if err != nil {
		tabCancel()
		return "", "", fmt.Errorf("login failed: %w", err)
	}

	log.Info().Msg("Waiting for game canvas")
	loadCtx, loadCancel := context.WithTimeout(tabCtx, gameLoadTimeout)
	defer loadCancel()

	err = waitForAnySelector(loadCtx, []string{"#ui-left", "#sidebar", "#game", ".vtt"})
	if err != nil {
		var screenshot []byte
		if screenshotErr := chromedp.Run(tabCtx, chromedp.CaptureScreenshot(&screenshot)); screenshotErr == nil && len(screenshot) > 0 {
			// The image shows a logged-in Foundry page of one account.
			debugPath := filepath.Join(m.dataDir, "headless-debug.png")
			// WriteFile sets the mode only on a new file. A file from an
			// older release can have a wider mode.
			os.Remove(debugPath)
			os.WriteFile(debugPath, screenshot, 0600)
			log.Warn().Str("screenshot", debugPath).Msg("Saved debug screenshot")
		}
		var pageURL, pageTitle string
		chromedp.Run(tabCtx, chromedp.Location(&pageURL), chromedp.Title(&pageTitle))
		log.Warn().Str("url", pageURL).Str("title", pageTitle).Msg("Browser state at timeout")

		tabCancel()
		return "", "", fmt.Errorf("game canvas did not load: %w", err)
	}

	if err := gamemasterRoleError(readFoundryUserRole(tabCtx), username); err != nil {
		tabCancel()
		return "", "", err
	}

	// A world paired to another relay connects there, so polling here would burn
	// the full 5-minute timeout. An inconclusive probe falls through to the poll.
	if err := m.verifyWorldPairedRelay(tabCtx); err != nil {
		tabCancel()
		return "", "", err
	}

	// The reserved ID becomes the session ID, thus the global Redis set counts
	// one member from the reservation through to the live session.
	sessionID = reservedID

	// No predicted client ID: the module connects with its paired fvtt_* ID.
	m.mu.Lock()
	delete(m.reservations, sessionID)
	m.pending[sessionID] = &PendingHeadless{
		SessionID:     sessionID,
		APIKey:        apiKey,
		ContextCancel: tabCancel,
		StartTime:     time.Now(),
	}
	m.mu.Unlock()

	log.Info().Str("sessionId", sessionID).Int("existingClients", len(existingClients)).Msg("Polling for client connection")

	pollCtx, pollCancel := context.WithTimeout(context.Background(), clientPollTimeout)
	defer pollCancel()

	ticker := time.NewTicker(clientPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if !m.isPending(sessionID) {
				return "", "", errLaunchEnded
			}
			// Any client on this key that was absent before the browser started.
			currentClients := m.clientManager.GetConnectedClients(apiKey)
			for _, cid := range currentClients {
				if !existingClients[cid] {
					connectedClientID := cid
					if !m.promotePending(&HeadlessSession{
						SessionID: sessionID, ClientID: connectedClientID, APIKey: apiKey,
						FoundryURL: foundryURL, Username: username, WorldName: worldName,
						ContextCancel: tabCancel, StartedAt: time.Now(), LastActivity: time.Now(),
					}) {
						return "", "", errLaunchEnded
					}
					m.registerInRedis(sessionID, connectedClientID, apiKey)
					established = true
					log.Info().Str("sessionId", sessionID).Str("clientId", connectedClientID).Msg("Headless session established")
					return sessionID, connectedClientID, nil
				}
			}
		case <-pollCtx.Done():
			m.mu.Lock()
			delete(m.pending, sessionID)
			m.mu.Unlock()
			role := readFoundryUserRole(tabCtx)
			tabCancel()
			return "", "", clientTimeoutError(role, username, fmt.Sprintf("client connection timed out after %s", clientPollTimeout))
		}
	}
}

// errLaunchEnded is the result of a launch whose pending entry is gone.
// EndSession, the cleanup of old pending launches or Shutdown removed it, and
// each of them closed the tab and gave back the slots.
var errLaunchEnded = errors.New("the headless session was ended before its Foundry client connected")

// isPending tells if the launch of sessionID still waits for its client.
func (m *HeadlessManager) isPending(sessionID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.pending[sessionID]
	return ok
}

// promotePending makes a pending launch a live session. It gives false, and
// adds no session, when the pending entry is gone. A session made then has a
// closed tab and no slot, and the client that the poll found belongs to a
// different browser: a later EndSession would disconnect that browser.
func (m *HeadlessManager) promotePending(s *HeadlessSession) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.pending[s.SessionID]; !ok {
		return false
	}
	delete(m.pending, s.SessionID)
	m.sessions[s.SessionID] = s
	return true
}

func (m *HeadlessManager) registerInRedis(sessionID, clientID, account string) {
	// The limit read uses the database, thus it runs before the lock.
	counted := m.globalSlotClient() != nil && (m.maxSessionsFor(account) > 0 || m.fleetSessions > 0)

	// The reservation normally counts this ID already. The entry is absent
	// when the launch outlived its reservation, or when Redis did not answer at
	// the reservation. A live session must count in both cases.
	//
	// The session can end between promotePending and this call. Its end
	// removes it from m.sessions under m.mu, and gives back the slot after
	// that. Thus the test for a live session and the add are one step under
	// m.mu: the end then finds the entry and removes it, or this step finds
	// no session and adds nothing.
	m.mu.RLock()
	_, live := m.sessions[sessionID]
	if live && counted {
		m.globalSlotsMu.Lock()
		if _, held := m.globalSlots[sessionID]; !held {
			m.globalSlots[sessionID] = account
		}
		m.globalSlotsMu.Unlock()
	}
	m.mu.RUnlock()
	if !live {
		return
	}

	if m.redis != nil && m.redis.IsConnected() {
		ctx := context.Background()
		m.redis.SafeSet(ctx, fmt.Sprintf("headless_session:%s", sessionID), clientID, globalSessionsTTL)
		m.redis.SafeSet(ctx, fmt.Sprintf("headless_client:%s", clientID), sessionID, globalSessionsTTL)
	}
	m.touchGlobalSlot(sessionID)
}

// reserveSessionSlot counts the live, pending and in-flight sessions of one
// account under a single lock, then records the reservation. It returns the ID
// the caller must use as the session ID: the global Redis set counts that same
// ID, thus the reservation and the session it becomes are one member.
//
// The caller must call releaseSessionSlot for every outcome. A successful
// launch calls it with established=true, which keeps the Redis member.
func (m *HeadlessManager) reserveSessionSlot(apiKey string) (string, error) {
	sessionID := uuid.New().String()
	limit := m.maxSessionsFor(apiKey)
	now := time.Now()

	m.mu.Lock()
	var stale []string
	// The tab close runs after the unlock: Chrome can be slow.
	var staleCancels []context.CancelFunc
	for id, s := range m.sessions {
		if m.clientManager != nil && m.clientManager.GetClient(s.ClientID) == nil {
			log.Info().Str("sessionId", id).Str("clientId", s.ClientID).Msg("Removing stale headless session")
			staleCancels = append(staleCancels, s.ContextCancel)
			delete(m.sessions, id)
			stale = append(stale, id)
		}
	}
	// A reservation outlives its launch only when the process lost the caller.
	var abandoned []string
	for id, r := range m.reservations {
		if now.Sub(r.StartedAt) > pendingSessionTimeout {
			delete(m.reservations, id)
			abandoned = append(abandoned, id)
		}
	}

	count := 0
	for _, s := range m.sessions {
		if s.APIKey == apiKey {
			count++
		}
	}
	for _, p := range m.pending {
		if p.APIKey == apiKey {
			count++
		}
	}
	for _, r := range m.reservations {
		if r.APIKey == apiKey {
			count++
		}
	}
	if limit > 0 && count >= limit {
		m.mu.Unlock()
		for _, cancel := range staleCancels {
			cancel()
		}
		m.releaseStaleSlots(stale)
		m.releaseAbandonedSlots(abandoned)
		m.fireSessionLimitAlert(limit)
		return "", fmt.Errorf("maximum headless sessions (%d) reached for this API key", limit)
	}
	m.reservations[sessionID] = &sessionReservation{APIKey: apiKey, StartedAt: now}
	m.mu.Unlock()
	for _, cancel := range staleCancels {
		cancel()
	}

	// A stale session or a launch that lost its caller keeps its fleet-wide slot
	// until the score ages out. The local slot came back above, thus this one
	// must too.
	m.releaseStaleSlots(stale)
	m.releaseAbandonedSlots(abandoned)

	if err := m.reserveGlobalSlot(sessionID, apiKey, limit); err != nil {
		m.releaseSessionSlot(sessionID, false)
		m.fireSessionLimitAlert(limit)
		return "", err
	}
	return sessionID, nil
}

// releaseAbandonedSlots gives back the fleet-wide slots of pruned reservations.
// It runs outside m.mu, because it talks to Redis.
func (m *HeadlessManager) releaseAbandonedSlots(sessionIDs []string) {
	for _, id := range sessionIDs {
		log.Warn().Str("sessionId", id).Msg("Dropping a headless reservation whose launch never finished")
		m.releaseGlobalSlot(id)
	}
}

// releaseStaleSlots gives back the fleet-wide slots of sessions whose client
// is gone. It runs outside m.mu, because it talks to Redis.
func (m *HeadlessManager) releaseStaleSlots(sessionIDs []string) {
	for _, id := range sessionIDs {
		m.releaseGlobalSlot(id)
	}
}

// releaseSessionSlot drops the local reservation. established=false also drops
// the global member, because no session took the slot.
func (m *HeadlessManager) releaseSessionSlot(sessionID string, established bool) {
	if sessionID == "" {
		return
	}
	m.mu.Lock()
	delete(m.reservations, sessionID)
	m.mu.Unlock()
	if !established {
		m.releaseGlobalSlot(sessionID)
	}
}

// accountSessionsKey names the fleet-wide set of one account. The identifier is
// an API key hash, and the digest keeps it out of the Redis key space in any
// case.
func accountSessionsKey(account string) string {
	sum := sha256.Sum256([]byte(account))
	return globalSessionsKeyPrefix + hex.EncodeToString(sum[:8])
}

// evalGlobalSlot runs the reservation script against one set. It reports
// whether the set granted a slot.
func (m *HeadlessManager) evalGlobalSlot(ctx context.Context, client *redis.Client, key, sessionID string, limit int) (bool, error) {
	now := time.Now()
	granted, err := client.Eval(ctx, reserveGlobalSlotScript,
		[]string{key},
		sessionID, limit, int(globalSessionsTTL.Seconds()),
		now.Add(-globalSessionMaxAge).Unix(), now.Unix(),
	).Int64()
	if err != nil {
		return false, err
	}
	return granted != 0, nil
}

// reserveGlobalSlot applies the two fleet-wide limits: limit for the
// account, and fleetSessions for the deployment. No-op without Redis. A Redis
// error leaves the local cap as the only limit: an unreachable cache must not
// stop every session.
func (m *HeadlessManager) reserveGlobalSlot(sessionID, account string, limit int) error {
	client := m.globalSlotClient()
	if client == nil {
		return nil
	}
	if limit <= 0 && m.fleetSessions <= 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	accountKey := accountSessionsKey(account)
	if limit > 0 {
		granted, err := m.evalGlobalSlot(ctx, client, accountKey, sessionID, limit)
		if err != nil {
			log.Warn().Err(err).Msg("Fleet-wide headless cap check failed. The per-instance cap still applies")
			return nil
		}
		if !granted {
			return fmt.Errorf("maximum headless sessions (%d) reached for this API key across all relay instances", limit)
		}
	}
	if m.fleetSessions > 0 {
		granted, err := m.evalGlobalSlot(ctx, client, fleetSessionsKey, sessionID, m.fleetSessions)
		if err != nil {
			log.Warn().Err(err).Msg("Deployment-wide headless cap check failed. The per-account caps still apply")
		} else if !granted {
			if limit > 0 {
				client.ZRem(ctx, accountKey, sessionID)
			}
			return fmt.Errorf("this relay deployment is at its limit of %d headless sessions", m.fleetSessions)
		}
	}

	m.globalSlotsMu.Lock()
	m.globalSlots[sessionID] = account
	m.globalSlotsMu.Unlock()
	return nil
}

func (m *HeadlessManager) releaseGlobalSlot(sessionID string) {
	m.globalSlotsMu.Lock()
	account, held := m.globalSlots[sessionID]
	delete(m.globalSlots, sessionID)
	m.globalSlotsMu.Unlock()
	if !held {
		return
	}
	client := m.globalSlotClient()
	if client == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.ZRem(ctx, accountSessionsKey(account), sessionID).Err(); err != nil {
		log.Debug().Err(err).Msg("Could not release the fleet-wide headless slot")
	}
	if m.fleetSessions > 0 {
		client.ZRem(ctx, fleetSessionsKey, sessionID)
	}
}

// touchGlobalSlot gives a session a new score, which keeps it in the fleet-wide
// count. Without it the session ages out and the cap under-counts.
func (m *HeadlessManager) touchGlobalSlot(sessionIDs ...string) {
	client := m.globalSlotClient()
	if client == nil || len(sessionIDs) == 0 {
		return
	}
	score := float64(time.Now().Unix())
	members := map[string][]redis.Z{}
	m.globalSlotsMu.Lock()
	for _, id := range sessionIDs {
		account, held := m.globalSlots[id]
		if !held {
			continue
		}
		key := accountSessionsKey(account)
		members[key] = append(members[key], redis.Z{Score: score, Member: id})
		if m.fleetSessions > 0 {
			members[fleetSessionsKey] = append(members[fleetSessionsKey], redis.Z{Score: score, Member: id})
		}
	}
	m.globalSlotsMu.Unlock()
	if len(members) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for key, z := range members {
		if err := client.ZAdd(ctx, key, z...).Err(); err != nil {
			log.Debug().Err(err).Msg("Could not refresh the fleet-wide headless slots")
			continue
		}
		client.Expire(ctx, key, globalSessionsTTL)

		// A release can finish between the snapshot above and ZADD. Remove
		// only IDs that were released from this batch. ZADD XX alone would prevent
		// live sessions from recovering after Redis restarts.
		var released []any
		m.globalSlotsMu.Lock()
		for _, member := range z {
			if _, held := m.globalSlots[member.Member.(string)]; !held {
				released = append(released, member.Member)
			}
		}
		m.globalSlotsMu.Unlock()
		if len(released) > 0 {
			if err := client.ZRem(ctx, key, released...).Err(); err != nil {
				log.Warn().Err(err).Msg("Could not remove a released headless slot after refresh")
			}
		}
	}
}

func (m *HeadlessManager) globalSlotClient() *redis.Client {
	if m.redis == nil || !m.redis.IsConnected() {
		return nil
	}
	return m.redis.Client()
}

func (m *HeadlessManager) fireSessionLimitAlert(limit int) {
	if alerts.Track("headless_limit", 3, 10*time.Minute, 1*time.Hour) {
		alerts.Fire(alerts.Event{
			Type:     alerts.TypeHeadlessSessionFlood,
			Severity: "warning",
			Message:  "Headless session limit hit 3+ times in 10 minutes",
			Details:  map[string]any{"maxSessions": limit},
		})
	}
}

// ErrSessionNotFound covers an unknown session and a session of another
// account. One error for both keeps the endpoint from telling a caller which
// session IDs exist.
var ErrSessionNotFound = errors.New("session not found")

// EndSessionForKey ends a session only if the given account started it.
// apiKey is the account identifier (the API key hash), the same value that
// LaunchSession stores on the session.
func (m *HeadlessManager) EndSessionForKey(sessionID, apiKey string) error {
	if apiKey == "" {
		return ErrSessionNotFound
	}
	m.mu.RLock()
	owner := ""
	if s, ok := m.sessions[sessionID]; ok {
		owner = s.APIKey
	} else if p, ok := m.pending[sessionID]; ok {
		owner = p.APIKey
	}
	m.mu.RUnlock()

	if owner != apiKey {
		return ErrSessionNotFound
	}
	return m.EndSession(sessionID)
}

// EndSession has no owner check. Only an internal caller or an admin route may
// use it. An account-scoped caller must use EndSessionForKey.
func (m *HeadlessManager) EndSession(sessionID string) error {
	m.mu.Lock()

	if s, ok := m.sessions[sessionID]; ok {
		delete(m.sessions, sessionID)
		m.mu.Unlock()
		s.ContextCancel() // Close the tab/context, not the whole browser
		m.clientManager.RemoveClient(s.ClientID)
		if m.redis != nil && m.redis.IsConnected() {
			ctx := context.Background()
			m.redis.SafeDel(ctx, fmt.Sprintf("headless_session:%s", sessionID))
			m.redis.SafeDel(ctx, fmt.Sprintf("headless_client:%s", s.ClientID))
		}
		m.releaseGlobalSlot(sessionID)
		log.Info().Str("sessionId", sessionID).Msg("Headless session ended")
		return nil
	}

	if p, ok := m.pending[sessionID]; ok {
		delete(m.pending, sessionID)
		m.mu.Unlock()
		p.ContextCancel()
		// The reservation put this ID in the global set, thus it must come out.
		m.releaseGlobalSlot(sessionID)
		log.Info().Str("sessionId", sessionID).Msg("Pending headless session ended")
		return nil
	}

	m.mu.Unlock()
	return ErrSessionNotFound
}

// ListSessions gives the sessions of one account only. apiKey is the account
// identifier (the API key hash). An empty apiKey gives nothing: a session
// holds the Foundry URL and the login name of its account, so a caller that
// forgets to pass the key must not get the sessions of every tenant.
// An admin route uses ListAllSessions instead.
func (m *HeadlessManager) ListSessions(apiKey string) []SessionInfo {
	if apiKey == "" {
		return nil
	}
	return m.listSessions(apiKey)
}

// ListAllSessions gives the sessions of every account. Only an admin route or
// an operator metric may call it.
func (m *HeadlessManager) ListAllSessions() []SessionInfo {
	return m.listSessions("")
}

// listSessions filters on apiKey. An empty apiKey gives every session.
func (m *HeadlessManager) listSessions(apiKey string) []SessionInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var infos []SessionInfo
	for _, s := range m.sessions {
		if apiKey != "" && s.APIKey != apiKey {
			continue
		}
		infos = append(infos, SessionInfo{
			SessionID: s.SessionID, ClientID: s.ClientID, FoundryURL: s.FoundryURL,
			Username: s.Username, WorldName: s.WorldName,
			StartedAt: s.StartedAt.UnixMilli(), LastActivity: s.LastActivity.UnixMilli(),
		})
	}
	return infos
}

// AutoStartForKnownClient (ws.HeadlessAutoStarter) launches a session for one
// (userId, clientId) when the remote-request handler finds the target offline.
// Concurrent calls of the same account join the in-flight launch. A cooldown
// for each (userId, clientId) blocks rapid retries after a failure.
func (m *HeadlessManager) AutoStartForKnownClient(ctx context.Context, userID int64, clientID string) (string, error) {
	key := launchKey{userID, clientID}
	m.failureCooldownsMu.Lock()
	if cd, ok := m.failureCooldowns[key]; ok {
		if time.Now().Before(cd.Until) {
			remaining := time.Until(cd.Until).Round(time.Second)
			reason := cd.Reason
			m.failureCooldownsMu.Unlock()
			return "", fmt.Errorf("%s (auto-start blocked for %s, retry after cooldown)", reason, remaining)
		}
		delete(m.failureCooldowns, key)
	}
	m.failureCooldownsMu.Unlock()

	registered, existingQ := m.tryRegisterLaunch(userID, clientID)
	if !registered {
		log.Info().Str("clientId", clientID).Msg("Auto-start is already in flight. Joining its result")
		select {
		case <-existingQ.done:
			if existingQ.clientID != "" {
				return existingQ.clientID, nil
			}
			if existingQ.errVal != nil {
				return "", existingQ.errVal
			}
			return "", fmt.Errorf("in-flight auto-start failed for %s", clientID)
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}

	// Convert a panic to an error: a leaked launchQueues entry would block this
	// client forever.
	resultID, err := func() (rid string, rerr error) {
		defer func() {
			if p := recover(); p != nil {
				rerr = fmt.Errorf("auto-start panicked: %v", p)
			}
		}()
		return m.doAutoStartForKnownClient(ctx, userID, clientID)
	}()
	if err != nil {
		m.FailLaunch(userID, clientID, err)
		m.failureCooldownsMu.Lock()
		m.failureCooldowns[key] = autoStartCooldown{
			Until:  time.Now().Add(autoStartCooldownOnFail),
			Reason: err.Error(),
		}
		m.failureCooldownsMu.Unlock()
		return "", err
	}
	m.CompleteLaunch(userID, clientID, resultID)
	return resultID, nil
}

// doAutoStartForKnownClient revokes the minted seed token on any error.
func (m *HeadlessManager) doAutoStartForKnownClient(ctx context.Context, userID int64, clientID string) (string, error) {
	if m.headlessDeps == nil || m.headlessDeps.DB == nil {
		return "", fmt.Errorf("headless manager has no DB wired, thus it cannot auto-start")
	}
	db := m.headlessDeps.DB
	cfg := m.headlessDeps.Cfg

	log.Info().Str("clientId", clientID).Int64("userId", userID).Msg("Headless auto-start: resolving credentials for offline world")

	user, err := db.UserStore().FindByID(ctx, userID)
	if err != nil || user == nil {
		log.Warn().Err(err).Str("clientId", clientID).Int64("userId", userID).Msg("Headless auto-start blocked: owning user not found")
		return "", fmt.Errorf("user %d not found", userID)
	}
	if !user.APIKeyHash.Valid || user.APIKeyHash.String == "" {
		log.Warn().Str("clientId", clientID).Int64("userId", userID).Msg("Headless auto-start blocked: user has no relay key hash (regenerate the relay key in the dashboard)")
		return "", fmt.Errorf("user %d has no apiKeyHash (must regenerate relay key)", userID)
	}
	accountIdentifier := user.APIKeyHash.String

	known, err := db.KnownClientStore().FindByClientID(ctx, userID, clientID)
	if err != nil || known == nil {
		log.Warn().Err(err).Str("clientId", clientID).Int64("userId", userID).Msg("Headless auto-start blocked: this account has no known client with that clientId (connect this world one time, then the relay remembers it)")
		return "", fmt.Errorf("clientId %s not found in known clients for user %d", clientID, userID)
	}
	if !bool(known.AutoStartOnRemoteRequest) {
		log.Warn().Str("clientId", clientID).Int64("userId", userID).Msg("Headless auto-start blocked: auto-start is not enabled for this client (turn it on in the Connections tab)")
		return "", fmt.Errorf("clientId %s does not have auto-start enabled", clientID)
	}

	// An explicit credentialId is mandatory: no automatic fallback.
	if !known.CredentialID.Valid {
		log.Warn().Str("clientId", clientID).Int64("userId", userID).Msg("Headless auto-start blocked: no credential assigned to this client (select one in the Connections tab)")
		return "", fmt.Errorf("clientId %s has auto-start enabled but no credential assigned. Select one in Connections", clientID)
	}
	credential, err := db.CredentialStore().FindByID(ctx, known.CredentialID.Int64)
	if err != nil || credential == nil || credential.UserID != userID {
		log.Warn().Err(err).Str("clientId", clientID).Int64("userId", userID).Int64("credentialId", known.CredentialID.Int64).Msg("Headless auto-start blocked: the assigned credential is absent, or this account does not own it (create it again in the Credentials tab)")
		return "", fmt.Errorf("KnownClient.credentialId references missing or unauthorized credential %d", known.CredentialID.Int64)
	}

	password, err := service.Decrypt(
		credential.EncryptedFoundryPassword, credential.PasswordIV,
		credential.PasswordAuthTag, cfg.CredentialsEncryptionKey,
	)
	if err != nil {
		log.Warn().Err(err).Str("clientId", clientID).Int64("userId", userID).Int64("credentialId", known.CredentialID.Int64).Msg("Headless auto-start blocked: could not decrypt the stored password. CREDENTIALS_ENCRYPTION_KEY can differ from the value at the last save. Save the credential again")
		return "", fmt.Errorf("decrypt credential: %w", err)
	}

	// Hash for storage, keep the raw value for the browser's localStorage.
	rawToken, tokenHash, err := GenerateHeadlessToken()
	if err != nil {
		return "", fmt.Errorf("generate headless token: %w", err)
	}
	headlessTokenName := fmt.Sprintf("headless %s %s", clientID, time.Now().Format("2006-01-02 15:04"))
	// Bound at mint, as the dashboard pairing flow does: this path launches one
	// known world, and the launch below waits for that exact clientId. Thus the
	// token can never claim another world of the account, not even in the
	// pairing window. Create writes ClientID, and its error is returned below,
	// thus the bind cannot fail without notice.
	headlessToken := &model.ConnectionToken{
		UserID:    userID,
		TokenHash: tokenHash,
		Name:      headlessTokenName,
		Source:    model.TokenSourceHeadless,
		ClientID:  clientID,
	}
	if err := db.ConnectionTokenStore().Create(ctx, headlessToken); err != nil {
		return "", fmt.Errorf("persist headless token: %w", err)
	}

	revoked := false
	revokeOnFail := func() {
		if revoked {
			return
		}
		// Fresh context: the caller's may already be cancelled.
		_ = db.ConnectionTokenStore().Delete(context.Background(), headlessToken.ID, headlessToken.UserID)
		revoked = true
	}
	defer revokeOnFail()

	// World to open on the Foundry setup screen: the credential's default, else
	// this client's last-connected world. Empty skips world selection, because
	// Foundry already has one active.
	worldToLaunch := credential.World
	if worldToLaunch == "" {
		worldToLaunch = known.WorldTitle.String
	}

	resultClientID, err := m.launchHeadlessWithSeededToken(ctx, launchSeededOpts{
		AccountIdentifier: accountIdentifier,
		FoundryURL:        credential.FoundryURL,
		Username:          credential.FoundryUsername,
		Password:          password,
		WorldName:         worldToLaunch,
		ExpectedClientID:  clientID,
		ExpectedWorldID:   known.WorldID.String,
		SeedToken:         rawToken,
		FoundryVersion:    known.FoundryVersion.String,
	})
	if err != nil {
		return "", err
	}

	// Keep the token alive; the cleanup loop revokes it when the session times out.
	revoked = true
	log.Info().
		Str("clientId", resultClientID).
		Int64("userId", userID).
		Int64("tokenId", headlessToken.ID).
		Msg("Headless auto-start succeeded for remote-request")
	return resultClientID, nil
}

type launchSeededOpts struct {
	AccountIdentifier string // user.APIKeyHash, what ClientManager registers under
	FoundryURL        string
	Username          string
	Password          string
	WorldName         string // optional
	ExpectedClientID  string // poll for this exact clientId in ClientManager
	ExpectedWorldID   string // if set, abort immediately if Foundry is in a different world
	SeedToken         string // raw connection token to inject into localStorage
	FoundryVersion    string // known Foundry version (for log filename), empty if unknown
}

// launchHeadlessWithSeededToken mirrors LaunchSession, but seeds the connection
// token into localStorage and polls for an exact clientId.
func (m *HeadlessManager) launchHeadlessWithSeededToken(ctx context.Context, opts launchSeededOpts) (clientID string, err error) {
	// See LaunchSession: the reservation closes the count-then-act window.
	sessionID, resErr := m.reserveSessionSlot(opts.AccountIdentifier)
	if resErr != nil {
		return "", resErr
	}
	established := false
	var navGuard *tabNavGuard
	defer func() {
		m.releaseSessionSlot(sessionID, established)
		if err != nil {
			if v := navGuard.Violation(); v != "" {
				err = fmt.Errorf("%w (SSRF guard: %s)", err, v)
			}
		}
	}()

	tabCtx, tabCancel, err := m.newIsolatedTab()
	if err != nil {
		return "", fmt.Errorf("create isolated tab: %w", err)
	}

	// Arm the in-browser SSRF guard before anything navigates.
	navGuard, err = m.installNavGuard(tabCtx, tabCancel)
	if err != nil {
		tabCancel()
		return "", err
	}
	m.watchTabNavigation(tabCtx, sessionID)

	logFile := setupBrowserConsoleCapture(tabCtx, m.dataDir, opts.Username, opts.FoundryVersion, opts.FoundryURL)
	if logFile != "" {
		log.Info().Str("logFile", logFile).Msg("Browser console logging enabled")
	}

	log.Info().
		Str("url", opts.FoundryURL).
		Str("username", opts.Username).
		Str("expectedClientId", opts.ExpectedClientID).
		Msg("Launching headless session with seeded connection token")

	if err := m.installPageScripts(tabCtx); err != nil {
		tabCancel()
		return "", err
	}

	// Seed the token before Foundry's module init runs: see
	// injectConnectionTokenSeed for the storage format.
	if err := injectConnectionTokenSeed(tabCtx, opts.SeedToken); err != nil {
		tabCancel()
		return "", fmt.Errorf("inject connection token seed: %w", err)
	}
	log.Info().Msg("Seeded connection token into headless browser localStorage (AutoStart path)")

	chromedp.Run(tabCtx, chromedp.EmulateViewport(int64(m.windowWidth), int64(m.windowHeight)))

	// Re-check SSRF: stored credentials can predate the save-time guard.
	navCtx, navCancel := context.WithTimeout(tabCtx, browserNavigateTimeout)
	defer navCancel()

	if err := m.validateBeforeNavigate(navCtx, opts.FoundryURL); err != nil {
		tabCancel()
		return "", err
	}
	if err := chromedp.Run(navCtx, chromedp.Navigate(opts.FoundryURL)); err != nil {
		tabCancel()
		return "", fmt.Errorf("navigate to Foundry: %w", err)
	}

	time.Sleep(300 * time.Millisecond)
	chromedp.Run(tabCtx, chromedp.Evaluate(`
		document.querySelectorAll('.notification .close, .notification a.close, #notifications .notification .close, .notification-pip, .notification .notification-close').forEach(el => el.click());
	`, nil))

	if opts.WorldName != "" {
		pageType := detectPage(tabCtx)
		if pageType == "worldList" {
			log.Info().Str("world", opts.WorldName).Msg("Selecting world")
			if err := selectWorld(tabCtx, opts.WorldName); err != nil {
				log.Warn().Err(err).Msg("World selection failed, continuing")
			}
		}
	}

	log.Info().Str("username", opts.Username).Msg("Logging in")
	if _, err := loginToFoundry(tabCtx, opts.Username, opts.Password); err != nil {
		tabCancel()
		return "", fmt.Errorf("login failed: %w", err)
	}

	log.Info().Msg("Waiting for game canvas")
	loadCtx, loadCancel := context.WithTimeout(tabCtx, gameLoadTimeout)
	defer loadCancel()
	if err := waitForAnySelector(loadCtx, []string{"#ui-left", "#sidebar", "#game", ".vtt"}); err != nil {
		tabCancel()
		return "", fmt.Errorf("game canvas did not load: %w", err)
	}

	// Fail now rather than burn the poll timeout on a world that can never
	// produce the expected clientId.
	if opts.ExpectedWorldID != "" {
		var loadedWorld string
		if err := chromedp.Run(tabCtx, chromedp.Evaluate(`
			(function(){ try { return game?.world?.id ?? ''; } catch(e) { return ''; } })()
		`, &loadedWorld)); err != nil {
			log.Warn().Err(err).Msg("Wrong-world check eval failed. Skipping the fast-fail")
		}
		if loadedWorld != "" && loadedWorld != opts.ExpectedWorldID {
			tabCancel()
			return "", fmt.Errorf("wrong world loaded: the server runs %q, but %q was expected", loadedWorld, opts.ExpectedWorldID)
		}
	}

	if err := gamemasterRoleError(readFoundryUserRole(tabCtx), opts.Username); err != nil {
		tabCancel()
		return "", err
	}

	// The module connects under the client ID of its world.
	m.mu.Lock()
	delete(m.reservations, sessionID)
	m.pending[sessionID] = &PendingHeadless{
		SessionID:        sessionID,
		ExpectedClientID: opts.ExpectedClientID,
		APIKey:           opts.AccountIdentifier,
		ContextCancel:    tabCancel,
		StartTime:        time.Now(),
	}
	m.mu.Unlock()

	pollCtx, pollCancel := context.WithTimeout(context.Background(), autoStartPollTimeout)
	defer pollCancel()
	ticker := time.NewTicker(clientPollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if !m.isPending(sessionID) {
				return "", errLaunchEnded
			}
			if client := m.clientManager.GetClient(opts.ExpectedClientID); client != nil {
				if client.APIKey() == opts.AccountIdentifier {
					if !m.promotePending(&HeadlessSession{
						SessionID:     sessionID,
						ClientID:      opts.ExpectedClientID,
						APIKey:        opts.AccountIdentifier,
						FoundryURL:    opts.FoundryURL,
						Username:      opts.Username,
						WorldName:     opts.WorldName,
						ContextCancel: tabCancel,
						StartedAt:     time.Now(),
						LastActivity:  time.Now(),
					}) {
						return "", errLaunchEnded
					}
					m.registerInRedis(sessionID, opts.ExpectedClientID, opts.AccountIdentifier)
					established = true
					log.Info().
						Str("sessionId", sessionID).
						Str("clientId", opts.ExpectedClientID).
						Msg("Headless session established (seeded-token, exact match)")
					return opts.ExpectedClientID, nil
				}
				// Must not happen, but guard anyway.
				log.Warn().
					Str("clientId", opts.ExpectedClientID).
					Msg("Found client with expected ID but wrong account identifier")
			}
		case <-pollCtx.Done():
			m.mu.Lock()
			delete(m.pending, sessionID)
			m.mu.Unlock()
			role := readFoundryUserRole(tabCtx)
			tabCancel()
			return "", clientTimeoutError(role, opts.Username, fmt.Sprintf("seeded headless client did not register within %s", autoStartPollTimeout))
		}
	}
}

// GenerateHeadlessToken returns the raw token (injected into localStorage) and
// its SHA-256 hash (stored in the DB).
func GenerateHeadlessToken() (raw, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	raw = hex.EncodeToString(b)
	sum := sha256.Sum256([]byte(raw))
	hash = hex.EncodeToString(sum[:])
	return raw, hash, nil
}

// Shutdown stops every session, gives back the fleet-wide slots, so that a
// redeploy does not leave them counted until their scores age out, and stops
// the browser.
//
// The slots go back before the browser stop, and the browser stop does not
// wait for a Chrome start in progress. The platform kills a process that does
// not stop in time, and the slots must be back before that.
func (m *HeadlessManager) Shutdown() {
	m.mu.Lock()
	ids := make([]string, 0, len(m.sessions)+len(m.pending)+len(m.reservations))
	// Closing an isolated tab can wait for Chrome. Detach all sessions
	// under the mutex, then return their slots before waiting for any tab.
	cancels := make([]context.CancelFunc, 0, len(m.sessions)+len(m.pending))
	for id, s := range m.sessions {
		cancels = append(cancels, s.ContextCancel)
		ids = append(ids, id)
	}
	for id, p := range m.pending {
		cancels = append(cancels, p.ContextCancel)
		ids = append(ids, id)
	}
	for id := range m.reservations {
		ids = append(ids, id)
	}
	m.sessions = make(map[string]*HeadlessSession)
	m.pending = make(map[string]*PendingHeadless)
	m.reservations = make(map[string]*sessionReservation)
	m.mu.Unlock()

	for _, id := range ids {
		m.releaseGlobalSlot(id)
	}
	for _, cancel := range cancels {
		cancel()
	}

	// The cancel ends a Chrome start in progress, which holds browserMu, and
	// it stops a browser that runs.
	if m.lifeCancel != nil {
		m.lifeCancel()
	}
	if !lockWithin(&m.browserMu, browserStopWait) {
		log.Warn().Msg("A Chrome start did not end in time. Shutdown does not wait for it")
		return
	}
	m.stopBrowserLocked()
	m.browserMu.Unlock()
	log.Info().Msg("All headless sessions and browser stopped")
}

// lockWithin takes mu and gives true, or gives false when mu is not free
// after d.
func lockWithin(mu *sync.Mutex, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for !mu.TryLock() {
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

func (m *HeadlessManager) StartCleanupLoop(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(60 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				m.cleanupInactive()
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				m.cleanupOrphanedPending()
			case <-ctx.Done():
				return
			}
		}
	}()
}

// MarkActivity resets the inactivity timer of each session that serves
// clientID. Each API call to the world calls it, thus cleanupInactive ends a
// session only when no call used it for the timeout.
func (m *HeadlessManager) MarkActivity(clientID string) {
	now := time.Now()
	m.mu.Lock()
	for _, s := range m.sessions {
		if s.ClientID == clientID {
			s.LastActivity = now
		}
	}
	m.mu.Unlock()
}

// HoldActivity keeps the sessions that serve clientID alive while one upload
// is open. The upload is one API call that can last longer than the
// inactivity timeout. Call the release function when it
// ends: the timer then starts again from that time. A second call of release
// does nothing.
func (m *HeadlessManager) HoldActivity(clientID string) (release func()) {
	m.mu.Lock()
	if m.holds == nil {
		m.holds = make(map[string]int)
	}
	m.holds[clientID]++
	m.mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			m.mu.Lock()
			if m.holds[clientID] <= 1 {
				delete(m.holds, clientID)
			} else {
				m.holds[clientID]--
			}
			m.mu.Unlock()
			m.MarkActivity(clientID)
		})
	}
}

func (m *HeadlessManager) cleanupInactive() {
	m.mu.Lock()
	now := time.Now()
	var toEnd, alive []string
	for id, s := range m.sessions {
		if m.inactiveTimeout > 0 && m.holds[s.ClientID] == 0 && now.Sub(s.LastActivity) > m.inactiveTimeout {
			toEnd = append(toEnd, id)
			continue
		}
		alive = append(alive, id)
	}
	m.mu.Unlock()
	for _, id := range toEnd {
		log.Info().Str("sessionId", id).Msg("Cleaning up inactive headless session")
		m.EndSession(id)
	}
	// The global count ages a member out after globalSessionMaxAge, thus a
	// live session must say so.
	m.touchGlobalSlot(alive...)
}

func (m *HeadlessManager) cleanupOrphanedPending() {
	m.mu.Lock()
	now := time.Now()
	var toEnd []string
	for id, p := range m.pending {
		if now.Sub(p.StartTime) > pendingSessionTimeout {
			toEnd = append(toEnd, id)
		}
	}
	m.mu.Unlock()
	for _, id := range toEnd {
		log.Info().Str("sessionId", id).Msg("Cleaning up orphaned pending session")
		m.EndSession(id)
	}
}

// isSafePathElement reports whether s can be one element of a file name. It
// refuses a path separator, a control character, "." and "..", and a name that
// starts with a dot. It does not rewrite s: a name that fails is rejected, so
// the log says what the caller sent.
func isSafePathElement(s string) bool {
	if s == "" || len(s) > 64 {
		return false
	}
	if s == "." || s == ".." || strings.HasPrefix(s, ".") {
		return false
	}
	if s != filepath.Base(s) {
		return false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || r == '/' || r == '\\' || r == ':' {
			return false
		}
	}
	return true
}

func setupBrowserConsoleCapture(ctx context.Context, dataDir, username, foundryVersion, foundryURL string) string {
	captureLevel := os.Getenv("CAPTURE_BROWSER_CONSOLE")
	if captureLevel == "" {
		return ""
	}
	// The username comes from the x-username request header. filepath.Join
	// calls Clean, which RESOLVES "..", thus an unchecked name moves the log
	// file to any directory. Refuse such a name: a rewritten name gives a file
	// that does not say who it belongs to.
	if !isSafePathElement(username) {
		log.Warn().Str("username", username).
			Msg("Browser console capture is off for this session: the login name is not usable as a file name")
		return ""
	}
	if foundryVersion != "" && !isSafePathElement(foundryVersion) {
		log.Warn().Str("foundryVersion", foundryVersion).
			Msg("Browser console capture is off for this session: the Foundry version is not usable as a file name")
		return ""
	}

	logDir := filepath.Join(dataDir, "browser-logs")
	os.MkdirAll(logDir, 0755)
	timestamp := time.Now().Format("2006-01-02T15-04-05")
	var filename string
	if foundryVersion != "" {
		filename = filepath.Join(logDir, fmt.Sprintf("headless_%s_v%s_%s.log", username, foundryVersion, timestamp))
	} else {
		filename = filepath.Join(logDir, fmt.Sprintf("headless_%s_%s.log", username, timestamp))
	}
	// Second line of defence: the file must stay directly in logDir.
	if rel, relErr := filepath.Rel(logDir, filename); relErr != nil || rel != filepath.Base(filename) {
		log.Warn().Str("file", filename).Msg("Browser log path escaped the log directory. Capture is off")
		return ""
	}
	// 0600: the file holds the console output of a logged-in Foundry session.
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		log.Warn().Err(err).Msg("Failed to create browser log file")
		return ""
	}

	chromedp.ListenTarget(ctx, func(ev any) {
		switch ev := ev.(type) {
		case *runtime.EventConsoleAPICalled:
			level := string(ev.Type)
			switch captureLevel {
			case "error":
				if level != "error" {
					return
				}
			case "warn":
				if level != "error" && level != "warning" {
					return
				}
			}
			var args []string
			for _, arg := range ev.Args {
				val := string(arg.Value)
				if val == "" {
					val = arg.Description
				}
				if len(val) > 1 && val[0] == '"' {
					val = val[1 : len(val)-1]
				}
				args = append(args, val)
			}
			fmt.Fprintf(f, "[%s] [%s] %s\n", time.Now().Format(time.RFC3339), level, strings.Join(args, " "))
		case *runtime.EventExceptionThrown:
			if ev.ExceptionDetails != nil {
				text := ev.ExceptionDetails.Text
				if ev.ExceptionDetails.Exception != nil {
					text += ": " + ev.ExceptionDetails.Exception.Description
				}
				fmt.Fprintf(f, "[%s] [exception] %s\n", time.Now().Format(time.RFC3339), text)
			}
		}
	})
	chromedp.Run(ctx, runtime.Enable())
	return filename
}

// CleanBrowserLogs deletes browser logs older than maxAgeDays from dataDir.
func CleanBrowserLogs(dataDir string, maxAgeDays int) {
	logDir := filepath.Join(dataDir, "browser-logs")
	entries, err := os.ReadDir(logDir)
	if err != nil {
		return // the directory is absent or unreadable, thus there is nothing to clean
	}
	cutoff := time.Now().AddDate(0, 0, -maxAgeDays)
	deleted := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			if removeErr := os.Remove(filepath.Join(logDir, entry.Name())); removeErr == nil {
				deleted++
			}
		}
	}
	if deleted > 0 {
		log.Info().Int("count", deleted).Msg("Cleaned up old browser log files")
	}
}

func waitForAnySelector(ctx context.Context, selectors []string) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			for _, sel := range selectors {
				var nodes []*cdp.Node
				err := chromedp.Run(ctx, chromedp.Nodes(sel, &nodes, chromedp.ByQuery, chromedp.AtLeast(0)))
				if err == nil && len(nodes) > 0 {
					log.Info().Str("selector", sel).Msg("Game canvas detected")
					return nil
				}
			}
		}
	}
}

// detectPage polls for the first known page state, or "unknown" after 15s. The
// poll avoids a race: Foundry v14+ can render the world list after first load.
func detectPage(ctx context.Context) string {
	checkCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	ticker := time.NewTicker(300 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-checkCtx.Done():
			return "unknown"
		case <-ticker.C:
			var result string
			err := chromedp.Run(checkCtx, chromedp.Evaluate(`
				(function() {
					if (document.querySelector('input[name="password"]')) return 'login';
					if (document.querySelector('li.package.world')) return 'worldList';
					if (document.querySelector('#ui-left, #sidebar, #game')) return 'game';
					return 'unknown';
				})()
			`, &result))
			if err == nil && result != "unknown" {
				return result
			}
		}
	}
}

// jsString gives s as a JavaScript string literal. Go %q is not one: it
// writes \a and \U0010FFFF for some characters, and JavaScript reads those as
// other text. A JSON string is a valid JavaScript string for every input.
func jsString(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		return `""`
	}
	return string(b)
}

func selectWorld(ctx context.Context, worldName string) error {
	selCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := chromedp.Run(selCtx, chromedp.WaitVisible(`li.package.world`, chromedp.ByQuery)); err != nil {
		return fmt.Errorf("world list not found: %w", err)
	}
	// Match world title or data-package-id slug, case-insensitively, so callers
	// can pass whichever they hold.
	js := fmt.Sprintf(`
		(function() {
			const target = %s;
			const worlds = document.querySelectorAll('li.package.world');
			for (const w of worlds) {
				const title = w.querySelector('h3.package-title, .package-title');
				const titleText = title ? title.textContent.trim().toLowerCase() : '';
				const id = (w.getAttribute('data-package-id') || w.dataset.packageId || '').trim().toLowerCase();
				if (titleText === target || (id && id === target)) {
					const playBtn = w.querySelector('a.control.play, button.control.play');
					if (playBtn) { playBtn.click(); return 'clicked'; }
				}
			}
			return 'not_found';
		})()
	`, jsString(strings.ToLower(worldName)))
	var result string
	if err := chromedp.Run(selCtx, chromedp.Evaluate(js, &result)); err != nil {
		return fmt.Errorf("world selection eval: %w", err)
	}
	if result != "clicked" {
		return fmt.Errorf("world %q not found", worldName)
	}
	time.Sleep(2 * time.Second)
	return nil
}

func loginToFoundry(ctx context.Context, username, password string) (string, error) {
	loginCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := chromedp.Run(loginCtx, chromedp.WaitVisible(`input[name="password"]`, chromedp.ByQuery)); err != nil {
		return "", fmt.Errorf("login form not found: %w", err)
	}

	// Name to id: the <select> (<=14.365) or game.users (14.366+); a socket reply
	// fills both after the form renders.
	var preCheck string
	if err := chromedp.Run(loginCtx, chromedp.Evaluate(fmt.Sprintf(`
		(async function() {
			const target = %s;
			const lower = target.toLowerCase();
			const pick = (list) => list.find(u => u.name === target) || list.find(u => u.name.trim().toLowerCase() === lower);
			for (let i = 0; i < 50; i++) {
				const sel = document.querySelector('select[name="userid"]');
				const opts = sel ? Array.from(sel.options).filter(o => o.value) : [];
				let users = opts.map(o => ({ name: o.textContent, id: o.value, active: o.disabled }));
				if (!users.length && typeof game !== 'undefined' && game.users && game.users.size > 0) {
					users = Array.from(game.users).map(u => ({ name: u.name || '', id: u.id, active: !!u.active }));
				}
				if (users.length) {
					const match = pick(users);
					if (!match) return 'not-found';
					if (match.active) return 'already-active';
					return 'ok:' + match.id;
				}
				await new Promise(r => setTimeout(r, 100));
			}
			return 'ok'; // no user list is available, thus let the server decide
		})()
	`, jsString(username)), &preCheck,
		func(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) },
	)); err != nil {
		log.Warn().Err(err).Msg("Pre-submit user check eval failed. Continuing without the pre-check")
	}
	userID := username
	switch {
	case preCheck == "not-found":
		return "", fmt.Errorf("configured Foundry user %q not found on this server (check credential settings)", username)
	case preCheck == "already-active":
		return "", fmt.Errorf("configured Foundry user is already logged in (another active session can hold the slot)")
	case strings.HasPrefix(preCheck, "ok:"):
		userID = strings.TrimPrefix(preCheck, "ok:")
	}

	// POST /join directly: Foundry's form drops an empty password field, so a
	// passwordless GM can never log in through it. 14.366 renamed the id field to
	// `userId`, so send both.
	js := fmt.Sprintf(`
		(async function() {
			const userId = %s;
			try {
				const resp = await fetch('/join', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ action: 'join', userid: userId, userId: userId, password: %s })
				});
				if (resp.ok) {
					let data = {};
					try { data = await resp.json(); } catch (e) {}
					if (!data || data.status !== 'success') return 'fail:' + ((data && data.message) || 'join was not accepted');
					setTimeout(function() { window.location.href = data.redirect || '/game'; }, 0);
					return 'ok';
				}
				const t = (await resp.text()).replace(/\s+/g, ' ').trim().substring(0, 120);
				return 'fail:' + t;
			} catch (e) {
				return 'fail:' + (e && e.message ? e.message : 'join request failed');
			}
		})()
	`, jsString(userID), jsString(password))

	var result string
	if err := chromedp.Run(loginCtx, chromedp.Evaluate(js, &result,
		func(p *runtime.EvaluateParams) *runtime.EvaluateParams { return p.WithAwaitPromise(true) },
	)); err != nil {
		return "", fmt.Errorf("login eval: %w", err)
	}
	if reason, ok := strings.CutPrefix(result, "fail:"); ok {
		return "", fmt.Errorf("login rejected by Foundry: %s", reason)
	}
	// The POST is the final verdict; the caller waits on the canvas for load.
	log.Info().Str("userId", userID).Msg("Headless login succeeded via POST /join")
	return userID, nil
}

func findChromeBinary() string {
	candidates := []string{
		"chromium-browser", "chromium", "google-chrome", "google-chrome-stable",
		"/snap/bin/chromium",
		"/usr/bin/chromium-browser", "/usr/bin/chromium",
		"/usr/bin/google-chrome", "/usr/bin/google-chrome-stable",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
		"/Applications/Chromium.app/Contents/MacOS/Chromium",
	}
	for _, c := range candidates {
		if path, err := exec.LookPath(c); err == nil {
			log.Info().Str("path", path).Msg("Auto-detected Chrome/Chromium binary")
			return path
		}
	}
	return ""
}
