// Package notification is the in-app inbox. Rows are written by the
// notification worker (reacting to domain events) and read by the client.
package notification

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

// ---- models ----

type Notification struct {
	ID        uint64          `db:"id" json:"id"`
	UserID    uint64          `db:"user_id" json:"-"`
	Type      string          `db:"type" json:"type"`
	Title     string          `db:"title" json:"title"`
	Body      *string         `db:"body" json:"body,omitempty"`
	Data      json.RawMessage `db:"data" json:"data,omitempty"`
	IsRead    bool            `db:"is_read" json:"is_read"`
	ReadAt    *time.Time      `db:"read_at" json:"read_at,omitempty"`
	CreatedAt time.Time       `db:"created_at" json:"created_at"`
}

// Recipient is the minimal user info the worker needs for outbound delivery.
type Recipient struct {
	ID       uint64 `db:"id"`
	Email    string `db:"email"`
	FullName string `db:"full_name"`
}

// ---- repo ----

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

func (r *Repository) Create(ctx context.Context, userID uint64, typ, title, body string, data map[string]any) (uint64, error) {
	var raw []byte
	if data != nil {
		raw, _ = json.Marshal(data)
	}
	res, err := r.db.ExecContext(ctx, `INSERT INTO notifications (user_id, type, title, body, data) VALUES (?, ?, ?, NULLIF(?, ''), ?)`,
		userID, typ, title, body, nullableJSON(raw))
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	return uint64(id), nil
}

func nullableJSON(b []byte) any {
	if len(b) == 0 {
		return nil
	}
	return string(b)
}

func (r *Repository) List(ctx context.Context, userID uint64, unreadOnly bool, limit, offset int) ([]Notification, error) {
	var out []Notification
	err := r.db.SelectContext(ctx, &out, `SELECT id, user_id, type, title, body, data, is_read, read_at, created_at FROM notifications
		WHERE user_id = ? AND (? = 0 OR is_read = 0) ORDER BY created_at DESC LIMIT ? OFFSET ?`, userID, unreadOnly, limit, offset)
	return out, err
}

func (r *Repository) UnreadCount(ctx context.Context, userID uint64) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0`, userID)
	return n, err
}

func (r *Repository) MarkRead(ctx context.Context, userID, id uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notifications SET is_read = 1, read_at = NOW() WHERE id = ? AND user_id = ? AND is_read = 0`, id, userID)
	return err
}

func (r *Repository) MarkAllRead(ctx context.Context, userID uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE notifications SET is_read = 1, read_at = NOW() WHERE user_id = ? AND is_read = 0`, userID)
	return err
}

// Recipients loads name/email for a set of users (worker helper).
func (r *Repository) Recipients(ctx context.Context, ids []uint64) (map[uint64]Recipient, error) {
	out := map[uint64]Recipient{}
	if len(ids) == 0 {
		return out, nil
	}
	q, args, _ := sqlx.In(`SELECT id, email, full_name FROM users WHERE id IN (?)`, ids)
	var rows []Recipient
	if err := r.db.SelectContext(ctx, &rows, r.db.Rebind(q), args...); err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ID] = row
	}
	return out, nil
}

// ---- usecase ----

type Usecase struct{ repo *Repository }

func NewUsecase(repo *Repository) *Usecase { return &Usecase{repo: repo} }

func (u *Usecase) List(ctx context.Context, userID uint64, unreadOnly bool, limit, offset int) ([]Notification, int, error) {
	items, err := u.repo.List(ctx, userID, unreadOnly, limit, offset)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	unread, err := u.repo.UnreadCount(ctx, userID)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	if items == nil {
		items = []Notification{}
	}
	return items, unread, nil
}

func (u *Usecase) MarkRead(ctx context.Context, userID, id uint64) error {
	if err := u.repo.MarkRead(ctx, userID, id); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (u *Usecase) MarkAllRead(ctx context.Context, userID uint64) error {
	if err := u.repo.MarkAllRead(ctx, userID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// ---- handler ----

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	g := protected.Group("/notifications")
	g.GET("", h.list)
	g.POST("/read-all", h.readAll)
	g.POST("/:id/read", h.read)
}

func (h *Handler) list(c *gin.Context) {
	p := httpx.GetPagination(c, 30, 100)
	items, unread, err := h.uc.List(c.Request.Context(), middleware.UserID(c), c.Query("unread_only") == "1", p.Limit, p.Offset)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OKWithMeta(c, items, gin.H{"limit": p.Limit, "offset": p.Offset, "unread_count": unread})
}

func (h *Handler) read(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	if err := h.uc.MarkRead(c.Request.Context(), middleware.UserID(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) readAll(c *gin.Context) {
	if err := h.uc.MarkAllRead(c.Request.Context(), middleware.UserID(c)); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}
