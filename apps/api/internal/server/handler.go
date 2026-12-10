// Package server monta o roteador HTTP e cuida do ciclo de vida do servidor.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/system"
)

// MaxBodyBytes é o limite padrão do corpo de uma requisição JSON.
const MaxBodyBytes = 1 << 20

// API junta os módulos que implementam as operações do OpenAPI. Cada módulo novo
// entra aqui como campo embutido; o compilador garante que nenhuma operação do
// contrato fique sem implementação.
type API struct {
	*system.Handler
	// authAPI traz as operações de /v1/auth/... (login, sessão, senha, 2FA).
	// O alias existe porque dois campos embutidos chamados Handler colidiriam.
	*authAPI
	Contacts *contact.Handler
}

type authAPI = auth.Handler

// NewAPI junta os módulos. Qualquer um pode ser nil em testes que não chegam a chamá-lo.
func NewAPI(sys *system.Handler, authHandler *auth.Handler, contacts *contact.Handler) API {
	return API{Handler: sys, authAPI: authHandler, Contacts: contacts}
}

// CreateContactMessage delega ao módulo de contato.
func (a API) CreateContactMessage(ctx context.Context, req apigen.CreateContactMessageRequestObject) (apigen.CreateContactMessageResponseObject, error) {
	return a.Contacts.CreateContactMessage(ctx, req)
}

var _ apigen.StrictServerInterface = API{}

// HandlerOptions reúne o que o roteador precisa.
type HandlerOptions struct {
	Logger        *slog.Logger
	InternalToken string
	API           apigen.StrictServerInterface
	// Middlewares rodam por operação, dentro do roteador (r.Pattern já está definido).
	// É onde entra a autenticação por sessão.
	Middlewares []apigen.MiddlewareFunc
}

// NewHandler monta o roteador. Ordem dos middlewares, de fora para dentro:
// pânico → IP/credencial → request_id → log → cabeçalhos → limite de corpo →
// exigência do token → rota.
func NewHandler(opts HandlerOptions) (http.Handler, error) {
	publicPaths, err := PublicPaths()
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	apigen.HandlerWithOptions(
		apigen.NewStrictHandlerWithOptions(opts.API, nil, apigen.StrictHTTPServerOptions{
			RequestErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				httpx.Fail(w, r, http.StatusBadRequest, requestErrorDetail(err))
			},
			ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				opts.Logger.ErrorContext(r.Context(), "erro ao tratar a requisição",
					"request_id", httpx.RequestID(r.Context()),
					"method", r.Method,
					"path", r.URL.Path,
					"error", err,
				)
				httpx.Fail(w, r, http.StatusInternalServerError, "")
			},
		}),
		apigen.StdHTTPServerOptions{
			BaseRouter:  mux,
			Middlewares: opts.Middlewares,
			ErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
				httpx.Fail(w, r, http.StatusBadRequest, requestErrorDetail(err))
			},
		},
	)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		httpx.Fail(w, r, http.StatusNotFound, "")
	})

	return httpx.Chain(mux,
		httpx.Recover(opts.Logger),
		httpx.TrustedProxy(opts.InternalToken),
		httpx.RequestIDMiddleware,
		httpx.AccessLog(opts.Logger),
		httpx.SecureHeaders,
		httpx.MaxBody(MaxBodyBytes),
		httpx.RequireInternalToken(publicPaths),
	), nil
}

// PublicPaths lista os caminhos que o OpenAPI declara sem credencial
// (`security: []`). Todo o resto exige o X-Internal-Token.
func PublicPaths() (map[string]struct{}, error) {
	spec, err := apigen.GetSpec()
	if err != nil {
		return nil, err
	}

	public := map[string]struct{}{}
	for path, item := range spec.Paths.Map() {
		for _, op := range item.Operations() {
			if op.Security != nil && len(*op.Security) == 0 {
				public[path] = struct{}{}
			}
		}
	}
	if len(public) == 0 {
		return nil, errors.New("server: o OpenAPI não declara nenhuma rota pública (healthz/readyz)")
	}
	return public, nil
}

// requestErrorDetail evita devolver detalhes internos do decodificador.
func requestErrorDetail(error) string { return "Requisição malformada." }
