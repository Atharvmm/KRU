package chat

import (
	"context"
	"fmt"
	"strings"

	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
	"github.com/Atharvmm/KRU/pkg/eventbus"
	"github.com/Atharvmm/KRU/pkg/moderation"
)

type Usecase struct {
	repo *Repository
	hub  *Hub
	bus  eventbus.Bus
}

func NewUsecase(repo *Repository, hub *Hub, bus eventbus.Bus) *Usecase {
	return &Usecase{repo: repo, hub: hub, bus: bus}
}

// Hub exposes the WebSocket hub (used by workers for presence checks).
func (u *Usecase) Hub() *Hub { return u.hub }

// ---------------------------------------------------------------- conversations

func (u *Usecase) List(ctx context.Context, userID uint64, typ, matchMode string, limit, offset int) ([]ConversationView, error) {
	rows, err := u.repo.ListForUser(ctx, userID, typ, matchMode, limit, offset)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.views(ctx, rows)
}

func (u *Usecase) Get(ctx context.Context, userID, convID uint64) (*ConversationView, error) {
	row, err := u.repo.GetForUser(ctx, userID, convID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("conversation not found")
		}
		return nil, apperror.Internal(err)
	}
	views, err := u.views(ctx, []Conversation{*row})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (u *Usecase) Messages(ctx context.Context, userID, convID, beforeID uint64, limit int) ([]Message, error) {
	if err := u.requireActive(ctx, convID, userID); err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	msgs, err := u.repo.Messages(ctx, convID, beforeID, limit)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if msgs == nil {
		msgs = []Message{}
	}
	return msgs, nil
}

// Send persists the message, fans it out in real time and emits message.sent.
func (u *Usecase) Send(ctx context.Context, userID, convID uint64, req SendRequest) (*Message, error) {
	if err := u.requireActive(ctx, convID, userID); err != nil {
		return nil, err
	}
	body := strings.TrimSpace(req.Body)
	if body == "" {
		return nil, apperror.Validation("message body is empty")
	}
	if err := moderation.Check(body); err != nil {
		return nil, err
	}
	typ := req.Type
	if typ == "" {
		typ = "text"
	}
	msg, err := u.repo.InsertMessage(ctx, convID, userID, typ, body)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	recipients, _ := u.repo.ActiveParticipantIDs(ctx, convID)
	u.hub.Broadcast(ctx, recipients, wsOutbound{Type: "message", ConversationID: convID, Message: msg})

	others := make([]uint64, 0, len(recipients))
	for _, r := range recipients {
		if r != userID {
			others = append(others, r)
		}
	}
	u.bus.Publish(ctx, eventbus.TopicMessageSent, map[string]any{
		"message_id": msg.ID, "conversation_id": convID, "sender_id": userID,
		"sender_name": derefStr(msg.SenderName), "recipient_ids": others, "preview": preview(body),
	})
	return msg, nil
}

func (u *Usecase) MarkRead(ctx context.Context, userID, convID, lastMessageID uint64) error {
	if err := u.requireActive(ctx, convID, userID); err != nil {
		return err
	}
	if err := u.repo.MarkRead(ctx, convID, userID, lastMessageID); err != nil {
		return apperror.Internal(err)
	}
	recipients, _ := u.repo.ActiveParticipantIDs(ctx, convID)
	u.hub.Broadcast(ctx, recipients, wsOutbound{Type: "read", ConversationID: convID, UserID: userID, LastMessageID: lastMessageID})
	return nil
}

func (u *Usecase) Typing(ctx context.Context, userID, convID uint64) {
	status, _, err := u.repo.MembershipStatus(ctx, convID, userID)
	if err != nil || status != "active" {
		return
	}
	recipients, _ := u.repo.ActiveParticipantIDs(ctx, convID)
	others := recipients[:0:0]
	for _, r := range recipients {
		if r != userID {
			others = append(others, r)
		}
	}
	u.hub.Broadcast(ctx, others, wsOutbound{Type: "typing", ConversationID: convID, UserID: userID})
}

// ---------------------------------------------------------------- groups

func (u *Usecase) CreateGroup(ctx context.Context, ownerID uint64, req CreateGroupRequest) (*ConversationView, error) {
	title := strings.TrimSpace(req.Title)
	if err := moderation.Check(title); err != nil {
		return nil, err
	}
	convID, err := u.repo.CreateGroup(ctx, ownerID, title, req.MemberIDs)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	u.notifyInvites(ctx, convID, ownerID, title, req.MemberIDs)
	return u.Get(ctx, ownerID, convID)
}

func (u *Usecase) Invite(ctx context.Context, userID, convID uint64, req InviteRequest) (*ConversationView, error) {
	conv, err := u.repo.GetForUser(ctx, userID, convID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("conversation not found")
		}
		return nil, apperror.Internal(err)
	}
	if conv.Type == "direct" {
		return nil, apperror.Validation("cannot invite people to a direct chat; create a group instead")
	}
	if conv.MyStatus != "active" {
		return nil, apperror.Forbidden("you are not an active member of this group")
	}
	if err := u.repo.Invite(ctx, convID, userID, req.UserIDs); err != nil {
		return nil, apperror.Internal(err)
	}
	u.notifyInvites(ctx, convID, userID, conv.Title.String, req.UserIDs)
	return u.Get(ctx, userID, convID)
}

