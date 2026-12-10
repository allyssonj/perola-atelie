# Contrato da API usado pelo site

O `apps/web` já está programado para este contrato. Ao implementar o
`apps/api` em Go, siga estes formatos (ou ajuste os schemas Zod indicados).

Base: variável `API_URL` do `apps/web` (ex.: `https://api.perolaatelie.com.br`).
JSON em `camelCase`.

## `GET /v1/products`

Lista os produtos exibidos na landing page.
Schema no front: `apps/web/src/features/products/schema.ts`.

```json
{
  "data": [
    {
      "id": "0196f1c2-7d3e-7c1a-9d0b-2f6f1c8a4b10",
      "slug": "kit-sousplat-xicara",
      "name": "Kit sousplat + xícara",
      "kind": "kit",
      "summary": "Sousplat de crochê com xícara de louça.",
      "includes": ["1 sousplat de crochê", "1 xícara de louça com pires"],
      "priceCents": 12990,
      "imageUrl": "https://cdn.perolaatelie.com.br/produtos/kit.jpg",
      "imageAlt": "Sousplat de crochê cru com xícara branca sobre mesa de madeira",
      "madeToOrder": true,
      "available": true
    }
  ]
}
```

| Campo         | Tipo               | Observação                                                   |
| ------------- | ------------------ | ------------------------------------------------------------ |
| `kind`        | `"kit" \| "avulso"` | Define o destaque e a mensagem do WhatsApp                   |
| `priceCents`  | `number \| null`   | Inteiro em centavos. `null` → o site mostra "Valor sob consulta" |
| `imageUrl`    | `string \| null`   | `null` → o site usa a ilustração padrão. O host precisa estar em `MEDIA_HOSTS` |
| `available`   | `boolean`          | `false` → não aparece no site                                |

Comportamento do site: resposta diferente de 2xx, timeout de 5 s, JSON fora do
contrato ou lista vazia fazem o site voltar ao catálogo local. O resultado fica
em cache por até 1 hora (tag `products`).

A API devolve só o que está publicado e ativo, com alguma variação ativa e, se
controla estoque sem ser sob encomenda, com saldo (`available` vem sempre
`true`). `priceCents` é o menor preço entre as variações ativas. A resposta fica
em cache no Valkey e é descartada a cada mudança no catálogo.

## `POST /api/revalidate` (no site)

Chamada pela API, em segundo plano, quando o catálogo muda. Cabeçalho
`Authorization: Bearer <WEB_REVALIDATE_TOKEN>`, sem corpo. `204` quando o cache
`products` foi descartado; `401` sem o segredo certo. Se o site estiver fora do
ar, a API tenta de novo (até 8 vezes).

## `POST /v1/contact-messages`

Recebe o formulário de contato. Quem chama é o servidor do Next (Server Action),
não o navegador. Contrato oficial: `apps/api/api/openapi.yaml`
(`createContactMessage`). Schema no front: `apps/web/src/features/contact/schema.ts`.

Cabeçalhos: `X-Internal-Token` (obrigatório) e `X-Forwarded-For` com o IP do
visitante (usado no limite de envios e, só como hash, na LGPD).

```json
{
  "name": "Maria Silva",
  "phone": "93999990000",
  "email": "maria@exemplo.com",
  "interest": "kit",
  "message": "Quero 6 kits na cor cru para presente.",
  "consent": true,
  "consentTextVersion": "2026-12-10",
  "source": "landing-page"
}
```

| Campo                | Tipo             | Regra                                                                 |
| -------------------- | ---------------- | --------------------------------------------------------------------- |
| `name`               | `string`         | 2 a 80 caracteres                                                     |
| `phone`              | `string`         | Dígitos com DDD (10, ou 11 com o 9 na frente); `+55` e máscara são aceitos e limpos |
| `email`              | `string \| null` | Opcional; e-mail válido de até 254 caracteres                         |
| `interest`           | `string`         | `kit`, `avulso`, `personalizado` ou `outro`                           |
| `message`            | `string`         | 10 a 1000 caracteres                                                  |
| `consent`            | `boolean`        | Precisa ser `true`; a API grava a data/hora do aceite                 |
| `consentTextVersion` | `string`         | Versão do texto que a pessoa viu (`^[A-Za-z0-9._-]{1,32}$`); constante `CONSENT_TEXT_VERSION` do front |
| `source`             | `string`         | Opcional, `^[a-z0-9-]{1,40}$`; padrão `landing-page`                  |

