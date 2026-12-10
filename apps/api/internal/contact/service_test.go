package contact_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/cache"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/jobs"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/mailer"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/ratelimit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/testenv"
)

type env struct {
	pool    *pgxpool.Pool
	store   *contact.Store
	queue   *jobs.Client
	mail    *mailer.Recorder
	service *contact.Service
}

type options struct {
	enqueuer jobs.Enqueuer
	limiter  contact.Limiter
}

func newEnv(t *testing.T, opts options) *env {
	t.Helper()

	pool, err := database.Open(t.Context(), testenv.Postgres(t), database.Options{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	valkey, err := cache.Open(t.Context(), testenv.Valkey(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(valkey.Close)

	logger := slog.New(slog.DiscardHandler)
	store := contact.NewStore(pool)
	rec := &mailer.Recorder{}

	workers := river.NewWorkers()
	river.AddWorker(workers, &contact.NotifyWorker{
		Store: store, Mailer: rec, To: []string{"contato@perolaatelie.com.br"}, Location: time.UTC,
	})
	queue, err := jobs.New(pool, workers, logger, jobs.Options{})
	if err != nil {
		t.Fatal(err)
	}

	var enqueuer jobs.Enqueuer = queue
	if opts.enqueuer != nil {
		enqueuer = opts.enqueuer
	}
	var limiter contact.Limiter = ratelimit.New(valkey, "teste:"+uuid.NewString())
	if opts.limiter != nil {
		limiter = opts.limiter
	}

	return &env{
		pool: pool, store: store, queue: queue, mail: rec,
		service: contact.NewService(contact.ServiceOptions{
			Pool: pool, Store: store, Limiter: limiter, Jobs: enqueuer,
			IPHashKey: []byte("chave-de-teste-chave-de-teste-123"), Logger: logger,
		}),
	}
}

func (e *env) startQueue(t *testing.T) {
	t.Helper()

	if err := e.queue.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = e.queue.Stop(ctx)
	})
}

func (e *env) count(t *testing.T, query string, args ...any) int {
	t.Helper()

	var n int
	if err := e.pool.QueryRow(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func uniqueIP() string {
	b := uuid.New()
	return fmt.Sprintf("10.%d.%d.%d", b[0], b[1], b[2])
}

func TestService_createStoresAndEnqueues(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})

	in := validInput()
	in.Email = ptr("Maria@Exemplo.com")
	before := time.Now().UTC()

	created, err := e.service.Create(t.Context(), in, "203.0.113.9")
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == uuid.Nil || created.CreatedAt.IsZero() {
		t.Fatalf("created = %+v", created)
	}

	var (
		name, phone, interest, message, source, status, version string
		email                                                   *string
		consentAt                                               time.Time
		ipHash                                                  []byte
	)
	err = e.pool.QueryRow(t.Context(),
		`SELECT name, phone, email::text, interest, message, source, status, consent_text_version, consent_at, ip_hash
		   FROM contact_messages WHERE id = $1`, created.ID,
	).Scan(&name, &phone, &email, &interest, &message, &source, &status, &version, &consentAt, &ipHash)
	if err != nil {
		t.Fatal(err)
	}

	if name != "Maria Silva" || phone != "93999990000" || interest != "kit" || source != "landing-page" || status != "new" || version != "2026-12-10" {
		t.Errorf("linha = %q %q %q %q %q %q", name, phone, interest, source, status, version)
	}
	if email == nil || *email != "maria@exemplo.com" {
		t.Errorf("email = %v", email)
	}
	if consentAt.Before(before.Add(-time.Second)) || consentAt.After(time.Now().Add(time.Second)) {
		t.Errorf("consent_at = %v", consentAt)
	}
	// LGPD: o IP nunca é gravado, só o HMAC.
	if len(ipHash) != 32 || string(ipHash) == "203.0.113.9" {
		t.Errorf("ip_hash = %x", ipHash)
	}
	if e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'contact.notify' AND state = 'available'`) != 1 {
		t.Error("a tarefa de aviso não foi enfileirada")
	}
}

func TestService_sameIPSameHashDifferentIPDifferentHash(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})

	hash := func(ip string) string {
		c, err := e.service.Create(t.Context(), validInput(), ip)
		if err != nil {
			t.Fatal(err)
		}
		var h []byte
		if err := e.pool.QueryRow(t.Context(), `SELECT ip_hash FROM contact_messages WHERE id = $1`, c.ID).Scan(&h); err != nil {
			t.Fatal(err)
		}
		return string(h)
	}

	a1, a2, b := hash("203.0.113.9"), hash("203.0.113.9"), hash("203.0.113.10")
	if a1 != a2 || a1 == b {
		t.Error("o hash deveria ser determinístico por IP")
	}
}

func TestService_deliversEmailThroughTheQueue(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	e.startQueue(t)

	created, err := e.service.Create(t.Context(), validInput(), uniqueIP())
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(15 * time.Second)
	for len(e.mail.Sent()) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("o e-mail de aviso não foi enviado a tempo")
		}
		time.Sleep(50 * time.Millisecond)
	}

	sent := e.mail.Sent()
	if len(sent) != 1 || sent[0].To[0] != "contato@perolaatelie.com.br" {
		t.Fatalf("enviados = %+v", sent)
	}
	msg, err := e.store.Get(t.Context(), created.ID)
	if err != nil {
		t.Fatal(err)
	}
	// A marcação acontece logo depois do envio.
	for deadline := time.Now().Add(5 * time.Second); msg.NotifiedAt == nil && time.Now().Before(deadline); {
		time.Sleep(50 * time.Millisecond)
		msg, _ = e.store.Get(t.Context(), created.ID)
	}
	if msg.NotifiedAt == nil {
		t.Error("notified_at não foi preenchido")
	}
}

func TestService_retriesWhenSMTPFails(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	e.mail.Err = errors.New("smtp fora do ar")
	e.startQueue(t)

	created, err := e.service.Create(t.Context(), validInput(), uniqueIP())
	if err != nil {
		t.Fatal(err)
	}

	// A mensagem está salva mesmo com o SMTP fora; a tarefa fica para tentar de novo.
	deadline := time.Now().Add(15 * time.Second)
	for e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'contact.notify' AND state = 'retryable'`) == 0 {
		if time.Now().After(deadline) {
			t.Fatal("a tarefa deveria ficar como 'retryable'")
		}
		time.Sleep(50 * time.Millisecond)
	}
	if _, err := e.store.Get(t.Context(), created.ID); err != nil {
		t.Errorf("mensagem perdida: %v", err)
	}
}

type failingEnqueuer struct{}

func (failingEnqueuer) InsertTx(context.Context, pgx.Tx, river.JobArgs, *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	return nil, errors.New("fila indisponível")
}

func TestService_rollsBackWhenEnqueueFails(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{enqueuer: failingEnqueuer{}})

	if _, err := e.service.Create(t.Context(), validInput(), uniqueIP()); err == nil {
		t.Fatal("esperava erro")
	}
	// Gravar e enfileirar são uma coisa só: sem aviso, sem mensagem "órfã".
	if n := e.count(t, `SELECT count(*) FROM contact_messages`); n != 0 {
		t.Errorf("%d mensagens gravadas sem o aviso enfileirado", n)
	}
}

