package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"github.com/riverqueue/river"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/catalog"
	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
	"github.com/allyssonj/perola-atelie/apps/api/internal/dashboard"
	"github.com/allyssonj/perola-atelie/apps/api/internal/inventory"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/cache"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/crypto"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/jobs"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/mailer"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/ratelimit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/storage"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/testenv"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
	"github.com/allyssonj/perola-atelie/apps/api/internal/server"
	"github.com/allyssonj/perola-atelie/apps/api/internal/suppliers"
	"github.com/allyssonj/perola-atelie/apps/api/internal/system"
	"github.com/allyssonj/perola-atelie/apps/api/internal/users"
)

const (
	internalToken = "0123456789abcdef0123456789abcdef"
	adminURL      = "https://painel.exemplo.com.br"
	strongPass    = "ferrugem-azul-cavalo-77"
	otherPass     = "tempestade-roxa-jacare-42"
)

// clock é um relógio manual: os testes andam no tempo sem esperar.
type clock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

const (
	mediaURL        = "http://midia.test/media"
	revalidateToken = "token-de-revalidacao-do-teste-000"
)

// env é um ambiente completo: PostgreSQL e Valkey reais, fila River e um Mailer falso.
type env struct {
	t       *testing.T
	pool    *pgxpool.Pool
	q       *dbgen.Queries
	svc     *auth.Service
	handler http.Handler
	mail    *mailer.Recorder
	clock   *clock
	aead    *crypto.AEAD
	queue   *jobs.Client
	hasher  *crypto.Hasher
	files   *storage.Disk
	// site conta os avisos de revalidação recebidos pela "landing".
	site *atomic.Int32
}

func newEnv(t *testing.T) *env {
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

	key, _ := crypto.ParseKey("a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90")
	aead, err := crypto.NewAEAD(key)
	if err != nil {
		t.Fatal(err)
	}
	// Argon2 barato: o teste não precisa de 64 MiB por senha.
	hasher := crypto.NewHasher(crypto.Argon2Params{MemoryKiB: 64, Time: 1, Parallelism: 1}, 4)
	logger := slog.New(slog.DiscardHandler)
	rec := &mailer.Recorder{}
	q := dbgen.New(pool)

	workers := river.NewWorkers()
	river.AddWorker(workers, &auth.EmailWorker{Queries: q, Mailer: rec, AEAD: aead, AdminURL: adminURL})
	files, err := storage.NewDisk(t.TempDir(), mediaURL)
	if err != nil {
		t.Fatal(err)
	}
	site := &atomic.Int32{}
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer "+revalidateToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		site.Add(1)
	}))
	t.Cleanup(web.Close)
	prefix := "teste:" + uuid.NewString()
	river.AddWorker(workers, &catalog.RevalidateWorker{Cache: catalog.NewCache(valkey), URL: web.URL, Token: revalidateToken})
	river.AddWorker(workers, &catalog.DeleteObjectWorker{Storage: files})
	queue, err := jobs.New(pool, workers, logger, jobs.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if err := queue.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = queue.Stop(ctx)
	})

	clk := &clock{t: time.Date(2026, 12, 10, 12, 0, 0, 7, time.UTC)}
	svc := auth.NewService(auth.Options{
		Pool:        pool,
		Hasher:      hasher,
		AEAD:        aead,
		Limiter:     ratelimit.New(valkey, prefix+":rl"),
		Challenges:  auth.NewValkeyChallenges(valkey, prefix+":auth"),
		Jobs:        queue,
		Logger:      logger,
		IdleTTL:     8 * time.Hour,
		AbsoluteTTL: 7 * 24 * time.Hour,
		TOTPIssuer:  "Pérola Ateliê",
		Now:         clk.Now,
	})

	spec, err := apigen.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	rules, err := auth.RulesFromSpec(spec)
	if err != nil {
		t.Fatal(err)
	}
	permissions, err := rbac.Catalog(spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := rbac.Sync(t.Context(), pool, permissions); err != nil {
		t.Fatal(err)
	}
	catalogService := catalog.NewService(catalog.Options{
		Pool: pool, Storage: files, Cache: valkey, Jobs: queue, Logger: logger,
	})
	handler, err := server.NewHandler(server.HandlerOptions{
		Logger:        logger,
		InternalToken: internalToken,
		API: server.NewAPI(server.Modules{
			System:       system.New(system.Options{Environment: "test", Version: "t", Database: pinger{}, Cache: pinger{}, Clock: q, Logger: logger}),
			Auth:         auth.NewHandler(svc, logger),
			Contact:      contact.NewHandler(nil, logger),
			ContactAdmin: contact.NewAdminHandler(pool, time.UTC),
			RBAC:         rbac.NewHandler(pool),
			Users:        users.NewHandler(pool, svc),
			Audit:        audit.NewHandler(pool, time.UTC),
			Suppliers:    suppliers.NewHandler(pool),
			Catalog:      catalog.NewHandler(catalogService),
			Inventory:    inventory.NewHandler(inventory.NewService(pool, catalogService, time.UTC)),
			Dashboard:    dashboard.NewHandler(pool, valkey, prefix+":dashboard", time.UTC, logger),
		}),
		Middlewares: []apigen.MiddlewareFunc{auth.Middleware(svc, rules)},
	})
	if err != nil {
		t.Fatal(err)
	}

	return &env{t: t, pool: pool, q: q, svc: svc, handler: handler, mail: rec, clock: clk, aead: aead, queue: queue, hasher: hasher, files: files, site: site}
}

type pinger struct{}

func (pinger) Ping(context.Context) error { return nil }

// --------------------------------------------------------------- HTTP

type response struct {
	Status int
	Header http.Header
	Body   []byte
}

