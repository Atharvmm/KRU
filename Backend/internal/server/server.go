// Package server wires configuration, infrastructure clients, modules, workers
// and the HTTP router together, and owns graceful shutdown.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/internal/config"
	"github.com/Atharvmm/KRU/internal/module/auth"
	"github.com/Atharvmm/KRU/internal/module/catalog"
	"github.com/Atharvmm/KRU/internal/module/chat"
	"github.com/Atharvmm/KRU/internal/module/discovery"
	"github.com/Atharvmm/KRU/internal/module/hackathon"
	"github.com/Atharvmm/KRU/internal/module/match"
	notifmodule "github.com/Atharvmm/KRU/internal/module/notification"
	"github.com/Atharvmm/KRU/internal/module/profile"
	"github.com/Atharvmm/KRU/internal/module/project"
	"github.com/Atharvmm/KRU/internal/module/report"
	"github.com/Atharvmm/KRU/internal/module/workspace"
	"github.com/Atharvmm/KRU/internal/router"
	"github.com/Atharvmm/KRU/internal/worker"
	"github.com/Atharvmm/KRU/pkg/auth/jwt"
	"github.com/Atharvmm/KRU/pkg/auth/oauth"
	"github.com/Atharvmm/KRU/pkg/cache"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
	"github.com/Atharvmm/KRU/pkg/eventbus"
	"github.com/Atharvmm/KRU/pkg/notification"
	"github.com/Atharvmm/KRU/pkg/storage"
)

type Server struct {
	cfg    *config.Config
	log    *slog.Logger
	db     *sqlx.DB
	cache  *cache.Cache
	bus    eventbus.Bus
	hub    *chat.Hub
	http   *http.Server
	cancel context.CancelFunc
}

// New builds the full dependency graph.
func New(ctx context.Context, cfg *config.Config, log *slog.Logger) (*Server, error) {
	// ---- infrastructure
	db, err := mysql.Connect(ctx, mysql.Options{
		DSN: cfg.DB.DSN(true), MaxOpenConns: cfg.DB.MaxOpenConns, MaxIdleConns: cfg.DB.MaxIdleConns, ConnMaxLifetime: cfg.DB.ConnMaxLifetime,
	})
	if err != nil {
		return nil, fmt.Errorf("mysql: %w (did you run `make migrate`?)", err)
	}
	rdb, err := cache.New(ctx, cache.Options{Addr: cfg.Redis.Addr, Password: cfg.Redis.Password, DB: cfg.Redis.DB})
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("redis: %w", err)
	}
	store, uploadDir, mediaUpload, err := openStorage(cfg, log)
	if err != nil {
		_ = rdb.Close()
		_ = db.Close()
		return nil, err
	}
	bus := eventbus.NewMemoryBus(log, 4, 2048)

	var notifier notification.Notifier = notification.NewConsole(log)
	if cfg.Notification.Channel == "smtp" && cfg.Notification.SMTPHost != "" {
		notifier = notification.Multi{
			notification.NewConsole(log),
			notification.NewSMTP(cfg.Notification.SMTPHost, cfg.Notification.SMTPPort, cfg.Notification.SMTPUser, cfg.Notification.SMTPPassword, cfg.Notification.SMTPFrom),
		}
	}

	jm := jwt.NewManager(cfg.Auth.JWTSecret, cfg.Auth.JWTIssuer, cfg.Auth.AccessTokenTTL)
	oauthReg := oauth.NewRegistry(
		oauth.NewGoogle(cfg.OAuth.GoogleClientID, cfg.OAuth.GoogleClientSecret, cfg.App.BaseURL+"/api/v1/auth/oauth/google/callback"),
		oauth.NewGitHub(cfg.OAuth.GitHubClientID, cfg.OAuth.GitHubClientSecret, cfg.App.BaseURL+"/api/v1/auth/oauth/github/callback"),
	)
	log.Info("oauth providers configured", "providers", oauthReg.Names())

	// ---- modules (repo -> usecase -> handler)
	authRepo := auth.NewRepository(db)
	authUC := auth.NewUsecase(authRepo, jm, oauthReg, rdb, bus, cfg.Auth, cfg.App.IsDev())
	authH := auth.NewHandler(authUC, cfg.App.OAuthSuccessRedirect)

	catalogH := catalog.NewHandler(catalog.NewUsecase(catalog.NewRepository(db)))

	profileUC := profile.NewUsecase(profile.NewRepository(db), store, bus, cfg.Storage.MaxUploadMB)
	profileH := profile.NewHandler(profileUC)

	hackUC := hackathon.NewUsecase(hackathon.NewRepository(db), bus)
	hackH := hackathon.NewHandler(hackUC)

	projectUC := project.NewUsecase(project.NewRepository(db))
	projectH := project.NewHandler(projectUC)

	discoveryUC := discovery.NewUsecase(discovery.NewRepository(db), rdb, profileUC, hackUC, projectUC, cfg.Discovery)
	discoveryH := discovery.NewHandler(discoveryUC)

	matchUC := match.NewUsecase(match.NewRepository(db), rdb, profileUC, discoveryUC, bus, cfg.Quota)
	matchH := match.NewHandler(matchUC)

	hub := chat.NewHub(rdb, log)
	chatUC := chat.NewUsecase(chat.NewRepository(db), hub, bus)
	chatH := chat.NewHandler(chatUC, cfg.App.CORSAllowedOrigins)

	wsUC := workspace.NewUsecase(workspace.NewRepository(db), bus)
	wsH := workspace.NewHandler(wsUC)

	reportH := report.NewHandler(report.NewUsecase(report.NewRepository(db), bus, cfg.Quota.ReportFlagThreshold))

	notifRepo := notifmodule.NewRepository(db)
	notifH := notifmodule.NewHandler(notifmodule.NewUsecase(notifRepo))

	// ---- background workers
	worker.NewNotificationWorker(notifRepo, notifier, hub, chatUC, log, cfg.App.BaseURL).Register(bus)
	worker.NewDeckWorker(discoveryUC, log).Register(bus)

	// ---- router
	started := time.Now()
	engine := router.New(router.Deps{
		Cfg: cfg, Log: log, JWT: jm, UploadDir: uploadDir, MediaUpload: mediaUpload, StartedAt: started,
		Health: func() gin.H {
			hctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			dbOK := db.PingContext(hctx) == nil
			redisOK := rdb.Client().Ping(hctx).Err() == nil
			return gin.H{"ok": dbOK && redisOK, "mysql": dbOK, "redis": redisOK}
		},
	}, router.Handlers{
		Auth: authH, Catalog: catalogH, Profile: profileH, Hackathon: hackH, Project: projectH,
		Discovery: discoveryH, Match: matchH, Chat: chatH, Workspace: wsH, Report: reportH, Notification: notifH,
	})

	return &Server{
		cfg: cfg, log: log, db: db, cache: rdb, bus: bus, hub: hub,
		http: &http.Server{
			Addr:              fmt.Sprintf(":%d", cfg.App.Port),
			Handler:           engine,
			ReadHeaderTimeout: 10 * time.Second,
			IdleTimeout:       120 * time.Second,
		},
	}, nil
}

