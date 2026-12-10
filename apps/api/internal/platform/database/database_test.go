package database_test

import (
	"context"
	"errors"
	"io/fs"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/allyssonj/perola-atelie/apps/api/db"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/testenv"
)

func openPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	pool, err := database.Open(t.Context(), testenv.Postgres(t), database.Options{ApplicationName: "teste"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func migrations(t *testing.T) fs.FS {
	t.Helper()

	sub, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	return sub
}

func TestOpen(t *testing.T) {
	t.Parallel()

	pool := openPool(t)

	var tz, app string
	if err := pool.QueryRow(t.Context(), "SHOW timezone").Scan(&tz); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(t.Context(), "SHOW application_name").Scan(&app); err != nil {
		t.Fatal(err)
	}
	if tz != "UTC" || app != "teste" {
		t.Errorf("timezone = %q, application_name = %q", tz, app)
	}
}

func TestOpen_errors(t *testing.T) {
	t.Parallel()

	if _, err := database.Open(t.Context(), "://invalida", database.Options{}); err == nil {
		t.Error("esperava erro para URL inválida")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if _, err := database.Open(ctx, "postgres://perola:perola@127.0.0.1:1/perola?connect_timeout=1", database.Options{}); err == nil {
		t.Error("esperava erro para banco inacessível")
	}
}

func TestMigrations_areApplied(t *testing.T) {
	t.Parallel()

	pool := openPool(t)

	for _, ext := range []string{"citext", "unaccent", "pg_trgm"} {
		var ok bool
		if err := pool.QueryRow(t.Context(), "SELECT EXISTS (SELECT 1 FROM pg_extension WHERE extname = $1)", ext).Scan(&ok); err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Errorf("extensão %s não instalada", ext)
		}
	}

	// uuidv7() nativo exige PostgreSQL 18+: o plano depende dele.
	var id string
	if err := pool.QueryRow(t.Context(), "SELECT uuidv7()::text").Scan(&id); err != nil {
		t.Fatalf("uuidv7() indisponível: %v", err)
	}
	if len(id) != 36 || id[14] != '7' {
		t.Errorf("uuidv7() = %q", id)
	}
}

func TestMigrator_upDownStatus(t *testing.T) {
	t.Parallel()

	url := testenv.Postgres(t) // já vem migrado: Up não deve fazer nada
	m, err := database.NewMigrator(url, migrations(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = m.Close() })

	applied, err := m.Up(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(applied) != 0 {
		t.Errorf("Up reaplicou %v", applied)
	}

	status, err := m.Status(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(status) == 0 || status[0].State != "applied" {
		t.Fatalf("status = %+v", status)
	}

	reverted, err := m.Down(t.Context())
	if err != nil || len(reverted) != 1 {
		t.Fatalf("Down = %v, %v", reverted, err)
	}

	again, err := m.Up(t.Context())
	if err != nil || len(again) != 1 {
		t.Fatalf("Up após Down = %v, %v", again, err)
	}
}

func TestNewMigrator_invalidURL(t *testing.T) {
	t.Parallel()

	if _, err := database.NewMigrator("://invalida", migrations(t)); err == nil {
		t.Error("esperava erro")
	}
}

func TestSetUpdatedAtTrigger(t *testing.T) {
	t.Parallel()

	pool := openPool(t)
	ctx := t.Context()

	stmts := []string{
		`CREATE TABLE gatilho (id int PRIMARY KEY, updated_at timestamptz NOT NULL DEFAULT '2020-01-01')`,
		`CREATE TRIGGER set_updated_at BEFORE UPDATE ON gatilho FOR EACH ROW EXECUTE FUNCTION set_updated_at()`,
		`INSERT INTO gatilho (id) VALUES (1)`,
		`UPDATE gatilho SET id = 1`,
	}
	for _, s := range stmts {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}

	var updated time.Time
	if err := pool.QueryRow(ctx, "SELECT updated_at FROM gatilho").Scan(&updated); err != nil {
		t.Fatal(err)
	}
	if time.Since(updated) > time.Minute {
		t.Errorf("updated_at = %v: o gatilho não atualizou", updated)
	}
}

func TestSqlcQueries(t *testing.T) {
	t.Parallel()

	pool := openPool(t)

	now, err := dbgen.New(pool).ServerTime(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(now); d < -time.Minute || d > time.Minute {
		t.Errorf("ServerTime = %v (diferença %v)", now, d)
	}
}

func TestInTx(t *testing.T) {
	t.Parallel()

	pool := openPool(t)
	ctx := t.Context()
	if _, err := pool.Exec(ctx, `CREATE TABLE itens (id int PRIMARY KEY)`); err != nil {
		t.Fatal(err)
	}
	count := func() int {
		var n int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM itens").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	insert := func(id int) func(pgx.Tx) error {
		return func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "INSERT INTO itens VALUES ($1)", id)
			return err
		}
	}

	t.Run("confirma quando fn devolve nil", func(t *testing.T) {
		if err := database.InTx(ctx, pool, insert(1)); err != nil {
			t.Fatal(err)
		}
		if count() != 1 {
			t.Errorf("count = %d", count())
		}
	})

	t.Run("desfaz quando fn devolve erro", func(t *testing.T) {
		boom := errors.New("falhou")
		err := database.InTx(ctx, pool, func(tx pgx.Tx) error {
			if err := insert(2)(tx); err != nil {
				return err
			}
			return boom
		})
		if !errors.Is(err, boom) {
			t.Errorf("err = %v", err)
		}
		if count() != 1 {
			t.Errorf("count = %d: a linha 2 deveria ter sido desfeita", count())
		}
	})

	t.Run("desfaz e repropaga pânico", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Error("esperava pânico")
			}
			if count() != 1 {
				t.Errorf("count = %d: a linha 3 deveria ter sido desfeita", count())
			}
		}()
		_ = database.InTx(ctx, pool, func(tx pgx.Tx) error {
			_ = insert(3)(tx)
			panic("boom")
		})
	})

	t.Run("desfaz mesmo com o contexto cancelado", func(t *testing.T) {
		cctx, cancel := context.WithCancel(ctx)
		err := database.InTx(cctx, pool, func(tx pgx.Tx) error {
			_, _ = tx.Exec(cctx, "INSERT INTO itens VALUES (4)")
			cancel()
			return cctx.Err()
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v", err)
		}
		if count() != 1 {
			t.Errorf("count = %d", count())
		}
	})
}

func TestErrorHelpers(t *testing.T) {
	t.Parallel()

	pool := openPool(t)
	ctx := t.Context()
	setup := []string{
		`CREATE TABLE pais (id int PRIMARY KEY, slug text CONSTRAINT pais_slug_key UNIQUE)`,
		`CREATE TABLE filhos (id int PRIMARY KEY, pai int REFERENCES pais(id), qtd int CONSTRAINT qtd_positiva CHECK (qtd >= 0))`,
		`INSERT INTO pais VALUES (1, 'a')`,
	}
	for _, s := range setup {
		if _, err := pool.Exec(ctx, s); err != nil {
			t.Fatal(err)
		}
	}

	_, err := pool.Exec(ctx, `INSERT INTO pais VALUES (2, 'a')`)
	if !database.IsUniqueViolation(err) || database.ConstraintName(err) != "pais_slug_key" {
		t.Errorf("unique: %v", err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO filhos VALUES (1, 99, 0)`)
	if !database.IsForeignKeyViolation(err) {
		t.Errorf("fk: %v", err)
	}
	_, err = pool.Exec(ctx, `INSERT INTO filhos VALUES (1, 1, -1)`)
	if !database.IsCheckViolation(err) || database.ConstraintName(err) != "qtd_positiva" {
		t.Errorf("check: %v", err)
	}
	if database.IsUniqueViolation(errors.New("outro")) || database.ConstraintName(nil) != "" {
		t.Error("falso positivo")
	}
}
