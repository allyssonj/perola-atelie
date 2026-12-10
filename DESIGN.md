# DESIGN.md — Pérola Ateliê

Sistema de design da landing page. Os valores daqui são os mesmos de
`packages/ui/src/styles/tokens.css` (compartilhado entre os apps); nos componentes use sempre o **nome** do token
(`bg-primary`, `text-muted-foreground`), nunca o valor cru.

## Direção

Pedido da cliente: rosa como cor principal, bastante detalhe e enfeite, "bem
menininha", com identidade feminina forte e própria.

A resposta é um ateliê de crochê visto como uma caixa de presente: fundo rosa
bem claro, rosa-pink vivo nas ações, um vinho-frutado para dar peso e contraste,
dourado só em pontos pequenos (como aviamento) e formas que vêm do próprio
crochê — borda em bico, linha de costura, fio de pérolas, laço, florzinha.

O que evita o genérico do nicho (tema de loja branco com botão preto): título em
serifa macia e pesada, palavra de destaque em letra cursiva, seções com borda de
"bico de crochê" em vez de corte reto e a peça desenhada vista de cima.

Não há modo escuro: a marca é clara por definição.

## Cor

| Token                  | Valor     | Papel                                                        |
| ---------------------- | --------- | ------------------------------------------------------------ |
| `background`           | `#fff3f7` | Fundo da página                                              |
| `foreground`           | `#4a1030` | Texto principal e títulos                                    |
| `card` / `popover`     | `#fffcfd` | Cartões, painéis laterais, campos                            |
| `primary`              | `#d81b60` | Ação principal: botões, links, foco (texto branco 4,95:1)    |
| `primary-deep`         | `#a3154d` | Hover/pressionado do primário, links sobre fundo claro       |
| `secondary` / `muted`  | `#fce3ec` | Faixas suaves, fundo de etiquetas e do rodapé do carrinho    |
| `muted-foreground`     | `#7a4259` | Texto de apoio                                               |
| `accent`               | `#ffd1e1` | Etiquetas e realces de fundo                                 |
| `berry`                | `#7a1444` | Seções escuras ("Feito à mão", rodapé), texto claro por cima |
| `rose`                 | `#f06a9b` | Enfeites (flores, pontos); nunca texto                       |
| `gold`                 | `#c8973e` | Detalhe pequeno: miolo de flor, brilho, linha de costura     |
| `gold-soft`            | `#f6dda8` | Texto de apoio sobre `berry`                                 |
| `border`               | `#f6c4d5` | Bordas decorativas e divisórias                              |
| `input`                | `#a8607c` | Borda de campos de formulário                                |
| `destructive`          | `#b3261e` | Erros de formulário                                          |
| `success`              | `#1f6b45` | Confirmação de envio                                         |
| `whatsapp`             | `#25d366` | Só botões que abrem o WhatsApp (texto `#06301f`)             |

Regras:

- Rosa `primary` é para ação. Enfeite usa `rose`, `accent` e `gold`.
- Verde aparece **apenas** em botão de WhatsApp, para a pessoa reconhecer o app.
- Texto nunca em `rose` nem `gold` sobre fundo claro (contraste insuficiente).
- Contraste de texto é conferido pelo axe nos testes E2E (`e2e/a11y.spec.ts`).

## Tipografia

| Uso                 | Fonte          | Observação                                          |
| ------------------- | -------------- | --------------------------------------------------- |
| Títulos             | **Fraunces**   | Eixo `SOFT` em 100; classe `font-heading`           |
| Texto e interface   | **Figtree**    | Classe `font-sans` (padrão)                         |
| Palavra de destaque | **Parisienne** | Classe `font-script`; logo e uma palavra por título |

Escala (tokens `text-*`):

| Token          | Tamanho                         | Altura de linha |
| -------------- | ------------------------------- | --------------- |
| `text-display` | `clamp(2.5rem, 6.4vw, 4.75rem)` | 1.02            |
| `text-title`   | `clamp(2rem, 4.2vw, 3.25rem)`   | 1.08            |
| `text-lead`    | 1.1875rem                       | 1.55            |
| `text-body`    | 1.0625rem (17px)                | 1.65            |
| `text-small`   | 0.9375rem                       | 1.5             |
| `text-eyebrow` | 0.8125rem, caixa alta           | 1.2             |

