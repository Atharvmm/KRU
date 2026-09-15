package discovery

import (
	"context"
	"strings"

	"github.com/jmoiron/sqlx"
)

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

// Self loads the viewer as a candidate so we can score against it.
func (r *Repository) Self(ctx context.Context, userID uint64) (*candidate, error) {
	var c candidate
	err := r.db.GetContext(ctx, &c, `SELECT p.user_id, p.experience_level, p.location_city, p.location_country,
		p.is_remote_ok, p.availability, p.project_intent, u.last_active_at, u.created_at, u.is_pro
		FROM profiles p JOIN users u ON u.id = p.user_id WHERE p.user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	if err := r.attachSets(ctx, map[uint64]*candidate{userID: &c}); err != nil {
		return nil, err
	}
	return &c, nil
}

// HardFilter is Stage 1 of the recommendation funnel: it never ranks, it only
// removes impossible matches (self, blocked, already swiped/matched, flagged,
// incomplete, wrong mode, not in the hackathon, etc.) and applies user filters.
func (r *Repository) HardFilter(ctx context.Context, viewerID uint64, req DeckRequest, limit int) ([]*candidate, error) {
	where := []string{
		"u.id <> ?",
		"u.status = 'active'",
		"u.is_flagged = 0",
		"p.is_complete = 1",
		"p.availability <> 'unavailable'",
		"(p.looking_for = ? OR p.looking_for = 'both')",
		// not already swiped by me in this mode/context
		`u.id NOT IN (SELECT s.target_id FROM swipes s WHERE s.swiper_id = ? AND s.mode = ? AND s.context_type = ? AND s.context_id = ?)`,
		// exclude people who already skipped me in this mode (their "left swipe" discards me)
		`u.id NOT IN (SELECT s.swiper_id FROM swipes s WHERE s.target_id = ? AND s.mode = ? AND s.action = 'skip')`,
		// blocks in either direction
		`u.id NOT IN (SELECT b.blocked_id FROM blocks b WHERE b.blocker_id = ?)`,
		`u.id NOT IN (SELECT b.blocker_id FROM blocks b WHERE b.blocked_id = ?)`,
		// already matched (any active match in this mode)
		`u.id NOT IN (SELECT CASE WHEN m.user_a_id = ? THEN m.user_b_id ELSE m.user_a_id END FROM matches m
			WHERE (m.user_a_id = ? OR m.user_b_id = ?) AND m.mode = ? AND m.status <> 'unmatched')`,
	}
	ctxType, ctxID := contextOf(req)
	args := []any{
		viewerID,
		string(req.Mode),
		viewerID, string(req.Mode), ctxType, ctxID,
		viewerID, string(req.Mode),
		viewerID,
		viewerID,
		viewerID, viewerID, viewerID, string(req.Mode),
	}

	if req.Mode == ModeHackathon && req.HackathonID > 0 {
		where = append(where, `u.id IN (SELECT hp.user_id FROM hackathon_participants hp WHERE hp.hackathon_id = ? AND hp.looking_for_team = 1)`)
		args = append(args, req.HackathonID)
	}

	f := req.Filters
	if f.ProjectIntent != "" {
		where = append(where, "(p.project_intent = ? OR p.project_intent = 'both')")
		args = append(args, f.ProjectIntent)
	}
	if len(f.SkillIDs) > 0 {
		where = append(where, "u.id IN (SELECT us.user_id FROM user_skills us WHERE us.skill_id IN (?))")
		args = append(args, f.SkillIDs)
	}
	if len(f.RoleIDs) > 0 {
		where = append(where, "u.id IN (SELECT ur.user_id FROM user_roles ur WHERE ur.role_id IN (?))")
		args = append(args, f.RoleIDs)
	}
	if len(f.InterestIDs) > 0 {
		where = append(where, "u.id IN (SELECT ui.user_id FROM user_interests ui WHERE ui.interest_id IN (?))")
		args = append(args, f.InterestIDs)
	}
	if len(f.ExperienceLevels) > 0 {
		where = append(where, "p.experience_level IN (?)")
		args = append(args, f.ExperienceLevels)
	}
	if f.LocationCity != "" {
		where = append(where, "p.location_city LIKE ?")
		args = append(args, f.LocationCity+"%")
	}
	if f.LocationCountry != "" {
		where = append(where, "p.location_country LIKE ?")
		args = append(args, f.LocationCountry+"%")
	}
	if f.RemoteOnly {
		where = append(where, "p.is_remote_ok = 1")
	}

	q := `SELECT p.user_id, p.experience_level, p.location_city, p.location_country, p.is_remote_ok, p.availability,
			p.project_intent, u.last_active_at, u.created_at, u.is_pro
		FROM users u JOIN profiles p ON p.user_id = u.id
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY u.last_active_at DESC LIMIT ?`
	args = append(args, limit)

	q, args, err := sqlx.In(q, args...)
	if err != nil {
		return nil, err
	}
	var rows []candidate
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	byID := make(map[uint64]*candidate, len(rows))
	out := make([]*candidate, 0, len(rows))
	for i := range rows {
		byID[rows[i].UserID] = &rows[i]
		out = append(out, &rows[i])
	}
	if err := r.attachSets(ctx, byID); err != nil {
		return nil, err
	}
	return out, nil
}

// attachSets loads skills/roles/interests/hackathons for all candidates in 4 queries.
func (r *Repository) attachSets(ctx context.Context, byID map[uint64]*candidate) error {
	if len(byID) == 0 {
		return nil
	}
	ids := make([]uint64, 0, len(byID))
	for id, c := range byID {
		ids = append(ids, id)
		c.Skills = map[uint64]struct{}{}
		c.Roles = map[uint64]struct{}{}
		c.Interests = map[uint64]struct{}{}
		c.Hackathons = map[uint64]struct{}{}
	}
	type pair struct {
		UserID uint64 `db:"user_id"`
		ID     uint64 `db:"id"`
	}
	load := func(query string, assign func(c *candidate, id uint64)) error {
		q, args, _ := sqlx.In(query, ids)
		var rows []pair
		if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
			return err
		}
		for _, p := range rows {
			if c, ok := byID[p.UserID]; ok {
				assign(c, p.ID)
			}
		}
		return nil
	}
	if err := load(`SELECT user_id, skill_id AS id FROM user_skills WHERE user_id IN (?)`, func(c *candidate, id uint64) { c.Skills[id] = struct{}{} }); err != nil {
		return err
	}
	if err := load(`SELECT user_id, role_id AS id FROM user_roles WHERE user_id IN (?)`, func(c *candidate, id uint64) { c.Roles[id] = struct{}{} }); err != nil {
		return err
	}
	if err := load(`SELECT user_id, interest_id AS id FROM user_interests WHERE user_id IN (?)`, func(c *candidate, id uint64) { c.Interests[id] = struct{}{} }); err != nil {
		return err
	}
	return load(`SELECT hp.user_id, hp.hackathon_id AS id FROM hackathon_participants hp JOIN hackathons h ON h.id = hp.hackathon_id
		WHERE hp.user_id IN (?) AND h.status IN ('upcoming','ongoing')`, func(c *candidate, id uint64) { c.Hackathons[id] = struct{}{} })
}

// SwipedTargets returns ids the viewer has already swiped in this mode/context
// (used to filter a cached deck without recomputing it).
func (r *Repository) SwipedTargets(ctx context.Context, viewerID uint64, mode Mode, ctxType string, ctxID uint64) (map[uint64]struct{}, error) {
	var ids []uint64
	err := r.db.SelectContext(ctx, &ids, `SELECT target_id FROM swipes WHERE swiper_id = ? AND mode = ? AND context_type = ? AND context_id = ?`,
		viewerID, string(mode), ctxType, ctxID)
	if err != nil {
		return nil, err
	}
	out := make(map[uint64]struct{}, len(ids))
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out, nil
}

// ProjectRolesNeeded returns the role ids a project is hiring for (boosts role fit).
func (r *Repository) ProjectRolesNeeded(ctx context.Context, projectID uint64) (map[uint64]struct{}, error) {
	var ids []uint64
	if err := r.db.SelectContext(ctx, &ids, `SELECT role_id FROM project_roles_needed WHERE project_id = ?`, projectID); err != nil {
		return nil, err
	}
	out := make(map[uint64]struct{}, len(ids))
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out, nil
}

func contextOf(req DeckRequest) (string, uint64) {
	switch {
	case req.Mode == ModeHackathon && req.HackathonID > 0:
		return "hackathon", req.HackathonID
	case req.Mode == ModeProject && req.ProjectID > 0:
		return "project", req.ProjectID
	default:
		return "general", 0
	}
}
