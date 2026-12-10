package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/config"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/server"
)

// seed garante o super admin (SEED_SUPER_ADMIN_NAME e SEED_SUPER_ADMIN_EMAIL).
func seed(ctx context.Context, stdout io.Writer) error {
	name, email := os.Getenv("SEED_SUPER_ADMIN_NAME"), os.Getenv("SEED_SUPER_ADMIN_EMAIL")
	if name == "" || email == "" {
		return errors.New("defina SEED_SUPER_ADMIN_NAME e SEED_SUPER_ADMIN_EMAIL")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := database.Open(ctx, cfg.DatabaseURL, database.Options{ApplicationName: "perola-seed"})
	if err != nil {
		return err
	}
	defer pool.Close()

	svc, err := server.NewAuthAdmin(cfg, pool)
	if err != nil {
		return err
	}
	result, err := svc.Seed(ctx, name, email, cfg.AdminURL)
	if err != nil {
		return err
	}

	switch result.InviteURL {
	case "":
		_, _ = fmt.Fprintf(stdout, "O super admin %s já está ativo. Nada a fazer.\n", result.User.Email)
	default:
		verb := "reenviado para"
		if result.Created {
			verb = "criado para"
		}
		_, _ = fmt.Fprintf(stdout, "Convite %s %s (válido por 72 horas).\n\n", verb, result.User.Email)
		_, _ = fmt.Fprintf(stdout, "Link para definir a senha (aparece só agora; não é guardado):\n  %s\n\n", result.InviteURL)
		_, _ = fmt.Fprintln(stdout, "O e-mail do convite sai assim que o servidor (api serve) estiver no ar.")
	}
	return nil
}

// adminCommand trata `api admin <subcomando>`.
func adminCommand(ctx context.Context, args []string, stdout io.Writer) error {
	if len(args) == 0 || args[0] != "reset-access" {
		return errors.New("uso: api admin reset-access <e-mail>")
	}
	if len(args) != 2 {
		return errors.New("uso: api admin reset-access <e-mail>")
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	pool, err := database.Open(ctx, cfg.DatabaseURL, database.Options{ApplicationName: "perola-admin"})
	if err != nil {
		return err
	}
	defer pool.Close()

	svc, err := server.NewAuthAdmin(cfg, pool)
	if err != nil {
		return err
	}
	result, err := svc.ResetAccess(ctx, args[1], cfg.AdminURL)
	if err != nil {
		return err
	}

	kind := "redefinição de senha, válido por 30 minutos"
	if result.Invite {
		kind = "convite, válido por 72 horas"
	}
	_, _ = fmt.Fprintf(stdout, "Acesso de %s recuperado: 2FA desligado, bloqueio removido e todas as sessões encerradas.\n\n", result.User.Email)
	_, _ = fmt.Fprintf(stdout, "Link de %s (aparece só agora; não é guardado nem enviado por e-mail):\n  %s\n\n", kind, result.LinkURL)
	if result.User.IsSuperAdmin {
		_, _ = fmt.Fprintln(stdout, "No próximo login o 2FA será exigido de novo (obrigatório para o super admin).")
	}
	return nil
}
