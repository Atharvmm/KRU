// Package chat implements 1:1, group and team conversations. Messages are
// persisted to MySQL first (durability), then fanned out over a Redis pub/sub
// channel to every API instance, which forwards to locally connected WebSocket
// clients. Group and team chats reuse the exact same pipeline.
package chat

import (
	"database/sql"
	"time"
)

type Conversation struct {
	ID            uint64         `db:"id" json:"id"`
	Type          string         `db:"type" json:"type"`
	Title         sql.NullString `db:"title" json:"-"`
	CreatedBy     sql.NullInt64  `db:"created_by" json:"-"`
	LastMessageAt sql.NullTime   `db:"last_message_at" json:"-"`
	CreatedAt     time.Time      `db:"created_at" json:"created_at"`
	MyStatus      string         `db:"my_status" json:"my_status"`
	MyRole        string         `db:"my_role" json:"my_role"`
	UnreadCount   int            `db:"unread_count" json:"unread_count"`
	MatchMode     sql.NullString `db:"match_mode" json:"-"`
	MatchContext  sql.NullString `db:"match_context" json:"-"`
	MatchID       sql.NullInt64  `db:"match_id" json:"-"`
	TeamID        sql.NullInt64  `db:"team_id" json:"-"`
}

type Participant struct {
	UserID    uint64         `db:"user_id" json:"user_id"`
	FullName  string         `db:"full_name" json:"full_name"`
	AvatarURL sql.NullString `db:"avatar_url" json:"-"`
	Avatar    string         `json:"avatar_url,omitempty"`
	Role      string         `db:"role" json:"role"`
	Status    string         `db:"status" json:"status"`
	JoinedAt  time.Time      `db:"joined_at" json:"joined_at"`
}

type Message struct {
	ID             uint64        `db:"id" json:"id"`
	ConversationID uint64        `db:"conversation_id" json:"conversation_id"`
	SenderID       sql.NullInt64 `db:"sender_id" json:"-"`
	Sender         *uint64       `json:"sender_id,omitempty"`
	SenderName     *string       `db:"sender_name" json:"sender_name,omitempty"`
	Type           string        `db:"type" json:"type"`
	Body           string        `db:"body" json:"body"`
	CreatedAt      time.Time     `db:"created_at" json:"created_at"`
}

func (m *Message) normalize() {
	if m.SenderID.Valid {
		v := uint64(m.SenderID.Int64)
		m.Sender = &v
	}
}

type ConversationView struct {
	ID            uint64        `json:"id"`
	Type          string        `json:"type"`
	Title         string        `json:"title,omitempty"`
	MyStatus      string        `json:"my_status"`
	MyRole        string        `json:"my_role"`
	UnreadCount   int           `json:"unread_count"`
	LastMessage   *Message      `json:"last_message,omitempty"`
	LastMessageAt *time.Time    `json:"last_message_at,omitempty"`
	Participants  []Participant `json:"participants"`
	MatchID       uint64        `json:"match_id,omitempty"`
	MatchMode     string        `json:"match_mode,omitempty"`    // project | hackathon (direct chats)
	MatchContext  string        `json:"match_context,omitempty"` // general | project | hackathon
	TeamID        uint64        `json:"team_id,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
}

type SendRequest struct {
	Body string `json:"body" binding:"required,min=1,max=4000"`
	Type string `json:"type" binding:"omitempty,oneof=text pitch_prompt"`
}

type CreateGroupRequest struct {
	Title     string   `json:"title" binding:"required,min=2,max=160"`
	MemberIDs []uint64 `json:"member_ids" binding:"required,min=1,max=50"`
}

type InviteRequest struct {
	UserIDs []uint64 `json:"user_ids" binding:"required,min=1,max=50"`
}

type RespondRequest struct {
	Accept bool `json:"accept"`
}

type ReadRequest struct {
	LastMessageID uint64 `json:"last_message_id" binding:"required"`
}

// wsInbound is what clients send over the socket.
type wsInbound struct {
	Type           string `json:"type"` // send | typing | read | ping
	ConversationID uint64 `json:"conversation_id"`
	Body           string `json:"body,omitempty"`
	LastMessageID  uint64 `json:"last_message_id,omitempty"`
}

// wsOutbound is what the server pushes.
type wsOutbound struct {
	Type           string   `json:"type"` // message | typing | read | error | pong | notification
	ConversationID uint64   `json:"conversation_id,omitempty"`
	Message        *Message `json:"message,omitempty"`
	UserID         uint64   `json:"user_id,omitempty"`
	LastMessageID  uint64   `json:"last_message_id,omitempty"`
	Error          string   `json:"error,omitempty"`
	Payload        any      `json:"payload,omitempty"`
}

// fanout is the envelope published on Redis.
type fanout struct {
	Recipients []uint64   `json:"recipients"`
	Event      wsOutbound `json:"event"`
}

// PitchPrompts are the quick-start prompts shown in a fresh chat.
var PitchPrompts = []string{
	"Here's what I'm building and why it matters: ...",
	"What's your ideal role on a team, and what do you want to learn?",
	"How many hours a week can you realistically commit?",
	"Show me something you've shipped that you're proud of.",
	"What's the one thing this project must nail to succeed?",
	"Which hackathon deadline are we aiming for?",
}
