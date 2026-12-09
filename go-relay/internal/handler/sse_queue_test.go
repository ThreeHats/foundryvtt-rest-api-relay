package handler

import (
	"sync"
	"testing"
	"time"
)

// The queue must never block the fan-out, whatever the subscriber does.
func TestEnqueueSSEDropsWhenTheQueueIsFull(t *testing.T) {
	conn := new(struct{ id int })
	frames, release := registerSSEQueue(conn)
	defer release()

	for i := 0; i < sseQueueDepth*4; i++ {
		EnqueueSSE(conn, "event: x\ndata: 1\n\n")
	}

	if got := len(frames); got != sseQueueDepth {
		t.Fatalf("queue holds %d frames, want %d", got, sseQueueDepth)
	}
}

func TestEnqueueSSEAfterReleaseIsANoOp(t *testing.T) {
	conn := new(struct{ id int })
	_, release := registerSSEQueue(conn)
	release()

	// Must not panic and must not store anything.
	EnqueueSSE(conn, "event: x\ndata: 1\n\n")

	if _, ok := sseQueues.Load(conn); ok {
		t.Fatal("the queue is still registered after release")
	}
}

// Two connections must not share a queue.
func TestSSEQueuesArePerConnection(t *testing.T) {
	a := new(struct{ id int })
	b := new(struct{ id int })
	framesA, releaseA := registerSSEQueue(a)
	defer releaseA()
	framesB, releaseB := registerSSEQueue(b)
	defer releaseB()

	EnqueueSSE(a, "for-a")

	if len(framesA) != 1 || len(framesB) != 0 {
		t.Fatalf("frames went to the wrong queue: a=%d b=%d", len(framesA), len(framesB))
	}
	if got := <-framesA; got != "for-a" {
		t.Fatalf("got %q, want %q", got, "for-a")
	}
}

// Run with -race: the fan-out enqueues while subscribers come and go.
//
// EnqueueSSE drops a frame when a queue is full, thus an exact count is not a
// contract and this test must not wait for one. What must hold: the fan-out
// never blocks, a release during the fan-out is safe, and a subscriber that
// stays gets at least one full queue of frames. Every wait has a deadline, so
// a regression fails the test instead of hanging it.
func TestSSEQueueConcurrentUse(t *testing.T) {
	const subscribers = 8 // even index stays to the end, odd index releases early
	const events = 200
	// The frame deadline must stay below the test deadline. A stuck subscriber
	// then leaves before the wait below gives up.
	const frameDeadline = 15 * time.Second
	const testDeadline = 30 * time.Second

	if events <= sseQueueDepth {
		t.Fatalf("events (%d) must be more than the queue depth (%d)", events, sseQueueDepth)
	}

	conns := make([]*struct{ id int }, subscribers)
	counts := make([]int, subscribers) // one writer per element
	fanOutDone := make(chan struct{})
	var wg sync.WaitGroup

	for i := range conns {
		conns[i] = &struct{ id int }{id: i}
		frames, release := registerSSEQueue(conns[i])

		wg.Add(1)
		go func(i int, frames <-chan string, release func()) {
			defer wg.Done()
			defer release()
			early := i%2 == 1
			timeout := time.NewTimer(frameDeadline)
			defer timeout.Stop()

			for {
				if early && counts[i] >= 4 {
					return // release while the fan-out still runs
				}
				select {
				case <-frames:
					counts[i]++
				case <-fanOutDone:
					// No producer is left, thus take what stayed in the queue.
					for {
						select {
						case <-frames:
							counts[i]++
						default:
							return
						}
					}
				case <-timeout.C:
					t.Errorf("subscriber %d got no frame in %s", i, frameDeadline)
					return
				}
			}
		}(i, frames, release)
	}

	fanOutEnded := make(chan struct{})
	go func() {
		defer close(fanOutEnded)
		for range events {
			for _, c := range conns {
				EnqueueSSE(c, "event: x\ndata: 1\n\n")
			}
		}
	}()

	blocked := false
	select {
	case <-fanOutEnded:
	case <-time.After(testDeadline):
		blocked = true
	}
	// Release the subscribers first, whatever the fan-out did.
	close(fanOutDone)

	if !waitTimeout(&wg, testDeadline) {
		t.Fatalf("the subscribers did not stop in %s", testDeadline)
	}
	if blocked {
		t.Fatalf("the fan-out did not end in %s; EnqueueSSE must never block", testDeadline)
	}

	for i, c := range conns {
		if _, ok := sseQueues.Load(c); ok {
			t.Errorf("the queue of subscriber %d outlived it", i)
		}
		if counts[i] == 0 {
			t.Errorf("subscriber %d got no frames", i)
		}
		if counts[i] > events {
			t.Errorf("subscriber %d got %d frames, more than the %d sent", i, counts[i], events)
		}
	}

	// A drop needs a full queue, thus a subscriber that stays to the end takes
	// at least sseQueueDepth frames however slow the machine is.
	for i := 0; i < subscribers; i += 2 {
		if counts[i] < sseQueueDepth {
			t.Errorf("subscriber %d got %d frames, want the queue depth %d or more", i, counts[i], sseQueueDepth)
		}
	}
}

// waitTimeout gives false when wg is not done before d.
func waitTimeout(wg *sync.WaitGroup, d time.Duration) bool {
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return true
	case <-time.After(d):
		return false
	}
}
