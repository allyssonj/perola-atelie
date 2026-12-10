package ratelimit_test

import (
	"testing"
	"time"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/cache"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/ratelimit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/testenv"
)

func newLimiter(t *testing.T) (*ratelimit.Limiter, *cache.Client) {
	t.Helper()

	c, err := cache.Open(t.Context(), testenv.Valkey(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(c.Close)
	if err := c.Do(t.Context(), c.B().Flushall().Build()).Error(); err != nil {
		t.Fatal(err)
	}
	return ratelimit.New(c, "teste:rl"), c
}

func TestAllow_blocksAfterLimit(t *testing.T) {
	l, _ := newLimiter(t)
	rule := ratelimit.Rule{Name: "t", Limit: 3, Window: time.Minute}

	for i := 1; i <= 3; i++ {
		d, err := l.Allow(t.Context(), "1.2.3.4", rule)
		if err != nil || !d.Allowed {
			t.Fatalf("tentativa %d: %+v, %v", i, d, err)
		}
	}

	d, err := l.Allow(t.Context(), "1.2.3.4", rule)
	if err != nil {
		t.Fatal(err)
	}
	if d.Allowed {
		t.Fatal("4ª tentativa deveria ser bloqueada")
	}
	if d.RetryAfter <= 0 || d.RetryAfter > time.Minute || d.Rule.Name != "t" {
		t.Errorf("decisão = %+v", d)
	}
}

func TestAllow_isPerKey(t *testing.T) {
	l, _ := newLimiter(t)
	rule := ratelimit.Rule{Name: "t", Limit: 1, Window: time.Minute}

	if d, _ := l.Allow(t.Context(), "a", rule); !d.Allowed {
		t.Fatal("a deveria passar")
	}
	if d, _ := l.Allow(t.Context(), "a", rule); d.Allowed {
		t.Fatal("a repetido deveria bloquear")
	}
	if d, _ := l.Allow(t.Context(), "b", rule); !d.Allowed {
		t.Fatal("b não tem relação com a")
	}
}

func TestAllow_windowReopens(t *testing.T) {
	l, _ := newLimiter(t)
	rule := ratelimit.Rule{Name: "t", Limit: 1, Window: 300 * time.Millisecond}

	l.Allow(t.Context(), "a", rule) //nolint:errcheck // só consome a cota
	if d, _ := l.Allow(t.Context(), "a", rule); d.Allowed {
		t.Fatal("deveria bloquear dentro da janela")
	}

	time.Sleep(400 * time.Millisecond)

	if d, err := l.Allow(t.Context(), "a", rule); err != nil || !d.Allowed {
		t.Fatalf("a janela deveria ter reaberto: %+v, %v", d, err)
	}
}

func TestAllow_multipleRules(t *testing.T) {
	l, _ := newLimiter(t)
	short := ratelimit.Rule{Name: "short", Limit: 2, Window: time.Minute}
	long := ratelimit.Rule{Name: "long", Limit: 100, Window: time.Hour}

	for range 2 {
		if d, _ := l.Allow(t.Context(), "a", short, long); !d.Allowed {
			t.Fatal("deveria passar")
		}
	}
	d, err := l.Allow(t.Context(), "a", short, long)
	if err != nil {
		t.Fatal(err)
	}
	if d.Allowed || d.Rule.Name != "short" {
		t.Errorf("decisão = %+v", d)
	}
}

func TestAllow_keyAlwaysExpires(t *testing.T) {
	l, c := newLimiter(t)

	// Chave sem expiração (ex.: criada por outro processo) é consertada, não bloqueia para sempre.
	if err := c.Do(t.Context(), c.B().Set().Key("teste:rl:t:a").Value("99").Build()).Error(); err != nil {
		t.Fatal(err)
	}
	d, err := l.Allow(t.Context(), "a", ratelimit.Rule{Name: "t", Limit: 5, Window: time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if d.Allowed {
		t.Fatal("contagem 100 > limite deveria bloquear")
	}

	ttl, err := c.Do(t.Context(), c.B().Pttl().Key("teste:rl:t:a").Build()).AsInt64()
	if err != nil || ttl <= 0 {
		t.Errorf("PTTL = %d, %v: a chave ficou sem expiração", ttl, err)
	}
}

func TestAllow_valkeyDown(t *testing.T) {
	l, c := newLimiter(t)
	c.Close()

	if _, err := l.Allow(t.Context(), "a", ratelimit.Rule{Name: "t", Limit: 1, Window: time.Minute}); err == nil {
		t.Error("esperava erro com o cliente fechado")
	}
}
