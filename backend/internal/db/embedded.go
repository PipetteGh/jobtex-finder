package db

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	embeddedpostgres "github.com/fergusstrange/embedded-postgres"
)

// EmbeddedInstance manages a real local PostgreSQL 16 instance for standalone dev and automated tests.
type EmbeddedInstance struct {
	pg  *embeddedpostgres.EmbeddedPostgres
	DSN string
}

// StartEmbeddedPostgres boots a real PostgreSQL 16 server storing data under dataDir.
func StartEmbeddedPostgres(dataDir string, port uint32, dbName string) (*EmbeddedInstance, error) {
	if dbName == "" {
		dbName = "jobtex"
	}
	absDir, err := filepath.Abs(dataDir)
	if err != nil {
		return nil, err
	}
	pgData := filepath.Join(absDir, "pgdata")
	runtimeDir := filepath.Join(absDir, "pgruntime")
	if err := os.MkdirAll(pgData, 0o700); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(runtimeDir, 0o700); err != nil {
		return nil, err
	}

	dsn := fmt.Sprintf("postgres://jobtex:jobtex_local_dev@127.0.0.1:%d/%s?sslmode=disable", port, dbName)

	// If embedded PostgreSQL is already listening on this port (e.g. fast backend restart),
	// reuse it cleanly instead of failing with "address already in use".
	if conn, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 500*time.Millisecond); err == nil {
		_ = conn.Close()
		return &EmbeddedInstance{pg: nil, DSN: dsn}, nil
	}

	// If nothing is listening on the port but a stale postmaster.pid remains after a hard kill, remove it.
	pidFile := filepath.Join(pgData, "postmaster.pid")
	if _, err := os.Stat(pidFile); err == nil {
		_ = os.Remove(pidFile)
	}

	cfg := embeddedpostgres.DefaultConfig().
		Version(embeddedpostgres.V16).
		Username("jobtex").
		Password("jobtex_local_dev").
		Database(dbName).
		Port(port).
		DataPath(pgData).
		RuntimePath(runtimeDir).
		StartTimeout(45 * time.Second).
		Logger(nil)

	pg := embeddedpostgres.NewDatabase(cfg)
	if err := pg.Start(); err != nil {
		return nil, fmt.Errorf("start embedded postgres: %w", err)
	}
	return &EmbeddedInstance{pg: pg, DSN: dsn}, nil
}

// Stop gracefully shuts down the embedded PostgreSQL instance.
func (e *EmbeddedInstance) Stop() error {
	if e == nil || e.pg == nil {
		return nil
	}
	return e.pg.Stop()
}
