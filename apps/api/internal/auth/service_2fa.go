package auth

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/crypto"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
)

// SetupTwoFactor gera um segredo novo, ainda inativo, para o usuário. Chamar de
// novo antes de confirmar troca o segredo pendente.
func (s *Service) SetupTwoFactor(ctx context.Context, p Principal) (TwoFactorSetup, error) {
	if TwoFactorEnabled(p.User) {
		return TwoFactorSetup{}, &ConflictError{Message: "O 2FA já está ligado. Desligue-o antes de configurar de novo."}
	}

	key, err := newTOTPKey(s.opts.TOTPIssuer, p.User.Email)
	if err != nil {
		return TwoFactorSetup{}, err
	}
	setup, err := describeKey(key)
	if err != nil {
		return TwoFactorSetup{}, err
	}
	sealed, err := s.opts.AEAD.Seal([]byte(key.Secret()), []byte(p.User.ID.String()))
	if err != nil {
		return TwoFactorSetup{}, fmt.Errorf("auth: cifrar segredo: %w", err)
	}
	if err := s.q.SetPendingTOTP(ctx, dbgen.SetPendingTOTPParams{ID: p.User.ID, TotpSecretEnc: sealed}); err != nil {
		return TwoFactorSetup{}, fmt.Errorf("auth: gravar segredo: %w", err)
	}
	return TwoFactorSetup(setup), nil
}

// TwoFactorSetup é o que a tela de configuração mostra.
type TwoFactorSetup struct {
	Secret        string
	OTPAuthURL    string
	QRCodeDataURL string
}

