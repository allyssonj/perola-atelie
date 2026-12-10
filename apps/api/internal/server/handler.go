// Package server monta o roteador HTTP e cuida do ciclo de vida do servidor.
package server

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/catalog"
	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
	"github.com/allyssonj/perola-atelie/apps/api/internal/dashboard"
	"github.com/allyssonj/perola-atelie/apps/api/internal/inventory"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/images"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
	"github.com/allyssonj/perola-atelie/apps/api/internal/suppliers"
	"github.com/allyssonj/perola-atelie/apps/api/internal/system"
	"github.com/allyssonj/perola-atelie/apps/api/internal/users"
)

// MaxBodyBytes é o limite padrão do corpo de uma requisição JSON.
const MaxBodyBytes = 1 << 20

// maxUploadBytes cobre a foto e a moldura do multipart. Só a rota de envio usa.
const maxUploadBytes = images.MaxBytes + MaxBodyBytes

func bodyLimit(r *http.Request) int64 {
	if r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/v1/admin/products/") && strings.HasSuffix(r.URL.Path, "/images") {
		return maxUploadBytes
	}
	return MaxBodyBytes
}

// API junta os módulos que implementam as operações do OpenAPI. Cada módulo novo
// entra aqui como campo embutido; o compilador garante que nenhuma operação do
// contrato fique sem implementação. Os aliases existem porque vários campos
// embutidos chamados Handler colidiriam.
type API struct {
	*system.Handler
	*authAPI
	*contactAPI
	*contactAdminAPI
	*rbacAPI
	*usersAPI
	*auditAPI
	*catalogAPI
	*suppliersAPI
	*inventoryAPI
	*dashboardAPI
}

type (
	authAPI         = auth.Handler
	contactAPI      = contact.Handler
	contactAdminAPI = contact.AdminHandler
	rbacAPI         = rbac.Handler
	usersAPI        = users.Handler
	auditAPI        = audit.Handler
	catalogAPI      = catalog.Handler
	suppliersAPI    = suppliers.Handler
	inventoryAPI    = inventory.Handler
	dashboardAPI    = dashboard.Handler
)

// Modules são os handlers de cada módulo. Qualquer um pode ser nil em testes que
// não chegam a chamá-lo.
type Modules struct {
	System       *system.Handler
	Auth         *auth.Handler
	Contact      *contact.Handler
	ContactAdmin *contact.AdminHandler
	RBAC         *rbac.Handler
	Users        *users.Handler
	Audit        *audit.Handler
	Catalog      *catalog.Handler
	Suppliers    *suppliers.Handler
	Inventory    *inventory.Handler
	Dashboard    *dashboard.Handler
}

// NewAPI junta os módulos.
func NewAPI(m Modules) API {
	return API{
		Handler: m.System, authAPI: m.Auth, contactAPI: m.Contact, contactAdminAPI: m.ContactAdmin,
		rbacAPI: m.RBAC, usersAPI: m.Users, auditAPI: m.Audit, catalogAPI: m.Catalog,
		suppliersAPI: m.Suppliers, inventoryAPI: m.Inventory,
		dashboardAPI: m.Dashboard,
	}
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
				// Erro de domínio (404, 409, 422...): responde como ele pede.
				var domain *httpx.Error
				if errors.As(err, &domain) {
					p := httpx.NewProblem(domain.Status, domain.Detail)
					p.Errors = domain.Fields
					httpx.WriteProblem(w, r, p)
					return
				}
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
		httpx.MaxBody(bodyLimit),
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
