package queue_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/beaverdam/beaverdam/internal/queue"
)

// waitFor polls cond until true or the deadline elapses.
func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met within timeout")
}

func TestMemoryQueueDelivers(t *testing.T) {
	q := queue.NewMemoryQueue()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var got [][]byte
	var mu sync.Mutex
	err := q.Subscribe(ctx, "topic.a", func(_ context.Context, msg []byte) error {
		mu.Lock()
		got = append(got, msg)
		mu.Unlock()
		return nil
	})
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	_ = q.Publish(ctx, "topic.a", []byte("hello"))

	waitFor(t, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(got) == 1
	})
	if string(got[0]) != "hello" {
		t.Errorf("payload: got %q want hello", got[0])
	}
}

func TestMemoryQueueRetryThenDeadLetter(t *testing.T) {
	q := queue.NewMemoryQueue()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var attempts int32
	err := q.Subscribe(ctx, "topic.fail", func(_ context.Context, _ []byte) error {
		atomic.AddInt32(&attempts, 1)
		return errors.New("always fails")
	})
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}

	_ = q.Publish(ctx, "topic.fail", []byte("doomed"))

	// Handler retried MaxDeliveryAttempts times, then dead-lettered.
	waitFor(t, func() bool { return len(q.DeadLettered()) == 1 })

	if n := atomic.LoadInt32(&attempts); n != int32(queue.MaxDeliveryAttempts) {
		t.Errorf("attempts: got %d want %d", n, queue.MaxDeliveryAttempts)
	}
	if dl := q.DeadLettered(); len(dl) != 1 || dl[0].Topic != "topic.fail" {
		t.Errorf("dead-letter: got %v", dl)
	}
}

func TestMemoryQueueDrainRecordsPublishes(t *testing.T) {
	q := queue.NewMemoryQueue()
	_ = q.Publish(context.Background(), "t1", []byte("a"))
	_ = q.Publish(context.Background(), "t2", []byte("b"))

	msgs := q.Drain()
	if len(msgs) != 2 {
		t.Fatalf("drain: got %d want 2", len(msgs))
	}
	if msgs[0].Topic != "t1" || msgs[1].Topic != "t2" {
		t.Errorf("topics: got %s,%s", msgs[0].Topic, msgs[1].Topic)
	}
	// Drain clears.
	if len(q.Drain()) != 0 {
		t.Error("drain did not clear recorded messages")
	}
}
