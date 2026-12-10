package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/catalog"
	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
	"github.com/allyssonj/perola-atelie/apps/api/internal/dashboard"
	"github.com/allyssonj/perola-atelie/apps/api/internal/inventory"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/cache"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/config"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/crypto"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/jobs"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/mailer"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/ratelimit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/storage"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
	"github.com/allyssonj/perola-atelie/apps/api/internal/retention"
	"github.com/allyssonj/perola-atelie/apps/api/internal/suppliers"
	"github.com/allyssonj/perola-atelie/apps/api/internal/system"
	"github.com/allyssonj/perola-atelie/apps/api/internal/users"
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
	aead, err := newAEAD(cfg)
	if err != nil {
		return err
	}
	river.AddWorker(workers, &auth.EmailWorker{
		Queries:  dbgen.New(pool),
		Mailer:   smtp,
		AEAD:     aead,
		AdminURL: cfg.AdminURL,
	})
	files, err := newStorage(cfg)
	if err != nil {
		return err
	}
	river.AddWorker(workers, &catalog.RevalidateWorker{
		Cache: catalog.NewCache(valkey), URL: cfg.WebRevalidateURL, Token: cfg.WebRevalidateToken,
	})
	river.AddWorker(workers, &catalog.DeleteObjectWorker{Storage: files})
	river.AddWorker(workers, &catalog.SweepWorker{Storage: files, DB: pool})
	river.AddWorker(workers, &retention.Worker{DB: pool, Logger: logger})
	queue, err := jobs.New(pool, workers, logger, jobs.Options{
		Periodic: append(catalog.PeriodicJobs(), retention.PeriodicJobs()...),
	})
	if err != nil {
		return err
	}

	limiter := ratelimit.New(valkey, "perola:rl")
	authService := auth.NewService(auth.Options{
		Pool:        pool,
		Hasher:      crypto.NewHasher(argon2Params(cfg), cfg.Argon2MaxConcurrency),
		AEAD:        aead,
		Limiter:     limiter,
		Challenges:  auth.NewValkeyChallenges(valkey, "perola:auth"),
		Jobs:        queue,
		Logger:      logger,
		IdleTTL:     cfg.SessionIdleTTL,
		AbsoluteTTL: cfg.SessionAbsoluteTTL,
		TOTPIssuer:  cfg.TOTPIssuer,
	})
	spec, err := apigen.GetSpec()
	if err != nil {
		return fmt.Errorf("server: ler o OpenAPI: %w", err)
	}
	authRules, err := auth.RulesFromSpec(spec)
	if err != nil {
		return err
	}
	permissions, err := rbac.Catalog(spec)
	if err != nil {
		return err
	}
	if err := rbac.Sync(ctx, pool, permissions); err != nil {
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
		Limiter:   limiter,
		Jobs:      queue,
		IPHashKey: []byte(cfg.IPHashSecret),
		Logger:    logger,
	})

	catalogService := catalog.NewService(catalog.Options{
		Pool: pool, Storage: files, Cache: valkey, Jobs: queue, Logger: logger,
	})
	handler, err := NewHandler(HandlerOptions{
		Logger:        logger,
		InternalToken: cfg.InternalToken,
		API: NewAPI(Modules{
			System:       sys,
			Auth:         auth.NewHandler(authService, logger),
			Contact:      contact.NewHandler(contactService, logger),
			ContactAdmin: contact.NewAdminHandler(pool, cfg.Location()),
			RBAC:         rbac.NewHandler(pool),
			Users:        users.NewHandler(pool, authService),
			Audit:        audit.NewHandler(pool, cfg.Location()),
			Suppliers:    suppliers.NewHandler(pool),
			Catalog:      catalog.NewHandler(catalogService),
			Inventory:    inventory.NewHandler(inventory.NewService(pool, catalogService, cfg.Location())),
			Dashboard:    dashboard.NewHandler(pool, valkey, "perola:dashboard", cfg.Location(), logger),
		}),
		Middlewares: []apigen.MiddlewareFunc{auth.Middleware(authService, authRules)},
	})
	if err != nil {
		return err
	}

	// Em desenvolvimento a própria API serve as fotos, sem token (como o domínio
	// público do R2 em produção).
	if disk, ok := files.(*storage.Disk); ok {
		root := http.NewServeMux()
		root.Handle("GET /media/", httpx.SecureHeaders(disk.Handler("/media/")))
		root.Handle("/", handler)
		handler = root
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

// newStorage escolhe onde as fotos ficam.
func newStorage(cfg config.Config) (storage.Storage, error) {
	if cfg.StorageDriver == config.StorageR2 {
		return storage.NewR2(storage.R2Options{
			AccountID: cfg.R2AccountID, Bucket: cfg.R2Bucket, AccessKeyID: cfg.R2AccessKeyID,
			SecretAccessKey: cfg.R2SecretAccessKey, PublicURL: cfg.MediaPublicURL,
		}), nil
	}
	return storage.NewDisk(cfg.StorageDiskPath, cfg.MediaPublicURL)
}

// argon2Params converte a configuração nos parâmetros do Argon2id.
func argon2Params(cfg config.Config) crypto.Argon2Params {
	return crypto.Argon2Params{MemoryKiB: cfg.Argon2MemoryKiB, Time: cfg.Argon2Time, Parallelism: cfg.Argon2Parallelism}
}

// newAEAD cria o cifrador de segredos (TOTP e tokens de e-mail) a partir de ENCRYPTION_KEY.
func newAEAD(cfg config.Config) (*crypto.AEAD, error) {
	key, err := crypto.ParseKey(cfg.EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("server: ENCRYPTION_KEY: %w", err)
	}
	return crypto.NewAEAD(key)
}

// NewAuthAdmin monta o Service de autenticação para os comandos de terminal
// (`api seed`, `api admin reset-access`): sem rede, só o que acessa o banco e a fila.
func NewAuthAdmin(cfg config.Config, pool *pgxpool.Pool) (*auth.Service, error) {
	aead, err := newAEAD(cfg)
	if err != nil {
		return nil, err
	}
	queue, err := jobs.NewInsertOnly(pool)
	if err != nil {
		return nil, err
	}
	return auth.NewService(auth.Options{Pool: pool, AEAD: aead, Jobs: queue}), nil
}
