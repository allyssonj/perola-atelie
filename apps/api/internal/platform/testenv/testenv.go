// Package testenv sobe PostgreSQL e Valkey reais (testcontainers-go) para os
// testes de integração. Os contêineres são compartilhados pelo binário de testes;
// cada teste recebe um banco novo, clonado de um modelo já migrado.
//
// Com `go test -short` os testes que usam este pacote são pulados.
package testenv

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io/fs"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/allyssonj/perola-atelie/apps/api/db"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
)

// Imagens iguais às do compose.yaml.
const (
	PostgresImage = "postgres:19-alpine"
	ValkeyImage   = "valkey/valkey:9-alpine"
	MailpitImage  = "axllent/mailpit:latest"

	templateDB = "perola_template"
)

var (
	pgOnce sync.Once
	pgErr  error
	pgBase *url.URL // aponta para o banco de manutenção "postgres"

	vkOnce sync.Once
	vkErr  error
	vkURL  string

	mpOnce sync.Once
	mpErr  error
	mpInfo MailpitInfo
)

// MailpitInfo diz onde falar com o Mailpit de teste.
type MailpitInfo struct {
	Host     string // host do SMTP e da API HTTP
	SMTPPort int
	// APIURL é a base da API HTTP (ex.: http://127.0.0.1:49153).
	APIURL string
}

// Postgres devolve a URL de um banco novo, com todas as migrações aplicadas.
// O banco é removido no fim do teste.
func Postgres(t testing.TB) string {
	t.Helper()
	skipIfShort(t)

	pgOnce.Do(func() { pgBase, pgErr = startPostgres(context.Background()) })
	if pgErr != nil {
		t.Fatalf("testenv: subir PostgreSQL: %v", pgErr)
	}

	name := "t_" + randomHex(6)
	ctx := t.Context()
	admin := connect(t, withDB(pgBase, "postgres"))
	if _, err := admin.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s TEMPLATE %s", name, templateDB)); err != nil {
		t.Fatalf("testenv: criar banco de teste: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_, _ = admin.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE)", name))
	})

	return withDB(pgBase, name)
}

// Valkey devolve a URL de um servidor Valkey compartilhado pelo binário de testes.
// Ele NÃO é limpo entre os testes: use chaves únicas (ex.: com um UUID) ou limpe o
// que precisar.
func Valkey(t testing.TB) string {
	t.Helper()
	skipIfShort(t)

	vkOnce.Do(func() { vkURL, vkErr = startValkey(context.Background()) })
	if vkErr != nil {
		t.Fatalf("testenv: subir Valkey: %v", vkErr)
	}
	return vkURL
}

// Mailpit devolve um servidor SMTP de teste com API HTTP (GET /api/v1/messages).
// A caixa é esvaziada na entrada; os testes que o usam não devem rodar em paralelo entre si.
func Mailpit(t testing.TB) MailpitInfo {
	t.Helper()
	skipIfShort(t)

	mpOnce.Do(func() { mpInfo, mpErr = startMailpit(context.Background()) })
	if mpErr != nil {
		t.Fatalf("testenv: subir Mailpit: %v", mpErr)
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodDelete, mpInfo.APIURL+"/api/v1/messages", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("testenv: limpar caixa do Mailpit: %v", err)
	}
	_ = resp.Body.Close()
	return mpInfo
}

func skipIfShort(t testing.TB) {
	t.Helper()
	if testing.Short() {
		t.Skip("teste de integração: pulado com -short")
	}
}

func startPostgres(ctx context.Context) (*url.URL, error) {
	ctr, err := tcpostgres.Run(ctx, PostgresImage,
		tcpostgres.WithDatabase("postgres"),
		tcpostgres.WithUsername("perola"),
		tcpostgres.WithPassword("perola"),
		tcpostgres.BasicWaitStrategies(),
	)
	if err != nil {
		return nil, err
	}

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		return nil, err
	}
	base, err := url.Parse(dsn)
	if err != nil {
		return nil, err
	}

	// Banco modelo: migrado uma vez, clonado por teste (CREATE DATABASE ... TEMPLATE).
	admin, err := pgxpool.New(ctx, withDB(base, "postgres"))
	if err != nil {
		return nil, err
	}
	defer admin.Close()
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+templateDB); err != nil {
		return nil, err
	}

	migrations, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		return nil, err
	}
	m, err := database.NewMigrator(withDB(base, templateDB), migrations)
	if err != nil {
		return nil, err
	}
	defer func() { _ = m.Close() }()
	if _, err := m.Up(ctx); err != nil {
		return nil, err
	}
	return base, nil
}

func startValkey(ctx context.Context) (string, error) {
	ctr, err := testcontainers.Run(ctx, ValkeyImage,
		testcontainers.WithExposedPorts("6379/tcp"),
		testcontainers.WithWaitStrategy(wait.ForLog("Ready to accept connections").WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		return "", err
	}
	host, err := ctr.Host(ctx)
	if err != nil {
		return "", err
	}
	port, err := ctr.MappedPort(ctx, "6379/tcp")
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("valkey://%s:%s", host, port.Port()), nil
}

func startMailpit(ctx context.Context) (MailpitInfo, error) {
	ctr, err := testcontainers.Run(ctx, MailpitImage,
		testcontainers.WithExposedPorts("1025/tcp", "8025/tcp"),
		testcontainers.WithWaitStrategy(wait.ForHTTP("/readyz").WithPort("8025/tcp").WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		return MailpitInfo{}, err
	}
	host, err := ctr.Host(ctx)
	if err != nil {
		return MailpitInfo{}, err
	}
	smtp, err := ctr.MappedPort(ctx, "1025/tcp")
	if err != nil {
		return MailpitInfo{}, err
	}
	smtpPort, err := strconv.Atoi(smtp.Port())
	if err != nil {
		return MailpitInfo{}, err
	}
	api, err := ctr.MappedPort(ctx, "8025/tcp")
	if err != nil {
		return MailpitInfo{}, err
	}
	return MailpitInfo{Host: host, SMTPPort: smtpPort, APIURL: fmt.Sprintf("http://%s:%s", host, api.Port())}, nil
}

func connect(t testing.TB, dsn string) *pgxpool.Pool {
	t.Helper()

	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatalf("testenv: conectar: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func withDB(base *url.URL, name string) string {
	u := *base
	u.Path = "/" + name
	return u.String()
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
