# Loop MVP — sequential, safe

Fonte: docs/plano-backend-admin.md (Fases 5 a 8).

Por fase: implementar → `make gen` → testes Go + Vitest + typecheck + Biome +
golangci-lint → marcar a fase no plano. Sem commit/push (não pedido).

Parada: Fases 5–8 marcadas, ou só restarem itens que dependem de contas e
infraestrutura externas (ficam desmarcados, com o motivo).

Máquina carregada: `go test -p 2`, `vitest run --maxWorkers=2`.
Monitorar: `git status` e os checkboxes do plano.
