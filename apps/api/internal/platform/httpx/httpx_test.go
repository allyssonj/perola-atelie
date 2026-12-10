package httpx_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
)

const secret = "0123456789abcdef0123456789abcdef"

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"ip":      httpx.ClientIP(r.Context()),
			"trusted": httpx.IsTrusted(r.Context()),
			"id":      httpx.RequestID(r.Context()),
		})
	})
}

func serve(t *testing.T, h http.Handler, mutate func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(http.MethodGet, "/v1/status", nil)
	req.RemoteAddr = "10.0.0.7:51234"
	if mutate != nil {
		mutate(req)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()

	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("corpo não é JSON: %v\n%s", err, rec.Body.String())
	}
	return out
}

func TestWriteProblem(t *testing.T) {
	t.Parallel()

	h := httpx.Chain(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := httpx.NewProblem(http.StatusUnprocessableEntity, "")
			p.Errors = []httpx.FieldError{{Field: "document", Code: "invalid_cnpj", Message: "CNPJ inválido."}}
			httpx.WriteProblem(w, r, p)
		}),
		httpx.TrustedProxy(secret),
		httpx.RequestIDMiddleware,
	)

	rec := serve(t, h, nil)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/problem+json" {
		t.Errorf("Content-Type = %q", got)
	}
	body := decode(t, rec)
	if body["type"] != "https://perolaatelie.com.br/erros/validacao" {
		t.Errorf("type = %v", body["type"])
	}
	if body["title"] != "Dados inválidos" || body["status"] != float64(422) {
		t.Errorf("title/status = %v / %v", body["title"], body["status"])
	}
	if body["requestId"] != rec.Header().Get("X-Request-ID") || body["requestId"] == "" {
		t.Errorf("requestId = %v, cabeçalho = %q", body["requestId"], rec.Header().Get("X-Request-ID"))
	}
	if errs, _ := body["errors"].([]any); len(errs) != 1 {
		t.Errorf("errors = %v", body["errors"])
	}
}

func TestNewProblem_statusTypes(t *testing.T) {
	t.Parallel()

	tests := map[int]string{
		http.StatusBadRequest:          "requisicao-invalida",
		http.StatusUnauthorized:        "nao-autenticado",
		http.StatusForbidden:           "sem-permissao",
		http.StatusNotFound:            "nao-encontrado",
		http.StatusConflict:            "conflito",
		http.StatusUnprocessableEntity: "validacao",
		http.StatusTooManyRequests:     "muitas-requisicoes",
		http.StatusServiceUnavailable:  "indisponivel",
		http.StatusInternalServerError: "erro-interno",
		http.StatusBadGateway:          "erro-interno",
	}
	for status, kind := range tests {
		if got := httpx.NewProblem(status, "").Type; got != httpx.ProblemTypeBase+kind {
			t.Errorf("status %d: type = %q", status, got)
		}
	}
}

func TestRequestID(t *testing.T) {
	t.Parallel()

	chain := httpx.Chain(okHandler(), httpx.TrustedProxy(secret), httpx.RequestIDMiddleware)

	t.Run("gera UUID v7 quando não veio", func(t *testing.T) {
		t.Parallel()

		id := decode(t, serve(t, chain, nil))["id"].(string)
		if len(id) != 36 || id[14] != '7' {
			t.Errorf("id = %q, esperava UUID v7", id)
		}
	})

	t.Run("aproveita o id de chamador confiável", func(t *testing.T) {
		t.Parallel()

		rec := serve(t, chain, func(r *http.Request) {
			r.Header.Set("X-Internal-Token", secret)
			r.Header.Set("X-Request-ID", "web-123_abc")
		})
		if got := decode(t, rec)["id"]; got != "web-123_abc" {
			t.Errorf("id = %v", got)
		}
		if rec.Header().Get("X-Request-ID") != "web-123_abc" {
			t.Errorf("cabeçalho = %q", rec.Header().Get("X-Request-ID"))
		}
	})

	t.Run("ignora o id de chamador sem token", func(t *testing.T) {
		t.Parallel()

		rec := serve(t, chain, func(r *http.Request) { r.Header.Set("X-Request-ID", "forjado") })
		if got := decode(t, rec)["id"]; got == "forjado" {
			t.Error("aceitou X-Request-ID de chamador não confiável")
		}
	})

	t.Run("descarta id malformado", func(t *testing.T) {
		t.Parallel()

		for _, bad := range []string{"com espaço", "aspas\"", strings.Repeat("a", 65), "quebra\nlinha"} {
			rec := serve(t, chain, func(r *http.Request) {
				r.Header.Set("X-Internal-Token", secret)
				r.Header["X-Request-Id"] = []string{bad}
			})
			if got := decode(t, rec)["id"]; got == bad {
				t.Errorf("aceitou id malformado %q", bad)
			}
		}
	})
}

