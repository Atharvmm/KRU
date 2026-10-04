// Package hackathon lists events, lets users join/leave them and exposes the
// participant list that Hackathon Mode discovery is scoped to.
package hackathon

import (
	"database/sql"
	"time"
)

type Hackathon struct {
	ID                   uint64         `db:"id" json:"id"`
	Name                 string         `db:"name" json:"name"`
	Slug                 string         `db:"slug" json:"slug"`
	Description          sql.NullString `db:"description" json:"-"`
	Organizer            sql.NullString `db:"organizer" json:"-"`
	WebsiteURL           sql.NullString `db:"website_url" json:"-"`
	Location             sql.NullString `db:"location" json:"-"`
	IsOnline             bool           `db:"is_online" json:"is_online"`
	StartsAt             time.Time      `db:"starts_at" json:"starts_at"`
	EndsAt               time.Time      `db:"ends_at" json:"ends_at"`
	RegistrationDeadline sql.NullTime   `db:"registration_deadline" json:"-"`
	MaxTeamSize          uint8          `db:"max_team_size" json:"max_team_size"`
	Status               string         `db:"status" json:"status"`
	CreatedBy            sql.NullInt64  `db:"created_by" json:"-"`
	CreatedAt            time.Time      `db:"created_at" json:"created_at"`
	ParticipantCount     int            `db:"participant_count" json:"participant_count"`
	Joined               bool           `db:"joined" json:"joined"`
}

type View struct {
	ID                   uint64     `json:"id"`
	Name                 string     `json:"name"`
	Slug                 string     `json:"slug"`
	Description          string     `json:"description,omitempty"`
	Organizer            string     `json:"organizer,omitempty"`
	WebsiteURL           string     `json:"website_url,omitempty"`
	Location             string     `json:"location,omitempty"`
	IsOnline             bool       `json:"is_online"`
	StartsAt             time.Time  `json:"starts_at"`
	EndsAt               time.Time  `json:"ends_at"`
	RegistrationDeadline *time.Time `json:"registration_deadline,omitempty"`
	MaxTeamSize          uint8      `json:"max_team_size"`
	Status               string     `json:"status"`
	ParticipantCount     int        `json:"participant_count"`
	Joined               bool       `json:"joined"`
	// RegistrationOpen is false once the deadline has passed (or starts_at when
	// no deadline is set), or when the event is completed/cancelled.
	RegistrationOpen bool      `json:"registration_open"`
	CreatedAt        time.Time `json:"created_at"`
}

// IsRegistrationOpen reports whether new participants may still join.
func (h Hackathon) IsRegistrationOpen(now time.Time) bool {
	if h.Status == "completed" || h.Status == "cancelled" {
		return false
	}
	cutoff := h.StartsAt
	if h.RegistrationDeadline.Valid {
		cutoff = h.RegistrationDeadline.Time
	}
	return !now.After(cutoff)
}

func (h Hackathon) View() View {
	v := View{
		ID: h.ID, Name: h.Name, Slug: h.Slug, Description: h.Description.String, Organizer: h.Organizer.String,
		WebsiteURL: h.WebsiteURL.String, Location: h.Location.String, IsOnline: h.IsOnline, StartsAt: h.StartsAt,
		EndsAt: h.EndsAt, MaxTeamSize: h.MaxTeamSize, Status: h.Status, ParticipantCount: h.ParticipantCount,
		Joined: h.Joined, RegistrationOpen: h.IsRegistrationOpen(time.Now()), CreatedAt: h.CreatedAt,
	}
	if h.RegistrationDeadline.Valid {
		t := h.RegistrationDeadline.Time
		v.RegistrationDeadline = &t
	}
	return v
}

type Participant struct {
	UserID         uint64         `db:"user_id" json:"user_id"`
	FullName       string         `db:"full_name" json:"full_name"`
	AvatarURL      sql.NullString `db:"avatar_url" json:"-"`
	Avatar         string         `json:"avatar_url,omitempty"`
	LookingForTeam bool           `db:"looking_for_team" json:"looking_for_team"`
	Note           sql.NullString `db:"note" json:"-"`
	NoteText       string         `json:"note,omitempty"`
	TeamID         sql.NullInt64  `db:"team_id" json:"-"`
	Team           *uint64        `json:"team_id,omitempty"`
	JoinedAt       time.Time      `db:"joined_at" json:"joined_at"`
}

type CreateRequest struct {
	Name                 string     `json:"name" binding:"required,min=3,max=160"`
	Description          string     `json:"description" binding:"max=5000"`
	Organizer            string     `json:"organizer" binding:"max=160"`
	WebsiteURL           string     `json:"website_url" binding:"omitempty,url,max=512"`
	Location             string     `json:"location" binding:"max=160"`
	IsOnline             *bool      `json:"is_online"`
	StartsAt             time.Time  `json:"starts_at" binding:"required"`
	EndsAt               time.Time  `json:"ends_at" binding:"required"`
	RegistrationDeadline *time.Time `json:"registration_deadline"`
	MaxTeamSize          uint8      `json:"max_team_size" binding:"omitempty,min=1,max=20"`
}

type JoinRequest struct {
	LookingForTeam *bool  `json:"looking_for_team"`
	Note           string `json:"note" binding:"max=500"`
}
