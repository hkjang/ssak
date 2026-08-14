package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hkjang/ssak/internal/config"
	appcrypto "github.com/hkjang/ssak/internal/crypto"
	"github.com/hkjang/ssak/internal/db"
	"github.com/hkjang/ssak/internal/server"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})))
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(1)
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	pool, err := db.Open(ctx, cfg.PostgresDSN)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	if err := db.Migrate(ctx, pool); err != nil {
		slog.Error("database migration failed", "error", err)
		os.Exit(1)
	}
	if err := db.Bootstrap(ctx, pool, cfg.BootstrapAdmin, cfg.BootstrapPassword); err != nil {
		slog.Error("admin bootstrap failed", "error", err)
		os.Exit(1)
	}
	vault, err := appcrypto.NewVault(cfg.EncryptionKey)
	if err != nil {
		slog.Error("encryption setup failed", "error", err)
		os.Exit(1)
	}
	app := server.New(cfg, pool, vault)
	go func() {
		if err := app.Start(ctx); err != nil {
			slog.Error("server stopped", "error", err)
			cancel()
		}
	}()
	<-ctx.Done()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()
	if err := app.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
	}
}
