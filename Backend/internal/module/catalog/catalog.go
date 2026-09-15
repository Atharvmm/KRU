// Package catalog serves the lookup vocabularies (skills, roles, interests)
// used by profiles, projects and filters. Read-only; seeded via migrations.
package catalog

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

type Item struct {
	ID       uint64  `db:"id" json:"id"`
	Name     string  `db:"name" json:"name"`
	Slug     string  `db:"slug" json:"slug"`
	Category *string `db:"category" json:"category,omitempty"`
}

// ---- repo ----

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Skills(ctx context.Context, q string) ([]Item, error) {
	var out []Item
	err := r.db.SelectContext(ctx, &out,
		`SELECT id, name, slug, category FROM skills WHERE (? = '' OR name LIKE CONCAT('%', ?, '%')) ORDER BY category, name LIMIT 200`, q, q)
	return out, err
}

func (r *Repository) Roles(ctx context.Context) ([]Item, error) {
	var out []Item
	err := r.db.SelectContext(ctx, &out, `SELECT id, name, slug, NULL AS category FROM roles ORDER BY name`)
	return out, err
}

func (r *Repository) Interests(ctx context.Context) ([]Item, error) {
	var out []Item
	err := r.db.SelectContext(ctx, &out, `SELECT id, name, slug, NULL AS category FROM interests ORDER BY name`)
	return out, err
}

// ---- usecase (thin; kept for structural symmetry) ----

type Usecase struct{ repo *Repository }

func NewUsecase(r *Repository) *Usecase { return &Usecase{repo: r} }

func (u *Usecase) Skills(ctx context.Context, q string) ([]Item, error) {
	items, err := u.repo.Skills(ctx, strings.TrimSpace(q))
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}
func (u *Usecase) Roles(ctx context.Context) ([]Item, error) {
	items, err := u.repo.Roles(ctx)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}
func (u *Usecase) Interests(ctx context.Context) ([]Item, error) {
	items, err := u.repo.Interests(ctx)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return items, nil
}

// ---- handler ----

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(public *gin.RouterGroup) {
	g := public.Group("/catalog")
	g.GET("/skills", func(c *gin.Context) {
		items, err := h.uc.Skills(c.Request.Context(), c.Query("q"))
		respond(c, items, err)
	})
	g.GET("/roles", func(c *gin.Context) {
		items, err := h.uc.Roles(c.Request.Context())
		respond(c, items, err)
	})
	g.GET("/interests", func(c *gin.Context) {
		items, err := h.uc.Interests(c.Request.Context())
		respond(c, items, err)
	})
}

func respond(c *gin.Context, items []Item, err error) {
	if err != nil {
		httpx.Error(c, err)
		return
	}
	if items == nil {
		items = []Item{}
	}
	httpx.OK(c, items)
}
