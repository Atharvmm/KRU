package workspace

import (
	"context"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/pkg/database/mysql"
)

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

var defaultColumns = []string{"Backlog", "To Do", "In Progress", "Review", "Done"}

const teamCols = `t.id, t.name, t.description, t.project_id, t.hackathon_id, t.conversation_id, t.created_by, t.status, t.created_at,
	(SELECT tm.status FROM team_members tm WHERE tm.team_id = t.id AND tm.user_id = ?) AS my_status,
	(SELECT tm.role FROM team_members tm WHERE tm.team_id = t.id AND tm.user_id = ?) AS my_role,
	(SELECT w.id FROM workspaces w WHERE w.team_id = t.id) AS workspace_id`

// CreateTeam creates team + members (creator active/lead, others invited) +
// team conversation + workspace + default board in one transaction.
func (r *Repository) CreateTeam(ctx context.Context, creatorID uint64, req CreateTeamRequest) (teamID uint64, convID uint64, err error) {
	err = mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		var projectID, hackathonID any
		if req.ProjectID > 0 {
			projectID = req.ProjectID
		}
		if req.HackathonID > 0 {
			hackathonID = req.HackathonID
		}
		convRes, err := tx.ExecContext(ctx, `INSERT INTO conversations (type, title, created_by) VALUES ('team', ?, ?)`, req.Name, creatorID)
		if err != nil {
			return err
		}
		cid, _ := convRes.LastInsertId()
		convID = uint64(cid)
		if _, err := tx.ExecContext(ctx, `INSERT INTO conversation_participants (conversation_id, user_id, role, status) VALUES (?, ?, 'owner', 'active')`, convID, creatorID); err != nil {
			return err
		}

		res, err := tx.ExecContext(ctx, `INSERT INTO teams (name, description, project_id, hackathon_id, conversation_id, created_by, status)
			VALUES (?, NULLIF(?, ''), ?, ?, ?, ?, 'forming')`, strings.TrimSpace(req.Name), req.Description, projectID, hackathonID, convID, creatorID)
		if err != nil {
			return err
		}
		tid, _ := res.LastInsertId()
		teamID = uint64(tid)

		if _, err := tx.ExecContext(ctx, `INSERT INTO team_members (team_id, user_id, role, status, joined_at) VALUES (?, ?, 'lead', 'active', NOW())`, teamID, creatorID); err != nil {
			return err
		}
		for _, uid := range req.MemberIDs {
			if uid == creatorID {
				continue
			}
			if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO team_members (team_id, user_id, role, status, invited_by) VALUES (?, ?, 'member', 'invited', ?)`, teamID, uid, creatorID); err != nil {
				return err
			}
			if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO conversation_participants (conversation_id, user_id, role, status, invited_by) VALUES (?, ?, 'member', 'pending', ?)`, convID, uid, creatorID); err != nil {
				return err
			}
		}
		if req.HackathonID > 0 {
			_, _ = tx.ExecContext(ctx, `UPDATE hackathon_participants SET team_id = ?, looking_for_team = 0 WHERE hackathon_id = ? AND user_id = ?`, teamID, req.HackathonID, creatorID)
		}

		wsRes, err := tx.ExecContext(ctx, `INSERT INTO workspaces (team_id, name, description) VALUES (?, ?, NULLIF(?, ''))`, teamID, req.Name+" Workspace", req.Description)
		if err != nil {
			return err
		}
		wid, _ := wsRes.LastInsertId()
		bRes, err := tx.ExecContext(ctx, `INSERT INTO boards (workspace_id, name, position) VALUES (?, 'Main Board', 0)`, wid)
		if err != nil {
			return err
		}
		bid, _ := bRes.LastInsertId()
		for i, name := range defaultColumns {
			if _, err := tx.ExecContext(ctx, `INSERT INTO board_columns (board_id, name, position) VALUES (?, ?, ?)`, bid, name, i); err != nil {
				return err
			}
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO messages (conversation_id, sender_id, type, body) VALUES (?, NULL, 'system', ?)`, convID, "Team created. Your workspace and kanban board are ready.")
		return err
	})
	return
}

func (r *Repository) GetTeam(ctx context.Context, viewerID, teamID uint64) (*Team, error) {
	var t Team
	err := r.db.GetContext(ctx, &t, `SELECT `+teamCols+` FROM teams t WHERE t.id = ?`, viewerID, viewerID, teamID)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) MyTeams(ctx context.Context, userID uint64) ([]Team, error) {
	var out []Team
	err := r.db.SelectContext(ctx, &out, `SELECT `+teamCols+` FROM teams t
		JOIN team_members tm ON tm.team_id = t.id AND tm.user_id = ? AND tm.status IN ('active','invited')
		ORDER BY t.created_at DESC`, userID, userID, userID)
	return out, err
}

func (r *Repository) Members(ctx context.Context, teamID uint64) ([]Member, error) {
	var out []Member
	err := r.db.SelectContext(ctx, &out, `SELECT tm.user_id, u.full_name, u.avatar_url, tm.role, tm.status, tm.joined_at
		FROM team_members tm JOIN users u ON u.id = tm.user_id WHERE tm.team_id = ? AND tm.status IN ('active','invited') ORDER BY tm.created_at`, teamID)
	for i := range out {
		out[i].Avatar = out[i].AvatarURL.String
		if out[i].JoinedAt.Valid {
			t := out[i].JoinedAt.Time
			out[i].Joined = &t
		}
	}
	return out, err
}

func (r *Repository) Invite(ctx context.Context, team *Team, inviterID uint64, userIDs []uint64) error {
	return mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		for _, uid := range userIDs {
			if _, err := tx.ExecContext(ctx, `INSERT INTO team_members (team_id, user_id, role, status, invited_by) VALUES (?, ?, 'member', 'invited', ?)
				ON DUPLICATE KEY UPDATE status = IF(status IN ('declined','left'), 'invited', status), invited_by = VALUES(invited_by)`, team.ID, uid, inviterID); err != nil {
				return err
			}
			if team.ConversationID.Valid {
				if _, err := tx.ExecContext(ctx, `INSERT INTO conversation_participants (conversation_id, user_id, role, status, invited_by) VALUES (?, ?, 'member', 'pending', ?)
					ON DUPLICATE KEY UPDATE status = IF(status IN ('declined','left'), 'pending', status)`, team.ConversationID.Int64, uid, inviterID); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// Respond flips the invitation; accepting also activates the chat membership.
func (r *Repository) Respond(ctx context.Context, team *Team, userID uint64, accept bool) (bool, error) {
	var changed bool
	err := mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		status := "declined"
		if accept {
			status = "active"
		}
		res, err := tx.ExecContext(ctx, `UPDATE team_members SET status = ?, joined_at = IF(? = 'active', NOW(), joined_at) WHERE team_id = ? AND user_id = ? AND status = 'invited'`, status, status, team.ID, userID)
		if err != nil {
			return err
		}
		n, _ := res.RowsAffected()
		changed = n > 0
		if !changed {
			return nil
		}
		if team.ConversationID.Valid {
			cstatus := "declined"
			if accept {
				cstatus = "active"
			}
			if _, err := tx.ExecContext(ctx, `UPDATE conversation_participants SET status = ? WHERE conversation_id = ? AND user_id = ? AND status = 'pending'`, cstatus, team.ConversationID.Int64, userID); err != nil {
				return err
			}
		}
		if accept {
			if team.HackathonID.Valid {
				_, _ = tx.ExecContext(ctx, `UPDATE hackathon_participants SET team_id = ?, looking_for_team = 0 WHERE hackathon_id = ? AND user_id = ?`, team.ID, team.HackathonID.Int64, userID)
			}
			_, _ = tx.ExecContext(ctx, `UPDATE teams SET status = 'active' WHERE id = ? AND status = 'forming'`, team.ID)
		}
		return nil
	})
	return changed, err
}

func (r *Repository) Leave(ctx context.Context, team *Team, userID uint64) error {
	return mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE team_members SET status = 'left' WHERE team_id = ? AND user_id = ? AND status = 'active'`, team.ID, userID); err != nil {
			return err
		}
		if team.ConversationID.Valid {
			_, _ = tx.ExecContext(ctx, `UPDATE conversation_participants SET status = 'left' WHERE conversation_id = ? AND user_id = ?`, team.ConversationID.Int64, userID)
		}
		return nil
	})
}