func TestService_validationErrorStoresNothing(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})

	in := validInput()
	in.Phone = "123"
	_, err := e.service.Create(t.Context(), in, uniqueIP())

	var verr *contact.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("err = %v", err)
	}
	if e.count(t, `SELECT count(*) FROM contact_messages`) != 0 || e.count(t, `SELECT count(*) FROM river_job WHERE kind = 'contact.notify'`) != 0 {
		t.Error("dados inválidos não podem gravar nada")
	}
}

func TestService_rateLimitPerIP(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	ip := uniqueIP()

	for i := 1; i <= 5; i++ {
		if _, err := e.service.Create(t.Context(), validInput(), ip); err != nil {
			t.Fatalf("mensagem %d: %v", i, err)
		}
	}

	_, err := e.service.Create(t.Context(), validInput(), ip)
	var limited *contact.RateLimitedError
	if !errors.As(err, &limited) {
		t.Fatalf("6ª mensagem: err = %v", err)
	}
	if limited.RetryAfter <= 0 || limited.RetryAfter > 10*time.Minute {
		t.Errorf("RetryAfter = %v", limited.RetryAfter)
	}
	if n := e.count(t, `SELECT count(*) FROM contact_messages`); n != 5 {
		t.Errorf("mensagens gravadas = %d", n)
	}

	// Outro IP não é afetado.
	if _, err := e.service.Create(t.Context(), validInput(), uniqueIP()); err != nil {
		t.Errorf("outro IP: %v", err)
	}
}

