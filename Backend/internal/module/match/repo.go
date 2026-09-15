package match

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/pkg/database/mysql"
)

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

// UserExists returns (exists, isFlagged, isPro).
func (r *Repository) UserState(ctx context.Context, id uint64) (exists, flagged, pro bool, err error) {
	var row struct {
		Flagged bool `db:"is_flagged"`
		Pro     bool `db:"is_pro"`
	}
	err = r.db.GetContext(ctx, &row, `SELECT is_flagged, is_pro FROM users WHERE id = ? AND status = 'active'`, id)
	if err != nil {
		if mysql.IsNoRows(err) {
			return false, false, false, nil
		}
		return false, false, false, err
	}
	return true, row.Flagged, row.Pro, nil
}

func (r *Repository) IsBlockedEitherWay(ctx context.Context, a, b uint64) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM blocks WHERE (blocker_id = ? AND blocked_id = ?) OR (blocker_id = ? AND blocked_id = ?)`, a, b, b, a)
	return n > 0, err
}

// ExistingAction returns the action the swiper already recorded for this exact
// target/mode/context ("" if none). Used to make repeat swipes idempotent.
func (r *Repository) ExistingAction(ctx context.Context, swiperID, targetID uint64, mode, ctxType string, ctxID uint64) (string, error) {
	var action string
	err := r.db.GetContext(ctx, &action, `SELECT action FROM swipes WHERE swiper_id = ? AND target_id = ? AND mode = ? AND context_type = ? AND context_id = ?`,
		swiperID, targetID, mode, ctxType, ctxID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return "", nil
		}
		return "", err
	}
	return action, nil
}

// SwipeAndMatch upserts the swipe and, for likes, checks for a reciprocal like.
// When mutual, it creates the conversation + participants + match row in the
// same transaction and returns the match id.
func (r *Repository) SwipeAndMatch(ctx context.Context, swiperID, targetID uint64, mode, ctxType string, ctxID uint64, action Action, note string, scoreFn func() float64) (swipeID, matchID, conversationID uint64, newMatch bool, err error) {
	err = mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		res, err := tx.ExecContext(ctx, `INSERT INTO swipes (swiper_id, target_id, mode, context_type, context_id, action, note)
			VALUES (?, ?, ?, ?, ?, ?, NULLIF(?, ''))
			ON DUPLICATE KEY UPDATE action = VALUES(action), note = VALUES(note), id = LAST_INSERT_ID(id)`,
			swiperID, targetID, mode, ctxType, ctxID, string(action), note)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		swipeID = uint64(id)

		if action == ActionSkip {
			return nil
		}

		// Reciprocal like from the target in the same mode? Accept general-context
		// likes as reciprocal to a contextual like so a hackathon like + a general
		// like still form a match.
		var reciprocal int
		if err := tx.GetContext(ctx, &reciprocal, `SELECT COUNT(*) FROM swipes
			WHERE swiper_id = ? AND target_id = ? AND mode = ? AND action IN ('like','super_like')
			AND (context_type = 'general' OR (context_type = ? AND context_id = ?))`,
			targetID, swiperID, mode, ctxType, ctxID); err != nil {
			return err
		}
		if reciprocal == 0 {
			return nil
		}

		a, b := swiperID, targetID
		if a > b {
			a, b = b, a
		}
		// Existing active match? (e.g. both liked in general and in a hackathon)
		var existing matchRow
		err = tx.GetContext(ctx, &existing, `SELECT id, conversation_id FROM matches
			WHERE user_a_id = ? AND user_b_id = ? AND mode = ? AND status <> 'unmatched' LIMIT 1 FOR UPDATE`, a, b, mode)
		if err == nil {
			matchID = existing.ID
			if existing.ConversationID.Valid {
				conversationID = uint64(existing.ConversationID.Int64)
			}
			return nil
		}
		if !mysql.IsNoRows(err) {
			return err
		}

		convRes, err := tx.ExecContext(ctx, `INSERT INTO conversations (type, created_by) VALUES ('direct', ?)`, swiperID)
		if err != nil {
			return err
		}
		cid, _ := convRes.LastInsertId()
		conversationID = uint64(cid)
		if _, err := tx.ExecContext(ctx, `INSERT INTO conversation_participants (conversation_id, user_id, role, status)
			VALUES (?, ?, 'member', 'active'), (?, ?, 'member', 'active')`, conversationID, a, conversationID, b); err != nil {
			return err
		}
		mres, err := tx.ExecContext(ctx, `INSERT INTO matches (user_a_id, user_b_id, mode, context_type, context_id, compatibility_score, conversation_id)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, a, b, mode, ctxType, ctxID, scoreFn(), conversationID)
		if err != nil {
			return err
		}
		mid, _ := mres.LastInsertId()
		matchID = uint64(mid)
		newMatch = true

		_, err = tx.ExecContext(ctx, `INSERT INTO messages (conversation_id, sender_id, type, body)
			VALUES (?, NULL, 'system', 'You matched! Say hi and share what you want to build.')`, conversationID)
		return err
	})
	return
}

