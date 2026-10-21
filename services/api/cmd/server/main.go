package main

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"reachaid/api/internal/mailer"
	"reachaid/api/internal/platform"
	"syscall"
	"time"
)

func main() {
	ctx := context.Background()
	c, e := platform.ConfigFromEnv()
	if e != nil {
		slog.Error("invalid configuration", "reason", e.Error())
		os.Exit(1)
	}
	startupCtx, cancelStartup := context.WithTimeout(ctx, 15*time.Second)
	defer cancelStartup()
	db, e := pgxpool.New(startupCtx, os.Getenv("DATABASE_URL"))
	if e != nil {
		slog.Error("database configuration failed")
		os.Exit(1)
	}
	defer db.Close()
	if e = db.Ping(startupCtx); e != nil {
		slog.Error("database unavailable")
		os.Exit(1)
	}
	if e = platform.ValidateDatabase(startupCtx, db, c); e != nil {
		slog.Error("database readiness failed", "reason", e.Error())
		os.Exit(1)
	}
	app := platform.New(db, c)
	workerCtx, cancelWorker := context.WithCancel(ctx)
	defer cancelWorker()
	if c.MailProvider == "resend" {
		go func() {
			sender := mailer.Resend{APIKey: c.MailAPIKey, From: c.MailFrom}
			for {
				if e := app.DeliverMail(workerCtx, sender); e != nil {
					slog.Error("mail worker failed")
				}
				select {
				case <-workerCtx.Done():
					return
				case <-time.After(10 * time.Second):
				}
			}
		}()
	}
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
	slog.Info("ReachAid listening", "address", addr, "environment", c.Env)
	if e = srv.ListenAndServe(); e != nil && e != http.ErrServerClosed {
		slog.Error("server stopped")
		os.Exit(1)
	}
}
