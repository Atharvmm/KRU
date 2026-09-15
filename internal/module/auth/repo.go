package auth

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/pkg/database/mysql"
)

type Repository struct {
	db *sqlx.DB
}

func NewRepository(db *sqlx.DB) *Repository { return &Repository{db: db} }

const userCols = `id, email, password_hash, full_name, phone, avatar_url, email_verified_at,
	status, is_flagged, is_pro, last_active_at, created_at, updated_at`

func (r *Repository) FindUserByEmail(ctx context.Context, email string) (*User, error) {
	var u User
	err := r.db.GetContext(ctx, &u, `SELECT `+userCols+` FROM users WHERE email = ? LIMIT 1`, email)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) FindUserByID(ctx context.Context, id uint64) (*User, error) {
	var u User
	err := r.db.GetContext(ctx, &u, `SELECT `+userCols+` FROM users WHERE id = ? LIMIT 1`, id)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// CreateUser inserts the user and an empty profile row in one transaction.
func (r *Repository) CreateUser(ctx context.Context, email string, passwordHash *string, fullName, phone, avatarURL string, emailVerified bool) (uint64, error) {
	var id uint64
	err := mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		var verifiedAt any
		if emailVerified {
			verifiedAt = time.Now().UTC()
		}
		res, err := tx.ExecContext(ctx, `INSERT INTO users (email, password_hash, full_name, phone, avatar_url, email_verified_at, last_active_at)
			VALUES (?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, NOW())`,
			email, passwordHash, fullName, phone, avatarURL, verifiedAt)
		if err != nil {
			return err
		}
		newID, err := res.LastInsertId()
		if err != nil {
			return err
		}
		id = uint64(newID)
		_, err = tx.ExecContext(ctx, `INSERT INTO profiles (user_id) VALUES (?)`, id)
		return err
	})
	return id, err
}

func (r *Repository) UpdatePassword(ctx context.Context, userID uint64, hash string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET password_hash = ? WHERE id = ?`, hash, userID)
	return err
}

func (r *Repository) TouchLastActive(ctx context.Context, userID uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET last_active_at = NOW() WHERE id = ?`, userID)
	return err
}

// ---- OAuth accounts ----

func (r *Repository) FindUserByOAuth(ctx context.Context, provider, providerUserID string) (*User, error) {
	var u User
	err := r.db.GetContext(ctx, &u, `SELECT u.id, u.email, u.password_hash, u.full_name, u.phone, u.avatar_url, u.email_verified_at,
			u.status, u.is_flagged, u.is_pro, u.last_active_at, u.created_at, u.updated_at
		FROM oauth_accounts oa JOIN users u ON u.id = oa.user_id
		WHERE oa.provider = ? AND oa.provider_user_id = ? LIMIT 1`, provider, providerUserID)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) LinkOAuth(ctx context.Context, userID uint64, provider, providerUserID, email string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO oauth_accounts (user_id, provider, provider_user_id, email)
		VALUES (?, ?, ?, ?) ON DUPLICATE KEY UPDATE email = VALUES(email), user_id = VALUES(user_id)`,
		userID, provider, providerUserID, email)
	return err
}

func (r *Repository) MarkEmailVerified(ctx context.Context, userID uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET email_verified_at = COALESCE(email_verified_at, NOW()) WHERE id = ?`, userID)
	return err
}

func (r *Repository) UpdateAvatarIfEmpty(ctx context.Context, userID uint64, avatarURL string) error {
	if avatarURL == "" {
		return nil
	}
	_, err := r.db.ExecContext(ctx, `UPDATE users SET avatar_url = COALESCE(avatar_url, ?) WHERE id = ?`, avatarURL, userID)
	return err
}

// ---- refresh tokens ----

func (r *Repository) StoreRefreshToken(ctx context.Context, userID uint64, tokenHash string, expiresAt time.Time, userAgent, ip string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO refresh_tokens (user_id, token_hash, expires_at, user_agent, ip_address)
		VALUES (?, ?, ?, NULLIF(?, ''), NULLIF(?, ''))`, userID, tokenHash, expiresAt, truncate(userAgent, 255), ip)
	return err
}

func (r *Repository) FindRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	var t RefreshToken
	err := r.db.GetContext(ctx, &t, `SELECT id, user_id, token_hash, expires_at, revoked_at FROM refresh_tokens WHERE token_hash = ? LIMIT 1`, tokenHash)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, id uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE id = ? AND revoked_at IS NULL`, id)
	return err
}

func (r *Repository) RevokeAllRefreshTokens(ctx context.Context, userID uint64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE refresh_tokens SET revoked_at = NOW() WHERE user_id = ? AND revoked_at IS NULL`, userID)
	return err
}

// ---- password reset ----

func (r *Repository) StoreResetToken(ctx context.Context, userID uint64, tokenHash string, expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO password_reset_tokens (user_id, token_hash, expires_at) VALUES (?, ?, ?)`, userID, tokenHash, expiresAt)
	return err
}

// ConsumeResetToken atomically marks a valid token used and returns its user id.
func (r *Repository) ConsumeResetToken(ctx context.Context, tokenHash string) (uint64, error) {
	var userID uint64
	err := mysql.WithTx(ctx, r.db, func(tx *sqlx.Tx) error {
		var row struct {
			ID     uint64 `db:"id"`
			UserID uint64 `db:"user_id"`
		}
		err := tx.GetContext(ctx, &row, `SELECT id, user_id FROM password_reset_tokens
			WHERE token_hash = ? AND used_at IS NULL AND expires_at > NOW() LIMIT 1 FOR UPDATE`, tokenHash)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE password_reset_tokens SET used_at = NOW() WHERE id = ?`, row.ID); err != nil {
			return err
		}
		userID = row.UserID
		return nil
	})
	return userID, err
}

func truncate(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// ErrNoRows re-exported for usecases.
var ErrNoRows = sql.ErrNoRows
