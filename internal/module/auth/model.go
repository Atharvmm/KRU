// Package auth implements registration, login, OAuth (Google/GitHub), token
// refresh and password reset. Layout: handler -> usecase -> repo.
package auth

import (
	"database/sql"
	"time"
)

type User struct {
	ID              uint64         `db:"id" json:"id"`
	Email           string         `db:"email" json:"email"`
	PasswordHash    sql.NullString `db:"password_hash" json:"-"`
	FullName        string         `db:"full_name" json:"full_name"`
	Phone           sql.NullString `db:"phone" json:"phone,omitempty"`
	AvatarURL       sql.NullString `db:"avatar_url" json:"avatar_url,omitempty"`
	EmailVerifiedAt sql.NullTime   `db:"email_verified_at" json:"-"`
	Status          string         `db:"status" json:"status"`
	IsFlagged       bool           `db:"is_flagged" json:"-"`
	IsPro           bool           `db:"is_pro" json:"is_pro"`
	LastActiveAt    sql.NullTime   `db:"last_active_at" json:"-"`
	CreatedAt       time.Time      `db:"created_at" json:"created_at"`
	UpdatedAt       time.Time      `db:"updated_at" json:"-"`
}

// Public is the JSON shape returned to clients.
type Public struct {
	ID            uint64    `json:"id"`
	Email         string    `json:"email"`
	FullName      string    `json:"full_name"`
	Phone         string    `json:"phone,omitempty"`
	AvatarURL     string    `json:"avatar_url,omitempty"`
	EmailVerified bool      `json:"email_verified"`
	IsPro         bool      `json:"is_pro"`
	HasPassword   bool      `json:"has_password"`
	CreatedAt     time.Time `json:"created_at"`
}

func (u *User) ToPublic() Public {
	return Public{
		ID:            u.ID,
		Email:         u.Email,
		FullName:      u.FullName,
		Phone:         u.Phone.String,
		AvatarURL:     u.AvatarURL.String,
		EmailVerified: u.EmailVerifiedAt.Valid,
		IsPro:         u.IsPro,
		HasPassword:   u.PasswordHash.Valid,
		CreatedAt:     u.CreatedAt,
	}
}

type RefreshToken struct {
	ID        uint64       `db:"id"`
	UserID    uint64       `db:"user_id"`
	TokenHash string       `db:"token_hash"`
	ExpiresAt time.Time    `db:"expires_at"`
	RevokedAt sql.NullTime `db:"revoked_at"`
}

type TokenPair struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type AuthResponse struct {
	User   Public    `json:"user"`
	Tokens TokenPair `json:"tokens"`
	IsNew  bool      `json:"is_new_user"`
}

// ---- request DTOs ----

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=72"`
	FullName string `json:"full_name" binding:"required,min=2,max=120"`
	Phone    string `json:"phone" binding:"omitempty,max=20"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token" binding:"required"`
	NewPassword string `json:"new_password" binding:"required,min=8,max=72"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=72"`
}
