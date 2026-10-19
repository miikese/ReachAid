package main

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"reachaid/api/internal/platform"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	ctx := context.Background()
	origin := os.Getenv("PUBLIC_ORIGIN")
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	if origin == "" {
		origin = "http://127.0.0.1:3200"
	}
	if env == "production" && !strings.HasPrefix(origin, "https://") {
		slog.Error("PUBLIC_ORIGIN must use HTTPS in production")
		os.Exit(1)
	}
	db, e := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if e != nil {
		slog.Error("database configuration failed")
		os.Exit(1)
	}
	defer db.Close()
	if e = db.Ping(ctx); e != nil {
		slog.Error("database unavailable")
		os.Exit(1)
	}
	secret := os.Getenv("RATE_LIMIT_SECRET")
	if len(secret) < 32 {
		slog.Error("RATE_LIMIT_SECRET must contain at least 32 characters")
		os.Exit(1)
	}
	days, _ := strconv.Atoi(os.Getenv("FRESHNESS_DAYS"))
	if days < 1 {
		days = 90
	}
	app := platform.New(db, platform.Config{Origin: origin, Env: env, StaticDir: os.Getenv("WEB_DIR"), RateSecret: secret, Demo: os.Getenv("DEMO_MODE") == "true", FreshnessDays: days})
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = "127.0.0.1:3200"
	}
	srv := &http.Server{Addr: addr, Handler: app.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16384}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-stop
		shutdown, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()
	slog.Info("ReachAid listening", "address", addr, "release", "development")
	if e = srv.ListenAndServe(); e != nil && e != http.ErrServerClosed {
		slog.Error("server stopped")
		os.Exit(1)
	}
}
