package config

import (
	"strings"
	"testing"
)

func TestLoadDBConfigFromMYSQLURL(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("MYSQL_URL", "mysql://railway:p%40ss@crossover.proxy.rlwy.net:12345/railway")

	db := loadDBConfig()
	if db.Host != "crossover.proxy.rlwy.net" {
		t.Fatalf("host: got %q", db.Host)
	}
	if db.Port != 12345 {
		t.Fatalf("port: got %d", db.Port)
	}
	if db.User != "railway" {
		t.Fatalf("user: got %q", db.User)
	}
	if db.Password != "p@ss" {
		t.Fatalf("password: got %q", db.Password)
	}
	if db.Name != "railway" {
		t.Fatalf("name: got %q", db.Name)
	}

	dsn := db.DSN(true)
	if strings.Contains(dsn, "mysql://") {
		t.Fatalf("DSN still looks like a URI: %s", dsn)
	}
	if !strings.Contains(dsn, "tcp(crossover.proxy.rlwy.net:12345)") {
		t.Fatalf("DSN missing tcp addr: %s", dsn)
	}
	if !strings.Contains(dsn, "/railway?") && !strings.Contains(dsn, "/railway") {
		t.Fatalf("DSN missing database: %s", dsn)
	}
}

func TestLoadDBConfigFromRailwayDiscreteVars(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("MYSQLHOST", "mysql.railway.internal")
	t.Setenv("MYSQLPORT", "3306")
	t.Setenv("MYSQLUSER", "root")
	t.Setenv("MYSQLPASSWORD", "secret")
	t.Setenv("MYSQLDATABASE", "kru")

	db := loadDBConfig()
	if db.Host != "mysql.railway.internal" || db.User != "root" || db.Name != "kru" || db.Password != "secret" {
		t.Fatalf("unexpected db config: %+v", db)
	}
}

func TestLoadDBConfigURIPastedAsHost(t *testing.T) {
	t.Setenv("DB_HOST", "mysql://root:pw@switchyard.proxy.rlwy.net:55432/railway")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")
	t.Setenv("DB_PORT", "")

	db := loadDBConfig()
	if db.Host != "switchyard.proxy.rlwy.net" {
		t.Fatalf("host: got %q", db.Host)
	}
	if db.Port != 55432 {
		t.Fatalf("port: got %d", db.Port)
	}
	if db.User != "root" || db.Password != "pw" || db.Name != "railway" {
		t.Fatalf("unexpected credentials: %+v", db)
	}
}

func TestLoadDBConfigLoopbackYieldsToMYSQLURL(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "3306")
	t.Setenv("DB_USER", "root")
	t.Setenv("DB_PASSWORD", "local")
	t.Setenv("DB_NAME", "kru")
	t.Setenv("MYSQL_URL", "mysql://railway:x@crossover.proxy.rlwy.net:12345/railway")

	db := loadDBConfig()
	if db.Host != "crossover.proxy.rlwy.net" || db.User != "railway" || db.Name != "railway" {
		t.Fatalf("MYSQL_URL should replace loopback DB_*: %+v", db)
	}
}

func TestLoadDBConfigExplicitRemoteDBVarsWin(t *testing.T) {
	t.Setenv("DB_HOST", "shared-mysql.example.com")
	t.Setenv("DB_PORT", "3307")
	t.Setenv("DB_USER", "kru")
	t.Setenv("DB_PASSWORD", "local")
	t.Setenv("DB_NAME", "kru")
	t.Setenv("MYSQL_URL", "mysql://railway:x@crossover.proxy.rlwy.net:12345/railway")

	db := loadDBConfig()
	if db.Host != "shared-mysql.example.com" || db.Port != 3307 || db.User != "kru" || db.Name != "kru" {
		t.Fatalf("explicit remote DB_* should win: %+v", db)
	}
}
