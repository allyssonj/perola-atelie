# @perola-atelie/web

Landing page da Pérola Ateliê. Como rodar, scripts e variáveis estão no
[README da raiz](../../README.md).

## Onde fica cada coisa

```
src/
├── app/                 Rotas, metadata, robots, sitemap, manifest, imagem OG, api/revalidate
├── components/
│   ├── layout/          Cabeçalho, rodapé, menu do celular, botão do WhatsApp
│   ├── sections/        Uma seção da página por arquivo (hero, produtos, FAQ…)
│   └── shared/          Enfeites, ilustrações, Reveal, efeitos de rolagem
├── config/              Dados do ateliê (site.ts), variáveis de ambiente
├── content/             Toda a copy da página (landing.ts) e a navegação
├── features/
│   ├── cart/            Carrinho no navegador e efeitos do "adicionar"
│   ├── contact/         Formulário: schema, Server Action, envio para a API
│   └── products/        Schema, catálogo local e leitura da API
└── lib/                 Formatação, WhatsApp, JSON-LD
e2e/                     Testes Playwright (fluxos, SEO, acessibilidade)
```

Para mudar um texto, edite `src/content/landing.ts`. Para mudar telefone ou
redes sociais, `src/config/site.ts`. Para mudar cor ou fonte, os tokens em
`packages/ui/src/styles/tokens.css` (documentados no `DESIGN.md` da raiz); o
`src/app/globals.css` guarda só o que é da landing (bico de crochê, animações,
rolagem). Componentes shadcn (`Button`, `Input`, `Sheet`…) vêm de
`@perola-atelie/ui/components/*`.

## Testes

- `src/**/*.test.{ts,tsx}` — Vitest + Testing Library: regras do carrinho,
  validação e envio do formulário, leitura de produtos, dados estruturados.
- `e2e/*.spec.ts` — Playwright em desktop e celular: navegação, carrinho,
  formulário, SEO, efeitos de rolagem e acessibilidade (axe).
