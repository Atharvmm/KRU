package profile

import (
	"github.com/gin-gonic/gin"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	g := protected.Group("/profile")
	g.GET("/me", h.me)
	g.PUT("/me", h.update)
	g.PATCH("/me", h.update)
	g.POST("/photo/upload-url", h.photoUploadURL)
	g.POST("/photo/complete", h.photoComplete)
	g.POST("/resume/upload-url", h.resumeUploadURL)
	g.POST("/resume/complete", h.resumeComplete)

	protected.GET("/profiles/:userID", h.getCard)
	protected.GET("/profiles/:userID/resume", h.resumeLink)
}

type uploadURLRequest struct {
	ContentType string `json:"content_type" binding:"required"`
	Size        int64  `json:"size" binding:"required,gt=0"`
}

type completeUploadRequest struct {
	Key string `json:"key" binding:"required"`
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

func (h *Handler) photoUploadURL(c *gin.Context) {
	var req uploadURLRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	intent, err := h.uc.PreparePhotoUpload(c.Request.Context(), middleware.UserID(c), req.ContentType, req.Size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, intent)
}

func (h *Handler) photoComplete(c *gin.Context) {
	var req completeUploadRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	url, err := h.uc.CompletePhotoUpload(c.Request.Context(), middleware.UserID(c), req.Key)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, gin.H{"avatar_url": url})
}

func (h *Handler) resumeUploadURL(c *gin.Context) {
	var req uploadURLRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	intent, err := h.uc.PrepareResumeUpload(c.Request.Context(), middleware.UserID(c), req.ContentType, req.Size)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, intent)
}

func (h *Handler) resumeComplete(c *gin.Context) {
	var req completeUploadRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.uc.CompleteResumeUpload(c.Request.Context(), middleware.UserID(c), req.Key); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, gin.H{"has_resume": true})
}

func (h *Handler) resumeLink(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "userID")
	if !ok {
		return
	}
	url, err := h.uc.ResumeLink(c.Request.Context(), id)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, gin.H{"url": url})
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
