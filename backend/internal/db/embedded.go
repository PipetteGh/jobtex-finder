package db

import (
	"fmt"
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
	dsn := fmt.Sprintf("postgres://jobtex:jobtex_local_dev@127.0.0.1:%d/%s?sslmode=disable", port, dbName)
	return &EmbeddedInstance{pg: pg, DSN: dsn}, nil
}

// Stop gracefully shuts down the embedded PostgreSQL instance.
func (e *EmbeddedInstance) Stop() error {
	if e == nil || e.pg == nil {
		return nil
	}
	return e.pg.Stop()
}
