package httpx

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// Cabeçalhos da conversa entre os apps Next e a API.
const (
	HeaderInternalToken = "X-Internal-Token"
	HeaderForwardedFor  = "X-Forwarded-For"
	// HeaderClientUserAgent leva o User-Agent do navegador da pessoa (o da
	// chamada em si é o do servidor do Next). Só vale com o token interno válido.
	HeaderClientUserAgent = "X-Client-User-Agent"
)

// maxUserAgentLength limita o que guardamos do navegador.
const maxUserAgentLength = 512

// TrustedProxy identifica se a chamada vem de um servidor do Next (o segredo
// X-Internal-Token confere, em tempo constante) e define o IP do cliente:
//
//   - com token válido, o IP é a última entrada válida de X-Forwarded-For (os
//     apps Next enviam o IP do visitante; a entrada mais próxima é a mais
//     difícil de forjar);
//   - caso contrário, o X-Forwarded-For é ignorado e vale o endereço da conexão.
//
// A decisão de exigir o token em cada rota fica no OpenAPI (ver RequireInternalToken).
func TrustedProxy(token string) func(http.Handler) http.Handler {
	want := sha256.Sum256([]byte(token))

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			trusted := tokenMatches(want, r.Header.Get(HeaderInternalToken))

			ip := remoteIP(r.RemoteAddr)
			if trusted {
				if forwarded, ok := lastForwardedIP(r.Header.Values(HeaderForwardedFor)); ok {
					ip = forwarded
				}
			}

			userAgent := ""
			if trusted {
				userAgent = r.Header.Get(HeaderClientUserAgent)
				if len(userAgent) > maxUserAgentLength {
					userAgent = userAgent[:maxUserAgentLength]
				}
			}

			ctx := context.WithValue(r.Context(), trustedKey, trusted)
			ctx = context.WithValue(ctx, clientIPKey, ip)
			ctx = context.WithValue(ctx, userAgentKey, userAgent)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireInternalToken recusa (401) quem não veio de um servidor confiável, com
// exceção das rotas públicas. É "seguro por padrão": rota nova, ou que nem
// existe, exige o token até que o OpenAPI a declare pública (`security: []`).
// Só há correspondência exata de caminho; rota pública com parâmetro não é suportada.
func RequireInternalToken(publicPaths map[string]struct{}) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, public := publicPaths[r.URL.Path]; !public && !IsTrusted(r.Context()) {
				Fail(w, r, http.StatusUnauthorized, "Chamada sem credencial interna válida.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// IsTrusted diz se a requisição trouxe o X-Internal-Token correto.
func IsTrusted(ctx context.Context) bool {
	trusted, _ := ctx.Value(trustedKey).(bool)
	return trusted
}

// ClientIP devolve o IP do cliente (real, se a chamada é confiável).
func ClientIP(ctx context.Context) string {
	ip, _ := ctx.Value(clientIPKey).(string)
	return ip
}

// UserAgent devolve o navegador da pessoa, informado pelo servidor do Next (vazio se desconhecido).
func UserAgent(ctx context.Context) string {
	ua, _ := ctx.Value(userAgentKey).(string)
	return ua
}

func tokenMatches(want [sha256.Size]byte, got string) bool {
	if got == "" {
		return false
	}
	// Comparar os resumos esconde também o tamanho do segredo.
	have := sha256.Sum256([]byte(got))
	return subtle.ConstantTimeCompare(want[:], have[:]) == 1
}

func remoteIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		return addr.Unmap().String()
	}
	return host
}

// lastForwardedIP percorre as entradas de trás para frente e devolve a primeira
// que é um IP válido.
func lastForwardedIP(values []string) (string, bool) {
	for i := len(values) - 1; i >= 0; i-- {
		parts := strings.Split(values[i], ",")
		for j := len(parts) - 1; j >= 0; j-- {
			if addr, err := netip.ParseAddr(strings.TrimSpace(parts[j])); err == nil {
				return addr.Unmap().String(), true
			}
		}
	}
	return "", false
}
