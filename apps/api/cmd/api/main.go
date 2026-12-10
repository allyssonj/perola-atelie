// Comando api: servidor HTTP e tarefas de operação da API da Pérola Ateliê.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"text/tabwriter"
	"time"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/config"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/server"
	"github.com/allyssonj/perola-atelie/apps/api/internal/version"
)

const usage = `Uso: api <comando>

Comandos:
  serve                 sobe o servidor HTTP
  migrate [up|down|status]
                        aplica (padrão), desfaz a última ou lista as migrações
  seed                  cria o super admin (SEED_SUPER_ADMIN_NAME/EMAIL) como convite pendente
  admin reset-access <e-mail>
                        saída de emergência: desliga o 2FA, encerra sessões e imprime um link de nova senha
  healthcheck           consulta /healthz do próprio servidor (usado pelo Docker)
  version               mostra a versão
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}

	var err error
	switch args[0] {
	case "serve":
		err = serve(ctx)
	case "migrate":
		err = migrate(ctx, args[1:], stdout)
	case "seed":
		err = seed(ctx, stdout)
	case "admin":
		err = adminCommand(ctx, args[1:], stdout)
	case "healthcheck":
		err = healthcheck(ctx)
	case "version":
		_, _ = fmt.Fprintln(stdout, version.Version)
	case "help", "-h", "--help":
		_, _ = fmt.Fprint(stdout, usage)
	default:
		_, _ = fmt.Fprintf(stderr, "comando desconhecido: %q\n\n%s", args[0], usage)
		return 2
	}

	if err != nil {
		_, _ = fmt.Fprintf(stderr, "erro: %v\n", err)
		return 1
	}
	return 0
}

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	level, _ := config.ParseLogLevel(cfg.LogLevel)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)

	return server.Run(ctx, cfg, logger)
}

func migrate(ctx context.Context, args []string, stdout io.Writer) error {
	action := "up"
	if len(args) > 0 {
		action = args[0]
	}

	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL não definida")
	}

	m, err := database.NewMigrator(url, migrationsFS())
	if err != nil {
		return err
	}
	defer func() { _ = m.Close() }()

	switch action {
	case "up":
		applied, err := m.Up(ctx)
		if err != nil {
			return err
		}
		if len(applied) == 0 {
			_, _ = fmt.Fprintln(stdout, "banco já está atualizado")
			return nil
		}
		_, _ = fmt.Fprintf(stdout, "migrações aplicadas: %v\n", applied)
	case "down":
		reverted, err := m.Down(ctx)
		if err != nil {
			return err
		}
		_, _ = fmt.Fprintf(stdout, "migração desfeita: %v\n", reverted)
	case "status":
		status, err := m.Status(ctx)
		if err != nil {
			return err
		}
		tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "VERSÃO\tARQUIVO\tSITUAÇÃO")
		for _, s := range status {
			state := "pendente"
			if s.State == "applied" {
				state = "aplicada em " + s.AppliedAt.UTC().Format(time.RFC3339)
			}
			_, _ = fmt.Fprintf(tw, "%d\t%s\t%s\n", s.Source.Version, s.Source.Path, state)
		}
		return tw.Flush()
	default:
		return fmt.Errorf("migrate: ação desconhecida %q (use up, down ou status)", action)
	}
	return nil
}

// healthcheck existe porque a imagem final não tem curl nem shell.
func healthcheck(ctx context.Context) error {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	host := addr
	if strings.HasPrefix(addr, ":") {
		host = "127.0.0.1" + addr
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	// O endereço vem de HTTP_ADDR, a configuração do próprio servidor: não é entrada de usuário.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+host+"/healthz", nil) //nolint:gosec // ver comentário acima
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // mesmo endereço local de HTTP_ADDR
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz respondeu %d", resp.StatusCode)
	}
	return nil
}
