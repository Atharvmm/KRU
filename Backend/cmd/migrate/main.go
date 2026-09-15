// Command migrate creates the database (if needed) and applies the SQL files in
// ./migrations in lexical order, recording each in schema_migrations.
//
//	go run ./cmd/migrate up
//	go run ./cmd/migrate status
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"github.com/Atharvmm/KRU/internal/config"
	"github.com/Atharvmm/KRU/pkg/database/mysql"
	"github.com/Atharvmm/KRU/pkg/logger"
)

const migrationsDir = "migrations"

func main() {
	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}
	log := logger.New(cfg.App.Env, cfg.App.LogLevel)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// 1. Ensure the database exists (connect without a schema).
	admin, err := mysql.Connect(ctx, mysql.Options{DSN: cfg.DB.DSN(false)})
	if err != nil {
		log.Error("connect to mysql server", "err", err)
		os.Exit(1)
	}
	if _, err := admin.ExecContext(ctx, fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", cfg.DB.Name)); err != nil {
		log.Error("create database", "err", err)
		os.Exit(1)
	}
	_ = admin.Close()

	// 2. Connect to the schema with multiStatements so each file runs as one batch.
	db, err := mysql.Connect(ctx, mysql.Options{DSN: cfg.DB.DSN(true, "multiStatements=true")})
	if err != nil {
		log.Error("connect to database", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version    VARCHAR(191) NOT NULL,
		applied_at DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
		PRIMARY KEY (version)
	) ENGINE=InnoDB`); err != nil {
		log.Error("create schema_migrations", "err", err)
		os.Exit(1)
	}

	applied, err := appliedVersions(ctx, db)
	if err != nil {
		log.Error("read schema_migrations", "err", err)
		os.Exit(1)
	}

	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.sql"))
	if err != nil {
		log.Error("glob migrations", "err", err)
		os.Exit(1)
	}
	sort.Strings(files)

	switch cmd {
	case "status":
		for _, f := range files {
			v := version(f)
			state := "pending"
			if applied[v] {
				state = "applied"
			}
			fmt.Printf("%-8s %s\n", state, v)
		}
	case "up":
		n := 0
		for _, f := range files {
			v := version(f)
			if applied[v] {
				continue
			}
			sqlBytes, err := os.ReadFile(f)
			if err != nil {
				log.Error("read migration", "file", f, "err", err)
				os.Exit(1)
			}
			log.Info("applying migration", "version", v)
			if _, err := db.ExecContext(ctx, string(sqlBytes)); err != nil {
				log.Error("migration failed", "version", v, "err", err)
				os.Exit(1)
			}
			if _, err := db.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES (?)", v); err != nil {
				log.Error("record migration", "version", v, "err", err)
				os.Exit(1)
			}
			n++
		}
		log.Info("migrations complete", "applied_now", n, "database", cfg.DB.Name)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q (use: up | status)\n", cmd)
		os.Exit(2)
	}
}

func appliedVersions(ctx context.Context, db *sqlx.DB) (map[string]bool, error) {
	var versions []string
	if err := db.SelectContext(ctx, &versions, "SELECT version FROM schema_migrations"); err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(versions))
	for _, v := range versions {
		out[v] = true
	}
	return out, nil
}

func version(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".sql")
}
