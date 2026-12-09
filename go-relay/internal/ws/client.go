package ws

import (
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

type Client struct {
	mu                sync.Mutex
	conn              *websocket.Conn
	id                string
	apiKey            string
	connectionTokenID int64  // 0 until the relay sets it. /relay accepts only a connection token
	tokenName         string // human-readable name of the connection token (e.g. "Firefox on Linux")
	lastSeen          time.Time
	connectedSince    time.Time
	connected         bool
	worldID           string
	worldTitle        string
	foundryVersion    string
	systemID          string
	systemTitle       string
	systemVersion     string
	customName        string
	publicUrl         string // browser Origin header at connection time (e.g. "https://myserver.example.com")
	ipAddress         string
	sendCh            chan []byte
	streamCh          chan *outStream
	streamMu          sync.Mutex
	pumpExited        bool
	done              chan struct{}
	features          map[string]bool
	chunkedUploads    atomic.Int32
}

// FeatureUploadChunk is the module feature for the chunked upload transfer.
const FeatureUploadChunk = "upload-chunk-v1"

// MaxChunkedUploadsPerClient is the number of chunked uploads that one client
// receives at the same time.
const MaxChunkedUploadsPerClient = 2

var knownFeatures = map[string]bool{FeatureUploadChunk: true}

// ParseFeatures reads the comma list of the features query param. It ignores
// names that the relay does not know, and a value longer than 256 characters.
func ParseFeatures(raw string) map[string]bool {
	if raw == "" || len(raw) > 256 {
		return nil
	}
	var set map[string]bool
	for _, name := range strings.Split(raw, ",") {
		name = strings.TrimSpace(name)
		if !knownFeatures[name] {
			continue
		}
		if set == nil {
			set = make(map[string]bool, 1)
		}
		set[name] = true
	}
	return set
}

// outStream is one text message that the write pump builds from prefix, the
// bytes of body and suffix. done gets the result of the write.
type outStream struct {
	prefix, suffix []byte
	body           io.Reader
	timeout        time.Duration
	done           chan error
}

var errStreamNotSent = errors.New("the client is gone or its stream queue is full")

type ClientInfo struct {
	ID             string `json:"clientId"`
	InstanceID     string `json:"instanceId,omitempty"`
	LastSeen       int64  `json:"lastSeen"`
	ConnectedSince int64  `json:"connectedSince"`
	WorldID        string `json:"worldId,omitempty"`
	WorldTitle     string `json:"worldTitle,omitempty"`
	FoundryVersion string `json:"foundryVersion,omitempty"`
	SystemID       string `json:"systemId,omitempty"`
	SystemTitle    string `json:"systemTitle,omitempty"`
	SystemVersion  string `json:"systemVersion,omitempty"`
	CustomName     string `json:"customName,omitempty"`
	PublicUrl      string `json:"publicUrl,omitempty"`
	IPAddress      string `json:"ipAddress,omitempty"`
	TokenName      string `json:"tokenName,omitempty"`
}

func NewClient(conn *websocket.Conn, id, apiKey, tokenName string, worldID, worldTitle, foundryVersion, systemID, systemTitle, systemVersion, customName, publicUrl string, features map[string]bool) *Client {
	remoteAddr := ""
	if conn.RemoteAddr() != nil {
		remoteAddr = conn.RemoteAddr().String()
	}

	c := &Client{
		conn:           conn,
		id:             id,
		apiKey:         apiKey,
		tokenName:      tokenName,
		lastSeen:       time.Now(),
		connectedSince: time.Now(),
		connected:      true,
		worldID:        worldID,
		worldTitle:     worldTitle,
		foundryVersion: foundryVersion,
		systemID:       systemID,
		systemTitle:    systemTitle,
		systemVersion:  systemVersion,
		customName:     customName,
		publicUrl:      publicUrl,
		ipAddress:      remoteAddr,
		sendCh:         make(chan []byte, 1024),
		streamCh:       make(chan *outStream, 8),
		done:           make(chan struct{}),
		features:       features,
	}

	// Serializes writes: concurrent WebSocket writes panic.
	go c.writePump()

	return c
}

func (c *Client) writePump() {
	defer func() {
		c.failQueuedStreams()
		c.conn.Close()
	}()

	for {
		select {
		case msg := <-c.sendCh:
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Error().Err(err).Str("clientId", c.id).Msg("Write error")
				return
			}
		case s := <-c.streamCh:
			connErr, err := c.writeStream(s)
			s.done <- err
			if connErr {
				log.Error().Err(err).Str("clientId", c.id).Msg("Write error")
				return
			}
		case <-c.done:
			return
		}
	}
}

func (c *Client) Send(data any) bool {
	if !c.IsAlive() {
		return false
	}

	msg, err := json.Marshal(data)
	if err != nil {
		log.Error().Err(err).Str("clientId", c.id).Msg("Marshal error")
		return false
	}

	select {
	case c.sendCh <- msg:
		return true
	default:
		log.Warn().Str("clientId", c.id).Msg("Send channel full, dropping message")
		return false
	}
}

// SendStream queues one text message made of prefix, the bytes of body and
// suffix. The write pump reads body while it writes, thus the message is never
// in memory as a whole. The returned channel gets exactly one value when the
// pump no longer reads body: nil after a complete write, else the error. The
// caller must keep body readable until then.
func (c *Client) SendStream(prefix []byte, body io.Reader, suffix []byte) <-chan error {
	return c.SendStreamWithin(prefix, body, suffix, 0)
}

