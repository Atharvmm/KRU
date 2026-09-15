// Package workspace covers team formation and the team workspace: a team gets
// a group conversation (via the chat pipeline) plus a kanban workspace with
// boards, columns and cards. Kanban CRUD is plain request/response.
package workspace

import (
	"database/sql"
	"time"
)

type Team struct {
	ID             uint64         `db:"id" json:"id"`
	Name           string         `db:"name" json:"name"`
	Description    sql.NullString `db:"description" json:"-"`
	ProjectID      sql.NullInt64  `db:"project_id" json:"-"`
	HackathonID    sql.NullInt64  `db:"hackathon_id" json:"-"`
	ConversationID sql.NullInt64  `db:"conversation_id" json:"-"`
	CreatedBy      uint64         `db:"created_by" json:"created_by"`
	Status         string         `db:"status" json:"status"`
	CreatedAt      time.Time      `db:"created_at" json:"created_at"`
	MyStatus       sql.NullString `db:"my_status" json:"-"`
	MyRole         sql.NullString `db:"my_role" json:"-"`
	WorkspaceID    sql.NullInt64  `db:"workspace_id" json:"-"`
}

type Member struct {
	UserID    uint64         `db:"user_id" json:"user_id"`
	FullName  string         `db:"full_name" json:"full_name"`
	AvatarURL sql.NullString `db:"avatar_url" json:"-"`
	Avatar    string         `json:"avatar_url,omitempty"`
	Role      string         `db:"role" json:"role"`
	Status    string         `db:"status" json:"status"`
	JoinedAt  sql.NullTime   `db:"joined_at" json:"-"`
	Joined    *time.Time     `json:"joined_at,omitempty"`
}

type TeamView struct {
	ID             uint64    `json:"id"`
	Name           string    `json:"name"`
	Description    string    `json:"description,omitempty"`
	ProjectID      uint64    `json:"project_id,omitempty"`
	HackathonID    uint64    `json:"hackathon_id,omitempty"`
	ConversationID uint64    `json:"conversation_id,omitempty"`
	WorkspaceID    uint64    `json:"workspace_id,omitempty"`
	CreatedBy      uint64    `json:"created_by"`
	Status         string    `json:"status"`
	MyStatus       string    `json:"my_status,omitempty"`
	MyRole         string    `json:"my_role,omitempty"`
	Members        []Member  `json:"members"`
	CreatedAt      time.Time `json:"created_at"`
}

type CreateTeamRequest struct {
	Name        string   `json:"name" binding:"required,min=2,max=120"`
	Description string   `json:"description" binding:"max=2000"`
	ProjectID   uint64   `json:"project_id"`
	HackathonID uint64   `json:"hackathon_id"`
	MemberIDs   []uint64 `json:"member_ids" binding:"max=20"`
}

type InviteRequest struct {
	UserIDs []uint64 `json:"user_ids" binding:"required,min=1,max=20"`
}

type RespondRequest struct {
	Accept bool `json:"accept"`
}

// ---- kanban ----

type Workspace struct {
	ID          uint64         `db:"id" json:"id"`
	TeamID      uint64         `db:"team_id" json:"team_id"`
	Name        string         `db:"name" json:"name"`
	Description sql.NullString `db:"description" json:"-"`
	CreatedAt   time.Time      `db:"created_at" json:"created_at"`
}

type Board struct {
	ID          uint64   `db:"id" json:"id"`
	WorkspaceID uint64   `db:"workspace_id" json:"workspace_id"`
	Name        string   `db:"name" json:"name"`
	Position    int      `db:"position" json:"position"`
	Columns     []Column `json:"columns"`
}

type Column struct {
	ID       uint64 `db:"id" json:"id"`
	BoardID  uint64 `db:"board_id" json:"board_id"`
	Name     string `db:"name" json:"name"`
	Position int    `db:"position" json:"position"`
	Cards    []Card `json:"cards"`
}

type Card struct {
	ID          uint64         `db:"id" json:"id"`
	BoardID     uint64         `db:"board_id" json:"board_id"`
	ColumnID    uint64         `db:"column_id" json:"column_id"`
	Title       string         `db:"title" json:"title"`
	Description sql.NullString `db:"description" json:"-"`
	Desc        string         `json:"description,omitempty"`
	AssigneeID  sql.NullInt64  `db:"assignee_id" json:"-"`
	Assignee    *uint64        `json:"assignee_id,omitempty"`
	Priority    string         `db:"priority" json:"priority"`
	DueDate     sql.NullTime   `db:"due_date" json:"-"`
	Due         *string        `json:"due_date,omitempty"` // YYYY-MM-DD
	Position    int            `db:"position" json:"position"`
	CreatedBy   sql.NullInt64  `db:"created_by" json:"-"`
	CreatedAt   time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at" json:"updated_at"`
}

func (c *Card) normalize() {
	c.Desc = c.Description.String
	if c.AssigneeID.Valid {
		v := uint64(c.AssigneeID.Int64)
		c.Assignee = &v
	}
	if c.DueDate.Valid {
		s := c.DueDate.Time.Format("2006-01-02")
		c.Due = &s
	}
}

type WorkspaceView struct {
	ID          uint64  `json:"id"`
	TeamID      uint64  `json:"team_id"`
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Boards      []Board `json:"boards"`
}

type CreateBoardRequest struct {
	Name string `json:"name" binding:"required,min=1,max=120"`
}

type CreateColumnRequest struct {
	Name string `json:"name" binding:"required,min=1,max=80"`
}

type CreateCardRequest struct {
	Title       string  `json:"title" binding:"required,min=1,max=200"`
	Description string  `json:"description" binding:"max=5000"`
	AssigneeID  *uint64 `json:"assignee_id"`
	Priority    string  `json:"priority" binding:"omitempty,oneof=low medium high urgent"`
	DueDate     *string `json:"due_date" binding:"omitempty,datetime=2006-01-02"`
}

type UpdateCardRequest struct {
	Title       *string `json:"title" binding:"omitempty,min=1,max=200"`
	Description *string `json:"description" binding:"omitempty,max=5000"`
	AssigneeID  *uint64 `json:"assignee_id"` // 0 clears
	Priority    *string `json:"priority" binding:"omitempty,oneof=low medium high urgent"`
	DueDate     *string `json:"due_date" binding:"omitempty,datetime=2006-01-02"` // "" clears
	ColumnID    *uint64 `json:"column_id"`
	Position    *int    `json:"position"`
}