// Respond lets an invited user accept or decline a group invitation.
func (u *Usecase) Respond(ctx context.Context, userID, convID uint64, accept bool) (*ConversationView, error) {
	ok, err := u.repo.Respond(ctx, convID, userID, accept)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if !ok {
		return nil, apperror.NotFound("no pending invitation for this conversation")
	}
	name := u.repo.UserName(ctx, userID)
	verb := "declined the invitation"
	if accept {
		verb = "joined the group"
	}
	if msg, err := u.repo.InsertSystemMessage(ctx, convID, fmt.Sprintf("%s %s.", name, verb)); err == nil {
		recipients, _ := u.repo.ActiveParticipantIDs(ctx, convID)
		u.hub.Broadcast(ctx, recipients, wsOutbound{Type: "message", ConversationID: convID, Message: msg})
	}
	if !accept {
		return &ConversationView{ID: convID, MyStatus: "declined"}, nil
	}
	return u.Get(ctx, userID, convID)
}

func (u *Usecase) Leave(ctx context.Context, userID, convID uint64) error {
	conv, err := u.repo.GetForUser(ctx, userID, convID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return apperror.NotFound("conversation not found")
		}
		return apperror.Internal(err)
	}
	if conv.Type == "direct" {
		return apperror.Validation("unmatch instead of leaving a direct chat")
	}
	if err := u.repo.Leave(ctx, convID, userID); err != nil {
		return apperror.Internal(err)
	}
	if msg, err := u.repo.InsertSystemMessage(ctx, convID, fmt.Sprintf("%s left the group.", u.repo.UserName(ctx, userID))); err == nil {
		recipients, _ := u.repo.ActiveParticipantIDs(ctx, convID)
		u.hub.Broadcast(ctx, recipients, wsOutbound{Type: "message", ConversationID: convID, Message: msg})
	}
	return nil
}

// ---------------------------------------------------------------- websocket dispatch

// HandleInbound processes a frame received from a socket for userID.
func (u *Usecase) HandleInbound(ctx context.Context, c *client, in wsInbound) {
	switch in.Type {
	case "ping":
		c.sendJSON(wsOutbound{Type: "pong"})
	case "send":
		if _, err := u.Send(ctx, c.userID, in.ConversationID, SendRequest{Body: in.Body}); err != nil {
			c.sendJSON(wsOutbound{Type: "error", ConversationID: in.ConversationID, Error: apperror.From(err).Message})
		}
	case "typing":
		u.Typing(ctx, c.userID, in.ConversationID)
	case "read":
		if err := u.MarkRead(ctx, c.userID, in.ConversationID, in.LastMessageID); err != nil {
			c.sendJSON(wsOutbound{Type: "error", ConversationID: in.ConversationID, Error: apperror.From(err).Message})
		}
	default:
		c.sendJSON(wsOutbound{Type: "error", Error: "unknown frame type: " + in.Type})
	}
}

// PushToUser sends an arbitrary event (e.g. a notification) to a user's sockets.
func (u *Usecase) PushToUser(ctx context.Context, userID uint64, typ string, payload any) {
	u.hub.Broadcast(ctx, []uint64{userID}, wsOutbound{Type: typ, Payload: payload})
}

// ---------------------------------------------------------------- helpers

func (u *Usecase) requireActive(ctx context.Context, convID, userID uint64) error {
	status, _, err := u.repo.MembershipStatus(ctx, convID, userID)
	if err != nil {
		return apperror.Internal(err)
	}
	switch status {
	case "active":
		return nil
	case "pending":
		return apperror.Forbidden("accept the invitation before participating")
	case "":
		return apperror.NotFound("conversation not found")
	default:
		return apperror.Forbidden("you are no longer part of this conversation")
	}
}

func (u *Usecase) notifyInvites(ctx context.Context, convID, inviterID uint64, title string, userIDs []uint64) {
	invitees := make([]uint64, 0, len(userIDs))
	for _, id := range userIDs {
		if id != inviterID {
			invitees = append(invitees, id)
		}
	}
	if len(invitees) == 0 {
		return
	}
	u.bus.Publish(ctx, eventbus.TopicGroupInvited, map[string]any{
		"conversation_id": convID, "inviter_id": inviterID, "inviter_name": u.repo.UserName(ctx, inviterID),
		"title": title, "user_ids": invitees,
	})
}

func (u *Usecase) views(ctx context.Context, rows []Conversation) ([]ConversationView, error) {
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	parts, err := u.repo.Participants(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	lasts, err := u.repo.LastMessages(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make([]ConversationView, 0, len(rows))
	for _, r := range rows {
		v := ConversationView{
			ID: r.ID, Type: r.Type, Title: r.Title.String, MyStatus: r.MyStatus, MyRole: r.MyRole,
			UnreadCount: r.UnreadCount, Participants: parts[r.ID], CreatedAt: r.CreatedAt,
			MatchMode: r.MatchMode.String, MatchContext: r.MatchContext.String,
		}
		if v.Participants == nil {
			v.Participants = []Participant{}
		}
		if r.LastMessageAt.Valid {
			t := r.LastMessageAt.Time
			v.LastMessageAt = &t
		}
		if lm, ok := lasts[r.ID]; ok {
			m := lm
			v.LastMessage = &m
		}
		if r.MatchID.Valid {
			v.MatchID = uint64(r.MatchID.Int64)
		}
		if r.TeamID.Valid {
			v.TeamID = uint64(r.TeamID.Int64)
		}
		out = append(out, v)
	}
	return out, nil
}

func preview(s string) string {
	if len(s) > 120 {
		return s[:117] + "..."
	}
	return s
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