// SendStreamWithin is SendStream with a write deadline: the write fails when
// it does not end within timeout after the pump starts it. A failed write
// closes the connection. A timeout of 0 sets no deadline.
func (c *Client) SendStreamWithin(prefix []byte, body io.Reader, suffix []byte, timeout time.Duration) <-chan error {
	done := make(chan error, 1)
	if !c.IsAlive() {
		done <- errStreamNotSent
		return done
	}
	c.streamMu.Lock()
	defer c.streamMu.Unlock()
	if c.pumpExited {
		done <- errStreamNotSent
		return done
	}
	select {
	case c.streamCh <- &outStream{prefix: prefix, body: body, suffix: suffix, timeout: timeout, done: done}:
	default:
		done <- errStreamNotSent
	}
	return done
}

// writeStream writes one queued stream. connErr is true when the connection
// failed. A read error on body leaves the connection usable: the module gets a
// message that is not valid JSON and drops it.
func (c *Client) writeStream(s *outStream) (connErr bool, err error) {
	if s.timeout > 0 {
		c.conn.SetWriteDeadline(time.Now().Add(s.timeout))
		defer c.conn.SetWriteDeadline(time.Time{})
	}
	w, err := c.conn.NextWriter(websocket.TextMessage)
	if err != nil {
		return true, err
	}
	body := &errTrackingReader{r: s.body}
	if _, err = w.Write(s.prefix); err == nil {
		if _, err = io.Copy(w, body); err == nil {
			_, err = w.Write(s.suffix)
		}
	}
	closeErr := w.Close()
	if body.err != nil && closeErr == nil {
		return false, body.err
	}
	if err == nil {
		err = closeErr
	}
	return err != nil, err
}

// failQueuedStreams runs when the write pump stops. It reports an error for
// each stream that the pump did not take, and SendStream queues no more.
func (c *Client) failQueuedStreams() {
	c.streamMu.Lock()
	defer c.streamMu.Unlock()
	c.pumpExited = true
	for {
		select {
		case s := <-c.streamCh:
			s.done <- errStreamNotSent
		default:
			return
		}
	}
}

// errTrackingReader keeps the first read error that is not io.EOF.
type errTrackingReader struct {
	r   io.Reader
	err error
}

func (e *errTrackingReader) Read(p []byte) (int, error) {
	n, err := e.r.Read(p)
	if err != nil && err != io.EOF && e.err == nil {
		e.err = err
	}
	return n, err
}

func (c *Client) SendRaw(msg []byte) bool {
	if !c.IsAlive() {
		return false
	}
	select {
	case c.sendCh <- msg:
		return true
	default:
		return false
	}
}

func (c *Client) IsAlive() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connected
}

func (c *Client) UpdateLastSeen() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastSeen = time.Now()
}

func (c *Client) Disconnect() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.connected {
		c.connected = false
		close(c.done)
		c.conn.Close()
	}
}

// Done is closed when the client disconnects.
func (c *Client) Done() <-chan struct{} { return c.done }

// HasFeature reports whether the module named the feature when it connected.
func (c *Client) HasFeature(name string) bool { return c.features[name] }

// featureList gives the names of the set as a sorted comma list.
func featureList(set map[string]bool) string {
	names := make([]string, 0, len(set))
	for name, on := range set {
		if on {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return strings.Join(names, ",")
}

// StartChunkedUpload takes one of the MaxChunkedUploadsPerClient slots. It
// gives false when all are taken. EndChunkedUpload gives the slot back.
func (c *Client) StartChunkedUpload() bool {
	for {
		n := c.chunkedUploads.Load()
		if n >= MaxChunkedUploadsPerClient {
			return false
		}
		if c.chunkedUploads.CompareAndSwap(n, n+1) {
			return true
		}
	}
}

func (c *Client) EndChunkedUpload() { c.chunkedUploads.Add(-1) }

func (c *Client) SetConnectionTokenID(id int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.connectionTokenID = id
}

// ConnectionTokenID is 0 for a client whose token ID is not set.
func (c *Client) ConnectionTokenID() int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connectionTokenID
}

func (c *Client) ID() string                { return c.id }
func (c *Client) APIKey() string            { return c.apiKey }
func (c *Client) IPAddress() string         { return c.ipAddress }
func (c *Client) WorldID() string           { return c.worldID }
func (c *Client) WorldTitle() string        { return c.worldTitle }
func (c *Client) FoundryVersion() string    { return c.foundryVersion }
func (c *Client) SystemID() string          { return c.systemID }
func (c *Client) SystemTitle() string       { return c.systemTitle }
func (c *Client) SystemVersion() string     { return c.systemVersion }
func (c *Client) CustomName() string        { return c.customName }
func (c *Client) PublicUrl() string         { return c.publicUrl }
func (c *Client) TokenName() string         { return c.tokenName }
func (c *Client) ConnectedSince() time.Time { return c.connectedSince }
func (c *Client) Conn() *websocket.Conn     { return c.conn }

// LastSeen takes the lock: the read loop and the pong handler write the field.
func (c *Client) LastSeen() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastSeen
}

func (c *Client) Info(instanceID string) ClientInfo {
	return ClientInfo{
		ID:             c.id,
		InstanceID:     instanceID,
		LastSeen:       c.LastSeen().UnixMilli(),
		ConnectedSince: c.connectedSince.UnixMilli(),
		WorldID:        c.worldID,
		WorldTitle:     c.worldTitle,
		FoundryVersion: c.foundryVersion,
		SystemID:       c.systemID,
		SystemTitle:    c.systemTitle,
		SystemVersion:  c.systemVersion,
		CustomName:     c.customName,
		PublicUrl:      c.publicUrl,
		IPAddress:      c.ipAddress,
		TokenName:      c.tokenName,
	}
}
