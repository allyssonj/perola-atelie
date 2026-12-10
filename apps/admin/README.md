# Painel da Pérola Ateliê (`apps/admin`)

Painel interno em Next.js: entrar (com 2FA), convite por e-mail, esqueci a
senha e "Minha conta". Não tem cadastro aberto: quem cria a conta é o convite.

O navegador nunca fala com a API. Os Server Actions do painel chamam a API com
`X-Internal-Token` e, quando há sessão, `Authorization: Bearer <token>`; o token
da sessão fica no cookie `__Host-pa_session` (HttpOnly, Secure, SameSite=Lax).

## Rodar

```bash
make up && make dev       # PostgreSQL, Valkey, Mailpit e a API em :8080
make seed                 # cria o super admin e mostra o link de convite
make dev-admin            # painel em http://localhost:3200
```

Variáveis (`.env.example`): `API_URL` e `API_INTERNAL_TOKEN` (o mesmo
`INTERNAL_TOKEN` da API). Só o servidor do painel as lê.

Sem HTTPS o cookie `__Host-` é aceito em `localhost` e `127.0.0.1`; em outro
host de desenvolvimento use um túnel HTTPS.

## Testes

| Comando | O que roda |
| --- | --- |
| `pnpm --filter @perola-atelie/admin test` | Vitest: fluxos (`features/auth/process`), componentes, cookies, CSP |
| `make e2e-api` | Playwright contra a API real: convite → senha → 2FA → sair → entrar com 2FA → recuperar senha |

Cada resposta leva CSP com nonce (`src/proxy.ts`), `Cache-Control: no-store` e
`X-Robots-Tag: noindex`.
