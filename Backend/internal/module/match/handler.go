package match

import (
	"github.com/gin-gonic/gin"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	protected.POST("/swipes", h.swipe)
	protected.GET("/swipes/quota", h.quota)

	r := protected.Group("/requests") // the "Match" tab: people who liked me
	r.GET("/incoming", h.incoming)
	r.POST("/:swipeID/accept", h.accept)
	r.POST("/:swipeID/reject", h.reject)

	m := protected.Group("/matches")
	m.GET("", h.list)
	m.GET("/:id", h.get)
	m.DELETE("/:id", h.unmatch)
	m.POST("/:id/commitment", h.commit)
}

func (h *Handler) swipe(c *gin.Context) {
	var req SwipeRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	res, err := h.uc.Swipe(c.Request.Context(), middleware.UserID(c), req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) quota(c *gin.Context) {
	q, err := h.uc.Quota(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, q)
}

func (h *Handler) incoming(c *gin.Context) {
	p := httpx.GetPagination(c, 20, 100)
	out, err := h.uc.Incoming(c.Request.Context(), middleware.UserID(c), c.Query("mode"), c.Query("context_type"), p.Limit, p.Offset)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OKWithMeta(c, out, p)
}

func (h *Handler) accept(c *gin.Context) { h.respond(c, true) }
func (h *Handler) reject(c *gin.Context) { h.respond(c, false) }

func (h *Handler) respond(c *gin.Context, accept bool) {
	id, ok := httpx.ParamUint64(c, "swipeID")
	if !ok {
		return
	}
	res, err := h.uc.Respond(c.Request.Context(), middleware.UserID(c), id, accept)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) list(c *gin.Context) {
	p := httpx.GetPagination(c, 20, 100)
	out, err := h.uc.List(c.Request.Context(), middleware.UserID(c), c.Query("mode"), c.Query("context_type"), p.Limit, p.Offset)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OKWithMeta(c, out, p)
}

func (h *Handler) get(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	out, err := h.uc.Get(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) unmatch(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	if err := h.uc.Unmatch(c.Request.Context(), middleware.UserID(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) commit(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req CommitRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.Commit(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}
