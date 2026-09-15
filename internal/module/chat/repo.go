package chat

import (
	"context"

	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/pkg/database/mysql"
)

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

const convCols = `c.id, c.type, c.title, c.created_by, c.last_message_at, c.created_at,
	cp.status AS my_status, cp.role AS my_role,
	(SELECT COUNT(*) FROM messages m WHERE m.conversation_id = c.id AND m.id > cp.last_read_message_id AND (m.sender_id IS NULL OR m.sender_id <> cp.user_id)) AS unread_count,
	(SELECT mt.mode FROM matches mt WHERE mt.conversation_id = c.id LIMIT 1) AS match_mode,
	(SELECT mt.context_type FROM matches mt WHERE mt.conversation_id = c.id LIMIT 1) AS match_context,
	(SELECT mt.id FROM matches mt WHERE mt.conversation_id = c.id LIMIT 1) AS match_id,
	(SELECT t.id FROM teams t WHERE t.conversation_id = c.id LIMIT 1) AS team_id`

// ListForUser returns conversations where the user is active or pending (invited).
func (r *Repository) ListForUser(ctx context.Context, userID uint64, typ, matchMode string, limit, offset int) ([]Conversation, error) {
	var out []Conversation
	err := r.db.SelectContext(ctx, &out, `SELECT `+convCols+` FROM conversations c
		JOIN conversation_participants cp ON cp.conversation_id = c.id AND cp.user_id = ?
		WHERE cp.status IN ('active','pending')
		  AND (? = '' OR c.type = ?)
		  AND (? = '' OR EXISTS (SELECT 1 FROM matches mt WHERE mt.conversation_id = c.id AND mt.mode = ?))
		ORDER BY COALESCE(c.last_message_at, c.created_at) DESC
		LIMIT ? OFFSET ?`, userID, typ, typ, matchMode, matchMode, limit, offset)
	return out, err
}

func (r *Repository) GetForUser(ctx context.Context, userID, convID uint64) (*Conversation, error) {
	var c Conversation
	err := r.db.GetContext(ctx, &c, `SELECT `+convCols+` FROM conversations c
		JOIN conversation_participants cp ON cp.conversation_id = c.id AND cp.user_id = ?
		WHERE c.id = ?`, userID, convID)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repository) Participants(ctx context.Context, convIDs []uint64) (map[uint64][]Participant, error) {
	out := map[uint64][]Participant{}
	if len(convIDs) == 0 {
		return out, nil
	}
	type row struct {
		ConvID uint64 `db:"conversation_id"`
		Participant
	}
	q, args, _ := sqlx.In(`SELECT cp.conversation_id, cp.user_id, u.full_name, u.avatar_url, cp.role, cp.status, cp.joined_at
		FROM conversation_participants cp JOIN users u ON u.id = cp.user_id
		WHERE cp.conversation_id IN (?) AND cp.status IN ('active','pending') ORDER BY cp.joined_at`, convIDs)
	var rows []row
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	for _, rw := range rows {
		rw.Participant.Avatar = rw.Participant.AvatarURL.String
		out[rw.ConvID] = append(out[rw.ConvID], rw.Participant)
	}
	return out, nil
}

// ActiveParticipantIDs returns users who should receive real-time events.
func (r *Repository) ActiveParticipantIDs(ctx context.Context, convID uint64) ([]uint64, error) {
	var ids []uint64
	err := r.db.SelectContext(ctx, &ids, `SELECT user_id FROM conversation_participants WHERE conversation_id = ? AND status = 'active'`, convID)
	return ids, err
}

func (r *Repository) LastMessages(ctx context.Context, convIDs []uint64) (map[uint64]Message, error) {
	out := map[uint64]Message{}
	if len(convIDs) == 0 {
		return out, nil
	}
	q, args, _ := sqlx.In(`SELECT m.id, m.conversation_id, m.sender_id, u.full_name AS sender_name, m.type, m.body, m.created_at
		FROM messages m LEFT JOIN users u ON u.id = m.sender_id
		WHERE m.id IN (SELECT MAX(id) FROM messages WHERE conversation_id IN (?) GROUP BY conversation_id)`, convIDs)
	var rows []Message
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	for _, m := range rows {
		m.normalize()
		out[m.ConversationID] = m
	}
	return out, nil
}

// Messages pages backwards: newest first, before a given id (0 = latest).
func (r *Repository) Messages(ctx context.Context, convID, beforeID uint64, limit int) ([]Message, error) {
	var rows []Message
	err := r.db.SelectContext(ctx, &rows, `SELECT m.id, m.conversation_id, m.sender_id, u.full_name AS sender_name, m.type, m.body, m.created_at
		FROM messages m LEFT JOIN users u ON u.id = m.sender_id
		WHERE m.conversation_id = ? AND (? = 0 OR m.id < ?)
		ORDER BY m.id DESC LIMIT ?`, convID, beforeID, beforeID, limit)
	for i := range rows {
		rows[i].normalize()
	}
	return rows, err
}

