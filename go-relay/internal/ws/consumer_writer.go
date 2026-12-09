package ws

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// consumerWriter owns every write to one /ws/api socket.
//
// Two rules make it necessary. Concurrent gorilla writes panic, and the
// response goroutines, the read loop, the SSE fan-out and the interactive
// session handlers all write to the same connection. A direct write also
// blocks until the peer reads, thus a stalled consumer could hold a caller
// for an unbounded time.
//
// Writes queue on a bounded channel and one pump drains them, thus a send
// never blocks and never races.
type consumerWriter struct {
	conn      *websocket.Conn
	sendCh    chan []byte
	done      chan struct{}
	closeOnce sync.Once
}

const (
	// consumerSendQueue bounds the queue. A full queue means the peer stopped
	// reading, thus the writer closes the connection. A dropped message would
	// leave the peer waiting for a result that never comes.
	consumerSendQueue = 256
	// consumerWriteTimeout bounds one frame. It reclaims the pump and the
	// socket when the peer stops acknowledging.
	consumerWriteTimeout = 60 * time.Second
	// consumerOverflowReason is the close reason the peer gets on a full queue.
	consumerOverflowReason = "Send queue full: the client does not read its messages"
)

func newConsumerWriter(conn *websocket.Conn) *consumerWriter {
	w := &consumerWriter{
		conn:   conn,
		sendCh: make(chan []byte, consumerSendQueue),
		done:   make(chan struct{}),
	}
	go w.pump()
	return w
}

func (w *consumerWriter) pump() {
	for {
		select {
		case msg := <-w.sendCh:
			_ = w.conn.SetWriteDeadline(time.Now().Add(consumerWriteTimeout))
			if err := w.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				w.Close()
				return
			}
		case <-w.done:
			return
		}
	}
}

// SendJSON queues one message. It gives false when the connection is closed,
// the queue is full, or the value does not marshal. A full queue also closes
// the connection.
func (w *consumerWriter) SendJSON(data any) bool {
	if w == nil {
		return false
	}
	msg, err := json.Marshal(data)
	if err != nil {
		return false
	}
	select {
	case <-w.done:
		return false
	default:
	}
	select {
	case w.sendCh <- msg:
		return true
	case <-w.done:
		return false
	default:
		w.closeOverflow()
		return false
	}
}

// closeOverflow closes the connection with code 1013 (try again later). The
// close frame goes out on its own goroutine, because the peer does not read and
// the write can wait for its deadline.
func (w *consumerWriter) closeOverflow() {
	w.closeOnce.Do(func() {
		close(w.done)
		go func() {
			msg := websocket.FormatCloseMessage(websocket.CloseTryAgainLater, consumerOverflowReason)
			_ = w.conn.WriteControl(websocket.CloseMessage, msg, time.Now().Add(time.Second))
			w.conn.Close()
		}()
	})
}

// WriteControl is safe next to the pump: gorilla serializes control frames on
// its own lock.
func (w *consumerWriter) WriteControl(messageType int, data []byte, deadline time.Time) error {
	if w == nil {
		return nil
	}
	return w.conn.WriteControl(messageType, data, deadline)
}

// Close stops the pump and the socket. It is safe to call more than once.
func (w *consumerWriter) Close() {
	if w == nil {
		return
	}
	w.closeOnce.Do(func() {
		close(w.done)
		w.conn.Close()
	})
}