// ConfirmTwoFactor liga o 2FA depois de o usuário provar que o aplicativo
// funciona, entrega os códigos de recuperação e libera a sessão restrita.
func (s *Service) ConfirmTwoFactor(ctx context.Context, p Principal, code string) ([]string, error) {
	if err := s.limit(ctx, p.User.ID.String(), sensitiveUserRule, true); err != nil {
		return nil, err
	}

	user, err := s.q.GetUserByID(ctx, p.User.ID)
	if err != nil {
		return nil, ErrUnauthenticated
	}
	if TwoFactorEnabled(user) {
		return nil, &ConflictError{Message: "O 2FA já está ligado."}
	}
	if len(user.TotpSecretEnc) == 0 {
		return nil, &ConflictError{Message: "Comece a configuração do 2FA antes de confirmar."}
	}

	secret, err := s.totpSecret(user)
	if err != nil {
		return nil, err
	}
	step, ok := totpStep(secret, code, s.now())
	if !ok {
		return nil, fieldError("code", "invalid_code", "Código incorreto. Confira o aplicativo e tente de novo.")
	}

	var codes []string
	err = database.InTx(ctx, s.opts.Pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		now := s.now()
		if err := q.EnableTOTP(ctx, dbgen.EnableTOTPParams{ID: user.ID, Now: &now, Step: pgtype.Int8{Int64: step, Valid: true}}); err != nil {
			return fmt.Errorf("auth: ligar 2FA: %w", err)
		}
		var err error
		codes, err = s.replaceRecoveryCodes(ctx, q, user.ID)
		if err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, userEntry("auth.2fa_enabled", user.ID)); err != nil {
			return err
		}
		if p.Session.Restricted {
			if err := q.UnrestrictSession(ctx, p.Session.ID); err != nil {
				return fmt.Errorf("auth: liberar sessão: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.opts.Logger.InfoContext(ctx, "2FA ligado", "event", "auth.2fa_enabled", "user_id", user.ID)
	return codes, nil
}

// DisableTwoFactor desliga o 2FA. Pede a senha e um código (do aplicativo ou de
// recuperação). Não vale quando o 2FA é obrigatório para o usuário.
func (s *Service) DisableTwoFactor(ctx context.Context, p Principal, password, code string) error {
	if p.Access.Require2FA {
		return &ConflictError{Message: "O 2FA é obrigatório para a sua conta e não pode ser desligado."}
	}
	if !TwoFactorEnabled(p.User) {
		return &ConflictError{Message: "O 2FA não está ligado."}
	}
	if err := s.reauthenticate(ctx, p, password, code, true); err != nil {
		return err
	}

	return database.InTx(ctx, s.opts.Pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		now := s.now()
		if err := q.DisableTOTP(ctx, p.User.ID); err != nil {
			return fmt.Errorf("auth: desligar 2FA: %w", err)
		}
		if err := q.DeleteRecoveryCodes(ctx, p.User.ID); err != nil {
			return fmt.Errorf("auth: apagar códigos: %w", err)
		}
		if err := q.RevokeOtherUserSessions(ctx, dbgen.RevokeOtherUserSessionsParams{UserID: p.User.ID, KeepID: p.Session.ID, Now: &now}); err != nil {
			return fmt.Errorf("auth: revogar sessões: %w", err)
		}
		s.opts.Logger.InfoContext(ctx, "2FA desligado", "event", "auth.2fa_disabled", "user_id", p.User.ID)
		return audit.Record(ctx, tx, userEntry("auth.2fa_disabled", p.User.ID))
	})
}

// RegenerateRecoveryCodes troca os códigos de recuperação. Pede a senha e um
// código do aplicativo (um código de recuperação não serve: ele está sendo trocado).
func (s *Service) RegenerateRecoveryCodes(ctx context.Context, p Principal, password, code string) ([]string, error) {
	if !TwoFactorEnabled(p.User) {
		return nil, &ConflictError{Message: "O 2FA não está ligado."}
	}
	if err := s.reauthenticate(ctx, p, password, code, false); err != nil {
		return nil, err
	}

	var codes []string
	err := database.InTx(ctx, s.opts.Pool, func(tx pgx.Tx) error {
		var err error
		codes, err = s.replaceRecoveryCodes(ctx, dbgen.New(tx), p.User.ID)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, userEntry("auth.recovery_codes_regenerated", p.User.ID))
	})
	if err != nil {
		return nil, err
	}
	s.opts.Logger.InfoContext(ctx, "códigos de recuperação renovados", "event", "auth.recovery_codes_regenerated", "user_id", p.User.ID)
	return codes, nil
}

// reauthenticate confere a senha e um código de segundo fator antes de uma ação sensível.
func (s *Service) reauthenticate(ctx context.Context, p Principal, password, code string, allowRecovery bool) error {
	if err := s.limit(ctx, p.User.ID.String(), sensitiveUserRule, true); err != nil {
		return err
	}
	if p.User.PasswordHash == nil {
		return ErrUnauthenticated
	}

	ok, _, err := s.opts.Hasher.Verify(ctx, password, *p.User.PasswordHash)
	if err != nil {
		return fmt.Errorf("auth: verificar senha: %w", err)
	}
	if !ok {
		return fieldError("password", "incorrect_password", "Senha incorreta.")
	}

	valid, err := s.verifySecondFactor(ctx, p.User, code, allowRecovery)
	if err != nil {
		return err
	}
	if !valid {
		return fieldError("code", "invalid_code", "Código incorreto.")
	}
	return nil
}

// replaceRecoveryCodes apaga os códigos antigos e grava 10 novos (só o hash).
// Devolve os códigos em texto: esta é a única vez que eles existem assim.
func (s *Service) replaceRecoveryCodes(ctx context.Context, q *dbgen.Queries, userID uuid.UUID) ([]string, error) {
	if err := q.DeleteRecoveryCodes(ctx, userID); err != nil {
		return nil, fmt.Errorf("auth: apagar códigos: %w", err)
	}
	codes := make([]string, 0, recoveryCodeCount)
	for len(codes) < recoveryCodeCount {
		code, err := crypto.NewRecoveryCode()
		if err != nil {
			return nil, err
		}
		if err := q.InsertRecoveryCode(ctx, dbgen.InsertRecoveryCodeParams{UserID: userID, CodeHash: crypto.HashRecoveryCode(code)}); err != nil {
			if database.IsUniqueViolation(err) {
				continue // colisão improvável; sorteia outro
			}
			return nil, fmt.Errorf("auth: gravar código: %w", err)
		}
		codes = append(codes, code)
	}
	return codes, nil
}
