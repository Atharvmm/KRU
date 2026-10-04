package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Atharvmm/KRU/internal/config"
	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/auth/jwt"
	"github.com/Atharvmm/KRU/pkg/auth/oauth"
	"github.com/Atharvmm/KRU/pkg/auth/password"
	"github.com/Atharvmm/KRU/pkg/cache"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
	"github.com/Atharvmm/KRU/pkg/eventbus"
	"github.com/Atharvmm/KRU/pkg/moderation"
)

const (
	oauthStateTTL    = 10 * time.Minute
	oauthStatePrefix = "oauth:state:"
)

type Usecase struct {
	repo  *Repository
	jwt   *jwt.Manager
	oauth *oauth.Registry
	cache *cache.Cache
	bus   eventbus.Bus
	cfg   config.AuthConfig
	isDev bool
}

func NewUsecase(repo *Repository, jm *jwt.Manager, reg *oauth.Registry, c *cache.Cache, bus eventbus.Bus, cfg config.AuthConfig, isDev bool) *Usecase {
	return &Usecase{repo: repo, jwt: jm, oauth: reg, cache: c, bus: bus, cfg: cfg, isDev: isDev}
}

// ClientMeta carries request metadata stored alongside refresh tokens.
type ClientMeta struct {
	UserAgent string
	IP        string
}

// ---------------------------------------------------------------- register/login

func (u *Usecase) Register(ctx context.Context, req RegisterRequest, meta ClientMeta) (*AuthResponse, error) {
	if err := moderation.Check(req.FullName); err != nil {
		return nil, err
	}
	email := normalizeEmail(req.Email)
	hash, err := password.Hash(req.Password)
	if err != nil {
		return nil, apperror.Validation(err.Error())
	}
	id, err := u.repo.CreateUser(ctx, email, &hash, strings.TrimSpace(req.FullName), req.Phone, "", false)
	if err != nil {
		if mysql.IsDuplicate(err) {
			return nil, apperror.Conflict("an account with this email already exists")
		}
		return nil, apperror.Internal(err)
	}
	user, err := u.repo.FindUserByID(ctx, id)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	return u.issueSession(ctx, user, meta, true)
}

func (u *Usecase) Login(ctx context.Context, req LoginRequest, meta ClientMeta) (*AuthResponse, error) {
	user, err := u.repo.FindUserByEmail(ctx, normalizeEmail(req.Email))
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.Unauthorized("invalid email or password")
		}
		return nil, apperror.Internal(err)
	}
	if !user.PasswordHash.Valid {
		return nil, apperror.Unauthorized("this account uses social login; sign in with Google/GitHub or reset your password")
	}
	if !password.Verify(user.PasswordHash.String, req.Password) {
		return nil, apperror.Unauthorized("invalid email or password")
	}
	if err := u.checkStatus(user); err != nil {
		return nil, err
	}
	_ = u.repo.TouchLastActive(ctx, user.ID)
	return u.issueSession(ctx, user, meta, false)
}

func (u *Usecase) Me(ctx context.Context, userID uint64) (*Public, error) {
	user, err := u.repo.FindUserByID(ctx, userID)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.NotFound("user not found")
		}
		return nil, apperror.Internal(err)
	}
	p := user.ToPublic()
	return &p, nil
}

// ---------------------------------------------------------------- tokens

func (u *Usecase) Refresh(ctx context.Context, rawRefresh string, meta ClientMeta) (*TokenPair, error) {
	hash := password.SHA256Hex(rawRefresh)
	rt, err := u.repo.FindRefreshToken(ctx, hash)
	if err != nil {
		if mysql.IsNoRows(err) {
			return nil, apperror.Unauthorized("invalid refresh token")
		}
		return nil, apperror.Internal(err)
	}
	if rt.RevokedAt.Valid || time.Now().After(rt.ExpiresAt) {
		return nil, apperror.Unauthorized("refresh token expired or revoked")
	}
	user, err := u.repo.FindUserByID(ctx, rt.UserID)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	if err := u.checkStatus(user); err != nil {
		return nil, err
	}
	// Rotate: revoke the old token and issue a new pair.
	if err := u.repo.RevokeRefreshToken(ctx, rt.ID); err != nil {
		return nil, apperror.Internal(err)
	}
	pair, err := u.newTokenPair(ctx, user, meta)
	if err != nil {
		return nil, err
	}
	return pair, nil
}

