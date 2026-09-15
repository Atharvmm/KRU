package chat

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/pkg/httpx"
	"github.com/Atharvmm/KRU/pkg/logger"
)

type Handler struct {
	uc       *Usecase
	upgrader websocket.Upgrader
}

func NewHandler(uc *Usecase, allowedOrigins []string) *Handler {
	allowed := map[string]struct{}{}
	allowAll := false
	for _, o := range allowedOrigins {
		if o == "*" {
			allowAll = true
		}
		allowed[o] = struct{}{}
	}
	return &Handler{
		uc: uc,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  4096,
			WriteBufferSize: 4096,
			CheckOrigin: func(r *http.Request) bool {
				origin := r.Header.Get("Origin")
				if origin == "" || allowAll {
					return true // non-browser clients / tools
				}
				_, ok := allowed[origin]
				return ok
			},
		},
	}
}

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	g := protected.Group("/chat")
	g.GET("/conversations", h.list)
	g.GET("/conversations/:id", h.get)
	g.GET("/conversations/:id/messages", h.messages)
	g.POST("/conversations/:id/messages", h.send)
	g.POST("/conversations/:id/read", h.read)
	g.POST("/conversations/:id/leave", h.leave)
	g.GET("/pitch-prompts", h.pitchPrompts)

	g.POST("/groups", h.createGroup)
	g.POST("/groups/:id/invite", h.invite)
	g.POST("/groups/:id/respond", h.respond)

	// WebSocket: ws://host/api/v1/chat/ws?token=<access_token>
	g.GET("/ws", h.ws)
}

func (h *Handler) list(c *gin.Context) {
	p := httpx.GetPagination(c, 30, 100)
	out, err := h.uc.List(c.Request.Context(), middleware.UserID(c), c.Query("type"), c.Query("mode"), p.Limit, p.Offset)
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

func (h *Handler) messages(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	p := httpx.GetPagination(c, 50, 100)
	out, err := h.uc.Messages(c.Request.Context(), middleware.UserID(c), id, httpx.QueryUint64(c, "before_id"), p.Limit)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, out)
}

func (h *Handler) send(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req SendRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	msg, err := h.uc.Send(c.Request.Context(), middleware.UserID(c), id, req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, msg)
}

func (h *Handler) read(c *gin.Context) {
	id, ok := httpx.ParamUint64(c, "id")
	if !ok {
		return
	}
	var req ReadRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	if err := h.uc.MarkRead(c.Request.Context(), middleware.UserID(c), id, req.LastMessageID); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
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

func (h *Handler) pitchPrompts(c *gin.Context) { httpx.OK(c, PitchPrompts) }

func (h *Handler) createGroup(c *gin.Context) {
	var req CreateGroupRequest
	if !httpx.BindJSON(c, &req) {
		return
	}
	out, err := h.uc.CreateGroup(c.Request.Context(), middleware.UserID(c), req)
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.Created(c, out)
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

// ws upgrades the connection and runs the read/write pumps for this user.
func (h *Handler) ws(c *gin.Context) {
	userID := middleware.UserID(c)
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.FromContext(c.Request.Context()).Warn("ws upgrade failed", "err", err)
		return
	}
	cl := &client{userID: userID, conn: conn, send: make(chan []byte, sendBuffer), hub: h.uc.hub}
	h.uc.hub.register(cl)
	cl.sendJSON(wsOutbound{Type: "connected", UserID: userID})

	go cl.writePump()
	// After the upgrade the connection is hijacked and the request context is no
	// longer reliable, so frames are processed with a fresh background context.
	log := logger.FromContext(c.Request.Context())
	cl.readPump(func(in wsInbound) {
		ctx, cancel := context.WithTimeout(logger.WithContext(context.Background(), log), 15*time.Second)
		defer cancel()
		h.uc.HandleInbound(ctx, cl, in)
	})
}
