package ws

import (
	"net/http"
	"sync"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/metrics"
	"github.com/rs/zerolog/log"
)

var PendingRequestTypes = map[string]bool{
	"search": true, "entity": true, "structure": true, "contents": true,
	"create": true, "update": true, "delete": true,
	"rolls": true, "last-roll": true, "roll": true,
	"macro-execute": true, "macros": true,
	"encounters": true, "start-encounter": true, "next-turn": true, "next-round": true,
	"last-turn": true, "last-round": true, "end-encounter": true,
	"add-to-encounter": true, "remove-from-encounter": true,
	"kill": true, "decrease": true, "increase": true, "give": true, "remove": true,
	"execute-js": true, "select": true, "selected": true,
	"file-system": true, "upload-file": true, "download-file": true,
	"get-actor-details": true, "modify-item-charges": true,
	"use-ability": true, "use-feature": true, "use-spell": true, "use-item": true,
	"modify-experience": true, "add-item": true, "add-resource": true,
	"get-folder": true, "create-folder": true, "delete-folder": true,
	"players":   true,
	"get-scene": true, "create-scene": true, "update-scene": true,
	"delete-scene": true, "switch-scene": true,
	"get-canvas-documents": true, "create-canvas-document": true,
	"update-canvas-document": true, "delete-canvas-document": true,
	"chat-messages": true, "chat-send": true, "chat-delete": true, "chat-flush": true,
	"short-rest": true, "long-rest": true, "skill-check": true,
	"ability-save": true, "ability-check": true, "death-save": true,
	"get-effects": true, "add-effect": true, "remove-effect": true,
	"get-status-effects": true,
	"sheet-screenshot":   true,
	"move-token":         true, "measure-distance": true,
	"get-playlists": true, "playlist-play": true, "playlist-stop": true,
	"playlist-next": true, "playlist-volume": true, "play-sound": true, "stop-sound": true,
	"world-info":         true,
	"environment-export": true,
	"get-concentration":  true, "break-concentration": true, "concentration-save": true,
	"equip-item": true, "attune-item": true, "transfer-currency": true,
	"modify-currency": true, "prepare-spell": true,
	"scene-screenshot": true, "scene-raw-image": true,
	"get-users": true, "get-user": true, "create-user": true,
	"update-user": true, "delete-user": true,
	"tables": true, "get-table": true, "roll-table": true, "create-table": true,
	"update-table": true, "delete-table": true, "get-table-results": true, "reset-table": true,
	"advance-time": true, "set-time": true,
	"get-time": true, "set-time-date": true,
	"advance-time-to": true,
	"pause-game":      true, "resume-game": true,
	"get-targets": true, "set-targets": true, "clear-targets": true,
	"update-initiative": true, "reroll-initiative": true,
	"list-compendiums": true, "get-compendium-document": true,
	"get-ownership": true, "set-ownership": true, "clear-ownership": true,
	"filter-documents":    true,
	"set-door-state":      true,
	"export-chat":         true,
	"roll-request-create": true, "roll-request-status": true,
	"rebuild-compendium-index": true, "get-compendium-index": true,
	"actor-summary": true,
	"trigger-ping":  true, "reset-fog": true, "fog-reveal": true, "fog-hide": true,
	"journal-pages-get": true, "journal-page-get": true,
	"journal-page-create": true, "journal-page-update": true,
	"journal-page-delete": true, "journal-pages-reorder": true,
	"player-prompt-create": true, "player-prompt-status": true,
	"show-image": true, "spawn-token": true, "modify-hp": true,
	"apply-patch": true,
}

type WSResponse struct {
	StatusCode int
	Data       map[string]any
	RawData    []byte // For binary responses (files, screenshots)
	// Expired is true when CleanupStale made the response, not the module.
	Expired bool
}

type PendingRequest struct {
	ResponseCh chan *WSResponse
	Type       string
	ClientID   string
	UUID       string
	Path       string
	Query      string
	Filter     string
	Format     string // set by the route: see entity.go, sheet.go, scene_image.go
	ActiveTab  *int
	DarkMode   bool
	InitScale  *float64
	Timestamp  time.Time
	MaxAge     time.Duration // 0 = use the global cleanup default

	Writer  http.ResponseWriter
	Flusher http.Flusher

	WSCallback func(statusCode int, data any)
}

