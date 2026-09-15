package discovery

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/internal/module/project"
	"github.com/Atharvmm/KRU/pkg/httpx"
)

type Handler struct{ uc *Usecase }

func NewHandler(uc *Usecase) *Handler { return &Handler{uc: uc} }

func (h *Handler) RegisterRoutes(protected *gin.RouterGroup) {
	g := protected.Group("/discovery")
	// GET /discovery/deck?mode=project|hackathon&hackathon_id=&project_id=&skill_ids=1,2&role_ids=&interest_ids=
	//     &experience=beginner,intermediate&city=&country=&remote_only=1&project_intent=want_project&limit=20&refresh=1
	g.GET("/deck", h.deck)
	g.POST("/deck/refresh", h.refresh)
}

func (h *Handler) parse(c *gin.Context) DeckRequest {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "0"))
	var exp []string
	if s := strings.TrimSpace(c.Query("experience")); s != "" {
		for _, p := range strings.Split(s, ",") {
			if p = strings.TrimSpace(p); p != "" {
				exp = append(exp, p)
			}
		}
	}
	return DeckRequest{
		Mode:        Mode(c.DefaultQuery("mode", "project")),
		HackathonID: httpx.QueryUint64(c, "hackathon_id"),
		ProjectID:   httpx.QueryUint64(c, "project_id"),
		Limit:       limit,
		Refresh:     c.Query("refresh") == "1",
		Filters: Filters{
			SkillIDs:         project.ParseIDs(c.Query("skill_ids")),
			RoleIDs:          project.ParseIDs(c.Query("role_ids")),
			InterestIDs:      project.ParseIDs(c.Query("interest_ids")),
			ExperienceLevels: exp,
			LocationCity:     strings.TrimSpace(c.Query("city")),
			LocationCountry:  strings.TrimSpace(c.Query("country")),
			RemoteOnly:       c.Query("remote_only") == "1",
			ProjectIntent:    strings.TrimSpace(c.Query("project_intent")),
		},
	}
}

func (h *Handler) deck(c *gin.Context) {
	res, err := h.uc.Deck(c.Request.Context(), middleware.UserID(c), h.parse(c))
	if err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.OK(c, res)
}

func (h *Handler) refresh(c *gin.Context) {
	if err := h.uc.Invalidate(c.Request.Context(), middleware.UserID(c)); err != nil {
		httpx.Error(c, err)
		return
	}
	httpx.NoContent(c)
}
