package project

import (
	"context"
	"strings"

	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/pkg/database/mysql"
)

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

const cols = `p.id, p.owner_id, u.full_name AS owner_name, u.avatar_url AS owner_avatar, p.title, p.description,
	p.stage, p.commitment, p.status, p.team_size_target, p.created_at, p.updated_at`

func (r *Repository) Get(ctx context.Context, id uint64) (*Row, error) {
	var row Row
	err := r.db.GetContext(ctx, &row, `SELECT `+cols+` FROM projects p JOIN users u ON u.id = p.owner_id WHERE p.id = ?`, id)
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *Repository) ListByOwner(ctx context.Context, ownerID uint64) ([]Row, error) {
	var rows []Row
	err := r.db.SelectContext(ctx, &rows, `SELECT `+cols+` FROM projects p JOIN users u ON u.id = p.owner_id
		WHERE p.owner_id = ? ORDER BY p.created_at DESC`, ownerID)
	return rows, err
}

// ListOpen browses open projects (excluding the viewer's own) with optional filters.
func (r *Repository) ListOpen(ctx context.Context, viewerID uint64, f ListFilter) ([]Row, error) {
	where := []string{"p.status = 'open'", "p.owner_id <> ?", "u.status = 'active'", "u.is_flagged = 0"}
	args := []any{viewerID}
	if f.Stage != "" {
		where = append(where, "p.stage = ?")
		args = append(args, f.Stage)
	}
	if len(f.InterestIDs) > 0 {
		where = append(where, "p.id IN (SELECT project_id FROM project_interests WHERE interest_id IN (?))")
		args = append(args, f.InterestIDs)
	}
	if len(f.RoleIDs) > 0 {
		where = append(where, "p.id IN (SELECT project_id FROM project_roles_needed WHERE role_id IN (?))")
		args = append(args, f.RoleIDs)
	}
	q := `SELECT ` + cols + ` FROM projects p JOIN users u ON u.id = p.owner_id WHERE ` +
		strings.Join(where, " AND ") + ` ORDER BY p.created_at DESC LIMIT ? OFFSET ?`
	args = append(args, f.Limit, f.Offset)
	q, args, err := sqlx.In(q, args...)
	if err != nil {
		return nil, err
	}
	var rows []Row
	err = r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...)
	return rows, err
}

func (r *Repository) Create(ctx context.Context, ownerID uint64, req CreateRequest) (uint64, error) {
	var id uint64
	err := mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		stage, commitment, size := req.Stage, req.Commitment, req.TeamSizeTarget
		if stage == "" {
			stage = "idea"
		}
		if commitment == "" {
			commitment = "part_time"
		}
		if size == 0 {
			size = 3
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO projects (owner_id, title, description, stage, commitment, team_size_target)
			VALUES (?, ?, NULLIF(?, ''), ?, ?, ?)`, ownerID, strings.TrimSpace(req.Title), req.Description, stage, commitment, size)
		if err != nil {
			return err
		}
		newID, _ := res.LastInsertId()
		id = uint64(newID)
		if err := setInterests(ctx, tx, id, req.InterestIDs); err != nil {
			return err
		}
		return setRoles(ctx, tx, id, req.RolesNeeded)
	})
	return id, err
}

func (r *Repository) Update(ctx context.Context, id uint64, req UpdateRequest) error {
	return mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		set, args := []string{}, []any{}
		add := func(col string, v any) { set = append(set, col+" = ?"); args = append(args, v) }
		if req.Title != nil {
			add("title", strings.TrimSpace(*req.Title))
		}
		if req.Description != nil {
			set = append(set, "description = NULLIF(?, '')")
			args = append(args, *req.Description)
		}
		if req.Stage != nil {
			add("stage", *req.Stage)
		}
		if req.Commitment != nil {
			add("commitment", *req.Commitment)
		}
		if req.Status != nil {
			add("status", *req.Status)
		}
		if req.TeamSizeTarget != nil {
			add("team_size_target", *req.TeamSizeTarget)
		}
		if len(set) > 0 {
			args = append(args, id)
			if _, err := tx.ExecContext(ctx, `UPDATE projects SET `+strings.Join(set, ", ")+` WHERE id = ?`, args...); err != nil {
				return err
			}
		}
		if req.InterestIDs != nil {
			if err := setInterests(ctx, tx, id, req.InterestIDs); err != nil {
				return err
			}
		}
		if req.RolesNeeded != nil {
			if err := setRoles(ctx, tx, id, req.RolesNeeded); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *Repository) Delete(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	return err
}

func setInterests(ctx context.Context, tx *sqlx.Tx, projectID uint64, ids []uint64) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM project_interests WHERE project_id = ?`, projectID); err != nil {
		return err
	}
	for _, id := range ids {
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO project_interests (project_id, interest_id) VALUES (?, ?)`, projectID, id); err != nil {
			return err
		}
	}
	return nil
}

func setRoles(ctx context.Context, tx *sqlx.Tx, projectID uint64, roles []RoleInput) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM project_roles_needed WHERE project_id = ?`, projectID); err != nil {
		return err
	}
	for _, rl := range roles {
		hc := rl.Headcount
		if hc == 0 {
			hc = 1
		}
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO project_roles_needed (project_id, role_id, headcount) VALUES (?, ?, ?)`, projectID, rl.RoleID, hc); err != nil {
			return err
		}
	}
	return nil
}

type projTag struct {
	ProjectID uint64 `db:"project_id"`
	Tag
}
type projRole struct {
	ProjectID uint64 `db:"project_id"`
	RoleNeeded
}

func (r *Repository) InterestsFor(ctx context.Context, ids []uint64) (map[uint64][]Tag, error) {
	out := map[uint64][]Tag{}
	if len(ids) == 0 {
		return out, nil
	}
	q, args, _ := sqlx.In(`SELECT pi.project_id, i.id, i.name FROM project_interests pi JOIN interests i ON i.id = pi.interest_id WHERE pi.project_id IN (?) ORDER BY i.name`, ids)
	var rows []projTag
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ProjectID] = append(out[row.ProjectID], row.Tag)
	}
	return out, nil
}

func (r *Repository) RolesFor(ctx context.Context, ids []uint64) (map[uint64][]RoleNeeded, error) {
	out := map[uint64][]RoleNeeded{}
	if len(ids) == 0 {
		return out, nil
	}
	q, args, _ := sqlx.In(`SELECT prn.project_id, r.id, r.name, prn.headcount FROM project_roles_needed prn JOIN roles r ON r.id = prn.role_id WHERE prn.project_id IN (?) ORDER BY r.name`, ids)
	var rows []projRole
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ProjectID] = append(out[row.ProjectID], row.RoleNeeded)
	}
	return out, nil
}