// Incoming lists likes I have received that I have not answered yet.
func (r *Repository) Incoming(ctx context.Context, userID uint64, mode, ctxType string, limit, offset int) ([]swipeRow, error) {
	var rows []swipeRow
	err := r.db.SelectContext(ctx, &rows, `SELECT s.id, s.swiper_id, s.target_id, s.mode, s.context_type, s.context_id, s.action, s.note, s.created_at, u.is_pro
		FROM swipes s JOIN users u ON u.id = s.swiper_id
		WHERE s.target_id = ? AND s.action IN ('like','super_like')
		  AND u.status = 'active' AND u.is_flagged = 0
		  AND (? = '' OR s.mode = ?)
		  AND (? = '' OR s.context_type = ?)
		  AND NOT EXISTS (SELECT 1 FROM swipes mine WHERE mine.swiper_id = s.target_id AND mine.target_id = s.swiper_id AND mine.mode = s.mode)
		  AND NOT EXISTS (SELECT 1 FROM blocks b WHERE (b.blocker_id = s.target_id AND b.blocked_id = s.swiper_id) OR (b.blocker_id = s.swiper_id AND b.blocked_id = s.target_id))
		ORDER BY u.is_pro DESC, s.action = 'super_like' DESC, s.created_at DESC
		LIMIT ? OFFSET ?`, userID, mode, mode, ctxType, ctxType, limit, offset)
	return rows, err
}

func (r *Repository) SwipeByID(ctx context.Context, id uint64) (*swipeRow, error) {
	var row swipeRow
	err := r.db.GetContext(ctx, &row, `SELECT s.id, s.swiper_id, s.target_id, s.mode, s.context_type, s.context_id, s.action, s.note, s.created_at, u.is_pro
		FROM swipes s JOIN users u ON u.id = s.swiper_id WHERE s.id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

const matchCols = `m.id, m.user_a_id, m.user_b_id, m.mode, m.context_type, m.context_id, m.compatibility_score, m.status, m.conversation_id, m.created_at,
	(SELECT c.status FROM commitments c WHERE c.match_id = m.id AND c.user_id = ? LIMIT 1) AS my_commitment,
	(SELECT c.status FROM commitments c WHERE c.match_id = m.id AND c.user_id <> ? LIMIT 1) AS their_commitment`

func (r *Repository) ListMatches(ctx context.Context, userID uint64, mode, ctxType string, limit, offset int) ([]matchRow, error) {
	var rows []matchRow
	err := r.db.SelectContext(ctx, &rows, `SELECT `+matchCols+` FROM matches m
		WHERE (m.user_a_id = ? OR m.user_b_id = ?) AND m.status <> 'unmatched'
		  AND (? = '' OR m.mode = ?) AND (? = '' OR m.context_type = ?)
		ORDER BY m.created_at DESC LIMIT ? OFFSET ?`,
		userID, userID, userID, userID, mode, mode, ctxType, ctxType, limit, offset)
	return rows, err
}

func (r *Repository) GetMatch(ctx context.Context, userID, id uint64) (*matchRow, error) {
	var row matchRow
	err := r.db.GetContext(ctx, &row, `SELECT `+matchCols+` FROM matches m WHERE m.id = ?`, userID, userID, id)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) Unmatch(ctx context.Context, id, byUser uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE matches SET status = 'unmatched', unmatched_by = ? WHERE id = ?`, byUser, id)
	return err
}

// UpsertCommitment records commit/decline; when both parties committed, the match flips to 'committed'.
func (r *Repository) UpsertCommitment(ctx context.Context, m *matchRow, userID uint64, status string, startsAt, endsAt *time.Time) error {
	return mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		var projectID, hackathonID any
		typ := m.Mode
		switch m.ContextType {
		case "project":
			projectID = m.ContextID
		case "hackathon":
			hackathonID = m.ContextID
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO commitments (user_id, match_id, type, project_id, hackathon_id, status, starts_at, ends_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE status = VALUES(status), starts_at = VALUES(starts_at), ends_at = VALUES(ends_at)`,
			userID, m.ID, typ, projectID, hackathonID, status, startsAt, endsAt); err != nil {
			return err
		}
		var committed int
		if err := tx.GetContext(ctx, &committed, `SELECT COUNT(*) FROM commitments WHERE match_id = ? AND status = 'committed'`, m.ID); err != nil {
			return err
		}
		newStatus := "active"
		if committed >= 2 {
			newStatus = "committed"
		}
		_, err := tx.ExecContext(ctx, `UPDATE matches SET status = ? WHERE id = ? AND status <> 'unmatched'`, newStatus, m.ID)
		return err
	})
}

func nullStr(s sql.NullString) string { return s.String }