// MemberStatus returns ” when the user is not on the team.
func (r *Repository) MemberStatus(ctx context.Context, teamID, userID uint64) (string, error) {
	var s string
	err := r.db.GetContext(ctx, &s, `SELECT status FROM team_members WHERE team_id = ? AND user_id = ?`, teamID, userID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return "", nil
		}
		return "", err
	}
	return s, nil
}

// ---- kanban ----

func (r *Repository) GetWorkspace(ctx context.Context, id uint64) (*Workspace, error) {
	var w Workspace
	if err := r.db.GetContext(ctx, &w, `SELECT id, team_id, name, description, created_at FROM workspaces WHERE id = ?`, id); err != nil {
		return nil, err
	}
	return &w, nil
}

// TeamIDForBoard / Column / Card resolve ownership for permission checks.
func (r *Repository) TeamIDForBoard(ctx context.Context, boardID uint64) (uint64, uint64, error) {
	var row struct {
		TeamID      uint64 `db:"team_id"`
		WorkspaceID uint64 `db:"workspace_id"`
	}
	err := r.db.GetContext(ctx, &row, `SELECT w.team_id, w.id AS workspace_id FROM boards b JOIN workspaces w ON w.id = b.workspace_id WHERE b.id = ?`, boardID)
	return row.TeamID, row.WorkspaceID, err
}

