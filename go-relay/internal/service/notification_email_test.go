package service

import (
	"bufio"
	"net"
	"strings"
	"sync"
	"testing"
)

// fakeSMTP is an SMTP server that offers no AUTH, as an internal mail relay
// does. It records the commands that it gets.
type fakeSMTP struct {
	host string
	port int

	mu       sync.Mutex
	commands []string
}

func startFakeSMTP(t *testing.T) *fakeSMTP {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	addr := ln.Addr().(*net.TCPAddr)
	f := &fakeSMTP{host: "127.0.0.1", port: addr.Port}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(conn)
		}
	}()
	return f
}

func (f *fakeSMTP) serve(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	reply := func(s string) { conn.Write([]byte(s + "\r\n")) }
	reply("220 fake ESMTP")
	inData := false
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		line = strings.TrimRight(line, "\r\n")
		if inData {
			if line == "." {
				inData = false
				reply("250 OK")
			}
			continue
		}
		f.mu.Lock()
		f.commands = append(f.commands, line)
		f.mu.Unlock()
		verb := strings.ToUpper(strings.SplitN(line, " ", 2)[0])
		switch verb {
		case "EHLO", "HELO":
			reply("250 fake")
		case "AUTH":
			reply("503 AUTH is not available")
		case "DATA":
			inData = true
			reply("354 Go ahead")
		case "QUIT":
			reply("221 Bye")
			return
		default:
			reply("250 OK")
		}
	}
}

func (f *fakeSMTP) command(prefix string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, c := range f.commands {
		if strings.HasPrefix(strings.ToUpper(c), prefix) {
			return c
		}
	}
	return ""
}

// SMTP_FROM with a display name and a server with no AUTH both work for the
// verification mail. The notification mails must work with the same settings.
func TestNotificationEmailUsesTheAddressAndNoLoginWithoutAUser(t *testing.T) {
	sends := map[string]func(cfg *NotificationConfig) error{
		"alert mail": func(cfg *NotificationConfig) error {
			return sendEmail("owner@example.com", "Subject", "Body", cfg)
		},
		"connect mail": func(cfg *NotificationConfig) error {
			return sendEmailNotification("owner@example.com", cfg, ClientConnectionInfo{ClientID: "fvtt_1"}, "connect")
		},
	}
	for name, send := range sends {
		t.Run(name, func(t *testing.T) {
			smtpServer := startFakeSMTP(t)
			cfg := &NotificationConfig{
				SMTPHost: smtpServer.host,
				SMTPPort: smtpServer.port,
				SMTPFrom: "Relay <noreply@example.com>",
			}

			if err := send(cfg); err != nil {
				t.Fatalf("send: %v", err)
			}
			// The full line: with the display name in it the line also
			// has the text "<noreply@example.com>".
			if got := smtpServer.command("MAIL FROM"); got != "MAIL FROM:<noreply@example.com>" {
				t.Errorf("envelope sender line = %q, want the address only", got)
			}
			if got := smtpServer.command("AUTH"); got != "" {
				t.Errorf("the relay sent %q with no SMTP_USER", got)
			}
		})
	}
}