Respostas:

| Status | Quando | Corpo |
| ------ | ------ | ----- |
| `201`  | Mensagem gravada e aviso enfileirado | `{ "id": "<uuid>", "createdAt": "<RFC 3339>" }` |
| `400`  | JSON malformado ou grande demais | `problem+json` |
| `401`  | `X-Internal-Token` ausente ou errado | `problem+json` |
| `422`  | Dados inválidos | `problem+json` com `errors[]` (`field`, `code`, `message`) |
| `429`  | Limite de envios do IP estourado | `problem+json` + `Retry-After` (segundos) |
| `500`  | Falha interna | `problem+json` sem detalhes internos |

Regras do servidor (o front só ajuda; a API não confia nele):

- **Limite por IP** (Valkey, janela fixa): 5 envios em 10 minutos e 20 em 24 h.
  Tentativas inválidas também contam. Se o Valkey cair, a API **deixa passar**
  e registra um aviso: perder a mensagem de uma cliente é pior que ficar sem limite.
- **LGPD**: grava `consent_at`, `consent_text_version` e o IP **apenas como
  HMAC-SHA256** (chave `IP_HASH_SECRET`). O IP em si nunca vai para o banco.
- **Aviso por e-mail**: gravar a mensagem e enfileirar o aviso (River) acontecem
  na mesma transação. O envio tem até 12 tentativas com recuo; a entrega é
  *pelo menos uma vez* (em caso raro de falha logo após o envio, o aviso pode
  chegar duplicado).

Comportamento do site: qualquer resposta diferente de `201`, timeout de 8 s ou
API fora do ar faz o site oferecer o WhatsApp com a mensagem pronta.

## Autenticação do painel (`/v1/auth/*`)

Quem chama é o servidor do `apps/admin`, nunca o navegador. Contrato oficial:
`apps/api/api/openapi.yaml` (tag "Autenticação"). Toda rota exige
`X-Internal-Token`; as que dependem de usuário exigem também
`Authorization: Bearer <token da sessão>`. O admin repassa `X-Forwarded-For`
(IP do navegador) e `X-Client-User-Agent` (aparece em "sessões abertas"); a API
só confia nesses dois cabeçalhos quando o token interno é válido.

| Operação | Rota | Sessão | Resposta |
| -------- | ---- | ------ | -------- |
| `login` | `POST /v1/auth/login` | não | `200` `LoginResult`; `401` genérico (senha errada, e-mail inexistente, conta inativa ou bloqueada); `429` |
| `loginTwoFactor` | `POST /v1/auth/login/2fa` | não | `200` `LoginResult`; `401` (código errado, desafio expirado ou esgotado) |
| `logout` | `POST /v1/auth/logout` | sim (também restrita) | `204` |
| `getMe` | `GET /v1/auth/me` | sim (também restrita) | `200` `{ user, session, permissions }`; `user.roles` traz as roles ativas |
| `forgotPassword` | `POST /v1/auth/password/forgot` | não | `202` sempre (não revela se o e-mail existe); `429` |
| `resetPassword` | `POST /v1/auth/password/reset` | não | `204`; `422` token inválido/vencido ou senha fora da política |
| `acceptInvite` | `POST /v1/auth/invite/accept` | não | `204`; `422` igual à redefinição |
| `changePassword` | `PUT /v1/auth/me/password` | sim | `204`; `422` (`currentPassword` errada, senha fraca) |
| `setupTwoFactor` | `POST /v1/auth/me/2fa/setup` | sim (também restrita) | `200` segredo, `otpauth://` e QR em PNG (data URL); `409` se já ligado |
| `confirmTwoFactor` | `POST /v1/auth/me/2fa/confirm` | sim (também restrita) | `200` `{ recoveryCodes[10] }` (aparecem só agora) |
| `disableTwoFactor` | `POST /v1/auth/me/2fa/disable` | sim | `204`; `409` se for obrigatório |
| `regenerateRecoveryCodes` | `POST /v1/auth/me/2fa/recovery-codes` | sim | `200` novos códigos (os antigos caem) |
| `listMySessions` | `GET /v1/auth/me/sessions` | sim | `200` `{ data[] }` com `current` |
| `revokeMySession` | `DELETE /v1/auth/me/sessions/{id}` | sim | `204`; `404` se não for do usuário |

