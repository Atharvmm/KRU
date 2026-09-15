// Package worker hosts the background consumers that react to domain events
// (the "Background workers" box in the HLD). They run in-process for the MVP
// and are wired to the event bus in server bootstrap.
package worker

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	notifmodule "github.com/Atharvmm/KRU/internal/module/notification"
	"github.com/Atharvmm/KRU/pkg/eventbus"
	"github.com/Atharvmm/KRU/pkg/notification"
)

// Presence tells the worker whether a user has a live socket (skip email/push if online).
type Presence interface {
	IsOnline(userID uint64) bool
}

// Pusher pushes a real-time "notification" frame to a connected user.
type Pusher interface {
	PushToUser(ctx context.Context, userID uint64, typ string, payload any)
}

// NotificationWorker turns events into in-app notifications and outbound messages.
type NotificationWorker struct {
	repo     *notifmodule.Repository
	notifier notification.Notifier
	presence Presence
	pusher   Pusher
	log      *slog.Logger
	baseURL  string
}

func NewNotificationWorker(repo *notifmodule.Repository, n notification.Notifier, presence Presence, pusher Pusher, log *slog.Logger, baseURL string) *NotificationWorker {
	return &NotificationWorker{repo: repo, notifier: n, presence: presence, pusher: pusher, log: log, baseURL: baseURL}
}

// Register subscribes to all notification-worthy topics.
func (w *NotificationWorker) Register(bus eventbus.Bus) {
	bus.Subscribe(eventbus.TopicSwipeLiked, w.onSwipeLiked)
	bus.Subscribe(eventbus.TopicMatchCreated, w.onMatchCreated)
	bus.Subscribe(eventbus.TopicMessageSent, w.onMessageSent)
	bus.Subscribe(eventbus.TopicGroupInvited, w.onGroupInvited)
	bus.Subscribe(eventbus.TopicTeamInvited, w.onTeamInvited)
	bus.Subscribe(eventbus.TopicPasswordReset, w.onPasswordReset)
	bus.Subscribe(eventbus.TopicMatchCommitted, w.onMatchCommitted)
}

func (w *NotificationWorker) onSwipeLiked(ctx context.Context, e eventbus.Event) error {
	from := eventbus.Uint64(e.Payload, "from_user_id")
	to := eventbus.Uint64(e.Payload, "to_user_id")
	recips, err := w.repo.Recipients(ctx, []uint64{from, to})
	if err != nil {
		return err
	}
	fromName := recips[from].FullName
	title := fmt.Sprintf("%s wants to build with you", fromName)
	if eventbus.String(e.Payload, "action") == "super_like" {
		title = fmt.Sprintf("%s sent you a Super Build!", fromName)
	}
	body := "Open your Match tab to view their profile and respond."
	if note := eventbus.String(e.Payload, "note"); note != "" {
		body = fmt.Sprintf("\"%s\"", note)
	}
	return w.deliver(ctx, to, recips[to], e.Topic, title, body, map[string]any{
		"swipe_id": eventbus.Uint64(e.Payload, "swipe_id"), "from_user_id": from, "mode": eventbus.String(e.Payload, "mode"),
	}, true)
}

func (w *NotificationWorker) onMatchCreated(ctx context.Context, e eventbus.Event) error {
	ids := eventbus.Uint64s(e.Payload, "user_ids")
	if len(ids) != 2 {
		return nil
	}
	recips, err := w.repo.Recipients(ctx, ids)
	if err != nil {
		return err
	}
	data := map[string]any{
		"match_id": eventbus.Uint64(e.Payload, "match_id"), "conversation_id": eventbus.Uint64(e.Payload, "conversation_id"),
	}
	for i, uid := range ids {
		other := recips[ids[1-i]]
		title := fmt.Sprintf("It's a match with %s!", other.FullName)
		body := "You both want to build together. Start the conversation now."
		if err := w.deliver(ctx, uid, recips[uid], e.Topic, title, body, data, true); err != nil {
			w.log.Error("match notification failed", "user_id", uid, "err", err)
		}
	}
	return nil
}

