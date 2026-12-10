package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// Migrator aplica as migrações SQL versionadas (goose). Usa um lock de sessão do
// PostgreSQL: duas instâncias subindo juntas não migram ao mesmo tempo.
type Migrator struct {
	db       *sql.DB
	provider *goose.Provider
}

// NewMigrator abre uma conexão própria (database/sql sobre pgx) e prepara o goose
// com as migrações de migrations (normalmente db.Migrations).
func NewMigrator(url string, migrations fs.FS) (*Migrator, error) {
	connCfg, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("database: DATABASE_URL inválida: %w", err)
	}

	db := stdlib.OpenDB(*connCfg)

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database: criar lock de migração: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, db, migrations, goose.WithSessionLocker(locker))
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("database: preparar migrações: %w", err)
	}
	return &Migrator{db: db, provider: provider}, nil
}

// Close libera a conexão.
func (m *Migrator) Close() error { return m.db.Close() }

// Up aplica todas as migrações pendentes e devolve as versões aplicadas.
func (m *Migrator) Up(ctx context.Context) ([]int64, error) {
	results, err := m.provider.Up(ctx)
	if err != nil {
		return nil, fmt.Errorf("database: migrar: %w", err)
	}
	return versions(results), nil
}

// Down desfaz a última migração aplicada.
func (m *Migrator) Down(ctx context.Context) ([]int64, error) {
	result, err := m.provider.Down(ctx)
	if err != nil {
		return nil, fmt.Errorf("database: desfazer migração: %w", err)
	}
	return versions([]*goose.MigrationResult{result}), nil
}

// Status lista todas as migrações e se foram aplicadas.
func (m *Migrator) Status(ctx context.Context) ([]*goose.MigrationStatus, error) {
	status, err := m.provider.Status(ctx)
	if err != nil {
		return nil, fmt.Errorf("database: estado das migrações: %w", err)
	}
	return status, nil
}

func versions(results []*goose.MigrationResult) []int64 {
	out := make([]int64, 0, len(results))
	for _, r := range results {
		out = append(out, r.Source.Version)
	}
	return out
}
