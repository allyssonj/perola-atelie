// Package cache é a fachada do Valkey (compatível com o protocolo Redis).
package cache

import (
	"context"
	"fmt"

	"github.com/valkey-io/valkey-go"
)

// Client é o cliente do Valkey. Rate limit e desafios de 2FA entram nas fases seguintes.
type Client struct {
	valkey.Client
}

// Open conecta e confirma que o servidor responde. A URL aceita os esquemas
// valkey://, redis:// e rediss://.
func Open(ctx context.Context, url string) (*Client, error) {
	opts, err := valkey.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("cache: VALKEY_URL inválida: %w", err)
	}
	// Sem cache do lado do cliente: simplifica e funciona em qualquer versão do servidor.
	opts.DisableCache = true

	client, err := valkey.NewClient(opts)
	if err != nil {
		return nil, fmt.Errorf("cache: conectar: %w", err)
	}

	c := &Client{Client: client}
	if err := c.Ping(ctx); err != nil {
		client.Close()
		return nil, err
	}
	return c, nil
}

// Ping confirma que o servidor responde.
func (c *Client) Ping(ctx context.Context) error {
	if err := c.Do(ctx, c.B().Ping().Build()).Error(); err != nil {
		return fmt.Errorf("cache: ping: %w", err)
	}
	return nil
}