func (w *NotificationWorker) onMessageSent(ctx context.Context, e eventbus.Event) error {
	recipients := eventbus.Uint64s(e.Payload, "recipient_ids")
	if len(recipients) == 0 {
		return nil
	}
	recips, err := w.repo.Recipients(ctx, recipients)
	if err != nil {
		return err
	}
	sender := eventbus.String(e.Payload, "sender_name")
	preview := eventbus.String(e.Payload, "preview")
	data := map[string]any{
		"conversation_id": eventbus.Uint64(e.Payload, "conversation_id"), "message_id": eventbus.Uint64(e.Payload, "message_id"),
	}
	for _, uid := range recipients {
		// Online users already received the message over the socket; only notify offline users.
		if w.presence != nil && w.presence.IsOnline(uid) {
			continue
		}
		if err := w.deliver(ctx, uid, recips[uid], e.Topic, fmt.Sprintf("New message from %s", sender), preview, data, false); err != nil {
			w.log.Error("message notification failed", "user_id", uid, "err", err)
		}
	}
	return nil
}

func (w *NotificationWorker) onGroupInvited(ctx context.Context, e eventbus.Event) error {
	return w.inviteFanout(ctx, e, "group",
		fmt.Sprintf("%s invited you to the group \"%s\"", eventbus.String(e.Payload, "inviter_name"), eventbus.String(e.Payload, "title")),
		"Accept or decline from your Messages tab.",
		map[string]any{"conversation_id": eventbus.Uint64(e.Payload, "conversation_id")})
}

func (w *NotificationWorker) onTeamInvited(ctx context.Context, e eventbus.Event) error {
	return w.inviteFanout(ctx, e, "team",
		fmt.Sprintf("You've been invited to join team \"%s\"", eventbus.String(e.Payload, "team_name")),
		"Accept to unlock the team chat and workspace.",
		map[string]any{"team_id": eventbus.Uint64(e.Payload, "team_id"), "conversation_id": eventbus.Uint64(e.Payload, "conversation_id")})
}

func (w *NotificationWorker) inviteFanout(ctx context.Context, e eventbus.Event, _ string, title, body string, data map[string]any) error {
	ids := eventbus.Uint64s(e.Payload, "user_ids")
	recips, err := w.repo.Recipients(ctx, ids)
	if err != nil {
		return err
	}
	for _, uid := range ids {
		if err := w.deliver(ctx, uid, recips[uid], e.Topic, title, body, data, true); err != nil {
			w.log.Error("invite notification failed", "user_id", uid, "err", err)
		}
	}
	return nil
}

func (w *NotificationWorker) onMatchCommitted(ctx context.Context, e eventbus.Event) error {
	me := eventbus.Uint64(e.Payload, "user_id")
	other := eventbus.Uint64(e.Payload, "other_user_id")
	recips, err := w.repo.Recipients(ctx, []uint64{me, other})
	if err != nil {
		return err
	}
	return w.deliver(ctx, other, recips[other], e.Topic,
		fmt.Sprintf("%s committed to building with you", recips[me].FullName),
		"Confirm your commitment from the match screen to make it official.",
		map[string]any{"match_id": eventbus.Uint64(e.Payload, "match_id")}, true)
}

// onPasswordReset is outbound-only (email); nothing is stored in the inbox.
func (w *NotificationWorker) onPasswordReset(ctx context.Context, e eventbus.Event) error {
	token := eventbus.String(e.Payload, "token")
	link := fmt.Sprintf("%s/app/#/reset-password?token=%s", w.baseURL, token)
	return w.notifier.Send(ctx, notification.Message{
		ToEmail: eventbus.String(e.Payload, "email"),
		ToName:  eventbus.String(e.Payload, "full_name"),
		Subject: "Reset your KRU password",
		Body: fmt.Sprintf("Hi %s,\n\nUse the link below to reset your password. It expires at %s.\n\n%s\n\nIf you didn't request this, ignore this email.",
			eventbus.String(e.Payload, "full_name"), eventbus.String(e.Payload, "expires_at"), link),
		Kind: e.Topic,
	})
}

// deliver writes the in-app row, pushes it over the socket if online and,
// when emailAlways or the user is offline, sends through the outbound notifier.
func (w *NotificationWorker) deliver(ctx context.Context, userID uint64, r notifmodule.Recipient, kind, title, body string, data map[string]any, emailAlways bool) error {
	id, err := w.repo.Create(ctx, userID, kind, title, body, data)
	if err != nil {
		return err
	}
	if w.pusher != nil {
		w.pusher.PushToUser(ctx, userID, "notification", map[string]any{
			"id": id, "type": kind, "title": title, "body": body, "data": data, "created_at": time.Now().UTC(),
		})
	}
	online := w.presence != nil && w.presence.IsOnline(userID)
	if (emailAlways || !online) && r.Email != "" {
		return w.notifier.Send(ctx, notification.Message{ToEmail: r.Email, ToName: r.FullName, Subject: title, Body: body, Kind: kind})
	}
	return nil
}
