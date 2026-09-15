// Package notification defines the outbound notification contract (email / push)
// and ships two implementations: a console notifier for local development and
// an SMTP notifier. In-app notifications are persisted by the notification module.
package notification

import (
	"context"
	"log/slog"
)

// Message is a channel-agnostic outbound notification.
type Message struct {
	ToEmail string
	ToName  string
	Subject string
	Body    string // plain text
	Kind    string // e.g. match.created, message.sent
}

// Notifier delivers a message via some external channel.
type Notifier interface {
	Send(ctx context.Context, msg Message) error
}

// ConsoleNotifier logs the message instead of sending it. Default for local dev.
type ConsoleNotifier struct {
	log *slog.Logger
}

func NewConsole(log *slog.Logger) *ConsoleNotifier { return &ConsoleNotifier{log: log} }

func (c *ConsoleNotifier) Send(_ context.Context, msg Message) error {
	c.log.Info("[notification]",
		"kind", msg.Kind,
		"to", msg.ToEmail,
		"subject", msg.Subject,
		"body", msg.Body,
	)
	return nil
}

// Multi fans a message out to several notifiers, returning the first error.
type Multi []Notifier

func (m Multi) Send(ctx context.Context, msg Message) error {
	var first error
	for _, n := range m {
		if err := n.Send(ctx, msg); err != nil && first == nil {
			first = err
		}
	}
	return first
}
