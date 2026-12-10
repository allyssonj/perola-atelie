// Package ratelimit limita requisições por chave (normalmente o IP) usando o Valkey.
package ratelimit

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/valkey-io/valkey-go"
)

// Rule é uma janela fixa: no máximo Limit eventos a cada Window.
type Rule struct {
	// Name entra na chave do Valkey; use um nome estável (ex.: "contact:10m").
	Name   string
	Limit  int
	Window time.Duration
}

// Decision é o resultado de uma verificação.
type Decision struct {
	Allowed bool
	// RetryAfter é quanto falta para a janela da regra estourada reabrir (só quando !Allowed).
	RetryAfter time.Duration
	// Rule é a regra que bloqueou (só quando !Allowed).
	Rule Rule
}

// Limiter conta eventos no Valkey. Janela fixa: um visitante pode concentrar
// até 2×Limit eventos na virada de duas janelas; para formulário de contato isso é aceitável.
type Limiter struct {
	client valkey.Client
	prefix string
}

// New cria o limitador. prefix isola as chaves do ambiente (ex.: "perola:rl").
func New(client valkey.Client, prefix string) *Limiter {
	return &Limiter{client: client, prefix: prefix}
}

// INCR + PEXPIRE atômicos. Devolve {contagem, ms restantes}. Se a chave ficou sem
// expiração por qualquer motivo, ela é consertada (nunca bloqueia para sempre).
var hitScript = valkey.NewLuaScript(`
local count = redis.call('INCR', KEYS[1])
if count == 1 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
end
local ttl = redis.call('PTTL', KEYS[1])
if ttl < 0 then
  redis.call('PEXPIRE', KEYS[1], ARGV[1])
  ttl = tonumber(ARGV[1])
end
return {count, ttl}
`)

// Allow registra um evento de key em todas as regras e diz se passa. Todas as
// regras contam o evento (inclusive quando uma delas bloqueia), para que quem
// insiste continue bloqueado. Em caso de erro do Valkey devolve o erro: quem
// chama decide se libera (formulário de contato) ou bloqueia (login).
func (l *Limiter) Allow(ctx context.Context, key string, rules ...Rule) (Decision, error) {
	decision := Decision{Allowed: true}

	for _, rule := range rules {
		redisKey := fmt.Sprintf("%s:%s:%s", l.prefix, rule.Name, key)

		resp, err := hitScript.Exec(ctx, l.client, []string{redisKey}, []string{strconv.FormatInt(rule.Window.Milliseconds(), 10)}).ToArray()
		if err != nil {
			return Decision{}, fmt.Errorf("ratelimit: %w", err)
		}
		if len(resp) != 2 {
			return Decision{}, fmt.Errorf("ratelimit: resposta inesperada do script (%d itens)", len(resp))
		}
		count, err := resp[0].AsInt64()
		if err != nil {
			return Decision{}, fmt.Errorf("ratelimit: contagem: %w", err)
		}
		ttlMs, err := resp[1].AsInt64()
		if err != nil {
			return Decision{}, fmt.Errorf("ratelimit: ttl: %w", err)
		}

		if count > int64(rule.Limit) && decision.Allowed {
			decision = Decision{
				Allowed:    false,
				RetryAfter: time.Duration(ttlMs) * time.Millisecond,
				Rule:       rule,
			}
		}
	}
	return decision, nil
}