A letra cursiva é enfeite: no máximo uma palavra por título e nunca em texto
corrido, rótulo de campo ou botão.

## Espaço e forma

- Escala de espaço do Tailwind (base 4px), com respiro generoso entre seções.
  Texto corrido com até ~65 caracteres por linha.
- Raio base `--radius: 1rem`. Botões e campos são pílula (`rounded-full`);
  cartões têm cantos bem arredondados.
- Sombras: `shadow-soft` (cartões) e `shadow-glow` (botão principal). Nada
  além dessas duas.

## Enfeites

Todos em `src/components/shared/ornaments.tsx` (SVG próprio, `aria-hidden`) e
em classes do `apps/web/src/app/globals.css`:

| Enfeite                         | Onde fica                                         |
| ------------------------------- | ------------------------------------------------- |
| `Bow` (laço)                    | Cartão do kit, título do carrinho e do menu       |
| `Heart`, `Sparkle`              | Listas, hero, partículas do carrinho              |
| `CrochetFlower`                 | Cantos de cartões, faixa de jogos, partículas     |
| `PearlString` / `.pearl`        | Divisórias e logo                                 |
| `.scallop-top/-bottom/-both`    | Borda em "bico de crochê" das seções `berry`      |
| `.stitch-line`                  | Linha de costura tracejada                        |
| `.bg-polka` / `.bg-polka-light` | Poá discreto de fundo                             |
| `SousplatArt`, `CupArt`         | Ilustração da peça vista de cima (até haver foto) |

Enfeite nunca fica por cima de texto nem recebe foco. Se uma seção já tem
borda em bico e poá, não ganha mais um elemento flutuante.

## Componentes

- **Botão** (`packages/ui/src/components/button.tsx`): `default` (rosa), `whatsapp` (verde),
  `outline`, `secondary`, `ghost`, `link`. Altura mínima de 44px (`h-11`);
  `lg` é maior, para as ações principais. Foco sempre visível, com anel em `ring`.
- **Campos**: pílula com borda `input`, rótulo sempre visível acima, erro em
  `destructive` com ícone e texto logo abaixo do campo.
- **Cartão de produto**: ilustração em cima, etiqueta, nome, lista com
  corações, preço (ou "Valor sob consulta"), botão "Adicionar ao carrinho" e
  link de dúvida pelo WhatsApp.
- **Painéis laterais** (menu do celular e carrinho): `Sheet` do shadcn, título
  com laço, ação principal fixa no rodapé.
- **FAQ**: `<details name="duvidas">` nativo — a resposta fica no HTML (bom para
  SEO e funciona sem JavaScript) e só uma pergunta abre por vez.
- **Botão flutuante do WhatsApp**: canto inferior direito, sempre visível ao
  rolar.

## Movimento

| Efeito                | Como                                                          |
| --------------------- | ------------------------------------------------------------- |
| Linha de progresso    | `.scroll-thread` no topo, largura por `--scroll-progress`     |
| Paralaxe dos enfeites | `.parallax` desloca por `--scroll-y`                          |
| Selo giratório        | `.scroll-spin` gira conforme a rolagem                        |
| Entrada das seções    | `Reveal` (IntersectionObserver), uma vez por bloco            |
| Adicionar ao carrinho | Explosão de corações, flores e pérolas; um coração voa até a sacola; a sacola balança; o botão vira "Adicionado!" |
| Barra de rolagem      | Rosa e arredondada (`::-webkit-scrollbar` + `scrollbar-color`) |

Regras:

- `prefers-reduced-motion: reduce` desliga tudo: nada entra animado, nada voa,
  o carrinho só atualiza o contador.
- Sem JavaScript todo o conteúdo fica visível (o `Reveal` só esconde depois de
  hidratar, e só o que está abaixo da dobra).
- Animação nunca atrasa uma ação: o item entra no carrinho no clique.

## Imagens e ícones

- Ícones de interface: `lucide-react`. Marcas (WhatsApp, Instagram, Facebook):
  SVG próprio em `components/shared/brand-icons.tsx`.
- Hoje as peças são **ilustrações**. Quando houver foto real, ela entra pelo
  campo `imageUrl` do produto (vinda da API). Foto ideal: vista de cima, luz
  natural, fundo claro.
- Nada de emoji como ícone e nada de foto de banco de imagens fingindo ser
  produto do ateliê.
