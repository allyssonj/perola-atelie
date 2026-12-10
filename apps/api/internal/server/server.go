package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/riverqueue/river"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/cache"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/config"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/jobs"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/mailer"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/ratelimit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/system"
	"github.com/allyssonj/perola-atelie/apps/api/internal/version"
)

// Run conecta nas dependências, atende HTTP até ctx ser cancelado (SIGINT/SIGTERM)
// e então desliga com calma: /readyz passa a 503, as requisições em andamento
// terminam (até SHUTDOWN_TIMEOUT) e as conexões são fechadas.
func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	pool, err := database.Open(ctx, cfg.DatabaseURL, database.Options{ApplicationName: "perola-api"})
	if err != nil {
		return err
	}
	defer pool.Close()

	valkey, err := cache.Open(ctx, cfg.ValkeyURL)
	if err != nil {
		return err
	}
	defer valkey.Close()

	smtp, err := mailer.NewSMTP(mailer.SMTPOptionsFrom(cfg))
	if err != nil {
		return err
	}

	// Tarefas em segundo plano (e-mails): os workers precisam existir antes do cliente.
	store := contact.NewStore(pool)
	workers := river.NewWorkers()
	river.AddWorker(workers, &contact.NotifyWorker{
		Store:    store,
		Mailer:   smtp,
		To:       cfg.ContactNotifyTo,
		Location: cfg.Location(),
	})
	queue, err := jobs.New(pool, workers, logger, jobs.Options{})
	if err != nil {
		return err
	}

	sys := system.New(system.Options{
		Environment: cfg.Env,
		Version:     version.Version,
		Database:    pool,
		Cache:       valkey,
		Clock:       dbgen.New(pool),
		Logger:      logger,
	})
	contactService := contact.NewService(contact.ServiceOptions{
		Pool:      pool,
		Store:     store,
		Limiter:   ratelimit.New(valkey, "perola:rl"),
		Jobs:      queue,
		IPHashKey: []byte(cfg.IPHashSecret),
		Logger:    logger,
	})

	handler, err := NewHandler(HandlerOptions{
		Logger:        logger,
		InternalToken: cfg.InternalToken,
		API: API{
			Handler:  sys,
			Contacts: contact.NewHandler(contactService, logger),
		},
	})
	if err != nil {
		return err
	}

	// A fila não deve parar junto com o sinal: ela termina o que está rodando no desligamento.
	if err := queue.Start(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("server: iniciar fila: %w", err)
	}

	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelWarn),
		// As requisições em andamento não devem morrer junto com o sinal de desligamento.
		BaseContext: func(net.Listener) context.Context { return context.WithoutCancel(ctx) },
	}

	var lc net.ListenConfig
	listener, err := lc.Listen(ctx, "tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("server: escutar em %s: %w", cfg.HTTPAddr, err)
	}
	logger.InfoContext(ctx, "API no ar",
		"addr", listener.Addr().String(),
		"env", cfg.Env,
		"version", version.Version,
	)

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Serve(listener) }()

	select {
	case err := <-serveErr:
		return fmt.Errorf("server: %w", err)
	case <-ctx.Done():
	}

	logger.InfoContext(ctx, "desligando")
	sys.BeginShutdown()

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		_ = srv.Close()
		_ = queue.StopAndCancel(shutdownCtx)
		return fmt.Errorf("server: desligar: %w", err)
	}
	// Com o HTTP fechado ninguém mais enfileira; espera as tarefas em andamento.
	if err := queue.Stop(shutdownCtx); err != nil {
		logger.WarnContext(ctx, "fila não parou a tempo", "error", err)
		_ = queue.StopAndCancel(shutdownCtx)
	}
	if err := <-serveErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server: %w", err)
	}
	logger.InfoContext(ctx, "desligado")
	return nil
}
