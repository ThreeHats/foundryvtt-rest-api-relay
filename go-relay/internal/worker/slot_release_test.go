package worker

// Checks that the headless manager gives back fleet-wide slots, and that it
// does not hold m.mu while it talks to Redis. A fake server can hold ZREM and DEL.

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/config"
	"github.com/ThreeHats/foundryvtt-rest-api-relay/go-relay/internal/ws"
)

type fakeRedis struct {
	cmds    chan []string
	release chan struct{}
	stall   bool
	once    sync.Once
}

func (f *fakeRedis) letGo() {
	f.once.Do(func() { close(f.release) })
}

func startFakeRedis(t *testing.T, stall bool) (*fakeRedis, *config.RedisClient) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	f := &fakeRedis{cmds: make(chan []string, 64), release: make(chan struct{}), stall: stall}
	t.Cleanup(func() {
		f.letGo()
		ln.Close()
	})
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(conn)
		}
	}()

	rc, err := config.NewRedisClient(&config.Config{RedisURL: "redis://" + ln.Addr().String()})
	if err != nil || rc == nil {
		t.Fatalf("connect to the fake Redis: %v", err)
	}
	t.Cleanup(func() { rc.Close() })
	return f, rc
}

func (f *fakeRedis) serve(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		args, err := readCommand(r)
		if err != nil {
			return
		}
		name := strings.ToUpper(args[0])
		switch name {
		case "PING":
			io.WriteString(conn, "+PONG\r\n")
		case "ZREM", "DEL", "ZADD":
			select {
			case f.cmds <- args:
			default:
			}
			if f.stall {
				<-f.release
			}
			io.WriteString(conn, ":1\r\n")
		default:
			io.WriteString(conn, "-ERR unknown command '"+name+"'\r\n")
		}
	}
}

func readCommand(r *bufio.Reader) ([]string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(line, "*") {
		return nil, fmt.Errorf("unexpected line %q", line)
	}
	n, err := strconv.Atoi(strings.TrimSpace(line[1:]))
	if err != nil {
		return nil, err
	}
	args := make([]string, 0, n)
	for i := 0; i < n; i++ {
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		size, err := strconv.Atoi(strings.TrimSpace(header[1:]))
		if err != nil {
			return nil, err
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		args = append(args, string(buf[:size]))
	}
	return args, nil
}

func (f *fakeRedis) waitFor(t *testing.T, cmd, member string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case args := <-f.cmds:
			if strings.EqualFold(args[0], cmd) && (member == "" || args[len(args)-1] == member) {
				return
			}
		case <-deadline:
			t.Fatalf("Redis did not receive %s %s", cmd, member)
		}
	}
}

func slotTestManager(rc *config.RedisClient) *HeadlessManager {
	m := newCapTestManager(0)
	m.redis = rc
	m.clientManager = ws.NewClientManager(nil, "test")
	return m
}

func addGoneSession(m *HeadlessManager, sessionID string) {
	m.sessions[sessionID] = &HeadlessSession{
		SessionID:     sessionID,
		ClientID:      "fvtt_" + sessionID,
		APIKey:        "acct-a",
		ContextCancel: func() {},
	}
	m.globalSlots = map[string]string{sessionID: "acct-a"}
}

// The prune removes a session whose client is gone. It must also give back the
// fleet-wide slot of that session.
func TestStalePruneReleasesTheFleetSlot(t *testing.T) {
	f, rc := startFakeRedis(t, false)
	m := slotTestManager(rc)
	addGoneSession(m, "gone")

	if _, err := m.reserveSessionSlot("acct-a"); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	f.waitFor(t, "ZREM", "gone")
	if _, held := m.globalSlots["gone"]; held {
		t.Error("the pruned session still holds its fleet-wide slot")
	}
}

func TestShutdownReleasesTheFleetSlots(t *testing.T) {
	f, rc := startFakeRedis(t, false)
	m := slotTestManager(rc)
	addGoneSession(m, "live")

	m.Shutdown()
	f.waitFor(t, "ZREM", "live")
	if len(m.globalSlots) != 0 {
		t.Errorf("Shutdown left %d fleet-wide slots held", len(m.globalSlots))
	}
}

// Each path that releases a slot must leave m.mu free while Redis is slow, so
// a launch on the same instance does not wait for Redis.
func TestSlowRedisDoesNotHoldTheLock(t *testing.T) {
	cases := map[string]struct {
		cmd string
		run func(m *HeadlessManager)
	}{
		"client disconnect": {"DEL", func(m *HeadlessManager) { m.OnClientDisconnected("fvtt_s1") }},
		"stale prune":       {"ZREM", func(m *HeadlessManager) { m.reserveSessionSlot("acct-a") }},
		"shutdown":          {"ZREM", func(m *HeadlessManager) { m.Shutdown() }},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f, rc := startFakeRedis(t, true)
			m := slotTestManager(rc)
			addGoneSession(m, "s1")

			done := make(chan struct{})
			go func() {
				tc.run(m)
				close(done)
			}()
			f.waitFor(t, tc.cmd, "")

			if !m.mu.TryLock() {
				t.Fatal("m.mu is held while Redis is slow")
			}
			m.mu.Unlock()

			f.letGo()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("the release did not finish after Redis answered")
			}
		})
	}
}
