package auth

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

type Handler struct {
	uc              *Usecase
	successRedirect string // where to send the browser after OAuth (tokens in fragment)
}

func NewHandler(uc *Usecase, successRedirect string) *Handler {
	return &Handler{uc: uc, successRedirect: successRedirect}
}

// RegisterRoutes mounts public and protected auth routes.
func (h *Handler) RegisterRoutes(public *gin.RouterGroup, protected *gin.RouterGroup) {
	a := public.Group("/auth")
	a.POST("/register", h.register)
	a.POST("/login", h.login)
	a.POST("/refresh", h.refresh)
	a.POST("/logout", h.logout)
	a.POST("/forgot-password", h.forgotPassword)
	a.POST("/reset-password", h.resetPassword)
	a.GET("/oauth/providers", h.providers)
	a.GET("/oauth/:provider/start", h.oauthStart)
	a.GET("/oauth/:provider/callback", h.oauthCallback)

	p := protected.Group("/auth")
	p.GET("/me", h.me)
	p.POST("/logout-all", h.logoutAll)
	p.POST("/change-password", h.changePassword)
}

func meta(c *gin.Context) ClientMeta {
	return ClientMeta{UserAgent: c.Request.UserAgent(), IP: c.ClientIP()}
}

func (h *Handler) register(c *gin.Context) {
	var req RegisterRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	res, err := h.uc.Register(c.Request.Context(), req, meta(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, res)
}

func (h *Handler) login(c *gin.Context) {
	var req LoginRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	res, err := h.uc.Login(c.Request.Context(), req, meta(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) refresh(c *gin.Context) {
	var req RefreshRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	pair, err := h.uc.Refresh(c.Request.Context(), req.RefreshToken, meta(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, pair)
}

func (h *Handler) logout(c *gin.Context) {
	var req RefreshRequest
	_ = c.ShouldBindJSON(&req)
	if err := h.uc.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) logoutAll(c *gin.Context) {
	if err := h.uc.LogoutAll(c.Request.Context(), middleware.UserID(c)); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) forgotPassword(c *gin.Context) {
	var req ForgotPasswordRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	devToken, err := h.uc.ForgotPassword(c.Request.Context(), req.Email)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	resp := gin.H{"message": "if an account exists for this email, a reset link has been sent"}
	if devToken != "" {
		resp["dev_reset_token"] = devToken
	}
	httpx.OK(c, resp)
}

func (h *Handler) resetPassword(c *gin.Context) {
	var req ResetPasswordRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.uc.ResetPassword(c.Request.Context(), req); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, gin.H{"message": "password updated; please log in again"})
}

func (h *Handler) changePassword(c *gin.Context) {
	var req ChangePasswordRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.uc.ChangePassword(c.Request.Context(), middleware.UserID(c), req); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) me(c *gin.Context) {
	res, err := h.uc.Me(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) providers(c *gin.Context) {
	httpx.OK(c, gin.H{"providers": h.uc.Providers()})
}

// oauthStart redirects the browser to the provider. Add ?json=1 to receive the URL instead.
func (h *Handler) oauthStart(c *gin.Context) {
	authURL, err := h.uc.OAuthStart(c.Request.Context(), c.Param("provider"))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	if c.Query("json") == "1" {
		httpx.OK(c, gin.H{"auth_url": authURL})
		return
	}
	c.Redirect(http.StatusFound, authURL)
}

// oauthCallback completes the flow. If OAUTH_SUCCESS_REDIRECT is configured the
// browser is redirected there with tokens in the URL fragment (never logged by
// servers); otherwise the tokens are returned as JSON.
func (h *Handler) oauthCallback(c *gin.Context) {
	if e := c.Query("error"); e != "" {
		httpx.Error(c, errOAuthDenied(e, c.Query("error_description")))
		return
	}
	res, err := h.uc.OAuthCallback(c.Request.Context(), c.Param("provider"), c.Query("code"), c.Query("state"), meta(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	if h.successRedirect == "" {
		httpx.OK(c, res)
		return
	}
	frag := url.Values{}
	frag.Set("access_token", res.Tokens.AccessToken)
	frag.Set("refresh_token", res.Tokens.RefreshToken)
	frag.Set("expires_at", res.Tokens.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"))
	if res.IsNew {
		frag.Set("is_new_user", "1")
	}
	// Append to an existing fragment (e.g. SPA hash routes like /#/auth/callback) or start one.
	target := h.successRedirect
	switch {
	case strings.HasSuffix(target, "#"):
		target += frag.Encode()
	case strings.Contains(target, "#"):
		if strings.Contains(target[strings.Index(target, "#"):], "?") {
			target += "&" + frag.Encode()
		} else {
			target += "?" + frag.Encode()
		}
	default:
		target += "#" + frag.Encode()
	}
	c.Redirect(http.StatusFound, target)
}

func errOAuthDenied(code, desc string) error {
	msg := "oauth login was cancelled or denied by the provider"
	if desc != "" {
		msg += ": " + desc
	} else if code != "" {
		msg += ": " + code
	}
	return apperror.Unauthorized(msg)
}