type PendingRequests struct {
	mu       sync.RWMutex
	requests map[string]*PendingRequest
	onStore  func(clientID string)
}

// SetOnStore sets a function that Store calls with the client ID of each
// request it accepts. The headless manager uses it to see API traffic.
func (p *PendingRequests) SetOnStore(fn func(clientID string)) {
	p.mu.Lock()
	p.onStore = fn
	p.mu.Unlock()
}

func NewPendingRequests() *PendingRequests {
	return &PendingRequests{
		requests: make(map[string]*PendingRequest),
	}
}

// Store refuses a duplicate id rather than overwriting: that would 408 the first
// caller despite Foundry answering, and could hand it the second caller's
// response. IDs come from NewRequestID, so a duplicate means an ID-generation bug.
func (p *PendingRequests) Store(id string, req *PendingRequest) bool {
	p.mu.Lock()
	if _, exists := p.requests[id]; exists {
		p.mu.Unlock()
		log.Error().
			Str("requestId", id).
			Str("type", req.Type).
			Str("clientId", req.ClientID).
			Msg("Duplicate pending requestId; rejecting store to avoid cross-wiring responses")
		return false
	}
	p.requests[id] = req
	count := len(p.requests)
	onStore := p.onStore
	p.mu.Unlock()
	metrics.WSPendingRequests.Set(float64(count))
	if onStore != nil && req.ClientID != "" {
		onStore(req.ClientID)
	}
	return true
}

func (p *PendingRequests) Count() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.requests)
}

func (p *PendingRequests) Load(id string) (*PendingRequest, bool) {
	p.mu.RLock()
	defer p.mu.RUnlock()
	req, ok := p.requests[id]
	return req, ok
}

func (p *PendingRequests) Delete(id string) {
	p.mu.Lock()
	delete(p.requests, id)
	count := len(p.requests)
	p.mu.Unlock()
	metrics.WSPendingRequests.Set(float64(count))
}

func (p *PendingRequests) Resolve(id string, statusCode int, data map[string]any) {
	p.mu.Lock()
	req, ok := p.requests[id]
	if ok {
		delete(p.requests, id)
	}
	p.mu.Unlock()

	if !ok {
		log.Warn().Str("requestId", id).Msg("No pending request found")
		return
	}

	resp := &WSResponse{StatusCode: statusCode, Data: data}

	select {
	case req.ResponseCh <- resp:
	default:
		log.Warn().
			Str("requestId", id).
			Str("clientId", req.ClientID).
			Str("type", req.Type).
			Msg("Response channel full or closed")
	}
}

func (p *PendingRequests) ResolveRaw(id string, statusCode int, raw []byte) {
	p.mu.Lock()
	req, ok := p.requests[id]
	if ok {
		delete(p.requests, id)
	}
	p.mu.Unlock()

	if !ok {
		return
	}

	resp := &WSResponse{StatusCode: statusCode, RawData: raw}
	select {
	case req.ResponseCh <- resp:
	default:
	}
}

// CleanupStale 408s each expired request so its handler exits cleanly.
// ResponseCh is never closed: receivers select on ctx.Done anyway, and closing
// could panic a racing send.
func (p *PendingRequests) CleanupStale(maxAge time.Duration) {
	p.mu.Lock()
	now := time.Now()
	var stale []*PendingRequest
	for id, req := range p.requests {
		age := maxAge
		if req.MaxAge > 0 {
			age = req.MaxAge
		}
		if req.Timestamp.Before(now.Add(-age)) {
			stale = append(stale, req)
			delete(p.requests, id)
		}
	}
	count := len(p.requests)
	p.mu.Unlock()

	metrics.WSPendingRequests.Set(float64(count))

	// Outside the lock, so a slow receiver cannot block the cleanup.
	for _, req := range stale {
		select {
		case req.ResponseCh <- &WSResponse{StatusCode: 408, Data: map[string]any{"error": "request timeout"}, Expired: true}:
		default:
		}
	}
}

func (p *PendingRequests) StartCleanupLoop(ctx interface{ Done() <-chan struct{} }, interval, maxAge time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				p.CleanupStale(maxAge)
			case <-ctx.Done():
				return
			}
		}
	}()
}
