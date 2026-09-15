package workspace

import (
	"github.com/gin-gonic/gin"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	t := protected.Group("/teams")
	t.GET("", h.myTeams)
	t.POST("", h.createTeam)
	t.GET("/:id", h.getTeam)
	t.POST("/:id/invite", h.invite)
	t.POST("/:id/respond", h.respond)
	t.POST("/:id/leave", h.leave)

	w := protected.Group("/workspaces")
	w.GET("/:id", h.getWorkspace)
	w.POST("/:id/boards", h.createBoard)

	protected.POST("/boards/:id/columns", h.createColumn)
	protected.DELETE("/columns/:id", h.deleteColumn)
	protected.POST("/columns/:id/cards", h.createCard)
	protected.PATCH("/cards/:id", h.updateCard)
	protected.DELETE("/cards/:id", h.deleteCard)
}

func (h *Handler) myTeams(c *gin.Context) {
	out, err := h.uc.MyTeams(c.Request.Context(), middleware.UserID(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) createTeam(c *gin.Context) {
	var req CreateTeamRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.CreateTeam(c.Request.Context(), middleware.UserID(c), req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h *Handler) getTeam(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	out, err := h.uc.GetTeam(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) invite(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req InviteRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.Invite(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) respond(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req RespondRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.Respond(c.Request.Context(), middleware.UserID(c), id, req.Accept)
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

func (h *Handler) getWorkspace(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	out, err := h.uc.GetWorkspace(c.Request.Context(), middleware.UserID(c), id)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) createBoard(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req CreateBoardRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.CreateBoard(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h *Handler) createColumn(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req CreateColumnRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.CreateColumn(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h *Handler) deleteColumn(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	if err := h.uc.DeleteColumn(c.Request.Context(), middleware.UserID(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) createCard(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req CreateCardRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.CreateCard(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, out)
}

func (h *Handler) updateCard(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req UpdateCardRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.UpdateCard(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) deleteCard(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	if err := h.uc.DeleteCard(c.Request.Context(), middleware.UserID(c), id); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}
