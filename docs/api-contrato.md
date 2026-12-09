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

Recebe o formulário de contato. Quem chama é o servidor do Next, não o
navegador. Schema no front: `apps/web/src/features/contact/schema.ts`.

```json
{
  "name": "Maria Silva",
  "phone": "93999990000",
  "email": "maria@exemplo.com",
  "interest": "kit",
  "message": "Quero 6 kits na cor cru para presente.",
  "consent": true,
  "source": "landing-page"
}
```

| Campo      | Tipo             | Regra                                                    |
| ---------- | ---------------- | -------------------------------------------------------- |
| `name`     | `string`         | 2 a 80 caracteres                                        |
| `phone`    | `string`         | Só dígitos, com DDD (10 ou 11)                           |
| `email`    | `string \| null` | Opcional                                                 |
| `interest` | `string`         | `kit`, `avulso`, `personalizado` ou `outro`              |
| `message`  | `string`         | 10 a 1000 caracteres                                     |
| `consent`  | `true`           | Sempre `true`; a API deve gravar a data/hora do aceite   |

Resposta esperada: qualquer `2xx` (sugestão: `201 Created`). Qualquer outra
resposta ou timeout de 8 s faz o site oferecer o WhatsApp com a mensagem pronta.

A API deve repetir a validação, aplicar rate limit por IP (Valkey) e não
confiar no front.
