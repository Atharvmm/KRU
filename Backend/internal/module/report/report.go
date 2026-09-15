// Package report implements trust & safety: reporting a profile (auto-flagging
// after N distinct reports so it drops out of every deck immediately) and
// blocking users.
package report

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
	"github.com/Atharvmm/KRU/pkg/eventbus"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

// ---- models ----

type CreateRequest struct {
	TargetUserID uint64 `json:"target_user_id" binding:"required"`
	Reason       string `json:"reason" binding:"required,oneof=fake_profile spam harassment inappropriate scam other"`
	Details      string `json:"details" binding:"max=1000"`
}

type Report struct {
	ID           uint64    `db:"id" json:"id"`
	ReporterID   uint64    `db:"reporter_id" json:"reporter_id"`
	TargetUserID uint64    `db:"target_user_id" json:"target_user_id"`
	Reason       string    `db:"reason" json:"reason"`
	Details      *string   `db:"details" json:"details,omitempty"`
	Status       string    `db:"status" json:"status"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type BlockedUser struct {
	UserID    uint64    `db:"user_id" json:"user_id"`
	FullName  string    `db:"full_name" json:"full_name"`
	AvatarURL *string   `db:"avatar_url" json:"avatar_url,omitempty"`
	CreatedAt time.Time `db:"created_at" json:"blocked_at"`
}

// ---- repo ----

type Repository struct{ db *sqlx.DB }

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

// Create inserts the report and flags the target when open reports reach threshold.
func (r *Repository) Create(ctx context.Context, req CreateRequest, reporterID uint64, threshold int) (flagged bool, err error) {
	err = mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT INTO reports (reporter_id, target_user_id, reason, details) VALUES (?, ?, ?, NULLIF(?, ''))
			ON DUPLICATE KEY UPDATE reason = VALUES(reason), details = VALUES(details), status = 'open'`,
			reporterID, req.TargetUserID, req.Reason, req.Details); err != nil {
			return err
		}
		var n int
		if err := tx.GetContext(ctx, &n, `SELECT COUNT(*) FROM reports WHERE target_user_id = ? AND status = 'open'`, req.TargetUserID); err != nil {
			return err
		}
		if n >= threshold {
			if _, err := tx.ExecContext(ctx, `UPDATE users SET is_flagged = 1 WHERE id = ?`, req.TargetUserID); err != nil {
				return err
			}
			flagged = true
		}
		return nil
	})
	return
}

func (r *Repository) Mine(ctx context.Context, reporterID uint64) ([]Report, error) {
	var out []Report
	err := r.db.SelectContext(ctx, &out, `SELECT id, reporter_id, target_user_id, reason, details, status, created_at FROM reports WHERE reporter_id = ? ORDER BY created_at DESC`, reporterID)
	return out, err
}

func (r *Repository) Block(ctx context.Context, blockerID, blockedID uint64) error {
	return mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		if _, err := tx.ExecContext(ctx, `INSERT IGNORE INTO blocks (blocker_id, blocked_id) VALUES (?, ?)`, blockerID, blockedID); err != nil {
			return err
		}
		// Blocking also ends any active match between the two.
		a, b := blockerID, blockedID
		if a > b {
			a, b = b, a
		}
		_, err := tx.ExecContext(ctx, `UPDATE matches SET status = 'unmatched', unmatched_by = ? WHERE user_a_id = ? AND user_b_id = ? AND status <> 'unmatched'`, blockerID, a, b)
		return err
	})
}

func (r *Repository) Unblock(ctx context.Context, blockerID, blockedID uint64) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM blocks WHERE blocker_id = ? AND blocked_id = ?`, blockerID, blockedID)
	return err
}

func (r *Repository) Blocked(ctx context.Context, blockerID uint64) ([]BlockedUser, error) {
	var out []BlockedUser
	err := r.db.SelectContext(ctx, &out, `SELECT u.id AS user_id, u.full_name, u.avatar_url, b.created_at FROM blocks b JOIN users u ON u.id = b.blocked_id WHERE b.blocker_id = ? ORDER BY b.created_at DESC`, blockerID)
	return out, err
}

func (r *Repository) UserExists(ctx context.Context, id uint64) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(*) FROM users WHERE id = ? AND status = 'active'`, id)
	return n > 0, err
}

// ---- usecase ----

type Usecase struct {
	repo      *Repository
	bus       eventbus.Bus
	threshold int
}

func NewUsecase(repo *Repository, bus eventbus.Bus, threshold int) *Usecase {
	if threshold <= 0 {
		threshold = 3
	}
	return &Usecase{repo: repo, bus: bus, threshold: threshold}
}

func (u *Usecase) Report(ctx context.Context, reporterID uint64, req CreateRequest) error {
	if req.TargetUserID == reporterID {
		return apperror.Validation("you cannot report yourself")
	}
	if ok, err := u.repo.UserExists(ctx, req.TargetUserID); err != nil {
		return apperror.Internal(err)
	} else if !ok {
		return apperror.NotFound("user not found")
	}
	flagged, err := u.repo.Create(ctx, req, reporterID, u.threshold)
	if err != nil {
		return apperror.Internal(err)
	}
	u.bus.Publish(ctx, eventbus.TopicUserReported, map[string]any{
		"reporter_id": reporterID, "target_user_id": req.TargetUserID, "reason": req.Reason, "flagged": flagged,
	})
	return nil
}

func (u *Usecase) MyReports(ctx context.Context, reporterID uint64) ([]Report, error) {
	out, err := u.repo.Mine(ctx, reporterID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if out == nil {
		out = []Report{}
	}
	return out, nil
}

func (u *Usecase) Block(ctx context.Context, blockerID, blockedID uint64) error {
	if blockerID == blockedID {
		return apperror.Validation("you cannot block yourself")
	}
	if ok, err := u.repo.UserExists(ctx, blockedID); err != nil {
		return apperror.Internal(err)
	} else if !ok {
		return apperror.NotFound("user not found")
	}
	if err := u.repo.Block(ctx, blockerID, blockedID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (u *Usecase) Unblock(ctx context.Context, blockerID, blockedID uint64) error {
	if err := u.repo.Unblock(ctx, blockerID, blockedID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func (u *Usecase) Blocked(ctx context.Context, blockerID uint64) ([]BlockedUser, error) {
	out, err := u.repo.Blocked(ctx, blockerID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if out == nil {
		out = []BlockedUser{}
	}
	return out, nil
}

// ---- handler ----

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	protected.POST("/reports", h.report)
	protected.GET("/reports/mine", h.mine)
	protected.GET("/blocks", h.blocked)
	protected.POST("/blocks/:userID", h.block)
	protected.DELETE("/blocks/:userID", h.unblock)
}

func (h *Handler) report(c *gin.Context) {
	var req CreateRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.uc.Report(c.Request.Context(), middleware.UserID(c), req); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, gin.H{"message": "report submitted"})
}

func (h *Handler) mine(c *gin.Context) {
	out, err := h.uc.MyReports(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) block(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "userID")
	if !ok {
		return
	}
	if err := h.uc.Block(c.Request.Context(), middleware.UserID(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) unblock(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "userID")
	if !ok {
		return
	}
	if err := h.uc.Unblock(c.Request.Context(), middleware.UserID(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) blocked(c *gin.Context) {
	out, err := h.uc.Blocked(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}
