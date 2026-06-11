package queue

import (
	"context"
	"sync"

	"github.com/rs/zerolog/log"
)

// Message is a recorded published message, used for test inspection via Drain.
type Message struct {
	Topic string
	Body  []byte
}

// MemoryQueue is a channel-based in-process queue for local dev and tests.
//
// Delivery is asynchronous: Publish enqueues onto each subscriber's channel and
// returns immediately. Each subscription runs a worker goroutine that invokes
// the handler, retrying up to MaxDeliveryAttempts before dead-lettering.
//
// Limitation: messages do not cross process boundaries. Running the API and the
// worker as separate processes locally requires Azure Service Bus instead.
type MemoryQueue struct {
	mu          sync.Mutex
	subscribers map[string][]chan []byte
	published   []Message // recorded for test inspection
	deadLetter  []Message
	bufferSize  int
}

func NewMemoryQueue() *MemoryQueue {
	return &MemoryQueue{
		subscribers: make(map[string][]chan []byte),
		bufferSize:  128,
	}
}

func (q *MemoryQueue) Publish(_ context.Context, topic string, message []byte) error {
	q.mu.Lock()
	q.published = append(q.published, Message{Topic: topic, Body: message})
	chans := append([]chan []byte(nil), q.subscribers[topic]...)
	q.mu.Unlock()

	for _, ch := range chans {
		// Copy the payload so concurrent handlers never share a backing array.
		buf := make([]byte, len(message))
		copy(buf, message)
		ch <- buf
	}
	return nil
}

func (q *MemoryQueue) Subscribe(ctx context.Context, topic string, handler Handler) error {
	ch := make(chan []byte, q.bufferSize)

	q.mu.Lock()
	q.subscribers[topic] = append(q.subscribers[topic], ch)
	q.mu.Unlock()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-ch:
				q.deliver(ctx, topic, handler, msg)
			}
		}
	}()
	return nil
}

// deliver invokes the handler with retries, dead-lettering on final failure.
func (q *MemoryQueue) deliver(ctx context.Context, topic string, handler Handler, msg []byte) {
	var lastErr error
	for attempt := 1; attempt <= MaxDeliveryAttempts; attempt++ {
		if err := handler(ctx, msg); err != nil {
			lastErr = err
			log.Ctx(ctx).Warn().
				Str("topic", topic).
				Int("attempt", attempt).
				Err(err).
				Msg("queue: handler failed, will retry")
			continue
		}
		return // success
	}

	log.Ctx(ctx).Error().
		Str("topic", topic).
		Err(lastErr).
		Msg("queue: message dead-lettered after max attempts")
	q.mu.Lock()
	q.deadLetter = append(q.deadLetter, Message{Topic: topic, Body: msg})
	q.mu.Unlock()
}

// ── Test inspection helpers ───────────────────────────────────────────────────

// Drain returns and clears all recorded published messages.
func (q *MemoryQueue) Drain() []Message {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := q.published
	q.published = nil
	return out
}

// DeadLettered returns a copy of the dead-letter queue.
func (q *MemoryQueue) DeadLettered() []Message {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]Message(nil), q.deadLetter...)
}
