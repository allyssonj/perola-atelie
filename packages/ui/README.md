# @perola-atelie/ui

Tokens da marca e componentes base (shadcn/ui, estilo `radix-nova`) usados pelos
apps. Pacote só com código-fonte: o app consumidor o compila
(`transpilePackages` no Next).

| Export | O que é |
| ------ | ------- |
| `@perola-atelie/ui/styles/tokens.css` | Cores, fontes, raios, sombras, escala de texto e base do Tailwind (valores do `DESIGN.md`) |
| `@perola-atelie/ui/lib/utils` | `cn()` |
| `@perola-atelie/ui/components/*` | `button`, `input`, `label`, `textarea`, `sheet` |

No CSS do app, depois dos imports do Tailwind:

```css
@import "tailwindcss";
@import "@perola-atelie/ui/styles/tokens.css";
```

O `tokens.css` já manda o Tailwind varrer o código do pacote (`@source`). As
fontes (Figtree, Fraunces, Parisienne) continuam sendo carregadas por cada app
com `next/font`, nas variáveis `--font-figtree`, `--font-fraunces` e
`--font-parisienne`.

Para acrescentar um componente: `pnpm dlx shadcn@latest add <nome>` dentro de
`packages/ui` (o `components.json` já aponta para `src/components`).