// InsertMessage persists the message and bumps the conversation's last_message_at.
func (r *Repository) InsertMessage(ctx context.Context, convID, senderID uint64, typ, body string) (*Message, error) {
	var msg Message
	err := mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO messages (conversation_id, sender_id, type, body) VALUES (?, ?, ?, ?)`, convID, senderID, typ, body)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		if _, err := tx.ExecContext(ctx, `UPDATE conversations SET last_message_at = NOW(3) WHERE id = ?`, convID); err != nil {
			return err
		}
		// Sender has read their own message.
		if _, err := tx.ExecContext(ctx, `UPDATE conversation_participants SET last_read_message_id = ? WHERE conversation_id = ? AND user_id = ?`, id, convID, senderID); err != nil {
			return err
		}
		return tx.GetContext(ctx, &msg, `SELECT m.id, m.conversation_id, m.sender_id, u.full_name AS sender_name, m.type, m.body, m.created_at
			FROM messages m LEFT JOIN users u ON u.id = m.sender_id WHERE m.id = ?`, id)
	})
	if err != nil {
		return nil, err
	}
	msg.normalize()
	return &msg, nil
}

func (r *Repository) MarkRead(ctx context.Context, convID, userID, lastMessageID uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE conversation_participants SET last_read_message_id = GREATEST(last_read_message_id, ?)
		WHERE conversation_id = ? AND user_id = ?`, lastMessageID, convID, userID)
	return err
}

// ---- groups ----

func (r *Repository) CreateGroup(ctx context.Context, ownerID uint64, title string, memberIDs []uint64) (uint64, error) {
	var convID uint64
	err := mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO conversations (type, title, created_by) VALUES ('group', ?, ?)`, title, ownerID)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		convID = uint64(id)
		if _, err := tx.ExecContext(ctx, `INSERT INTO conversation_participants (conversation_id, user_id, role, status) VALUES (?, ?, 'owner', 'active')`, convID, ownerID); err != nil {
			return err
		}
		for _, m := range memberIDs {
			if m == ownerID {
				continue
			}
			if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO conversation_participants (conversation_id, user_id, role, status, invited_by) VALUES (?, ?, 'member', 'pending', ?)`, convID, m, ownerID); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO messages (conversation_id, sender_id, type, body) VALUES (?, NULL, 'system', ?)`, convID, "Group created. Invited members can accept or decline to join.")
		return err
	})
	return convID, err
}

func (r *Repository) Invite(ctx context.Context, convID, inviterID uint64, userIDs []uint64) error {
	for _, uid := range userIDs {
		if _, err := r.db.ExecContext(ctx, `INSERT INTO conversation_participants (conversation_id, user_id, role, status, invited_by)
			VALUES (?, ?, 'member', 'pending', ?)
			ON DUPLICATE KEY UPDATE status = IF(status IN ('declined','left'), 'pending', status), invited_by = VALUES(invited_by)`,
			convID, uid, inviterID); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) Respond(ctx context.Context, convID, userID uint64, accept bool) (bool, error) {
	status := "declined"
	if accept {
		status = "active"
	}
	res, err := r.db.ExecContext(ctx, `UPDATE conversation_participants SET status = ?, joined_at = IF(? = 'active', NOW(), joined_at)
		WHERE conversation_id = ? AND user_id = ? AND status = 'pending'`, status, status, convID, userID)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *Repository) Leave(ctx context.Context, convID, userID uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE conversation_participants SET status = 'left' WHERE conversation_id = ? AND user_id = ? AND status = 'active'`, convID, userID)
	return err
}

// MembershipStatus returns the caller's participant status (” when not a participant).
func (r *Repository) MembershipStatus(ctx context.Context, convID, userID uint64) (status, role string, err error) {
	var row struct {
		Status string `db:"status"`
		Role   string `db:"role"`
	}
	err = r.db.GetContext(ctx, &row, `SELECT status, role FROM conversation_participants WHERE conversation_id = ? AND user_id = ?`, convID, userID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return "", "", nil
		}
		return "", "", err
	}
	return row.Status, row.Role, nil
}

func (r *Repository) InsertSystemMessage(ctx context.Context, convID uint64, body string) (*Message, error) {
	res, err := r.db.ExecContext(ctx, `INSERT INTO messages (conversation_id, sender_id, type, body) VALUES (?, NULL, 'system', ?)`, convID, body)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	_, _ = r.db.ExecContext(ctx, `UPDATE conversations SET last_message_at = NOW(3) WHERE id = ?`, convID)
	var msg Message
	if err := r.db.GetContext(ctx, &msg, `SELECT m.id, m.conversation_id, m.sender_id, NULL AS sender_name, m.type, m.body, m.created_at FROM messages m WHERE m.id = ?`, id); err != nil {
		return nil, err
	}
	msg.normalize()
	return &msg, nil
}

func (r *Repository) UserName(ctx context.Context, userID uint64) string {
	var name string
	_ = r.db.GetContext(ctx, &name, `SELECT full_name FROM users WHERE id = ?`, userID)
	return name
}
