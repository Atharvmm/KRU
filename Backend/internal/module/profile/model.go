// Package profile manages the collaboration profile: bio, skills, roles,
// interests, location, availability, resume/photo uploads and the public
// "card" used by discovery, match requests and matches.
package profile

import (
	"database/sql"
	"time"
)

// Row mirrors the profiles table joined with a few user columns.
type Row struct {
	UserID          uint64         `db:"user_id"`
	FullName        string         `db:"full_name"`
	Email           string         `db:"email"`
	AvatarURL       sql.NullString `db:"avatar_url"`
	Phone           sql.NullString `db:"phone"`
	IsPro           bool           `db:"is_pro"`
	LastActiveAt    sql.NullTime   `db:"last_active_at"`
	Headline        sql.NullString `db:"headline"`
	Bio             sql.NullString `db:"bio"`
	ExperienceLevel string         `db:"experience_level"`
	LocationCity    sql.NullString `db:"location_city"`
	LocationCountry sql.NullString `db:"location_country"`
	IsRemoteOK      bool           `db:"is_remote_ok"`
	Availability    string         `db:"availability"`
	LookingFor      string         `db:"looking_for"`
	ProjectIntent   string         `db:"project_intent"`
	ResumeURL       sql.NullString `db:"resume_url"`
	PortfolioURL    sql.NullString `db:"portfolio_url"`
	GithubURL       sql.NullString `db:"github_url"`
	LinkedinURL     sql.NullString `db:"linkedin_url"`
	IsComplete      bool           `db:"is_complete"`
	CompletedAt     sql.NullTime   `db:"completed_at"`
	CreatedAt       time.Time      `db:"created_at"`
	UpdatedAt       time.Time      `db:"updated_at"`
}

type Tag struct {
	ID   uint64 `db:"id" json:"id"`
	Name string `db:"name" json:"name"`
}

type SkillTag struct {
	ID          uint64 `db:"id" json:"id"`
	Name        string `db:"name" json:"name"`
	Proficiency string `db:"proficiency" json:"proficiency"`
}

// Commitment summary displayed on cards ("committed to X until <date>").
type CommitmentSummary struct {
	Type    string     `db:"type" json:"type"`
	Title   string     `db:"title" json:"title"`
	StartAt *time.Time `db:"starts_at" json:"starts_at,omitempty"`
	EndAt   *time.Time `db:"ends_at" json:"ends_at,omitempty"`
}

type HackathonTag struct {
	ID       uint64    `db:"id" json:"id"`
	Name     string    `db:"name" json:"name"`
	StartsAt time.Time `db:"starts_at" json:"starts_at"`
	EndsAt   time.Time `db:"ends_at" json:"ends_at"`
}

// Card is the public projection of a user shown in decks, requests and matches.
type Card struct {
	UserID          uint64              `json:"user_id"`
	FullName        string              `json:"full_name"`
	AvatarURL       string              `json:"avatar_url,omitempty"`
	Headline        string              `json:"headline,omitempty"`
	Bio             string              `json:"bio,omitempty"`
	ExperienceLevel string              `json:"experience_level"`
	LocationCity    string              `json:"location_city,omitempty"`
	LocationCountry string              `json:"location_country,omitempty"`
	IsRemoteOK      bool                `json:"is_remote_ok"`
	Availability    string              `json:"availability"`
	LookingFor      string              `json:"looking_for"`
	ProjectIntent   string              `json:"project_intent"`
	ResumeURL       string              `json:"resume_url,omitempty"`
	HasResume       bool                `json:"has_resume,omitempty"`
	PortfolioURL    string              `json:"portfolio_url,omitempty"`
	GithubURL       string              `json:"github_url,omitempty"`
	LinkedinURL     string              `json:"linkedin_url,omitempty"`
	IsPro           bool                `json:"is_pro"`
	LastActiveAt    *time.Time          `json:"last_active_at,omitempty"`
	Skills          []SkillTag          `json:"skills"`
	Roles           []Tag               `json:"roles"`
	Interests       []Tag               `json:"interests"`
	Hackathons      []HackathonTag      `json:"hackathons"`
	Commitments     []CommitmentSummary `json:"commitments"`
}

// Me is the owner's view (card + private fields + stats).
type Me struct {
	Card
	Email      string `json:"email"`
	Phone      string `json:"phone,omitempty"`
	IsComplete bool   `json:"is_complete"`
	Stats      Stats  `json:"stats"`
}

type Stats struct {
	HackathonsJoined  int `db:"hackathons_joined" json:"hackathons_joined"`
	ProjectsCommitted int `db:"projects_committed" json:"projects_committed"`
	MatchesTotal      int `db:"matches_total" json:"matches_total"`
	TeamsFormed       int `db:"teams_formed" json:"teams_formed"`
}

// UpdateRequest is a full-or-partial profile update (nil pointer = unchanged).
type UpdateRequest struct {
	FullName        *string      `json:"full_name" binding:"omitempty,min=2,max=120"`
	Phone           *string      `json:"phone" binding:"omitempty,max=20"`
	Headline        *string      `json:"headline" binding:"omitempty,max=160"`
	Bio             *string      `json:"bio" binding:"omitempty,max=4000"`
	ExperienceLevel *string      `json:"experience_level" binding:"omitempty,oneof=beginner intermediate advanced expert"`
	LocationCity    *string      `json:"location_city" binding:"omitempty,max=100"`
	LocationCountry *string      `json:"location_country" binding:"omitempty,max=100"`
	IsRemoteOK      *bool        `json:"is_remote_ok"`
	Availability    *string      `json:"availability" binding:"omitempty,oneof=available busy unavailable"`
	LookingFor      *string      `json:"looking_for" binding:"omitempty,oneof=project hackathon both"`
	ProjectIntent   *string      `json:"project_intent" binding:"omitempty,oneof=want_project have_project both"`
	PortfolioURL    *string      `json:"portfolio_url" binding:"omitempty,max=512"`
	GithubURL       *string      `json:"github_url" binding:"omitempty,max=512"`
	LinkedinURL     *string      `json:"linkedin_url" binding:"omitempty,max=512"`
	Skills          []SkillInput `json:"skills"`
	RoleIDs         []uint64     `json:"role_ids"`
	InterestIDs     []uint64     `json:"interest_ids"`
}

type SkillInput struct {
	SkillID     uint64 `json:"skill_id" binding:"required"`
	Proficiency string `json:"proficiency" binding:"omitempty,oneof=learning comfortable strong expert"`
}
