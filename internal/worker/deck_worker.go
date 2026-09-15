package worker

import (
	"context"
	"log/slog"

	"github.com/Atharvmm/KRU/pkg/eventbus"
)

// DeckInvalidator drops a user's cached recommendation pools.
type DeckInvalidator interface {
	Invalidate(ctx context.Context, userID uint64) error
}

// DeckWorker keeps the Redis candidate pools fresh: when a profile changes or a
// user joins a hackathon, their own deck must be recomputed (their inputs to the
// scorer changed). Other users' decks pick the change up on natural TTL expiry.
type DeckWorker struct {
	decks DeckInvalidator
	log   *slog.Logger
}

func NewDeckWorker(decks DeckInvalidator, log *slog.Logger) *DeckWorker {
	return &DeckWorker{decks: decks, log: log}
}

func (w *DeckWorker) Register(bus eventbus.Bus) {
	bus.Subscribe(eventbus.TopicProfileUpdated, w.invalidateOwner)
	bus.Subscribe(eventbus.TopicHackathonJoined, w.invalidateOwner)
	bus.Subscribe(eventbus.TopicMatchCreated, w.invalidateMatched)
}

func (w *DeckWorker) invalidateOwner(ctx context.Context, e eventbus.Event) error {
	uid := eventbus.Uint64(e.Payload, "user_id")
	if uid == 0 {
		return nil
	}
	return w.decks.Invalidate(ctx, uid)
}

func (w *DeckWorker) invalidateMatched(ctx context.Context, e eventbus.Event) error {
	for _, uid := range eventbus.Uint64s(e.Payload, "user_ids") {
		if err := w.decks.Invalidate(ctx, uid); err != nil {
			w.log.Warn("deck invalidate failed", "user_id", uid, "err", err)
		}
	}
	return nil
}
