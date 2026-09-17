// Package match owns the swipe -> request -> mutual match lifecycle: daily
// like quotas (Redis), swipe persistence, reciprocal-like detection, atomic
// match + conversation creation, the incoming "match requests" inbox and the
// post-chat commit/decline step.
package match

import (
	"database/sql"
	"time"

	"github.com/Atharvmm/KRU/internal/module/discovery"
	"github.com/Atharvmm/KRU/internal/module/profile"
)

type Action string

const (
	ActionLike      Action = "like"
	ActionSkip      Action = "skip"
	ActionSuperLike Action = "super_like"
)

type SwipeRequest struct {
	TargetID    uint64 `json:"target_id" binding:"required"`
	Action      Action `json:"action" binding:"required,oneof=like skip super_like"`
	Mode        string `json:"mode" binding:"required,oneof=project hackathon"`
	HackathonID uint64 `json:"hackathon_id"`
	ProjectID   uint64 `json:"project_id"`
	Note        string `json:"note" binding:"max=500"`
}

type SwipeResult struct {
	SwipeID uint64     `json:"swipe_id"`
	Action  Action     `json:"action"`
	Matched bool       `json:"matched"`
	Match   *MatchView `json:"match,omitempty"`
	Quota   Quota      `json:"quota"`
}

type Quota struct {
	LikesUsed       int64     `json:"likes_used"`
	LikesLimit      int       `json:"likes_limit"`
	SuperLikesUsed  int64     `json:"super_likes_used"`
	SuperLikesLimit int       `json:"super_likes_limit"`
	ResetsAt        time.Time `json:"likes_reset_at"`
}

type swipeRow struct {
	ID          uint64         `db:"id"`
	SwiperID    uint64         `db:"swiper_id"`
	TargetID    uint64         `db:"target_id"`
	Mode        string         `db:"mode"`
	ContextType string         `db:"context_type"`
	ContextID   uint64         `db:"context_id"`
	Action      string         `db:"action"`
	Note        sql.NullString `db:"note"`
	CreatedAt   time.Time      `db:"created_at"`
	IsPro       bool           `db:"is_pro"`
}

// IncomingRequest is one entry on the "Match" tab: someone liked me.
type IncomingRequest struct {
	SwipeID        uint64                   `json:"swipe_id"`
	Action         Action                   `json:"action"`
	Mode           string                   `json:"mode"`
	ContextType    string                   `json:"context_type"`
	ContextID      uint64                   `json:"context_id,omitempty"`
	Note           string                   `json:"note,omitempty"`
	CreatedAt      time.Time                `json:"created_at"`
	From           profile.Card             `json:"from"`
	Compatibility  float64                  `json:"compatibility_score"`
	ScoreBreakdown discovery.ScoreBreakdown `json:"score_breakdown"`
}

type matchRow struct {
	ID              uint64         `db:"id"`
	UserAID         uint64         `db:"user_a_id"`
	UserBID         uint64         `db:"user_b_id"`
	Mode            string         `db:"mode"`
	ContextType     string         `db:"context_type"`
	ContextID       uint64         `db:"context_id"`
	Score           float64        `db:"compatibility_score"`
	Status          string         `db:"status"`
	ConversationID  sql.NullInt64  `db:"conversation_id"`
	CreatedAt       time.Time      `db:"created_at"`
	MyCommitment    sql.NullString `db:"my_commitment"`
	TheirCommitment sql.NullString `db:"their_commitment"`
}

type MatchView struct {
	ID                 uint64       `json:"id"`
	Mode               string       `json:"mode"`
	ContextType        string       `json:"context_type"`
	ContextID          uint64       `json:"context_id,omitempty"`
	CompatibilityScore float64      `json:"compatibility_score"`
	Status             string       `json:"status"`
	ConversationID     uint64       `json:"conversation_id,omitempty"`
	MyCommitment       string       `json:"my_commitment,omitempty"` // committed | declined | ""
	TheirCommitment    string       `json:"their_commitment,omitempty"`
	CreatedAt          time.Time    `json:"created_at"`
	Other              profile.Card `json:"other"`
}

type CommitRequest struct {
	Decision string     `json:"decision" binding:"required,oneof=commit decline"`
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
}
