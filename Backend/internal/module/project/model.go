// Package project lets "I have a project" users publish what they're building
// and the roles they need; Project Mode discovery uses it as context.
package project

import (
	"database/sql"
	"time"
)

type Row struct {
	ID             uint64         `db:"id"`
	OwnerID        uint64         `db:"owner_id"`
	OwnerName      string         `db:"owner_name"`
	OwnerAvatar    sql.NullString `db:"owner_avatar"`
	Title          string         `db:"title"`
	Description    sql.NullString `db:"description"`
	Stage          string         `db:"stage"`
	Commitment     string         `db:"commitment"`
	Status         string         `db:"status"`
	TeamSizeTarget uint8          `db:"team_size_target"`
	CreatedAt      time.Time      `db:"created_at"`
	UpdatedAt      time.Time      `db:"updated_at"`
}

type Tag struct {
	ID   uint64 `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

type RoleNeeded struct {
	ID        uint64 `db:"id" json:"id"`
	Name      string `db:"name" json:"name"`
	Headcount uint8  `db:"headcount" json:"headcount"`
}

type View struct {
	ID             uint64       `json:"id"`
	OwnerID        uint64       `json:"owner_id"`
	OwnerName      string       `json:"owner_name"`
	OwnerAvatarURL string       `json:"owner_avatar_url,omitempty"`
	Title          string       `json:"title"`
	Description    string       `json:"description,omitempty"`
	Stage          string       `json:"stage"`
	Commitment     string       `json:"commitment"`
	Status         string       `json:"status"`
	TeamSizeTarget uint8        `json:"team_size_target"`
	Interests      []Tag        `json:"interests"`
	RolesNeeded    []RoleNeeded `json:"roles_needed"`
	CreatedAt      time.Time    `json:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at"`
}

type RoleInput struct {
	RoleID    uint64 `json:"role_id" binding:"required"`
	Headcount uint8  `json:"headcount" binding:"omitempty,min=1,max=20"`
}

type CreateRequest struct {
	Title          string      `json:"title" binding:"required,min=3,max=160"`
	Description    string      `json:"description" binding:"max=5000"`
	Stage          string      `json:"stage" binding:"omitempty,oneof=idea prototype mvp launched"`
	Commitment     string      `json:"commitment" binding:"omitempty,oneof=casual part_time full_time"`
	TeamSizeTarget uint8       `json:"team_size_target" binding:"omitempty,min=1,max=20"`
	InterestIDs    []uint64    `json:"interest_ids"`
	RolesNeeded    []RoleInput `json:"roles_needed"`
}

type UpdateRequest struct {
	Title          *string     `json:"title" binding:"omitempty,min=3,max=160"`
	Description    *string     `json:"description" binding:"omitempty,max=5000"`
	Stage          *string     `json:"stage" binding:"omitempty,oneof=idea prototype mvp launched"`
	Commitment     *string     `json:"commitment" binding:"omitempty,oneof=casual part_time full_time"`
	Status         *string     `json:"status" binding:"omitempty,oneof=open closed completed"`
	TeamSizeTarget *uint8      `json:"team_size_target" binding:"omitempty,min=1,max=20"`
	InterestIDs    []uint64    `json:"interest_ids"`
	RolesNeeded    []RoleInput `json:"roles_needed"`
}

type ListFilter struct {
	InterestIDs []uint64
	RoleIDs     []uint64
	Stage       string
	Limit       int
	Offset      int
}
