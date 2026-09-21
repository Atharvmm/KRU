package profile

import (
	"context"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/pkg/database/mysql"
)

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

const rowCols = `p.user_id, u.full_name, u.email, u.avatar_url, u.phone, u.is_pro, u.last_active_at,
	p.headline, p.bio, p.experience_level, p.location_city, p.location_country, p.is_remote_ok,
	p.availability, p.looking_for, p.project_intent, p.resume_url, p.portfolio_url, p.github_url,
	p.linkedin_url, p.is_complete, p.completed_at, p.created_at, p.updated_at`

func (r *Repository) Get(ctx context.Context, userID uint64) (*Row, error) {
	var row Row
	err := r.db.GetContext(ctx, &row, `SELECT `+rowCols+` FROM profiles p JOIN users u ON u.id = p.user_id WHERE p.user_id = ?`, userID)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// GetMany loads rows for a set of users (active, non-deleted).
func (r *Repository) GetMany(ctx context.Context, userIDs []uint64) ([]Row, error) {
	if len(userIDs) == 0 {
		return nil, nil
	}
	q, args, err := sqlx.In(`SELECT `+rowCols+` FROM profiles p JOIN users u ON u.id = p.user_id
		WHERE p.user_id IN (?) AND u.status = 'active'`, userIDs)
	if err != nil {
		return nil, err
	}
	var rows []Row
	err = r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...)
	return rows, err
}

// Update applies scalar fields then replaces the skill/role/interest sets, all in one tx.
func (r *Repository) Update(ctx context.Context, userID uint64, req UpdateRequest) error {
	return mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		// users table
		if req.FullName != nil || req.Phone != nil {
			set, args := []string{}, []any{}
			if req.FullName != nil {
				set = append(set, "full_name = ?")
				args = append(args, strings.TrimSpace(*req.FullName))
			}
			if req.Phone != nil {
				set = append(set, "phone = NULLIF(?, '')")
				args = append(args, *req.Phone)
			}
			args = append(args, userID)
			if _, err := tx.ExecContext(ctx, `UPDATE users SET `+strings.Join(set, ", ")+` WHERE id = ?`, args...); err != nil {
				return err
			}
		}

		// profiles table
		set, args := []string{}, []any{}
		add := func(col string, v any) { set = append(set, col+" = ?"); args = append(args, v) }
		addNullable := func(col string, v *string) {
			if v != nil {
				set = append(set, col+" = NULLIF(?, '')")
				args = append(args, strings.TrimSpace(*v))
			}
		}
		addNullable("headline", req.Headline)
		addNullable("bio", req.Bio)
		if req.ExperienceLevel != nil {
			add("experience_level", *req.ExperienceLevel)
		}
		addNullable("location_city", req.LocationCity)
		addNullable("location_country", req.LocationCountry)
		if req.IsRemoteOK != nil {
			add("is_remote_ok", *req.IsRemoteOK)
		}
		if req.Availability != nil {
			add("availability", *req.Availability)
		}
		if req.LookingFor != nil {
			add("looking_for", *req.LookingFor)
		}
		if req.ProjectIntent != nil {
			add("project_intent", *req.ProjectIntent)
		}
		addNullable("portfolio_url", req.PortfolioURL)
		addNullable("github_url", req.GithubURL)
		addNullable("linkedin_url", req.LinkedinURL)
		if len(set) > 0 {
			args = append(args, userID)
			if _, err := tx.ExecContext(ctx, `UPDATE profiles SET `+strings.Join(set, ", ")+` WHERE user_id = ?`, args...); err != nil {
				return err
			}
		}

		// Tag sets: nil slice = unchanged, empty slice = clear.
		if req.Skills != nil {
			if _, err := tx.ExecContext(ctx, `DELETE FROM user_skills WHERE user_id = ?`, userID); err != nil {
				return err
			}
			for _, s := range req.Skills {
				prof := s.Proficiency
				if prof == "" {
					prof = "comfortable"
				}
				if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO user_skills (user_id, skill_id, proficiency) VALUES (?, ?, ?)`, userID, s.SkillID, prof); err != nil {
					return err
				}
			}
		}
		if req.RoleIDs != nil {
			if err := replaceSet(ctx, tx, "user_roles", "role_id", userID, req.RoleIDs); err != nil {
				return err
			}
		}
		if req.InterestIDs != nil {
			if err := replaceSet(ctx, tx, "user_interests", "interest_id", userID, req.InterestIDs); err != nil {
				return err
			}
		}

		// Recompute completeness: name + bio + >=1 skill + >=1 role + experience.
		_, err := tx.ExecContext(ctx, `UPDATE profiles p SET
			p.is_complete = (
				p.bio IS NOT NULL AND CHAR_LENGTH(p.bio) >= 20
				AND EXISTS (SELECT 1 FROM user_skills us WHERE us.user_id = p.user_id)
				AND EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id = p.user_id)
			),
			p.completed_at = CASE WHEN p.completed_at IS NULL AND
				(p.bio IS NOT NULL AND CHAR_LENGTH(p.bio) >= 20
				AND EXISTS (SELECT 1 FROM user_skills us WHERE us.user_id = p.user_id)
				AND EXISTS (SELECT 1 FROM user_roles ur WHERE ur.user_id = p.user_id))
				THEN NOW() ELSE p.completed_at END
			WHERE p.user_id = ?`, userID)
		return err
	})
}

func replaceSet(ctx context.Context, tx *sqlx.Tx, table, col string, userID uint64, ids []uint64) error {
	if _, err := tx.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s WHERE user_id = ?`, table), userID); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`INSERT IGNORE INTO %s (user_id, %s) VALUES (?, ?)`, table, col), userID, id); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) SetAvatar(ctx context.Context, userID uint64, url string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET avatar_url = ? WHERE id = ?`, url, userID)
	return err
}

func (r *Repository) SetResume(ctx context.Context, userID uint64, url string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE profiles SET resume_url = ? WHERE user_id = ?`, url, userID)
	return err
}

