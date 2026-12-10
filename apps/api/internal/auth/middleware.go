package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
)

// SessionSecurityScheme é o nome do esquema de segurança do OpenAPI que exige sessão.
const SessionSecurityScheme = "SessionToken"

// OpRule diz o que o OpenAPI exige de uma operação.
type OpRule struct {
	// RequiresSession: a operação declara `SessionToken` em `security`.
	RequiresSession bool
	// AllowRestricted: a operação aceita sessão restrita (`x-allow-restricted: true`).
	AllowRestricted bool
}

// RulesFromSpec lê do OpenAPI quais operações exigem sessão. A chave é o padrão
// do ServeMux ("POST /v1/auth/logout"). Quem exige sessão é decidido só pelo
// contrato: rota nova nasce coberta pelo mesmo mecanismo.
func RulesFromSpec(spec *openapi3.T) map[string]OpRule {
	rules := map[string]OpRule{}
	for path, item := range spec.Paths.Map() {
		for method, op := range item.Operations() {
			rule := OpRule{}
			if op.Security != nil {
				for _, req := range *op.Security {
					if _, ok := req[SessionSecurityScheme]; ok {
						rule.RequiresSession = true
					}
				}
			}
			if v, ok := op.Extensions["x-allow-restricted"].(bool); ok {
				rule.AllowRestricted = v
			}
			rules[method+" "+path] = rule
		}
	}
	return rules
}

// Middleware autentica as operações que exigem sessão e põe o Principal no contexto.
//
//   - sem token, token desconhecido, vencido ou revogado → 401;
//   - sessão restrita (2FA exigido e ainda não configurado) numa operação que
//     não a aceita → 403.
//
// Roda dentro do roteador (depois de o ServeMux escolher a rota), então
// r.Pattern identifica a operação.
func Middleware(svc *Service, rules map[string]OpRule) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rule, known := rules[r.Pattern]
			if !known || !rule.RequiresSession {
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

			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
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

// CheckRules confere que toda operação do contrato que exige sessão conhece o
// padrão do roteador. Chamado na partida e nos testes.
func CheckRules(rules map[string]OpRule) error {
	for pattern := range rules {
		method, path, found := strings.Cut(pattern, " ")
		if !found || method == "" || !strings.HasPrefix(path, "/") {
			return fmt.Errorf("auth: padrão de rota inesperado %q", pattern)
		}
	}
	return nil
}
