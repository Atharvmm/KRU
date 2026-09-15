package project

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	g := protected.Group("/projects")
	g.GET("", h.browse)
	g.POST("", h.create)
	g.GET("/mine", h.mine)
	g.GET("/:id", h.get)
	g.PATCH("/:id", h.update)
	g.DELETE("/:id", h.delete)
}

func (h *Handler) browse(c *gin.Context) {
	p := httpx.GetPagination(c, 20, 100)
	f := ListFilter{
		InterestIDs: ParseIDs(c.Query("interest_ids")),
		RoleIDs:     ParseIDs(c.Query("role_ids")),
		Stage:       c.Query("stage"),
		Limit:       p.Limit,
		Offset:      p.Offset,
	}
	out, err := h.uc.Browse(c.Request.Context(), middleware.UserID(c), f)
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
	out, err := h.uc.Get(c.Request.Context(), id)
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

func (h *Handler) update(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req UpdateRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.Update(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) delete(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	if err := h.uc.Delete(c.Request.Context(), middleware.UserID(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

// ParseIDs parses "1,2,3" into []uint64 (shared by discovery filters).
func ParseIDs(s string) []uint64 {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]uint64, 0, len(parts))
	for _, p := range parts {
		if v, err := strconv.ParseUint(strings.TrimSpace(p), 10, 64); err == nil && v > 0 {
			out = append(out, v)
		}
	}
	return out
}
