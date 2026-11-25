package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jobtex-finder/backend/internal/config"
	"github.com/jobtex-finder/backend/internal/db"
	"github.com/jobtex-finder/backend/internal/logsink"
	"github.com/jobtex-finder/backend/internal/security"
	"github.com/jobtex-finder/backend/internal/server"
)

func main() {
	sink := logsink.New(os.Stdout, 600)
	log.SetOutput(sink)

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("[config] failed to load configuration: %v", err)
	}
	_ = os.MkdirAll(cfg.DataDir, 0o755)
	_ = os.MkdirAll(cfg.KeyDir, 0o700)
	_ = os.MkdirAll(cfg.SkillDir, 0o755)

	dsn := cfg.EffectivePostgresDSN()
	var embPG *db.EmbeddedInstance
	if cfg.EmbeddedPG {
		log.Printf("[db] Starting embedded PostgreSQL 16 on 127.0.0.1:%d ...", cfg.EmbeddedPGPort)
		embPG, err = db.StartEmbeddedPostgres(cfg.DataDir, uint32(cfg.EmbeddedPGPort), cfg.PGDatabase)
		if err != nil {
			log.Fatalf("[db] failed to start embedded postgres: %v", err)
		}
		defer func() { _ = embPG.Stop() }()
		dsn = embPG.DSN
	}

	snap, _ := json.Marshal(cfg.RedactedSnapshot())
	log.Printf("[config] snapshot %s", string(snap))

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	store, err := db.Open(ctx, dsn, cfg.RedisURL)
	cancel()
	if err != nil {
		log.Fatalf("[db] open failed: %v", err)
	}
	defer store.Close()

	vault, err := security.NewVault(cfg.KeyDir, cfg.SecretKeyHex)
	if err != nil {
		log.Fatalf("[security] vault init failed: %v", err)
	}
	egress := security.NewEgressGuard(cfg.AllowPrivateEndpoints)

	srv, err := server.New(cfg, store, vault, egress)
	if err != nil {
		log.Fatalf("[server] init failed: %v", err)
	}
	srv.LogSink = sink

	// Recover autonomous tasks that were active before any restart!
	if err := srv.Engine.RecoverOnStartup(context.Background()); err != nil {
		log.Printf("[engine] startup recovery warning: %v", err)
	}

	httpServer := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 15 * time.Second,
	}

	go func() {
		log.Printf("[server] Jobtex-Finder listening on http://%s", cfg.ListenAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[server] listen error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh
	log.Printf("[server] received signal %v; initiating graceful shutdown...", sig)

	srv.Engine.Shutdown()
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	_ = httpServer.Shutdown(shutCtx)
	log.Printf("[server] shutdown complete")
}