func TestTrustedProxy(t *testing.T) {
	t.Parallel()

	chain := httpx.Chain(okHandler(), httpx.TrustedProxy(secret))

	tests := []struct {
		name        string
		headers     map[string][]string
		wantIP      string
		wantTrusted bool
	}{
		{"sem token usa o endereço da conexão", nil, "10.0.0.7", false},
		{
			"sem token ignora X-Forwarded-For",
			map[string][]string{"X-Forwarded-For": {"203.0.113.9"}},
			"10.0.0.7", false,
		},
		{
			"token errado ignora X-Forwarded-For",
			map[string][]string{"X-Internal-Token": {"errado"}, "X-Forwarded-For": {"203.0.113.9"}},
			"10.0.0.7", false,
		},
		{
			"token certo usa X-Forwarded-For",
			map[string][]string{"X-Internal-Token": {secret}, "X-Forwarded-For": {"203.0.113.9"}},
			"203.0.113.9", true,
		},
		{
			"usa a última entrada da lista",
			map[string][]string{"X-Internal-Token": {secret}, "X-Forwarded-For": {"1.1.1.1, 203.0.113.9"}},
			"203.0.113.9", true,
		},
		{
			"usa a última entre cabeçalhos repetidos",
			map[string][]string{"X-Internal-Token": {secret}, "X-Forwarded-For": {"1.1.1.1", "203.0.113.9"}},
			"203.0.113.9", true,
		},
		{
			"aceita IPv6",
			map[string][]string{"X-Internal-Token": {secret}, "X-Forwarded-For": {"2001:db8::1"}},
			"2001:db8::1", true,
		},
		{
			"ignora lixo e fica com o endereço da conexão",
			map[string][]string{"X-Internal-Token": {secret}, "X-Forwarded-For": {"não-é-ip"}},
			"10.0.0.7", true,
		},
		{
			"pula entradas inválidas no fim",
			map[string][]string{"X-Internal-Token": {secret}, "X-Forwarded-For": {"203.0.113.9, lixo"}},
			"203.0.113.9", true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			body := decode(t, serve(t, chain, func(r *http.Request) {
				for k, vs := range tt.headers {
					for _, v := range vs {
						r.Header.Add(k, v)
					}
				}
			}))
			if body["ip"] != tt.wantIP {
				t.Errorf("ip = %v, esperado %s", body["ip"], tt.wantIP)
			}
			if body["trusted"] != tt.wantTrusted {
				t.Errorf("trusted = %v, esperado %v", body["trusted"], tt.wantTrusted)
			}
		})
	}
}

func TestRequireInternalToken(t *testing.T) {
	t.Parallel()

	chain := httpx.Chain(okHandler(),
		httpx.TrustedProxy(secret),
		httpx.RequestIDMiddleware,
		httpx.RequireInternalToken(map[string]struct{}{"/healthz": {}}),
	)

	rec := serve(t, chain, nil)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem token: status = %d", rec.Code)
	}

	public := httptest.NewRecorder()
	chain.ServeHTTP(public, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if public.Code != http.StatusOK {
		t.Fatalf("rota pública sem token: status = %d", public.Code)
	}
	if rec.Header().Get("Content-Type") != "application/problem+json" {
		t.Errorf("Content-Type = %q", rec.Header().Get("Content-Type"))
	}

	rec = serve(t, chain, func(r *http.Request) { r.Header.Set("X-Internal-Token", secret) })
	if rec.Code != http.StatusOK {
		t.Fatalf("com token: status = %d", rec.Code)
	}
}

func TestRecover(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	chain := httpx.Chain(
		http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }),
		httpx.TrustedProxy(secret),
		httpx.RequestIDMiddleware,
		httpx.Recover(logger),
	)

	rec := serve(t, chain, nil)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", rec.Code)
	}
	body := decode(t, rec)
	if body["type"] != "https://perolaatelie.com.br/erros/erro-interno" {
		t.Errorf("type = %v", body["type"])
	}
	if strings.Contains(rec.Body.String(), "boom") {
		t.Error("a mensagem do pânico vazou na resposta")
	}
	if !strings.Contains(logs.String(), "boom") || !strings.Contains(logs.String(), body["requestId"].(string)) {
		t.Errorf("log sem o pânico ou o request_id: %s", logs.String())
	}
}

func TestAccessLog(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))
	chain := httpx.Chain(
		http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusTeapot)
			_, _ = w.Write([]byte("chá"))
		}),
		httpx.TrustedProxy(secret),
		httpx.RequestIDMiddleware,
		httpx.AccessLog(logger),
	)

	serve(t, chain, func(r *http.Request) {
		r.Header.Set("X-Internal-Token", secret)
		r.Header.Set("X-Forwarded-For", "203.0.113.9")
	})

	var line map[string]any
	if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
		t.Fatalf("log inválido: %v\n%s", err, logs.String())
	}
	if line["status"] != float64(http.StatusTeapot) || line["client_ip"] != "203.0.113.9" ||
		line["method"] != "GET" || line["path"] != "/v1/status" || line["request_id"] == "" {
		t.Errorf("linha de log inesperada: %v", line)
	}
	if strings.Contains(logs.String(), secret) {
		t.Error("o segredo apareceu no log")
	}
}

func TestAccessLog_probesAreDebug(t *testing.T) {
	t.Parallel()

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelInfo}))
	chain := httpx.Chain(okHandler(), httpx.TrustedProxy(secret), httpx.RequestIDMiddleware, httpx.AccessLog(logger))

	req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	chain.ServeHTTP(httptest.NewRecorder(), req)

	if logs.Len() != 0 {
		t.Errorf("sonda registrada em nível info: %s", logs.String())
	}
}