func (r response) JSON() map[string]any {
	var m map[string]any
	if err := json.Unmarshal(r.Body, &m); err != nil {
		panic(fmt.Sprintf("corpo não é JSON: %s", r.Body))
	}
	return m
}

func (r response) String(path ...string) string {
	var cur any = r.JSON()
	for _, p := range path {
		cur = cur.(map[string]any)[p]
	}
	s, _ := cur.(string)
	return s
}

// client simula um servidor do Next chamando a API em nome de um visitante.
type client struct {
	e     *env
	ip    string
	token string // sessão
}

func (e *env) client() *client {
	return &client{e: e, ip: fmt.Sprintf("203.0.%d.%d", uuid.New()[0], uuid.New()[1])}
}

func (c *client) as(token string) *client {
	cp := *c
	cp.token = token
	return &cp
}

func (c *client) do(method, path string, body any) response {
	c.e.t.Helper()

	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			c.e.t.Fatal(err)
		}
		reader = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Internal-Token", internalToken)
	req.Header.Set("X-Forwarded-For", c.ip)
	req.Header.Set("X-Client-User-Agent", "Teste/1.0 (Linux)")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	rec := httptest.NewRecorder()
	c.e.handler.ServeHTTP(rec, req)
	return response{Status: rec.Code, Header: rec.Header(), Body: rec.Body.Bytes()}
}

// --------------------------------------------------------------- dados

// createUser cria um usuário ativo direto no banco, como super admin ou com a role `admin`.
func (e *env) createUser(email, password string, superAdmin bool) dbgen.User {
	e.t.Helper()

	hash, err := e.hasher.Hash(e.t.Context(), password)
	if err != nil {
		e.t.Fatal(err)
	}
	u, err := e.q.CreateUser(e.t.Context(), dbgen.CreateUserParams{Name: "Maria Silva", Email: email, Status: auth.StatusPending})
	if err != nil {
		e.t.Fatal(err)
	}
	slug := rbac.Admin
	if superAdmin {
		slug = rbac.SuperAdmin
	}
	e.assignRole(u.ID, slug)
	if err := e.q.SetUserPassword(e.t.Context(), dbgen.SetUserPasswordParams{ID: u.ID, PasswordHash: &hash}); err != nil {
		e.t.Fatal(err)
	}
	u, err = e.q.GetUserByID(e.t.Context(), u.ID)
	if err != nil {
		e.t.Fatal(err)
	}
	return u
}

// assignRole dá a role (pelo slug) ao usuário.
func (e *env) assignRole(userID uuid.UUID, slug string) {
	e.t.Helper()
	roleID, err := e.q.LockRoleBySlug(e.t.Context(), slug)
	if err != nil {
		e.t.Fatal(err)
	}
	if err := e.q.InsertUserRoles(e.t.Context(), dbgen.InsertUserRolesParams{UserID: userID, RoleIds: []uuid.UUID{roleID}}); err != nil {
		e.t.Fatal(err)
	}
}

// login entra com e-mail e senha e devolve o resultado bruto.
func (c *client) login(email, password string) response {
	c.e.t.Helper()
	return c.do(http.MethodPost, "/v1/auth/login", map[string]string{"email": email, "password": password})
}

// session faz o login completo de um usuário sem 2FA e devolve o token.
func (c *client) session(email, password string) string {
	c.e.t.Helper()
	res := c.login(email, password)
	if res.Status != http.StatusOK || res.String("status") != "authenticated" {
		c.e.t.Fatalf("login: %d %s", res.Status, res.Body)
	}
	return res.String("session", "token")
}

// ----------------------------------------------------------------- e-mails

var linkRE = regexp.MustCompile(`https://painel\.exemplo\.com\.br/[a-z-]+\?token=([A-Za-z0-9_%-]+)`)

// waitMail espera chegar o n-ésimo e-mail (contando desde 1) e o devolve.
func (e *env) waitMail(n int) mailer.Message {
	e.t.Helper()

	deadline := time.Now().Add(15 * time.Second)
	for {
		if sent := e.mail.Sent(); len(sent) >= n {
			return sent[n-1]
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("o e-mail %d não chegou (enviados: %d)", n, len(e.mail.Sent()))
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// tokenFrom extrai o token do link do e-mail.
func tokenFrom(e *testing.T, msg mailer.Message) string {
	e.Helper()
	m := linkRE.FindStringSubmatch(msg.Text)
	if m == nil {
		e.Fatalf("sem link no e-mail:\n%s", msg.Text)
	}
	return m[1]
}

// ------------------------------------------------------------------ TOTP

// code calcula o código TOTP do segredo na hora do relógio de teste.
func (e *env) code(secret string) string {
	e.t.Helper()
	code, err := totp.GenerateCodeCustom(secret, e.clock.Now(), totp.ValidateOpts{Period: 30, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	if err != nil {
		e.t.Fatal(err)
	}
	return code
}

// enable2FA liga o 2FA do usuário da sessão e devolve o segredo e os códigos de recuperação.
func (c *client) enable2FA(token string) (string, []string) {
	c.e.t.Helper()
	as := c.as(token)

	setup := as.do(http.MethodPost, "/v1/auth/me/2fa/setup", nil)
	if setup.Status != http.StatusOK {
		c.e.t.Fatalf("setup: %d %s", setup.Status, setup.Body)
	}
	secret := setup.String("secret")

	confirm := as.do(http.MethodPost, "/v1/auth/me/2fa/confirm", map[string]string{"code": c.e.code(secret)})
	if confirm.Status != http.StatusOK {
		c.e.t.Fatalf("confirm: %d %s", confirm.Status, confirm.Body)
	}
	var codes []string
	for _, v := range confirm.JSON()["recoveryCodes"].([]any) {
		codes = append(codes, v.(string))
	}
	return secret, codes
}
