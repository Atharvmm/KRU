package hackathon

import (
	"github.com/gin-gonic/gin"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	g := protected.Group("/hackathons")
	g.GET("", h.list)
	g.POST("", h.create)
	g.GET("/mine", h.mine)
	g.GET("/:id", h.get)
	g.POST("/:id/join", h.join)
	g.DELETE("/:id/leave", h.leave)
	g.GET("/:id/participants", h.participants)
}

func (h *Handler) list(c *gin.Context) {
	p := httpx.GetPagination(c, 20, 100)
	openOnly := c.Query("open") == "1" || c.Query("open") == "true"
	out, err := h.uc.List(c.Request.Context(), middleware.UserID(c), c.Query("status"), openOnly, p.Limit, p.Offset)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OKWithMeta(c, out, p)
}

func (h *Handler) mine(c *gin.Context) {
	out, err := h.uc.Mine(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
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

func (h *Handler) create(c *gin.Context) {
	var req CreateRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.Create(c.Request.Context(), middleware.UserID(c), req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h *Handler) join(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req JoinRequest
	_ = c.ShouldBindJSON(&req)
	out, err := h.uc.Join(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) leave(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	if err := h.uc.Leave(c.Request.Context(), middleware.UserID(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) participants(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	p := httpx.GetPagination(c, 50, 200)
	out, err := h.uc.Participants(c.Request.Context(), id, c.Query("looking_for_team") == "1", p.Limit, p.Offset)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OKWithMeta(c, out, p)
}
