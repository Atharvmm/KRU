// Package discovery builds the swipe deck: a hard-filter SQL layer removes
// impossible candidates, a rule-based compatibility scorer ranks the rest, and
// the ordered candidate pool is cached in Redis per (user, mode, context, filters).
package discovery

import (
	"database/sql"
	"time"

	"github.com/Atharvmm/KRU/internal/module/profile"
)

// Mode is the discovery mode the user is browsing in.
type Mode string

const (
	ModeProject   Mode = "project"
	ModeHackathon Mode = "hackathon"
)

// Filters are the "smart filters" a user can apply on top of the mode.
type Filters struct {
	SkillIDs         []uint64 `json:"skill_ids,omitempty"`
	RoleIDs          []uint64 `json:"role_ids,omitempty"`
	InterestIDs      []uint64 `json:"interest_ids,omitempty"`
	ExperienceLevels []string `json:"experience_levels,omitempty"`
	LocationCity     string   `json:"location_city,omitempty"`
	LocationCountry  string   `json:"location_country,omitempty"`
	RemoteOnly       bool     `json:"remote_only,omitempty"`
	ProjectIntent    string   `json:"project_intent,omitempty"` // want_project | have_project
}

// DeckRequest describes one deck fetch.
type DeckRequest struct {
	Mode        Mode
	HackathonID uint64 // required for hackathon mode
	ProjectID   uint64 // optional in project mode: "find teammates for my project X"
	Filters     Filters
	Limit       int
	Refresh     bool
}

// candidate is the raw, scoring-ready representation of a user.
type candidate struct {
	UserID          uint64         `db:"user_id"`
	ExperienceLevel string         `db:"experience_level"`
	LocationCity    sql.NullString `db:"location_city"`
	LocationCountry sql.NullString `db:"location_country"`
	IsRemoteOK      bool           `db:"is_remote_ok"`
	Availability    string         `db:"availability"`
	ProjectIntent   string         `db:"project_intent"`
	LastActiveAt    sql.NullTime   `db:"last_active_at"`
	CreatedAt       time.Time      `db:"created_at"`
	IsPro           bool           `db:"is_pro"`

	Skills     map[uint64]struct{}
	Roles      map[uint64]struct{}
	Interests  map[uint64]struct{}
	Hackathons map[uint64]struct{}
}

// ScoreBreakdown is exposed so the UI can explain "why this match".
type ScoreBreakdown struct {
	SkillFit        float64 `json:"skill_fit"`
	InterestOverlap float64 `json:"interest_overlap"`
	RoleFit         float64 `json:"role_fit"`
	Experience      float64 `json:"experience"`
	Location        float64 `json:"location"`
	Availability    float64 `json:"availability"`
	SharedContext   float64 `json:"shared_context"`
	Activity        float64 `json:"activity"`
}

// ScoredCandidate is what we cache: id + score (+ breakdown).
type ScoredCandidate struct {
	UserID    uint64         `json:"user_id"`
	Score     float64        `json:"score"`
	Breakdown ScoreBreakdown `json:"breakdown"`
}

// DeckCard is the API response item.
type DeckCard struct {
	profile.Card
	CompatibilityScore float64        `json:"compatibility_score"`
	ScoreBreakdown     ScoreBreakdown `json:"score_breakdown"`
}

type DeckResponse struct {
	Mode        Mode       `json:"mode"`
	HackathonID uint64     `json:"hackathon_id,omitempty"`
	ProjectID   uint64     `json:"project_id,omitempty"`
	Cards       []DeckCard `json:"cards"`
	Remaining   int        `json:"remaining"` // candidates left in the cached pool after this page
	FromCache   bool       `json:"from_cache"`
}
