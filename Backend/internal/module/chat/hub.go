package chat

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/Atharvmm/KRU/pkg/cache"
)

const (
	redisChannel   = "kru:chat:events"
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 8 * 1024
	sendBuffer     = 64
)

// Hub tracks local WebSocket connections per user and bridges them to Redis
// pub/sub so multiple API instances can each deliver to their own sockets.
type Hub struct {
	mu    sync.RWMutex
	conns map[uint64]map[*client]struct{}
	cache *cache.Cache
	log   *slog.Logger
}

type client struct {
	userID uint64
	conn   *websocket.Conn
	send   chan []byte
	hub    *Hub
	once   sync.Once
}

func NewHub(c *cache.Cache, log *slog.Logger) *Hub {
	return &Hub{conns: make(map[uint64]map[*client]struct{}), cache: c, log: log}
}

// Run subscribes to the Redis channel and forwards events to local clients until ctx ends.
func (h *Hub) Run(ctx context.Context) {
	sub := h.cache.Subscribe(ctx, redisChannel)
	defer sub.Close()
	ch := sub.Channel()
	h.log.Info("chat hub subscribed", "channel", redisChannel)
	for {
		select {
		case <-ctx.Done():
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			var f fanout
			if err := json.Unmarshal([]byte(msg.Payload), &f); err != nil {
				h.log.Warn("chat hub: bad payload", "err", err)
				continue
			}
			raw, _ := json.Marshal(f.Event)
			h.deliverLocal(f.Recipients, raw)
		}
	}
}

// Broadcast publishes an event for the given recipients to every instance.
func (h *Hub) Broadcast(ctx context.Context, recipients []uint64, ev wsOutbound) {
	if len(recipients) == 0 {
		return
	}
	if err := h.cache.Publish(ctx, redisChannel, fanout{Recipients: recipients, Event: ev}); err != nil {
		// Redis down: still deliver to local sockets so single-instance dev keeps working.
		h.log.Warn("chat hub: publish failed, delivering locally", "err", err)
		raw, _ := json.Marshal(ev)
		h.deliverLocal(recipients, raw)
	}
}

// IsOnline reports whether the user has a live socket on this instance.
func (h *Hub) IsOnline(userID uint64) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.conns[userID]) > 0
}

func (h *Hub) deliverLocal(recipients []uint64, raw []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, uid := range recipients {
		for c := range h.conns[uid] {
			select {
			case c.send <- raw:
			default:
				// slow consumer; drop the connection rather than block everyone
				go c.close()
			}
		}
	}
}

func (h *Hub) register(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.conns[c.userID] == nil {
		h.conns[c.userID] = make(map[*client]struct{})
	}
	h.conns[c.userID][c] = struct{}{}
}

func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if set, ok := h.conns[c.userID]; ok {
		delete(set, c)
		if len(set) == 0 {
			delete(h.conns, c.userID)
		}
	}
}

// ---- client pumps ----

func (c *client) close() {
	c.once.Do(func() {
		c.hub.unregister(c)
		close(c.send)
		_ = c.conn.Close()
	})
}

func (c *client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.close()
	}()
	for {
		select {
		case msg, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// readPump reads client frames and hands them to onMessage.
func (c *client) readPump(onMessage func(in wsInbound)) {
	defer c.close()
	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})
	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			return
		}
		var in wsInbound
		if err := json.Unmarshal(raw, &in); err != nil {
			c.sendJSON(wsOutbound{Type: "error", Error: "invalid json"})
			continue
		}
		onMessage(in)
	}
}

func (c *client) sendJSON(v wsOutbound) {
	raw, _ := json.Marshal(v)
	select {
	case c.send <- raw:
	default:
	}
}
