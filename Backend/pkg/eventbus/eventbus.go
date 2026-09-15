// Package eventbus is a small in-process publish/subscribe bus. It stands in for
// the cloud Pub/Sub described in the HLD so that request handlers can emit domain
// events (match.created, message.sent, ...) and background workers can react to
// them asynchronously without coupling. Swap the implementation for Redis
// Streams / Pub/Sub later without touching the modules.
package eventbus

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

// Topics emitted across the application.
const (
	TopicProfileUpdated   = "profile.updated"
	TopicSwipeLiked       = "swipe.liked"
	TopicMatchCreated     = "match.created"
	TopicMessageSent      = "message.sent"
	TopicGroupInvited     = "group.invited"
	TopicTeamInvited      = "team.invited"
	TopicPasswordReset    = "auth.password_reset_requested"
	TopicHackathonJoined  = "hackathon.joined"
	TopicUserReported     = "user.reported"
	TopicMatchCommitted   = "match.committed"
	TopicConversationRead = "conversation.read"
)

// Event is the envelope delivered to subscribers.
type Event struct {
	Topic      string
	OccurredAt time.Time
	Payload    map[string]any
}

// Handler processes an event. Errors are logged, not retried (MVP).
type Handler func(ctx context.Context, e Event) error

// Bus is the publish/subscribe contract used by modules and workers.
type Bus interface {
	Publish(ctx context.Context, topic string, payload map[string]any)
	Subscribe(topic string, h Handler)
	Close()
}

type memoryBus struct {
	mu       sync.RWMutex
	subs     map[string][]Handler
	queue    chan Event
	wg       sync.WaitGroup
	log      *slog.Logger
	closed   bool
	closeMux sync.Once
}

// NewMemoryBus starts `workers` goroutines draining a buffered queue.
func NewMemoryBus(log *slog.Logger, workers, buffer int) Bus {
	if workers <= 0 {
		workers = 4
	}
	if buffer <= 0 {
		buffer = 1024
	}
	b := &memoryBus{
		subs:  make(map[string][]Handler),
		queue: make(chan Event, buffer),
		log:   log,
	}
	for i := 0; i < workers; i++ {
		b.wg.Add(1)
		go b.worker()
	}
	return b
}

func (b *memoryBus) worker() {
	defer b.wg.Done()
	for e := range b.queue {
		b.mu.RLock()
		handlers := append([]Handler(nil), b.subs[e.Topic]...)
		b.mu.RUnlock()
		for _, h := range handlers {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			func() {
				defer func() {
					if r := recover(); r != nil {
						b.log.Error("eventbus handler panic", "topic", e.Topic, "panic", r)
					}
				}()
				if err := h(ctx, e); err != nil {
					b.log.Error("eventbus handler failed", "topic", e.Topic, "err", err)
				}
			}()
			cancel()
		}
	}
}

func (b *memoryBus) Publish(_ context.Context, topic string, payload map[string]any) {
	b.mu.RLock()
	closed := b.closed
	b.mu.RUnlock()
	if closed {
		return
	}
	e := Event{Topic: topic, OccurredAt: time.Now().UTC(), Payload: payload}
	select {
	case b.queue <- e:
	default:
		// Never block a request path on a full queue; drop with a log line.
		b.log.Warn("eventbus queue full, dropping event", "topic", topic)
	}
}

func (b *memoryBus) Subscribe(topic string, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subs[topic] = append(b.subs[topic], h)
}

func (b *memoryBus) Close() {
	b.closeMux.Do(func() {
		b.mu.Lock()
		b.closed = true
		b.mu.Unlock()
		close(b.queue)
		b.wg.Wait()
	})
}

// Helpers to read typed values from payloads.

func Uint64(p map[string]any, key string) uint64 {
	switch v := p[key].(type) {
	case uint64:
		return v
	case int64:
		return uint64(v)
	case int:
		return uint64(v)
	case float64:
		return uint64(v)
	}
	return 0
}

func String(p map[string]any, key string) string {
	if v, ok := p[key].(string); ok {
		return v
	}
	return ""
}

func Uint64s(p map[string]any, key string) []uint64 {
	switch v := p[key].(type) {
	case []uint64:
		return v
	case []any:
		out := make([]uint64, 0, len(v))
		for _, x := range v {
			switch n := x.(type) {
			case uint64:
				out = append(out, n)
			case float64:
				out = append(out, uint64(n))
			case int:
				out = append(out, uint64(n))
			}
		}
		return out
	}
	return nil
}
