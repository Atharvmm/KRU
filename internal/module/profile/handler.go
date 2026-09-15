package profile

import (
	"github.com/gin-gonic/gin"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/apperror"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	g := protected.Group("/profile")
	g.GET("/me", h.me)
	g.PUT("/me", h.update)
	g.PATCH("/me", h.update)
	g.POST("/photo", h.uploadPhoto)
	g.POST("/resume", h.uploadResume)

	protected.GET("/profiles/:userID", h.getCard)
}

func (h *Handler) me(c *gin.Context) {
	me, err := h.uc.GetMe(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, me)
}

func (h *Handler) update(c *gin.Context) {
	var req UpdateRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	me, err := h.uc.Update(c.Request.Context(), middleware.UserID(c), req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, me)
}

func (h *Handler) uploadPhoto(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.Error(c, apperror.BadRequest("multipart field 'file' is required"))
		return
	}
	url, err := h.uc.UploadPhoto(c.Request.Context(), middleware.UserID(c), fh)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, gin.H{"avatar_url": url})
}

func (h *Handler) uploadResume(c *gin.Context) {
	fh, err := c.FormFile("file")
	if err != nil {
		httpx.Error(c, apperror.BadRequest("multipart field 'file' is required"))
		return
	}
	url, err := h.uc.UploadResume(c.Request.Context(), middleware.UserID(c), fh)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, gin.H{"resume_url": url})
}

func (h *Handler) getCard(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "userID")
	if !ok {
		return
	}
	card, err := h.uc.GetCard(c.Request.Context(), id)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, card)
}
