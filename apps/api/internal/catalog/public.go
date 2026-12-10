package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/valkey-io/valkey-go"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/cache"
)

const (
	generationKey = "perola:catalog:generation"
	productsKey   = "perola:catalog:products:"
	cacheTTL      = time.Hour
)

// Cache guarda a lista pública. A chave inclui uma geração: descartar é somar
// um, e uma leitura antiga em andamento grava na geração que ninguém mais lê.
type Cache struct{ client *cache.Client }

// NewCache cria o Cache.
func NewCache(client *cache.Client) *Cache { return &Cache{client: client} }

// Bump descarta o que está guardado.
func (c *Cache) Bump(ctx context.Context) error {
	if err := c.client.Do(ctx, c.client.B().Incr().Key(generationKey).Build()).Error(); err != nil {
		return fmt.Errorf("catalog: descartar cache: %w", err)
	}
	return nil
}

func (c *Cache) key(ctx context.Context) (string, error) {
	n, err := c.client.Do(ctx, c.client.B().Get().Key(generationKey).Build()).AsInt64()
	if err != nil && !valkey.IsValkeyNil(err) {
		return "", err
	}
	return productsKey + strconv.FormatInt(n, 10), nil
}

// PublicProducts devolve a lista do site, do cache quando possível. Valkey fora
// do ar não derruba a landing: a consulta vai ao banco.
func (s *Service) PublicProducts(ctx context.Context) ([]apigen.PublicProduct, error) {
	c := s.cache.client
	key, err := s.cache.key(ctx)
	if err == nil {
		raw, getErr := c.Do(ctx, c.B().Get().Key(key).Build()).AsBytes()
		var cached []apigen.PublicProduct
		if getErr == nil && json.Unmarshal(raw, &cached) == nil {
			return cached, nil
		}
		if !valkey.IsValkeyNil(getErr) {
			err = getErr
		}
	}
	if err != nil {
		s.logger.WarnContext(ctx, "cache de produtos indisponível", "error", err)
	}

	rows, err := dbgen.New(s.pool).ListPublicProducts(ctx)
	if err != nil {
		return nil, fmt.Errorf("catalog: listar produtos publicados: %w", err)
	}
	out := make([]apigen.PublicProduct, 0, len(rows))
	for _, r := range rows {
		out = append(out, apigen.PublicProduct{
			Id: r.ID, Slug: r.Slug, Name: r.Name, Kind: apigen.ProductKind(r.Kind), Summary: r.Summary,
			Includes: r.Includes, PriceCents: price(r.PriceCents), ImageUrl: s.imageURL(r.CoverKey), ImageAlt: r.CoverAlt,
			MadeToOrder: r.MadeToOrder, Available: true,
		})
	}
	if key != "" {
		raw, err := json.Marshal(out)
		if err == nil {
			err = c.Do(ctx, c.B().Set().Key(key).Value(valkey.BinaryString(raw)).Ex(cacheTTL).Build()).Error()
		}
		if err != nil && !errors.Is(err, context.Canceled) {
			s.logger.WarnContext(ctx, "lista de produtos não guardada no cache", "error", err)
		}
	}
	return out, nil
}

// price transforma o 0 das consultas ("sem preço") em nulo.
func price(cents int32) *int64 {
	if cents <= 0 {
		return nil
	}
	n := int64(cents)
	return &n
}

func (s *Service) imageURL(key string) *string {
	if key == "" {
		return nil
	}
	u := s.storage.URL(key)
	return &u
}