func (r *Repository) TeamIDForColumn(ctx context.Context, columnID uint64) (teamID, boardID uint64, err error) {
	var row struct {
		TeamID  uint64 `db:"team_id"`
		BoardID uint64 `db:"board_id"`
	}
	err = r.db.GetContext(ctx, &row, `SELECT w.team_id, c.board_id FROM board_columns c JOIN boards b ON b.id = c.board_id JOIN workspaces w ON w.id = b.workspace_id WHERE c.id = ?`, columnID)
	return row.TeamID, row.BoardID, err
}

func (r *Repository) TeamIDForCard(ctx context.Context, cardID uint64) (uint64, error) {
	var teamID uint64
	err := r.db.GetContext(ctx, &teamID, `SELECT w.team_id FROM cards k JOIN boards b ON b.id = k.board_id JOIN workspaces w ON w.id = b.workspace_id WHERE k.id = ?`, cardID)
	return teamID, err
}

func (r *Repository) Boards(ctx context.Context, workspaceID uint64) ([]Board, error) {
	var boards []Board
	if err := r.db.SelectContext(ctx, &boards, `SELECT id, workspace_id, name, position FROM boards WHERE workspace_id = ? ORDER BY position, id`, workspaceID); err != nil {
		return nil, err
	}
	if len(boards) == 0 {
		return []Board{}, nil
	}
	boardIDs := make([]uint64, 0, len(boards))
	idx := map[uint64]*Board{}
	for i := range boards {
		boards[i].Columns = []Column{}
		boardIDs = append(boardIDs, boards[i].ID)
		idx[boards[i].ID] = &boards[i]
	}
	q, args, _ := sqlx.In(`SELECT id, board_id, name, position FROM board_columns WHERE board_id IN (?) ORDER BY position, id`, boardIDs)
	var cols []Column
	if err := r.db.SelectContext(ctx, &cols, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	q, args, _ = sqlx.In(`SELECT id, board_id, column_id, title, description, assignee_id, priority, due_date, position, created_by, created_at, updated_at
		FROM cards WHERE board_id IN (?) ORDER BY position, id`, boardIDs)
	var cards []Card
	if err := r.db.SelectContext(ctx, &cards, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	byCol := map[uint64][]Card{}
	for i := range cards {
		cards[i].normalize()
		byCol[cards[i].ColumnID] = append(byCol[cards[i].ColumnID], cards[i])
	}
	for _, c := range cols {
		c.Cards = byCol[c.ID]
		if c.Cards == nil {
			c.Cards = []Card{}
		}
		if b, ok := idx[c.BoardID]; ok {
			b.Columns = append(b.Columns, c)
		}
	}
	return boards, nil
}

func (r *Repository) CreateBoard(ctx context.Context, workspaceID uint64, name string) (uint64, error) {
	var pos int
	_ = r.db.GetContext(ctx, &pos, `SELECT COALESCE(MAX(position)+1, 0) FROM boards WHERE workspace_id = ?`, workspaceID)
	res, err := r.db.ExecContext(ctx, `INSERT INTO boards (workspace_id, name, position) VALUES (?, ?, ?)`, workspaceID, name, pos)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *Repository) CreateColumn(ctx context.Context, boardID uint64, name string) (uint64, error) {
	var pos int
	_ = r.db.GetContext(ctx, &pos, `SELECT COALESCE(MAX(position)+1, 0) FROM board_columns WHERE board_id = ?`, boardID)
	res, err := r.db.ExecContext(ctx, `INSERT INTO board_columns (board_id, name, position) VALUES (?, ?, ?)`, boardID, name, pos)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *Repository) DeleteColumn(ctx context.Context, columnID uint64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM board_columns WHERE id = ?`, columnID)
	return err
}

func (r *Repository) CreateCard(ctx context.Context, boardID, columnID, creatorID uint64, req CreateCardRequest) (uint64, error) {
	var pos int
	_ = r.db.GetContext(ctx, &pos, `SELECT COALESCE(MAX(position)+1, 0) FROM cards WHERE column_id = ?`, columnID)
	priority := req.Priority
	if priority == "" {
		priority = "medium"
	}
	var assignee any
	if req.AssigneeID != nil && *req.AssigneeID > 0 {
		assignee = *req.AssigneeID
	}
	var due any
	if req.DueDate != nil && *req.DueDate != "" {
		due = *req.DueDate
	}
	res, err := r.db.ExecContext(ctx, `INSERT INTO cards (board_id, column_id, title, description, assignee_id, priority, due_date, position, created_by)
		VALUES (?, ?, ?, NULLIF(?, ''), ?, ?, ?, ?, ?)`, boardID, columnID, strings.TrimSpace(req.Title), req.Description, assignee, priority, due, pos, creatorID)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func (r *Repository) GetCard(ctx context.Context, id uint64) (*Card, error) {
	var c Card
	err := r.db.GetContext(ctx, &c, `SELECT id, board_id, column_id, title, description, assignee_id, priority, due_date, position, created_by, created_at, updated_at FROM cards WHERE id = ?`, id)
	if err != nil {
		return nil, err
	}
	c.normalize()
	return &c, nil
}

func (r *Repository) UpdateCard(ctx context.Context, id uint64, req UpdateCardRequest) error {
	set, args := []string{}, []any{}
	add := func(col string, v any) { set = append(set, col+" = ?"); args = append(args, v) }
	if req.Title != nil {
		add("title", strings.TrimSpace(*req.Title))
	}
	if req.Description != nil {
		set = append(set, "description = NULLIF(?, '')")
		args = append(args, *req.Description)
	}
	if req.AssigneeID != nil {
		if *req.AssigneeID == 0 {
			set = append(set, "assignee_id = NULL")
		} else {
			add("assignee_id", *req.AssigneeID)
		}
	}
	if req.Priority != nil {
		add("priority", *req.Priority)
	}
	if req.DueDate != nil {
		if *req.DueDate == "" {
			set = append(set, "due_date = NULL")
		} else {
			add("due_date", *req.DueDate)
		}
	}
	if req.ColumnID != nil {
		add("column_id", *req.ColumnID)
	}
	if req.Position != nil {
		add("position", *req.Position)
	}
	if len(set) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := r.db.ExecContext(ctx, `UPDATE cards SET `+strings.Join(set, ", ")+` WHERE id = ?`, args...)
	return err
}

func (r *Repository) DeleteCard(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM cards WHERE id = ?`, id)
	return err
}
