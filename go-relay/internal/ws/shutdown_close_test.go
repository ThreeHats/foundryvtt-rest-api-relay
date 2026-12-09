package ws

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/model"
	"github.com/gorilla/websocket"
)

// readCloseCode reads until the peer closes and gives the close code.
func readCloseCode(t *testing.T, conn *websocket.Conn) int {
	t.Helper()
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			var ce *websocket.CloseError
			if errors.As(err, &ce) {
				return ce.Code
			}
			t.Fatalf("connection ended with no close frame: %v", err)
		}
	}
}

// TestCloseAllLocalSendsServerShutdownToModule checks that a module socket
// gets close code 4005 at shutdown, while the write pump sends data.
func TestCloseAllLocalSendsServerShutdownToModule(t *testing.T) {
	mgr := NewClientManager(nil, "shutdown-test")
	// The remove callback must see the shutdown, thus it sends no disconnect
	// notice for a world that connects again to another instance.
	sawShutdown := make(chan bool, 1)
	mgr.OnClientRemoved = func(string, string) {
		select {
		case sawShutdown <- mgr.ShuttingDown():
		default:
		}
	}
	added := make(chan *Client, 1)
	up := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := up.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("upgrade failed: %v", err)
			return
		}
		c, err := mgr.AddClient(conn, "shutdown-world", "acct", "", "w", "W", "13", "dnd5e", "DnD5e", "3.0.0", "", "")
		if err != nil {
			t.Errorf("AddClient failed: %v", err)
			return
		}
		added <- c
	}))
	defer srv.Close()

	module, _, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatalf("dial failed: %v", err)
	}
	defer module.Close()
	client := <-added

	// The pump writes data frames while the close frame goes out.
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		for {
			select {
			case <-stop:
				return
			default:
				client.Send(map[string]any{"type": "ping"})
				time.Sleep(100 * time.Microsecond)
			}
		}
	}()

	if n := mgr.CloseAllLocal(CloseServerShutdown, "Server shutting down"); n != 1 {
		t.Fatalf("closed %d connections, want 1", n)
	}
	if code := readCloseCode(t, module); code != CloseServerShutdown {
		t.Fatalf("close code = %d, want %d", code, CloseServerShutdown)
	}
	if client.IsAlive() {
		t.Fatal("the client is still alive after CloseAllLocal")
	}
	// The read loop of the /relay socket runs this when the socket closes.
	mgr.RemoveClientIfMatch("shutdown-world", client)
	select {
	case saw := <-sawShutdown:
		if !saw {
			t.Error("OnClientRemoved ran with ShuttingDown false")
		}
	case <-time.After(2 * time.Second):
		t.Error("OnClientRemoved did not run")
	}
}

// TestCloseAllLocalSendsServerShutdownToConsumer checks the /ws/api side.
func TestCloseAllLocalSendsServerShutdownToConsumer(t *testing.T) {
	rig := newClientAPIRig(t, "shutdown-consumer-world", scopedValidation(model.ScopeWorldInfo))

	if n := rig.mgr.CloseAllLocal(CloseServerShutdown, "Server shutting down"); n != 2 {
		t.Fatalf("closed %d connections, want 2 (module and consumer)", n)
	}
	if code := readCloseCode(t, rig.consumer); code != CloseServerShutdown {
		t.Fatalf("close code = %d, want %d", code, CloseServerShutdown)
	}
}
