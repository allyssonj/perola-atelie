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