`LoginResult.status`:

- `authenticated`: `session.token` já vale (guarde no cookie HttpOnly);
- `two_factor_required`: devolve `challengeId` (5 min, 5 tentativas); envie o
  código do app ou de recuperação em `login/2fa`;
- `two_factor_setup_required`: sessão **restrita** — só `me`, `logout`,
  `2fa/setup` e `2fa/confirm` funcionam (as demais respondem `403`).

Sessão ausente, inválida, expirada ou revogada: `401` `problem+json`.
Erros de senha trazem `errors[].code` (`password_too_short`, `password_too_long`,
`password_common`, `password_personal`, `password_pattern`, `incorrect_password`).

## Painel (`/v1/admin/*`)

Contrato oficial: `apps/api/api/openapi.yaml`. Além do token interno e da
sessão, cada operação exige a permission declarada em `x-permission` (`403` sem
ela ou com sessão restrita).

| Recurso | Rotas | Quem |
| ------- | ----- | ---- |
| Atributos | `GET`/`POST /attributes` · `GET`/`PUT`/`DELETE /attributes/{id}` | `attributes.*` |
| Produtos | `GET`/`POST /products` · `GET`/`PUT`/`DELETE /products/{id}` · `GET /products/attributes` · `PUT /products/{id}/publication` · `POST`/`PUT /products/{id}/images` · `DELETE /products/{id}/images/{imageId}` | `products.*` |
| Mensagens | `GET /contact-messages` · `GET`/`PATCH`/`DELETE /contact-messages/{id}` | `contact-messages.*` |
| Fornecedores | `GET`/`POST /suppliers` · `GET`/`PUT`/`DELETE /suppliers/{id}` | `suppliers.*` |
| Estoque | `GET /stock` (posição) · `GET /stock/{id}` (extrato da variação) | `stock.view` |
| Movimentações | `GET /stock-movements` · `GET /stock-movements/options` · `POST /stock-movements/entries` · `/exits` · `/adjustments` · `GET`/`PATCH /stock-movements/{id}` · `POST /stock-movements/{id}/reversal` | `stock-movements.*` |
| Dashboard | `GET /dashboard?days=7\|30\|90` (blocos conforme a permission; cache de 30 s) | `dashboard.view` |
| Usuários | `GET`/`POST /users` · `GET`/`PUT`/`DELETE /users/{id}` · `POST /users/{id}/invite` · `POST /users/{id}/reset-2fa` · `DELETE /users/{id}/sessions` | super admin |
| Roles | `GET`/`POST /roles` · `GET`/`PUT`/`DELETE /roles/{id}` | super admin |
| Permissions | `GET /permissions` · `GET /permissions/{id}` | super admin |
| Auditoria | `GET /audit-logs` · `GET /audit-logs/{id}` | super admin |

Listas aceitam `page`, `perPage` (até 100), `q`, `sort` (`campo` ou `-campo`) e
os filtros do recurso, e respondem `{ data, meta: { page, perPage, total,
totalPages } }`. `404` registro inexistente; `409` conflito (nome em uso, role
com usuários, último super admin); `422` dados inválidos, com `errors[]`.