// ---- batched tag loaders (used to hydrate cards) ----

type userTag struct {
	UserID uint64 `db:"user_id"`
	Tag
}
type userSkill struct {
	UserID uint64 `db:"user_id"`
	SkillTag
}
type userHackathon struct {
	UserID uint64 `db:"user_id"`
	HackathonTag
}
type userCommitment struct {
	UserID uint64 `db:"user_id"`
	CommitmentSummary
}

func (r *Repository) SkillsFor(ctx context.Context, userIDs []uint64) (map[uint64][]SkillTag, error) {
	out := map[uint64][]SkillTag{}
	if len(userIDs) == 0 {
		return out, nil
	}
	q, args, _ := sqlx.In(`SELECT us.user_id, s.id, s.name, us.proficiency FROM user_skills us JOIN skills s ON s.id = us.skill_id WHERE us.user_id IN (?) ORDER BY s.name`, userIDs)
	var rows []userSkill
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.SkillTag)
	}
	return out, nil
}

func (r *Repository) RolesFor(ctx context.Context, userIDs []uint64) (map[uint64][]Tag, error) {
	return r.tagsFor(ctx, `SELECT ur.user_id, r.id, r.name FROM user_roles ur JOIN roles r ON r.id = ur.role_id WHERE ur.user_id IN (?) ORDER BY r.name`, userIDs)
}

func (r *Repository) InterestsFor(ctx context.Context, userIDs []uint64) (map[uint64][]Tag, error) {
	return r.tagsFor(ctx, `SELECT ui.user_id, i.id, i.name FROM user_interests ui JOIN interests i ON i.id = ui.interest_id WHERE ui.user_id IN (?) ORDER BY i.name`, userIDs)
}

func (r *Repository) tagsFor(ctx context.Context, query string, userIDs []uint64) (map[uint64][]Tag, error) {
	out := map[uint64][]Tag{}
	if len(userIDs) == 0 {
		return out, nil
	}
	q, args, _ := sqlx.In(query, userIDs)
	var rows []userTag
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.Tag)
	}
	return out, nil
}

func (r *Repository) HackathonsFor(ctx context.Context, userIDs []uint64) (map[uint64][]HackathonTag, error) {
	out := map[uint64][]HackathonTag{}
	if len(userIDs) == 0 {
		return out, nil
	}
	q, args, _ := sqlx.In(`SELECT hp.user_id, h.id, h.name, h.starts_at, h.ends_at FROM hackathon_participants hp
		JOIN hackathons h ON h.id = hp.hackathon_id
		WHERE hp.user_id IN (?) AND h.status IN ('upcoming','ongoing') ORDER BY h.starts_at`, userIDs)
	var rows []userHackathon
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.HackathonTag)
	}
	return out, nil
}

func (r *Repository) CommitmentsFor(ctx context.Context, userIDs []uint64) (map[uint64][]CommitmentSummary, error) {
	out := map[uint64][]CommitmentSummary{}
	if len(userIDs) == 0 {
		return out, nil
	}
	q, args, _ := sqlx.In(`SELECT c.user_id, c.type,
			COALESCE(p.title, h.name, '') AS title,
			COALESCE(c.starts_at, h.starts_at) AS starts_at,
			COALESCE(c.ends_at, h.ends_at) AS ends_at
		FROM commitments c
		LEFT JOIN matches m ON m.id = c.match_id
		LEFT JOIN projects p ON p.id = COALESCE(c.project_id, IF(m.context_type = 'project' AND m.context_id > 0, m.context_id, NULL))
		LEFT JOIN hackathons h ON h.id = COALESCE(c.hackathon_id, IF(m.context_type = 'hackathon' AND m.context_id > 0, m.context_id, NULL))
		WHERE c.user_id IN (?) AND c.status = 'committed'
			AND (c.match_id IS NULL OR m.status IN ('active', 'committed'))
		ORDER BY c.created_at DESC`, userIDs)
	var rows []userCommitment
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.CommitmentSummary)
	}
	return out, nil
}

func (r *Repository) Stats(ctx context.Context, userID uint64) (*Stats, error) {
	var s Stats
	err := r.db.GetContext(ctx, &s, `SELECT
		(SELECT COUNT(*) FROM hackathon_participants WHERE user_id = ?) AS hackathons_joined,
		(SELECT COUNT(*) FROM commitments WHERE user_id = ? AND type = 'project' AND status IN ('committed','completed')) AS projects_committed,
		(SELECT COUNT(*) FROM matches WHERE (user_a_id = ? OR user_b_id = ?) AND status <> 'unmatched') AS matches_total,
		(SELECT COUNT(*) FROM team_members WHERE user_id = ? AND status = 'active') AS teams_formed`,
		userID, userID, userID, userID, userID)
	return &s, err
}