// Run starts the hub and HTTP server and blocks until ctx is cancelled.
func (s *Server) Run(ctx context.Context) error {
	hubCtx, cancel := context.WithCancel(context.Background())
	s.cancel = cancel
	go s.hub.Run(hubCtx)

	errCh := make(chan error, 1)
	go func() {
		s.log.Info("kru api listening", "addr", s.http.Addr, "env", s.cfg.App.Env, "base_url", s.cfg.App.BaseURL)
		if err := s.http.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		return s.shutdown()
	}
}

func openStorage(cfg *config.Config, log *slog.Logger) (storage.Store, string, http.Handler, error) {
	maxBytes := cfg.Storage.MaxUploadMB * 1024 * 1024
	if maxBytes <= 0 {
		maxBytes = 5 * 1024 * 1024
	}
	if cfg.Storage.UseR2() {
		store, err := storage.NewR2(storage.R2Options{
			Endpoint:      cfg.Storage.R2Endpoint,
			AccessKey:     cfg.Storage.R2AccessKeyID,
			SecretKey:     cfg.Storage.R2SecretAccessKey,
			PublicBucket:  cfg.Storage.R2PublicBucket,
			PublicBaseURL: cfg.Storage.R2PublicBaseURL,
			PrivateBucket: cfg.Storage.R2PrivateBucket,
		}, maxBytes)
		if err != nil {
			return nil, "", nil, fmt.Errorf("r2: %w", err)
		}
		log.Info("object storage", "backend", "r2", "public_bucket", cfg.Storage.R2PublicBucket)
		return store, "", nil, nil
	}
	if cfg.App.IsDev() {
		local, err := storage.NewLocal(cfg.Storage.UploadDir, cfg.App.BaseURL+"/uploads", cfg.App.BaseURL, cfg.Auth.JWTSecret, maxBytes)
		if err != nil {
			return nil, "", nil, err
		}
		log.Info("object storage", "backend", "local", "dir", local.BaseDir())
		return local, local.BaseDir(), local.UploadHandler(), nil
	}
	log.Warn("object storage disabled; set R2_* env vars to enable photo and resume uploads")
	return storage.Disabled{}, "", nil, nil
}

func (s *Server) shutdown() error {
	s.log.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	err := s.http.Shutdown(ctx)
	if s.cancel != nil {
		s.cancel()
	}
	s.bus.Close() // drain pending events
	_ = s.cache.Close()
	_ = s.db.Close()
	s.log.Info("bye")
	return err
}
