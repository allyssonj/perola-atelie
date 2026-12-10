package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/server"
	"github.com/allyssonj/perola-atelie/apps/api/internal/system"
)

const token = "0123456789abcdef0123456789abcdef"

type okPinger struct{}

func (okPinger) Ping(context.Context) error { return nil }

type clock struct{ err error }

func (c clock) ServerTime(context.Context) (time.Time, error) {
	return time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC), c.err
}

func newHandler(t *testing.T, api apigen.StrictServerInterface) http.Handler {
	t.Helper()

	h, err := server.NewHandler(server.HandlerOptions{
		Logger:        slog.New(slog.DiscardHandler),
		InternalToken: token,
		API:           api,
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

type noopCreator struct{}

func (noopCreator) Create(context.Context, contact.Input, string) (contact.Created, error) {
	return contact.Created{ID: uuid.New(), CreatedAt: time.Now()}, nil
}

func realAPI(c clock) apigen.StrictServerInterface {
	logger := slog.New(slog.DiscardHandler)
	return server.NewAPI(server.Modules{
		System: system.New(system.Options{
			Environment: "test",
			Version:     "1.2.3",
			Database:    okPinger{},
			Cache:       okPinger{},
			Clock:       c,
			Logger:      logger,
		}),
		Contact: contact.NewHandler(noopCreator{}, logger),
	})
}

func do(h http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.RemoteAddr = "10.0.0.7:4000"
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestProbesArePublic(t *testing.T) {
	t.Parallel()

	h := newHandler(t, realAPI(clock{}))

	for _, path := range []string{"/healthz", "/readyz"} {
		rec := do(h, http.MethodGet, path, nil)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d", path, rec.Code)
		}
		if rec.Header().Get("X-Request-ID") == "" {
			t.Errorf("%s: sem X-Request-ID", path)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: sem nosniff", path)
		}
	}
}

func TestStatus_requiresInternalToken(t *testing.T) {
	t.Parallel()

	h := newHandler(t, realAPI(clock{}))

	rec := do(h, http.MethodGet, "/v1/status", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token: status = %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q", got)
	}

	rec = do(h, http.MethodGet, "/v1/status", map[string]string{"X-Internal-Token": "errado"})
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("token errado: status = %d", rec.Code)
	}

	rec = do(h, http.MethodGet, "/v1/status", map[string]string{"X-Internal-Token": token})
	if rec.Code != http.StatusOK {
		t.Fatalf("token certo: status = %d (%s)", rec.Code, rec.Body)
	}
	var body apigen.Status
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Version != "1.2.3" || body.Environment != "test" || body.ServerTime.IsZero() {
		t.Errorf("corpo = %+v", body)
	}
}

// Todas as operações do OpenAPI precisam exigir o token, salvo as que o contrato
// declara públicas e que estão na lista abaixo. Rota nova sem `security: []`
// nasce protegida; este teste pega o caso de alguém tornar uma rota pública sem querer.
func TestEveryOperationRequiresTokenUnlessAllowlisted(t *testing.T) {
	t.Parallel()

	allowedPublic := map[string]bool{"/healthz": true, "/readyz": true}

	spec, err := apigen.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	h := newHandler(t, realAPI(clock{}))

	count := 0
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			count++
			declaredPublic := op.Security != nil && len(*op.Security) == 0
			if declaredPublic != allowedPublic[path] {
				t.Errorf("%s %s: público no contrato = %v, na lista = %v", method, path, declaredPublic, allowedPublic[path])
			}

			rec := do(h, method, path, nil)
			if allowedPublic[path] {
				if rec.Code == http.StatusUnauthorized {
					t.Errorf("%s %s deveria ser público", method, path)
				}
				continue
			}
			if rec.Code != http.StatusUnauthorized {
				t.Errorf("%s %s sem token: status = %d, esperado 401", method, path, rec.Code)
			}
		}
	}
	if count == 0 {
		t.Fatal("nenhuma operação encontrada no OpenAPI")
	}
}

func TestUnknownRouteIs404ProblemJSON(t *testing.T) {
	t.Parallel()

	h := newHandler(t, realAPI(clock{}))

	rec := do(h, http.MethodGet, "/nao-existe", map[string]string{"X-Internal-Token": token})
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q", got)
	}

	// Quem não tem credencial não descobre o que existe: recebe 401 também.
	rec = do(h, http.MethodGet, "/nao-existe", nil)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("sem token: status = %d", rec.Code)
	}
}

func TestInternalErrorsDoNotLeak(t *testing.T) {
	t.Parallel()

	h := newHandler(t, realAPI(clock{err: errors.New("senha do banco: hunter2")}))

	rec := do(h, http.MethodGet, "/v1/status", map[string]string{"X-Internal-Token": token})
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "hunter2") {
		t.Errorf("detalhe interno vazou: %s", rec.Body)
	}

	var p apigen.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatal(err)
	}
	if p.Status != 500 || p.RequestId == nil || *p.RequestId == "" {
		t.Errorf("problem = %+v", p)
	}
}

func TestProblemMatchesContract(t *testing.T) {
	t.Parallel()

	// O erro escrito por httpx precisa caber no schema `Problem` do OpenAPI.
	rec := httptest.NewRecorder()
	p := httpx.NewProblem(http.StatusUnprocessableEntity, "detalhe")
	p.Errors = []httpx.FieldError{{Field: "email", Code: "invalid", Message: "E-mail inválido."}}
	httpx.WriteProblem(rec, httptest.NewRequest(http.MethodGet, "/", nil), p)

	dec := json.NewDecoder(rec.Body)
	dec.DisallowUnknownFields()
	var got apigen.Problem
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("problem fora do contrato: %v", err)
	}
	if got.Status != 422 || got.Errors == nil || len(*got.Errors) != 1 {
		t.Errorf("problem = %+v", got)
	}
}

func TestPublicPaths(t *testing.T) {
	t.Parallel()

	paths, err := server.PublicPaths()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := paths["/healthz"]; !ok {
		t.Error("/healthz deveria ser público")
	}
	if _, ok := paths["/v1/status"]; ok {
		t.Error("/v1/status não deveria ser público")
	}
}
