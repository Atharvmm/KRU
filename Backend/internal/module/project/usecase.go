package project

import (
	"context"

	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
	"github.com/Atharvmm/KRU/pkg/moderation"
)

type Usecase struct{ repo *Repository }

func NewUsecase(repo *Repository) *Usecase { return &Usecase{repo: repo} }

func (u *Usecase) Get(ctx context.Context, id uint64) (*View, error) {
	row, err := u.repo.Get(ctx, id)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("project not found")
		}
		return nil, apperror.Internal(err)
	}
	views, err := u.hydrate(ctx, []Row{*row})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (u *Usecase) Mine(ctx context.Context, ownerID uint64) ([]View, error) {
	rows, err := u.repo.ListByOwner(ctx, ownerID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.hydrate(ctx, rows)
}

func (u *Usecase) Browse(ctx context.Context, viewerID uint64, f ListFilter) ([]View, error) {
	rows, err := u.repo.ListOpen(ctx, viewerID, f)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.hydrate(ctx, rows)
}

func (u *Usecase) Create(ctx context.Context, ownerID uint64, req CreateRequest) (*View, error) {
	if err := moderation.Check(req.Title, req.Description); err != nil {
		return nil, err
	}
	id, err := u.repo.Create(ctx, ownerID, req)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.Get(ctx, id)
}

func (u *Usecase) Update(ctx context.Context, userID, id uint64, req UpdateRequest) (*View, error) {
	if err := moderation.CheckOptional(req.Title, req.Description); err != nil {
		return nil, err
	}
	if err := u.assertOwner(ctx, userID, id); err != nil {
		return nil, err
	}
	if err := u.repo.Update(ctx, id, req); err != nil {
		return nil, apperror.Internal(err)
	}
	return u.Get(ctx, id)
}

func (u *Usecase) Delete(ctx context.Context, userID, id uint64) error {
	if err := u.assertOwner(ctx, userID, id); err != nil {
		return err
	}
	if err := u.repo.Delete(ctx, id); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// OwnerOf is used by discovery/swipe to validate a project context.
func (u *Usecase) OwnerOf(ctx context.Context, id uint64) (uint64, error) {
	row, err := u.repo.Get(ctx, id)
	if err != nil {
		if mysql.IsNoRows(err) {
			return 0, apperror.NotFound("project not found")
		}
		return 0, apperror.Internal(err)
	}
	return row.OwnerID, nil
}

func (u *Usecase) assertOwner(ctx context.Context, userID, id uint64) error {
	owner, err := u.OwnerOf(ctx, id)
	if err != nil {
		return err
	}
	if owner != userID {
		return apperror.Forbidden("you do not own this project")
	}
	return nil
}

func (u *Usecase) hydrate(ctx context.Context, rows []Row) ([]View, error) {
	ids := make([]uint64, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	interests, err := u.repo.InterestsFor(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	roles, err := u.repo.RolesFor(ctx, ids)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	out := make([]View, 0, len(rows))
	for _, r := range rows {
		v := View{
			ID: r.ID, OwnerID: r.OwnerID, OwnerName: r.OwnerName, OwnerAvatarURL: r.OwnerAvatar.String,
			Title: r.Title, Description: r.Description.String, Stage: r.Stage, Commitment: r.Commitment,
			Status: r.Status, TeamSizeTarget: r.TeamSizeTarget, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
			Interests: interests[r.ID], RolesNeeded: roles[r.ID],
		}
		if v.Interests == nil {
			v.Interests = []Tag{}
		}
		if v.RolesNeeded == nil {
			v.RolesNeeded = []RoleNeeded{}
		}
		out = append(out, v)
	}
	return out, nil
}
