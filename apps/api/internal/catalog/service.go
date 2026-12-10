// Package catalog cuida dos produtos: atributos, variações, fotos, a lista
// pública da landing e o aviso de que ela mudou.
package catalog

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/cache"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/jobs"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/storage"
)

// Situações gravadas no banco.
const (
	statusActive   = "active"
	statusInactive = "inactive"
)

// Options reúne as dependências do Service.
type Options struct {
	Pool    *pgxpool.Pool
	Storage storage.Storage
	Cache   *cache.Client
	Jobs    jobs.Enqueuer
	Logger  *slog.Logger
}

// Service reúne as regras do catálogo.
type Service struct {
	pool    *pgxpool.Pool
	storage storage.Storage
	cache   *Cache
	jobs    jobs.Enqueuer
	logger  *slog.Logger
}

// NewService cria o Service.
func NewService(o Options) *Service {
	return &Service{pool: o.Pool, storage: o.Storage, cache: NewCache(o.Cache), jobs: o.Jobs, logger: o.Logger}
}

// Changed enfileira, na transação da escrita, o aviso de que a lista pública mudou.
func (s *Service) Changed(ctx context.Context, tx pgx.Tx) error {
	if _, err := s.jobs.InsertTx(ctx, tx, RevalidateArgs{}, nil); err != nil {
		return fmt.Errorf("catalog: enfileirar revalidação: %w", err)
	}
	return nil
}

// Refresh descarta o cache logo após o commit. Se falhar, a tarefa enfileirada
// tenta de novo.
func (s *Service) Refresh(ctx context.Context) {
	if err := s.cache.Bump(ctx); err != nil {
		s.logger.WarnContext(ctx, "cache de produtos não descartado", "error", err)
	}
}

// sortIDs ordena e remove repetidos.
func sortIDs(ids []uuid.UUID) []uuid.UUID {
	out := slices.Clone(ids)
	slices.SortFunc(out, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	return slices.Compact(out)
}

// optionsKey identifica a combinação de opções de uma variação.
func optionsKey(ids []uuid.UUID) string {
	parts := make([]string, 0, len(ids))
	for _, id := range sortIDs(ids) {
		parts = append(parts, id.String())
	}
	return strings.Join(parts, ",")
}
