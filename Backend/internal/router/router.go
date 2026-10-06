// Package router mounts global middleware and every module's routes under /api/v1.
package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/Atharvmm/KRU/internal/config"
	"github.com/Atharvmm/KRU/internal/middleware"
	"github.com/Atharvmm/KRU/internal/module/auth"
	"github.com/Atharvmm/KRU/internal/module/catalog"
	"github.com/Atharvmm/KRU/internal/module/chat"
	"github.com/Atharvmm/KRU/internal/module/discovery"
	"github.com/Atharvmm/KRU/internal/module/hackathon"
	"github.com/Atharvmm/KRU/internal/module/match"
	"github.com/Atharvmm/KRU/internal/module/notification"
	"github.com/Atharvmm/KRU/internal/module/profile"
	"github.com/Atharvmm/KRU/internal/module/project"
	"github.com/Atharvmm/KRU/internal/module/report"
	"github.com/Atharvmm/KRU/internal/module/workspace"
	"github.com/Atharvmm/KRU/pkg/auth/jwt"
)

// Handlers groups every module handler so main() can wire them in one call.
type Handlers struct {
	Auth         *auth.Handler
	Catalog      *catalog.Handler
	Profile      *profile.Handler
	Hackathon    *hackathon.Handler
	Project      *project.Handler
	Discovery    *discovery.Handler
	Match        *match.Handler
	Chat         *chat.Handler
	Workspace    *workspace.Handler
	Report       *report.Handler
	Notification *notification.Handler
}

// Deps are the cross-cutting dependencies the router needs.
type Deps struct {
	Cfg         *config.Config
	Log         *slog.Logger
	JWT         *jwt.Manager
	UploadDir   string       // served at /uploads when set (local dev)
	MediaUpload http.Handler // unauthenticated local PUT target; nil when using R2
	Health      func() gin.H // returns dependency health
	StartedAt   time.Time
}

func New(d Deps, h Handlers) *gin.Engine {
	if d.Cfg.App.IsDev() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(
		middleware.RequestID(d.Log),
		middleware.Recovery(),
		middleware.RequestLogger(),
		middleware.CORS(d.Cfg.App.CORSAllowedOrigins),
		middleware.MaxBodyBytes((d.Cfg.Storage.MaxUploadMB+1)*1024*1024),
	)

	// Health & meta
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "uptime_s": int(time.Since(d.StartedAt).Seconds())})
	})
	r.GET("/readyz", func(c *gin.Context) {
		status := d.Health()
		code := http.StatusOK
		if status["ok"] != true {
			code = http.StatusServiceUnavailable
		}
		c.JSON(code, status)
	})

	// Local development serves uploaded files. Production reads them from R2.
	if d.UploadDir != "" {
		r.Static("/uploads", d.UploadDir)
	}
	if d.MediaUpload != nil {
		r.PUT("/api/v1/media/upload", gin.WrapH(d.MediaUpload))
	}
	r.Static("/app", "./web")

	v1 := r.Group("/api/v1")
	public := v1.Group("")
	protected := v1.Group("", middleware.Auth(d.JWT), middleware.NoCache())

	h.Auth.RegisterRoutes(public, protected)
	h.Catalog.RegisterRoutes(public)
	h.Profile.RegisterRoutes(protected)
	h.Hackathon.RegisterRoutes(protected)
	h.Project.RegisterRoutes(protected)
	h.Discovery.RegisterRoutes(protected)
	h.Match.RegisterRoutes(protected)
	h.Chat.RegisterRoutes(protected)
	h.Workspace.RegisterRoutes(protected)
	h.Report.RegisterRoutes(protected)
	h.Notification.RegisterRoutes(protected)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "error": gin.H{"code": "not_found", "message": "route not found"}})
	})
	return r
}