func TestService_invalidAttemptsCountTowardsTheLimit(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	ip := uniqueIP()

	bad := validInput()
	bad.Message = "x"
	for range 5 {
		_, err := e.service.Create(t.Context(), bad, ip)
		var verr *contact.ValidationError
		if !errors.As(err, &verr) {
			t.Fatalf("err = %v", err)
		}
	}

	_, err := e.service.Create(t.Context(), validInput(), ip)
	var limited *contact.RateLimitedError
	if !errors.As(err, &limited) {
		t.Errorf("tentativas inválidas deveriam esgotar o limite: %v", err)
	}
}

type brokenLimiter struct{}

func (brokenLimiter) Allow(context.Context, string, ...ratelimit.Rule) (ratelimit.Decision, error) {
	return ratelimit.Decision{}, errors.New("valkey fora do ar")
}

func TestService_failsOpenWithoutValkey(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{limiter: brokenLimiter{}})

	// Perder a mensagem de uma cliente é pior do que ficar sem limite por um tempo.
	if _, err := e.service.Create(t.Context(), validInput(), uniqueIP()); err != nil {
		t.Errorf("deveria aceitar sem o limitador: %v", err)
	}
}

func TestService_withoutIPStoresNullHash(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})

	c, err := e.service.Create(t.Context(), validInput(), "")
	if err != nil {
		t.Fatal(err)
	}
	var h []byte
	if err := e.pool.QueryRow(t.Context(), `SELECT ip_hash FROM contact_messages WHERE id = $1`, c.ID).Scan(&h); err != nil {
		t.Fatal(err)
	}
	if h != nil {
		t.Errorf("ip_hash = %x", h)
	}
}

func TestStore_getNotFound(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})

	if _, err := e.store.Get(t.Context(), uuid.New()); !errors.Is(err, contact.ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

// As restrições do banco são a última barreira: valem mesmo se a validação da API falhar.
func TestMigration_constraints(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})

	insert := func(extra string) error {
		_, err := e.pool.Exec(t.Context(), `
			INSERT INTO contact_messages (name, phone, interest, message, consent_at, consent_text_version`+columns(extra)+`)
			VALUES ('Maria', '93999990000', 'kit', 'mensagem de teste', now(), 'v1'`+values(extra)+`)`)
		return err
	}
	if err := insert(""); err != nil {
		t.Fatalf("linha válida recusada: %v", err)
	}

	invalid := map[string]string{
		"interesse fora da lista": `UPDATE contact_messages SET interest = 'jogos'`,
		"telefone com letras":     `UPDATE contact_messages SET phone = '9399999abcd'`,
		"status desconhecido":     `UPDATE contact_messages SET status = 'sumiu'`,
		"origem com maiúscula":    `UPDATE contact_messages SET source = 'Site'`,
		"hash de tamanho errado":  `UPDATE contact_messages SET ip_hash = '\x00'`,
		"mensagem curta":          `UPDATE contact_messages SET message = 'oi'`,
		"nome curto":              `UPDATE contact_messages SET name = 'M'`,
	}
	for name, stmt := range invalid {
		if _, err := e.pool.Exec(t.Context(), stmt); !database.IsCheckViolation(err) {
			t.Errorf("%s: esperava violação de CHECK, veio %v", name, err)
		}
	}

	// Anonimizada (Fase 8): os campos pessoais podem ser trocados por um texto neutro.
	_, err := e.pool.Exec(t.Context(), `
		UPDATE contact_messages
		   SET name = '-', phone = '-', message = '-', email = NULL, ip_hash = NULL, anonymized_at = now()`)
	if err != nil {
		t.Errorf("anonimização recusada: %v", err)
	}
}

func columns(extra string) string {
	if extra == "" {
		return ""
	}
	return ", " + extra
}

func values(extra string) string {
	if extra == "" {
		return ""
	}
	return ", NULL"
}

func TestMigration_updatedAtTrigger(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})

	c, err := e.service.Create(t.Context(), validInput(), uniqueIP())
	if err != nil {
		t.Fatal(err)
	}
	var created, updated time.Time
	read := func() {
		if err := e.pool.QueryRow(t.Context(), `SELECT created_at, updated_at FROM contact_messages WHERE id = $1`, c.ID).Scan(&created, &updated); err != nil {
			t.Fatal(err)
		}
	}
	read()
	first := updated

	time.Sleep(20 * time.Millisecond)
	if _, err := e.pool.Exec(t.Context(), `UPDATE contact_messages SET status = 'read' WHERE id = $1`, c.ID); err != nil {
		t.Fatal(err)
	}
	read()
	if !updated.After(first) {
		t.Errorf("updated_at não mudou: %v -> %v", first, updated)
	}
}
