package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
)

// SessionSecurityScheme é o nome do esquema de segurança do OpenAPI que exige sessão.
const SessionSecurityScheme = "SessionToken"

// OpRule diz o que o OpenAPI exige de uma operação.
type OpRule struct {
	// RequiresSession: a operação declara `x-authenticated` ou `x-permission`.
	RequiresSession bool
	// Permission exigida (`x-permission`); vazia = basta estar logado.
	Permission string
	// AllowRestricted: a operação aceita sessão restrita (`x-allow-restricted: true`).
	AllowRestricted bool
}

// RulesFromSpec lê do OpenAPI a regra de cada operação. A chave é o padrão do
// ServeMux ("POST /v1/auth/logout"). Toda operação precisa ter exatamente uma das
// marcas `x-public`, `x-authenticated` ou `x-permission`, e `SessionToken` em
// `security` quando não for pública: não existe rota sem permission por esquecimento.
func RulesFromSpec(spec *openapi3.T) (map[string]OpRule, error) {
	catalog, err := rbac.Catalog(spec)
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, p := range catalog {
		known[p.Slug] = true
	}

	rules := map[string]OpRule{}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			pattern := method + " " + path
			public, _ := op.Extensions["x-public"].(bool)
			authenticated, _ := op.Extensions["x-authenticated"].(bool)
			permission, _ := op.Extensions["x-permission"].(string)

			marks := 0
			for _, set := range []bool{public, authenticated, permission != ""} {
				if set {
					marks++
				}
			}
			if marks != 1 {
				return nil, fmt.Errorf("auth: %s precisa de exatamente uma marca x-public, x-authenticated ou x-permission (tem %d)", pattern, marks)
			}
			if permission != "" && !known[permission] {
				return nil, fmt.Errorf("auth: %s usa a permission %q, que não está no catálogo", pattern, permission)
			}

			session := false
			if op.Security != nil {
				for _, req := range *op.Security {
					if _, ok := req[SessionSecurityScheme]; ok {
						session = true
					}
				}
			}
			if session == public {
				return nil, fmt.Errorf("auth: %s: operação pública não leva SessionToken, as demais levam", pattern)
			}

			restricted, _ := op.Extensions["x-allow-restricted"].(bool)
			if restricted && permission != "" {
				return nil, fmt.Errorf("auth: %s: sessão restrita não acessa operação com permission", pattern)
			}
			rules[pattern] = OpRule{RequiresSession: !public, Permission: permission, AllowRestricted: restricted}
		}
	}
	return rules, nil
}

// Middleware autentica as operações que exigem sessão e põe o Principal no contexto.
//
//   - sem token, token desconhecido, vencido ou revogado → 401;
//   - sessão restrita (2FA exigido e ainda não configurado) numa operação que
//     não a aceita → 403;
//   - sem a permission da operação → 403.
//
// Roda dentro do roteador (depois de o ServeMux escolher a rota), então
// r.Pattern identifica a operação.
func Middleware(svc *Service, rules map[string]OpRule) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rule, known := rules[r.Pattern]
			if !known {
				// Rota fora do contrato não deveria existir: nega em vez de liberar.
				httpx.Fail(w, r, http.StatusForbidden, "")
				return
			}
			if !rule.RequiresSession {
				next.ServeHTTP(w, r)
				return
			}

			token, ok := bearerToken(r)
			if !ok {
				httpx.Fail(w, r, http.StatusUnauthorized, "Sessão ausente ou expirada.")
				return
			}
			principal, err := svc.Authenticate(r.Context(), token)
			if errors.Is(err, ErrUnauthenticated) {
				httpx.Fail(w, r, http.StatusUnauthorized, "Sessão ausente ou expirada.")
				return
			}
			if err != nil {
				httpx.Fail(w, r, http.StatusInternalServerError, "")
				svc.opts.Logger.ErrorContext(r.Context(), "autenticar sessão", "error", err)
				return
			}

			if principal.Restricted() && !rule.AllowRestricted {
				p := httpx.NewProblem(http.StatusForbidden, "Configure o 2FA para continuar usando o painel.")
				p.Errors = []httpx.FieldError{{Field: "session", Code: "two_factor_setup_required", Message: "Configure o 2FA para continuar."}}
				httpx.WriteProblem(w, r, p)
				return
			}

			if rule.Permission != "" && !principal.Access.Can(rule.Permission) {
				httpx.Fail(w, r, http.StatusForbidden, "Você não tem permissão para fazer isso.")
				return
			}

			ctx := audit.WithActor(WithPrincipal(r.Context(), principal), principal.User.ID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}
	return strings.TrimSpace(header[len(prefix):]), true
}