func (u *Usecase) Logout(ctx context.Context, rawRefresh string) error {
	if rawRefresh == "" {
		return nil
	}
	rt, err := u.repo.FindRefreshToken(ctx, password.SHA256Hex(rawRefresh))
	if err != nil {
		return nil // idempotent
	}
	return u.repo.RevokeRefreshToken(ctx, rt.ID)
}

func (u *Usecase) LogoutAll(ctx context.Context, userID uint64) error {
	if err := u.repo.RevokeAllRefreshTokens(ctx, userID); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// ---------------------------------------------------------------- password reset

// ForgotPassword always succeeds from the client's perspective (no user enumeration).
// In development the raw token is returned so you can test without email.
func (u *Usecase) ForgotPassword(ctx context.Context, email string) (devToken string, err error) {
	user, err := u.repo.FindUserByEmail(ctx, normalizeEmail(email))
	if err != nil {
		return "", nil
	}
	raw, err := password.RandomToken(32)
	if err != nil {
		return "", apperror.Internal(err)
	}
	exp := time.Now().UTC().Add(u.cfg.PasswordResetTTL)
	if err := u.repo.StoreResetToken(ctx, user.ID, password.SHA256Hex(raw), exp); err != nil {
		return "", apperror.Internal(err)
	}
	u.bus.Publish(ctx, eventbus.TopicPasswordReset, map[string]any{
		"user_id": user.ID, "email": user.Email, "full_name": user.FullName, "token": raw,
		"expires_at": exp.Format(time.RFC3339),
	})
	if u.isDev {
		return raw, nil
	}
	return "", nil
}

func (u *Usecase) ResetPassword(ctx context.Context, req ResetPasswordRequest) error {
	userID, err := u.repo.ConsumeResetToken(ctx, password.SHA256Hex(req.Token))
	if err != nil {
		if mysql.IsNoRows(err) {
			return apperror.BadRequest("reset token is invalid or has expired")
		}
		return apperror.Internal(err)
	}
	hash, err := password.Hash(req.NewPassword)
	if err != nil {
		return apperror.Validation(err.Error())
	}
	if err := u.repo.UpdatePassword(ctx, userID, hash); err != nil {
		return apperror.Internal(err)
	}
	_ = u.repo.RevokeAllRefreshTokens(ctx, userID)
	return nil
}

func (u *Usecase) ChangePassword(ctx context.Context, userID uint64, req ChangePasswordRequest) error {
	user, err := u.repo.FindUserByID(ctx, userID)
	if err != nil {
		return apperror.Internal(err)
	}
	if user.PasswordHash.Valid && !password.Verify(user.PasswordHash.String, req.CurrentPassword) {
		return apperror.Unauthorized("current password is incorrect")
	}
	hash, err := password.Hash(req.NewPassword)
	if err != nil {
		return apperror.Validation(err.Error())
	}
	if err := u.repo.UpdatePassword(ctx, userID, hash); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

// ---------------------------------------------------------------- OAuth

// Providers lists configured OAuth providers (for the login screen).
func (u *Usecase) Providers() []string { return u.oauth.Names() }

// OAuthStart returns the provider's consent URL and stores a one-time state in Redis.
func (u *Usecase) OAuthStart(ctx context.Context, provider string) (string, error) {
	p, err := u.oauth.Get(provider)
	if err != nil {
		return "", apperror.NotFound(fmt.Sprintf("oauth provider %q is not configured", provider))
	}
	state, err := password.RandomToken(16)
	if err != nil {
		return "", apperror.Internal(err)
	}
	if err := u.cache.Set(ctx, oauthStatePrefix+state, provider, oauthStateTTL); err != nil {
		return "", apperror.Internal(err)
	}
	return p.AuthCodeURL(state), nil
}

// OAuthCallback validates state, exchanges the code, upserts the user and issues tokens.
func (u *Usecase) OAuthCallback(ctx context.Context, provider, code, state string, meta ClientMeta) (*AuthResponse, error) {
	if code == "" || state == "" {
		return nil, apperror.BadRequest("missing code or state")
	}
	stored, err := u.cache.Get(ctx, oauthStatePrefix+state)
	if err != nil || stored != provider {
		return nil, apperror.BadRequest("invalid or expired oauth state; please retry login")
	}
	_ = u.cache.Del(ctx, oauthStatePrefix+state)

	p, err := u.oauth.Get(provider)
	if err != nil {
		return nil, apperror.NotFound("unknown oauth provider")
	}
	tok, err := p.Exchange(ctx, code)
	if err != nil {
		return nil, apperror.Unauthorized("oauth code exchange failed").WithCause(err)
	}
	ident, err := p.FetchIdentity(ctx, tok)
	if err != nil {
		return nil, apperror.Unauthorized("could not fetch identity from provider").WithCause(err)
	}

	// 1. Existing link for this provider account?
	user, err := u.repo.FindUserByOAuth(ctx, ident.Provider, ident.ProviderID)
	isNew := false
	switch {
	case err == nil:
		// linked already
	case mysql.IsNoRows(err):
		// 2. Existing user with the same (verified) email -> link accounts.
		email := normalizeEmail(ident.Email)
		user, err = u.repo.FindUserByEmail(ctx, email)
		if err != nil && !mysql.IsNoRows(err) {
			return nil, apperror.Internal(err)
		}
		if err != nil { // 3. brand-new user
			name := ident.Name
			if name == "" || moderation.Check(name) != nil {
				name = strings.Split(email, "@")[0]
			}
			if moderation.Check(name) != nil {
				name = "Builder"
			}
			id, cerr := u.repo.CreateUser(ctx, email, nil, name, "", ident.AvatarURL, ident.EmailVerified)
			if cerr != nil {
				return nil, apperror.Internal(cerr)
			}
			user, err = u.repo.FindUserByID(ctx, id)
			if err != nil {
				return nil, apperror.Internal(err)
			}
			isNew = true
		}
		if err := u.repo.LinkOAuth(ctx, user.ID, ident.Provider, ident.ProviderID, ident.Email); err != nil {
			return nil, apperror.Internal(err)
		}
		if ident.EmailVerified {
			_ = u.repo.MarkEmailVerified(ctx, user.ID)
		}
		_ = u.repo.UpdateAvatarIfEmpty(ctx, user.ID, ident.AvatarURL)
	default:
		return nil, apperror.Internal(err)
	}

	if err := u.checkStatus(user); err != nil {
		return nil, err
	}
	_ = u.repo.TouchLastActive(ctx, user.ID)
	return u.issueSession(ctx, user, meta, isNew)
}

// ---------------------------------------------------------------- helpers

func (u *Usecase) issueSession(ctx context.Context, user *User, meta ClientMeta, isNew bool) (*AuthResponse, error) {
	pair, err := u.newTokenPair(ctx, user, meta)
	if err != nil {
		return nil, err
	}
	return &AuthResponse{User: user.ToPublic(), Tokens: *pair, IsNew: isNew}, nil
}

func (u *Usecase) newTokenPair(ctx context.Context, user *User, meta ClientMeta) (*TokenPair, error) {
	access, exp, err := u.jwt.Issue(user.ID, user.Email)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	raw, err := password.RandomToken(32)
	if err != nil {
		return nil, apperror.Internal(err)
	}
	refreshExp := time.Now().UTC().Add(u.cfg.RefreshTokenTTL)
	if err := u.repo.StoreRefreshToken(ctx, user.ID, password.SHA256Hex(raw), refreshExp, meta.UserAgent, meta.IP); err != nil {
		return nil, apperror.Internal(err)
	}
	return &TokenPair{AccessToken: access, RefreshToken: raw, TokenType: "Bearer", ExpiresAt: exp}, nil
}

func (u *Usecase) checkStatus(user *User) error {
	switch user.Status {
	case "suspended":
		return apperror.Forbidden("this account has been suspended")
	case "deleted":
		return apperror.Unauthorized("this account no longer exists")
	}
	return nil
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// ErrNotFound is exposed for other modules that embed auth lookups.
var ErrNotFound = errors.New("auth: not found")
