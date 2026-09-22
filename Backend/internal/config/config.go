// Package config loads application configuration from environment variables
// (optionally from a .env file) and exposes it as a typed struct.
package config

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

type Config struct {
	App          AppConfig
	DB           DBConfig
	Redis        RedisConfig
	Auth         AuthConfig
	OAuth        OAuthConfig
	Quota        QuotaConfig
	Discovery    DiscoveryConfig
	Storage      StorageConfig
	Notification NotificationConfig
}

type AppConfig struct {
	Name                 string
	Env                  string
	Port                 int
	BaseURL              string
	OAuthSuccessRedirect string
	CORSAllowedOrigins   []string
	LogLevel             string
}

func (a AppConfig) IsDev() bool { return a.Env != "production" }

type DBConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DSN builds a go-sql-driver/mysql DSN (not a mysql:// URI). If withDB is false
// the database name is omitted (used by the migrator to create the database).
func (d DBConfig) DSN(withDB bool, extraParams ...string) string {
	cfg := mysql.NewConfig()
	cfg.User = d.User
	cfg.Passwd = d.Password
	cfg.Net = "tcp"
	cfg.Addr = net.JoinHostPort(d.Host, strconv.Itoa(d.Port))
	if withDB {
		cfg.DBName = d.Name
	}
	cfg.ParseTime = true
	cfg.Params = map[string]string{
		"charset":   "utf8mb4",
		"collation": "utf8mb4_unicode_ci",
		"loc":       "UTC",
		"time_zone": "'+00:00'",
	}
	for _, p := range extraParams {
		k, v, ok := strings.Cut(p, "=")
		if ok {
			cfg.Params[k] = v
		}
	}
	return cfg.FormatDSN()
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type AuthConfig struct {
	JWTSecret        string
	JWTIssuer        string
	AccessTokenTTL   time.Duration
	RefreshTokenTTL  time.Duration
	PasswordResetTTL time.Duration
}

type OAuthConfig struct {
	GoogleClientID     string
	GoogleClientSecret string
	GitHubClientID     string
	GitHubClientSecret string
}

type QuotaConfig struct {
	LikesPerDay          int
	SuperLikesPerWeek    int
	ProLikesPerDay       int
	ProSuperLikesPerWeek int
	ReportFlagThreshold  int
}

type DiscoveryConfig struct {
	DeckCacheTTL   time.Duration
	CandidateLimit int
	PageSize       int
}

type StorageConfig struct {
	UploadDir   string
	MaxUploadMB int64
}

type NotificationConfig struct {
	Channel      string // console | smtp
	SMTPHost     string
	SMTPPort     int
	SMTPUser     string
	SMTPPassword string
	SMTPFrom     string
}

// Load reads .env (if present) then the process environment.
func Load() (*Config, error) {
	_ = godotenv.Load() // ignore missing .env; real env always wins

	cfg := &Config{
		App: AppConfig{
			Name:                 getStr("APP_NAME", "kru"),
			Env:                  getStr("APP_ENV", "development"),
			Port:                 getInt("APP_PORT", getInt("PORT", 8080)),
			BaseURL:              getStr("APP_BASE_URL", "http://localhost:8080"),
			OAuthSuccessRedirect: getStr("OAUTH_SUCCESS_REDIRECT", ""),
			CORSAllowedOrigins:   getList("CORS_ALLOWED_ORIGINS", []string{"http://localhost:3000"}),
			LogLevel:             getStr("LOG_LEVEL", "info"),
		},
		DB:    loadDBConfig(),
		Redis: loadRedisConfig(),
		Auth: AuthConfig{
			JWTSecret:        getStr("JWT_SECRET", ""),
			JWTIssuer:        getStr("JWT_ISSUER", "kru"),
			AccessTokenTTL:   time.Duration(getInt("ACCESS_TOKEN_TTL_MIN", 30)) * time.Minute,
			RefreshTokenTTL:  time.Duration(getInt("REFRESH_TOKEN_TTL_HOURS", 720)) * time.Hour,
			PasswordResetTTL: time.Duration(getInt("PASSWORD_RESET_TTL_MIN", 30)) * time.Minute,
		},
		OAuth: OAuthConfig{
			GoogleClientID:     getStr("GOOGLE_CLIENT_ID", ""),
			GoogleClientSecret: getStr("GOOGLE_CLIENT_SECRET", ""),
			GitHubClientID:     getStr("GITHUB_CLIENT_ID", ""),
			GitHubClientSecret: getStr("GITHUB_CLIENT_SECRET", ""),
		},
		Quota: QuotaConfig{
			LikesPerDay:          getInt("LIKES_PER_DAY", 7),
			SuperLikesPerWeek:    getInt("SUPER_LIKES_PER_WEEK", 3),
			ProLikesPerDay:       getInt("PRO_LIKES_PER_DAY", 15),
			ProSuperLikesPerWeek: getInt("PRO_SUPER_LIKES_PER_WEEK", 12),
			ReportFlagThreshold:  getInt("REPORT_FLAG_THRESHOLD", 3),
		},
		Discovery: DiscoveryConfig{
			DeckCacheTTL:   time.Duration(getInt("DECK_CACHE_TTL_MIN", 10)) * time.Minute,
			CandidateLimit: getInt("DECK_CANDIDATE_LIMIT", 200),
			PageSize:       getInt("DECK_PAGE_SIZE", 20),
		},
		Storage: StorageConfig{
			UploadDir:   getStr("UPLOAD_DIR", "./uploads"),
			MaxUploadMB: int64(getInt("MAX_UPLOAD_MB", 5)),
		},
		Notification: NotificationConfig{
			Channel:      getStr("NOTIFY_CHANNEL", "console"),
			SMTPHost:     getStr("SMTP_HOST", ""),
			SMTPPort:     getInt("SMTP_PORT", 587),
			SMTPUser:     getStr("SMTP_USER", ""),
			SMTPPassword: getStr("SMTP_PASSWORD", ""),
			SMTPFrom:     getStr("SMTP_FROM", "KRU <no-reply@kru.local>"),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.Auth.JWTSecret == "" || c.Auth.JWTSecret == "change-me-to-a-long-random-secret" {
		if !c.App.IsDev() {
			return fmt.Errorf("JWT_SECRET must be set to a strong random value in production")
		}
		if c.Auth.JWTSecret == "" {
			c.Auth.JWTSecret = "dev-only-insecure-secret-change-me"
		}
	}
	if c.DB.Name == "" {
		return fmt.Errorf("DB_NAME is required")
	}
	return nil
}

func getStr(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return def
}

func getInt(key string, def int) int {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return def
}

func getList(key string, def []string) []string {
	v := getStr(key, "")
	if v == "" {
		return def
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if s := strings.TrimSpace(p); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func firstStr(keys ...string) string {
	for _, k := range keys {
		if v := getStr(k, ""); v != "" {
			return v
		}
	}
	return ""
}

func firstInt(def int, keys ...string) int {
	for _, k := range keys {
		if v := getStr(k, ""); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				return n
			}
		}
	}
	return def
}
