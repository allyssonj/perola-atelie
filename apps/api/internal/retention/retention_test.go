package retention_test

import (
	"log/slog"
	"testing"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/testenv"
	"github.com/allyssonj/perola-atelie/apps/api/internal/retention"
)

func TestWorker(t *testing.T) {
	t.Parallel()
	pool, err := database.Open(t.Context(), testenv.Postgres(t), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}

	// Só a mensagem arquivada e com mais de 12 meses perde os dados.
	exec(`INSERT INTO contact_messages (name, phone, email, interest, message, status, consent_at,
			consent_text_version, notes, created_at)
		SELECT name, '91988887777', 'a@exemplo.test', 'kit', 'Mensagem de teste', status, now(), 'v1', 'anotação',
			now() - age::interval
		FROM (VALUES ('vencida', 'archived', '13 months'), ('arquivada nova', 'archived', '11 months'),
			('em aberto', 'answered', '13 months')) AS m(name, status, age)`)
	exec(`INSERT INTO users (name, email, status) VALUES ('Pessoa', 'p@exemplo.test', 'pending')`)
	exec(`INSERT INTO sessions (user_id, token_hash, expires_at, idle_expires_at, revoked_at)
		SELECT id, sha256(s.label::bytea), now() + s.expires::interval, now(), now() - s.revoked::interval
		FROM users, (VALUES ('ativa', '1 day', NULL), ('vencida há pouco', '-29 days', NULL),
			('vencida', '-31 days', NULL), ('revogada', '1 day', '31 days')) AS s(label, expires, revoked)`)
	exec(`INSERT INTO user_tokens (user_id, kind, token_hash, expires_at)
		SELECT id, 'invite', sha256(s.label::bytea), now() + s.expires::interval
		FROM users, (VALUES ('válido', '1 day'), ('vencido', '-31 days')) AS s(label, expires)`)

	worker := &retention.Worker{DB: pool, Logger: slog.New(slog.DiscardHandler)}
	if err := worker.Work(t.Context(), nil); err != nil {
		t.Fatal(err)
	}

	count := func(sql string) (n int) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), sql).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	for sql, want := range map[string]int{
		`SELECT count(*) FROM contact_messages WHERE anonymized_at IS NOT NULL AND name = '-'
			AND phone = '-' AND email IS NULL AND notes IS NULL`: 1,
		`SELECT count(*) FROM contact_messages WHERE name IN ('arquivada nova', 'em aberto')`: 2,
		`SELECT count(*) FROM sessions`:    2,
		`SELECT count(*) FROM user_tokens`: 1,
	} {
		if got := count(sql); got != want {
			t.Errorf("%s = %d, esperado %d", sql, got, want)
		}
	}
}
