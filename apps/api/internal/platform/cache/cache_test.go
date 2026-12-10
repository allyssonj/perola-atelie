package cache_test

import (
	"context"
	"testing"
	"time"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/cache"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/testenv"
)

func TestOpenAndPing(t *testing.T) {
	c, err := cache.Open(t.Context(), testenv.Valkey(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)

	if err := c.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}

	// Ida e volta de verdade, para provar que o cliente fala com o servidor.
	if err := c.Do(t.Context(), c.B().Set().Key("teste:chave").Value("valor").Ex(time.Minute).Build()).Error(); err != nil {
		t.Fatal(err)
	}
	got, err := c.Do(t.Context(), c.B().Get().Key("teste:chave").Build()).ToString()
	if err != nil || got != "valor" {
		t.Errorf("GET = %q, %v", got, err)
	}
}

func TestOpen_errors(t *testing.T) {
	t.Parallel()

	if _, err := cache.Open(t.Context(), "://invalida"); err == nil {
		t.Error("esperava erro para URL inválida")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	if _, err := cache.Open(ctx, "valkey://127.0.0.1:1"); err == nil {
		t.Error("esperava erro para servidor inacessível")
	}
}
