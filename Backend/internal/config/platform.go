package config

import (
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// loadDBConfig reads DB_* first (local .env), then Railway-style MYSQL*
// discrete variables, then mysql:// URIs (MYSQL_URL / DATABASE_URL).
// go-sql-driver/mysql cannot use a mysql:// URI as a DSN; if one is passed
// through as the host it silently dials 127.0.0.1:3306.
func loadDBConfig() DBConfig {
	db := DBConfig{
		Host:            firstStr("DB_HOST"),
		Port:            firstInt(0, "DB_PORT"),
		User:            firstStr("DB_USER"),
		Password:        firstStr("DB_PASSWORD"),
		Name:            firstStr("DB_NAME"),
		MaxOpenConns:    getInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:    getInt("DB_MAX_IDLE_CONNS", 10),
		ConnMaxLifetime: time.Duration(getInt("DB_CONN_MAX_LIFETIME_MIN", 30)) * time.Minute,
	}

	// Someone pasted MYSQL_URL into DB_HOST in the Railway dashboard.
	if looksLikeURI(db.Host) {
		applyMySQLURL(&db, db.Host)
	}

	// A copied .env often pins DB_HOST=127.0.0.1. If Railway also injected
	// MYSQL_URL / MYSQLHOST, prefer those or we will dial localhost in the container.
	if isLoopbackHost(db.Host) && platformMySQLPresent() {
		db.Host, db.Port, db.User, db.Password, db.Name = "", 0, "", "", ""
	}

	if db.Host == "" {
		db.Host = firstStr("MYSQLHOST", "MYSQL_HOST")
	}
	if db.Port == 0 {
		db.Port = firstInt(0, "MYSQLPORT", "MYSQL_PORT")
	}
	if db.User == "" {
		db.User = firstStr("MYSQLUSER", "MYSQL_USER")
	}
	if db.Password == "" {
		db.Password = firstStr("MYSQLPASSWORD", "MYSQL_PASSWORD")
	}
	if db.Name == "" {
		db.Name = firstStr("MYSQLDATABASE", "MYSQL_DATABASE")
	}

	applyMySQLURL(&db, firstStr("MYSQL_URL", "DATABASE_URL", "MYSQL_PUBLIC_URL", "MYSQL_PRIVATE_URL"))

	if host, port, err := net.SplitHostPort(db.Host); err == nil {
		db.Host = host
		if db.Port == 0 {
			if n, err := strconv.Atoi(port); err == nil {
				db.Port = n
			}
		}
	}

	if db.Host == "" {
		db.Host = "127.0.0.1"
	}
	if db.Port == 0 {
		db.Port = 3306
	}
	if db.User == "" {
		db.User = "root"
	}
	if db.Name == "" {
		db.Name = "kru"
	}
	return db
}

func loadRedisConfig() RedisConfig {
	addr := firstStr("REDIS_ADDR")
	pass := firstStr("REDIS_PASSWORD", "REDISPASSWORD", "REDIS_PASS")
	dbn := getInt("REDIS_DB", 0)

	if looksLikeURI(addr) {
		applyRedisURL(&addr, &pass, &dbn, addr)
	}

	if isLoopbackRedis(addr) && platformRedisPresent() {
		addr, pass = "", ""
	}

	if addr == "" {
		if host := firstStr("REDISHOST", "REDIS_HOST"); host != "" {
			port := firstStr("REDISPORT", "REDIS_PORT")
			if port == "" {
				port = "6379"
			}
			addr = net.JoinHostPort(host, port)
		}
	}

	if raw := firstStr("REDIS_URL", "REDIS_PRIVATE_URL", "REDIS_PUBLIC_URL"); raw != "" {
		applyRedisURL(&addr, &pass, &dbn, raw)
	}

	if addr == "" {
		addr = "127.0.0.1:6379"
	}
	return RedisConfig{Addr: addr, Password: pass, DB: dbn}
}

func looksLikeURI(s string) bool {
	return strings.Contains(s, "://")
}

func isLoopbackHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "" || h == "127.0.0.1" || h == "localhost" || h == "::1"
}

func platformMySQLPresent() bool {
	return firstStr("MYSQLHOST", "MYSQL_HOST", "MYSQL_URL", "DATABASE_URL", "MYSQL_PUBLIC_URL", "MYSQL_PRIVATE_URL") != ""
}

func platformRedisPresent() bool {
	return firstStr("REDISHOST", "REDIS_HOST", "REDIS_URL", "REDIS_PRIVATE_URL", "REDIS_PUBLIC_URL") != ""
}

func isLoopbackRedis(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	return isLoopbackHost(host)
}

func applyMySQLURL(db *DBConfig, raw string) {
	if raw == "" || !looksLikeURI(raw) {
		return
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return
	}
	if db.User == "" {
		db.User = u.User.Username()
	}
	if db.Password == "" {
		if p, ok := u.User.Password(); ok {
			db.Password = p
		}
	}
	if db.Host == "" || looksLikeURI(db.Host) {
		if h := u.Hostname(); h != "" {
			db.Host = h
		}
	}
	if db.Port == 0 {
		if p := u.Port(); p != "" {
			if n, err := strconv.Atoi(p); err == nil {
				db.Port = n
			}
		}
	}
	if db.Name == "" {
		name := strings.TrimPrefix(u.Path, "/")
		if i := strings.IndexAny(name, "?/"); i >= 0 {
			name = name[:i]
		}
		db.Name = name
	}
}

func applyRedisURL(addr, pass *string, dbn *int, raw string) {
	if raw == "" || !looksLikeURI(raw) {
		return
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return
	}
	if *addr == "" || looksLikeURI(*addr) {
		port := u.Port()
		if port == "" {
			port = "6379"
		}
		*addr = net.JoinHostPort(u.Hostname(), port)
	}
	if *pass == "" {
		if p, ok := u.User.Password(); ok {
			*pass = p
		}
	}
	if *dbn == 0 && strings.TrimPrefix(u.Path, "/") != "" {
		if n, err := strconv.Atoi(strings.TrimPrefix(u.Path, "/")); err == nil {
			*dbn = n
		}
	}
}
