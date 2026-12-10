package auth

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/crypto"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/jobs"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/ratelimit"
)

// Status das contas (coluna users.status).
const (
	StatusPending  = "pending"
	StatusActive   = "active"
	StatusInactive = "inactive"
)

// Tipos de token (coluna user_tokens.kind).
const (
	TokenInvite        = "invite"
	TokenPasswordReset = "password_reset"
)

const (
	inviteTTL        = 72 * time.Hour
	passwordResetTTL = 30 * time.Minute

	recoveryCodeCount = 10

	// Falhas seguidas até o primeiro bloqueio; depois o bloqueio dobra, até o teto.
	lockAfterFailures = 5
	maxLockDuration   = 30 * time.Minute

	// Não gravamos a sessão a cada requisição: só quando o último uso passou disto.
	touchInterval = time.Minute
)

// Limites de tentativas. Janela fixa, contada no Valkey.
var (
	loginIPRules = []ratelimit.Rule{{Name: "auth:login:ip", Limit: 20, Window: 10 * time.Minute}}
	// A chave é e-mail + IP: só por e-mail, qualquer um trancaria a conta alheia
	// por um dia. Tentativas de vários IPs esbarram no bloqueio da conta.
	loginEmailRules = []ratelimit.Rule{
		{Name: "auth:login:email:10m", Limit: 8, Window: 10 * time.Minute},
		{Name: "auth:login:email:24h", Limit: 40, Window: 24 * time.Hour},
	}
	twoFactorIPRules  = []ratelimit.Rule{{Name: "auth:2fa:ip", Limit: 30, Window: 10 * time.Minute}}
	forgotIPRules     = []ratelimit.Rule{{Name: "auth:forgot:ip", Limit: 10, Window: time.Hour}}
	forgotEmailRules  = []ratelimit.Rule{{Name: "auth:forgot:email", Limit: 3, Window: time.Hour}}
	tokenIPRules      = []ratelimit.Rule{{Name: "auth:token:ip", Limit: 10, Window: 10 * time.Minute}}
	sensitiveUserRule = []ratelimit.Rule{{Name: "auth:sensitive:user", Limit: 10, Window: 10 * time.Minute}}
)

// Limiter é o que o Service usa do limitador de taxa.
type Limiter interface {
	Allow(ctx context.Context, key string, rules ...ratelimit.Rule) (ratelimit.Decision, error)
}

// ClientMeta descreve de onde veio a requisição.
type ClientMeta struct {
	IP        string
	UserAgent string
}

func (m ClientMeta) addr() *netip.Addr {
	addr, err := netip.ParseAddr(m.IP)
	if err != nil {
		return nil
	}
	addr = addr.Unmap()
	return &addr
}

func (m ClientMeta) agent() *string {
	ua := strings.ToValidUTF8(m.UserAgent, "")
	if ua == "" {
		return nil
	}
	if len(ua) > 512 {
		ua = ua[:512]
	}
	return &ua
}

// Options reúne as dependências do Service.
type Options struct {
	Pool       *pgxpool.Pool
	Hasher     *crypto.Hasher
	AEAD       *crypto.AEAD
	Limiter    Limiter
	Challenges Challenges
	Jobs       jobs.Enqueuer
	Logger     *slog.Logger
	// IdleTTL e AbsoluteTTL são os prazos da sessão (8 h sem uso, 7 dias no total).
	IdleTTL     time.Duration
	AbsoluteTTL time.Duration
	// TOTPIssuer é o nome mostrado no aplicativo autenticador.
	TOTPIssuer string
	// Now é injetável nos testes.
	Now func() time.Time
}

// Service reúne as regras de autenticação.
type Service struct {
	opts Options
	q    *dbgen.Queries
}

// NewService cria o Service.
func NewService(opts Options) *Service {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	if opts.Logger == nil {
		opts.Logger = slog.Default()
	}
	if opts.TOTPIssuer == "" {
		opts.TOTPIssuer = "Pérola Ateliê"
	}
	return &Service{opts: opts, q: dbgen.New(opts.Pool)}
}

func (s *Service) now() time.Time { return s.opts.Now().UTC() }

// limit conta uma tentativa. failClosed: se o Valkey falhar, nega (login) em vez de liberar.
func (s *Service) limit(ctx context.Context, key string, rules []ratelimit.Rule, failClosed bool) error {
	decision, err := s.opts.Limiter.Allow(ctx, key, rules...)
	if err != nil {
		if failClosed {
			return fmt.Errorf("auth: limitador indisponível: %w", err)
		}
		s.opts.Logger.WarnContext(ctx, "limite de taxa indisponível, seguindo sem limite", "error", err)
		return nil
	}
	if !decision.Allowed {
		return &RateLimitedError{RetryAfter: decision.RetryAfter}
	}
	return nil
}

// userEntry é um registro em que a própria pessoa é autora e alvo.
func userEntry(action string, userID uuid.UUID) audit.Entry {
	return audit.Entry{Actor: userID, Action: action, EntityType: "user", EntityID: userID}
}

// auditLog grava fora de transação: falhar aqui não desfaz o que já aconteceu.
func (s *Service) auditLog(ctx context.Context, entry audit.Entry) {
	if err := audit.Record(ctx, s.opts.Pool, entry); err != nil {
		s.opts.Logger.ErrorContext(ctx, "registrar auditoria", "action", entry.Action, "error", err)
	}
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// ------------------------------------------------------------------- login

// LoginStatus diz o próximo passo depois de e-mail e senha corretos.
type LoginStatus string

// Resultados possíveis do login.
const (
	LoginAuthenticated        LoginStatus = "authenticated"
	LoginTwoFactorRequired    LoginStatus = "two_factor_required"
	LoginTwoFactorSetupNeeded LoginStatus = "two_factor_setup_required"
)

// SessionGrant é a sessão recém-criada. O token só existe aqui.
type SessionGrant struct {
	Token     string
	ExpiresAt time.Time
}

// LoginResult é o resultado do login (ou da segunda etapa).
type LoginResult struct {
	Status      LoginStatus
	Session     *SessionGrant
	ChallengeID string
	User        *dbgen.User
	Access      Access
}

// TwoFactorEnabled diz se o usuário já tem o 2FA ligado.
func TwoFactorEnabled(u dbgen.User) bool { return u.TotpEnabledAt != nil }

// Login confere e-mail e senha.
func (s *Service) Login(ctx context.Context, email, password string, meta ClientMeta) (LoginResult, error) {
	email = normalizeEmail(email)

	if meta.IP != "" {
		if err := s.limit(ctx, meta.IP, loginIPRules, true); err != nil {
			return LoginResult{}, err
		}
	}
	if err := s.limit(ctx, email+"|"+meta.IP, loginEmailRules, true); err != nil {
		return LoginResult{}, err
	}

	user, err := s.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) {
		return LoginResult{}, s.rejectUnknown(ctx, password)
	}
	if err != nil {
		return LoginResult{}, fmt.Errorf("auth: buscar usuário: %w", err)
	}

	now := s.now()
	locked := user.LockedUntil != nil && user.LockedUntil.After(now)
	if user.Status != StatusActive || user.PasswordHash == nil || locked {
		// Mesma resposta e mesmo gasto de tempo de uma senha errada.
		return LoginResult{}, s.rejectUnknown(ctx, password)
	}

	access, err := LoadAccess(ctx, s.q, user.ID)
	if err != nil {
		return LoginResult{}, err
	}
	if !access.CanSignIn() {
		return LoginResult{}, s.rejectUnknown(ctx, password)
	}

	ok, rehash, err := s.opts.Hasher.Verify(ctx, password, *user.PasswordHash)
	if err != nil {
		return LoginResult{}, fmt.Errorf("auth: verificar senha: %w", err)
	}
	if !ok {
		s.registerFailure(ctx, user)
		return LoginResult{}, ErrInvalidCredentials
	}

	if rehash {
		s.rehash(ctx, user.ID, password)
	}

	switch {
	case TwoFactorEnabled(user):
		id, err := s.opts.Challenges.Create(ctx, user.ID)
		if err != nil {
			return LoginResult{}, err
		}
		return LoginResult{Status: LoginTwoFactorRequired, ChallengeID: id}, nil

	case access.Require2FA:
		// 2FA exigido e ainda não configurado: sessão restrita, só para configurar.
		grant, err := s.finishLogin(ctx, user, true, meta)
		if err != nil {
			return LoginResult{}, err
		}
		return LoginResult{Status: LoginTwoFactorSetupNeeded, Session: &grant, User: &user, Access: access}, nil

	default:
		grant, err := s.finishLogin(ctx, user, false, meta)
		if err != nil {
			return LoginResult{}, err
		}
		return LoginResult{Status: LoginAuthenticated, Session: &grant, User: &user, Access: access}, nil
	}
}

// rejectUnknown gasta o tempo de uma verificação e devolve o erro genérico.
func (s *Service) rejectUnknown(ctx context.Context, password string) error {
	if err := s.opts.Hasher.Dummy(ctx, password); err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	return ErrInvalidCredentials
}

// registerFailure soma a falha e, passado o limite, bloqueia por um tempo crescente
// (nunca para sempre: bloqueio permanente viraria forma de derrubar a conta de alguém).
func (s *Service) registerFailure(ctx context.Context, user dbgen.User) {
	count, err := s.q.RegisterLoginFailure(ctx, user.ID)
	if err != nil {
		s.opts.Logger.ErrorContext(ctx, "registrar falha de login", "user_id", user.ID, "error", err)
		return
	}
	s.opts.Logger.InfoContext(ctx, "falha de login", "event", "auth.login_failed", "user_id", user.ID, "failures", count)
	// Ninguém está logado: o registro não tem autor, só a conta visada.
	s.auditLog(ctx, audit.Entry{Action: "auth.login_failed", EntityType: "user", EntityID: user.ID})

	if d := lockDuration(int(count)); d > 0 {
		until := s.now().Add(d)
		if err := s.q.LockUserUntil(ctx, dbgen.LockUserUntilParams{ID: user.ID, LockedUntil: &until}); err != nil {
			s.opts.Logger.ErrorContext(ctx, "bloquear usuário", "user_id", user.ID, "error", err)
		}
	}
}

// lockDuration: 0 até 4 falhas; depois 1, 2, 4, 8, 16 minutos e teto de 30.
func lockDuration(failures int) time.Duration {
	if failures < lockAfterFailures {
		return 0
	}
	shift := failures - lockAfterFailures
	if shift > 5 {
		return maxLockDuration
	}
	return min(time.Duration(1<<shift)*time.Minute, maxLockDuration)
}

func (s *Service) rehash(ctx context.Context, userID uuid.UUID, password string) {
	hash, err := s.opts.Hasher.Hash(ctx, password)
	if err == nil {
		err = s.q.UpdatePasswordHash(ctx, dbgen.UpdatePasswordHashParams{ID: userID, PasswordHash: &hash})
	}
	if err != nil {
		// Não impede o login: o hash antigo continua válido.
		s.opts.Logger.WarnContext(ctx, "não foi possível refazer o hash da senha", "user_id", userID, "error", err)
	}
}

// finishLogin zera as falhas e cria a sessão.
func (s *Service) finishLogin(ctx context.Context, user dbgen.User, restricted bool, meta ClientMeta) (SessionGrant, error) {
	now := s.now()
	if err := s.q.RegisterLoginSuccess(ctx, dbgen.RegisterLoginSuccessParams{ID: user.ID, Now: &now}); err != nil {
		return SessionGrant{}, fmt.Errorf("auth: registrar login: %w", err)
	}
	grant, err := s.newSession(ctx, s.q, user.ID, restricted, meta)
	if err != nil {
		return SessionGrant{}, err
	}
	s.opts.Logger.InfoContext(ctx, "login", "event", "auth.login", "user_id", user.ID, "restricted", restricted)
	s.auditLog(ctx, userEntry("auth.login", user.ID))
	return grant, nil
}

func (s *Service) newSession(ctx context.Context, q *dbgen.Queries, userID uuid.UUID, restricted bool, meta ClientMeta) (SessionGrant, error) {
	token, hash, err := crypto.NewToken()
	if err != nil {
		return SessionGrant{}, err
	}
	now := s.now()
	expires := now.Add(s.opts.AbsoluteTTL)
	idle := minTime(now.Add(s.opts.IdleTTL), expires)

	_, err = q.CreateSession(ctx, dbgen.CreateSessionParams{
		UserID:        userID,
		TokenHash:     hash,
		ExpiresAt:     expires,
		IdleExpiresAt: idle,
		Restricted:    restricted,
		Ip:            meta.addr(),
		UserAgent:     meta.agent(),
	})
	if err != nil {
		return SessionGrant{}, fmt.Errorf("auth: criar sessão: %w", err)
	}
	return SessionGrant{Token: token, ExpiresAt: expires}, nil
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

// LoginTwoFactor conclui o login com o código do aplicativo ou um código de recuperação.
func (s *Service) LoginTwoFactor(ctx context.Context, challengeID, code string, meta ClientMeta) (LoginResult, error) {
	if meta.IP != "" {
		if err := s.limit(ctx, meta.IP, twoFactorIPRules, true); err != nil {
			return LoginResult{}, err
		}
	}

	userID, err := s.opts.Challenges.Attempt(ctx, challengeID)
	if errors.Is(err, ErrChallengeInvalid) {
		return LoginResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, err
	}

	user, err := s.q.GetUserByID(ctx, userID)
	if err != nil {
		return LoginResult{}, ErrInvalidCredentials
	}
	now := s.now()
	if user.Status != StatusActive || !TwoFactorEnabled(user) || (user.LockedUntil != nil && user.LockedUntil.After(now)) {
		return LoginResult{}, ErrInvalidCredentials
	}

	access, err := LoadAccess(ctx, s.q, user.ID)
	if err != nil {
		return LoginResult{}, err
	}
	if !access.CanSignIn() {
		return LoginResult{}, ErrInvalidCredentials
	}

	ok, err := s.verifySecondFactor(ctx, user, code, true)
	if err != nil {
		return LoginResult{}, err
	}
	if !ok {
		s.registerFailure(ctx, user)
		return LoginResult{}, ErrInvalidCredentials
	}

	if err := s.opts.Challenges.Done(ctx, challengeID); err != nil {
		s.opts.Logger.WarnContext(ctx, "encerrar desafio", "error", err)
	}
	grant, err := s.finishLogin(ctx, user, false, meta)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Status: LoginAuthenticated, Session: &grant, User: &user, Access: access}, nil
}

// verifySecondFactor confere um código TOTP (6 dígitos) ou, se permitido, de recuperação.
// Cada código vale uma única vez.
func (s *Service) verifySecondFactor(ctx context.Context, user dbgen.User, code string, allowRecovery bool) (bool, error) {
	code = strings.TrimSpace(code)
	compact := strings.ReplaceAll(code, " ", "")

	if looksLikeTOTP(compact) {
		secret, err := s.totpSecret(user)
		if err != nil {
			return false, err
		}
		step, ok := totpStep(secret, compact, s.now())
		if !ok {
			return false, nil
		}
		rows, err := s.q.ConsumeTOTPStep(ctx, dbgen.ConsumeTOTPStepParams{ID: user.ID, Step: pgtype.Int8{Int64: step, Valid: true}})
		if err != nil {
			return false, fmt.Errorf("auth: registrar passo TOTP: %w", err)
		}
		return rows == 1, nil
	}

	if !allowRecovery || code == "" {
		return false, nil
	}
	rows, err := s.q.UseRecoveryCode(ctx, dbgen.UseRecoveryCodeParams{
		UserID:   user.ID,
		CodeHash: crypto.HashRecoveryCode(code),
		Now:      ptr(s.now()),
	})
	if err != nil {
		return false, fmt.Errorf("auth: usar código de recuperação: %w", err)
	}
	return rows == 1, nil
}

func (s *Service) totpSecret(user dbgen.User) (string, error) {
	if len(user.TotpSecretEnc) == 0 {
		return "", errors.New("auth: usuário sem segredo TOTP")
	}
	plain, err := s.opts.AEAD.Open(user.TotpSecretEnc, []byte(user.ID.String()))
	if err != nil {
		return "", fmt.Errorf("auth: segredo TOTP: %w", err)
	}
	return string(plain), nil
}

func ptr[T any](v T) *T { return &v }

// ------------------------------------------------------------------ sessão

// Authenticate resolve o token de sessão. Qualquer problema (token desconhecido,
// revogado, vencido, usuário inativo) vira ErrUnauthenticated.
func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	if token == "" || len(token) > 256 {
		return Principal{}, ErrUnauthenticated
	}

	session, err := s.q.GetSessionByTokenHash(ctx, crypto.HashToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUnauthenticated
	}
	if err != nil {
		return Principal{}, fmt.Errorf("auth: buscar sessão: %w", err)
	}

	now := s.now()
	if session.RevokedAt != nil || !session.ExpiresAt.After(now) || !session.IdleExpiresAt.After(now) {
		return Principal{}, ErrUnauthenticated
	}

	user, err := s.q.GetUserByID(ctx, session.UserID)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && user.Status != StatusActive) {
		return Principal{}, ErrUnauthenticated
	}
	if err != nil {
		return Principal{}, fmt.Errorf("auth: buscar usuário: %w", err)
	}

	access, err := LoadAccess(ctx, s.q, user.ID)
	if err != nil {
		return Principal{}, err
	}
	if !access.CanSignIn() {
		return Principal{}, ErrUnauthenticated
	}
	// Role passou a exigir 2FA com a sessão aberta: vira restrita até configurar.
	session.Restricted = session.Restricted || (access.Require2FA && !TwoFactorEnabled(user))

	if now.Sub(session.LastSeenAt) > touchInterval {
		idle := minTime(now.Add(s.opts.IdleTTL), session.ExpiresAt)
		if err := s.q.TouchSession(ctx, dbgen.TouchSessionParams{ID: session.ID, Now: now, IdleExpiresAt: idle}); err != nil {
			s.opts.Logger.WarnContext(ctx, "renovar sessão", "session_id", session.ID, "error", err)
		} else {
			session.LastSeenAt, session.IdleExpiresAt = now, idle
		}
	}
	return Principal{User: user, Session: session, Access: access}, nil
}

// Logout encerra a sessão atual.
func (s *Service) Logout(ctx context.Context, p Principal) error {
	_, err := s.q.RevokeSession(ctx, dbgen.RevokeSessionParams{ID: p.Session.ID, UserID: p.User.ID, Now: ptr(s.now())})
	if err != nil {
		return fmt.Errorf("auth: encerrar sessão: %w", err)
	}
	s.opts.Logger.InfoContext(ctx, "logout", "event", "auth.logout", "user_id", p.User.ID)
	s.auditLog(ctx, userEntry("auth.logout", p.User.ID))
	return nil
}

// SessionSummary é uma sessão aberta, como a pessoa a vê em "Minha conta".
type SessionSummary struct {
	ID         uuid.UUID
	CreatedAt  time.Time
	LastSeenAt time.Time
	ExpiresAt  time.Time
	IP         *string
	UserAgent  *string
	Current    bool
}

// ListSessions devolve as sessões abertas do usuário, a mais recente primeiro.
func (s *Service) ListSessions(ctx context.Context, p Principal) ([]SessionSummary, error) {
	rows, err := s.q.ListActiveSessions(ctx, dbgen.ListActiveSessionsParams{UserID: p.User.ID, Now: s.now()})
	if err != nil {
		return nil, fmt.Errorf("auth: listar sessões: %w", err)
	}
	out := make([]SessionSummary, 0, len(rows))
	for _, r := range rows {
		item := SessionSummary{
			ID: r.ID, CreatedAt: r.CreatedAt, LastSeenAt: r.LastSeenAt,
			ExpiresAt: minTime(r.ExpiresAt, r.IdleExpiresAt), UserAgent: r.UserAgent,
			Current: r.ID == p.Session.ID,
		}
		if r.Ip != nil {
			ip := r.Ip.String()
			item.IP = &ip
		}
		out = append(out, item)
	}
	return out, nil
}

// RevokeSession encerra uma sessão do próprio usuário.
func (s *Service) RevokeSession(ctx context.Context, p Principal, id uuid.UUID) error {
	rows, err := s.q.RevokeSession(ctx, dbgen.RevokeSessionParams{ID: id, UserID: p.User.ID, Now: ptr(s.now())})
	if err != nil {
		return fmt.Errorf("auth: encerrar sessão: %w", err)
	}
	if rows == 0 {
		return ErrNotFound
	}
	s.auditLog(ctx, userEntry("auth.session_revoked", p.User.ID))
	return nil
}

// ----------------------------------------------------------------- tokens

// issueToken cria um token de convite ou redefinição, cancela os anteriores do
// mesmo tipo e enfileira o e-mail, tudo na transação recebida.
func (s *Service) issueToken(ctx context.Context, tx pgx.Tx, user dbgen.User, kind string, ttl time.Duration, meta ClientMeta) (string, error) {
	q := dbgen.New(tx)
	now := s.now()

	if err := q.InvalidateUserTokens(ctx, dbgen.InvalidateUserTokensParams{UserID: user.ID, Kind: kind, Now: &now}); err != nil {
		return "", fmt.Errorf("auth: cancelar tokens anteriores: %w", err)
	}
	token, hash, err := crypto.NewToken()
	if err != nil {
		return "", err
	}
	if _, err := q.CreateUserToken(ctx, dbgen.CreateUserTokenParams{
		UserID: user.ID, Kind: kind, TokenHash: hash, ExpiresAt: now.Add(ttl), RequestedIp: meta.addr(),
	}); err != nil {
		return "", fmt.Errorf("auth: criar token: %w", err)
	}
	return token, nil
}

// ------------------------------------------------------ esqueci minha senha

// ForgotPassword envia o link de redefinição se existir uma conta ativa com o
// e-mail. O chamador responde sempre a mesma coisa, exista a conta ou não.
func (s *Service) ForgotPassword(ctx context.Context, email string, meta ClientMeta) error {
	email = normalizeEmail(email)
	if email == "" {
		return fieldError("email", "required", "Informe o e-mail.")
	}

	if meta.IP != "" {
		if err := s.limit(ctx, meta.IP, forgotIPRules, false); err != nil {
			return err
		}
	}
	if err := s.limit(ctx, email, forgotEmailRules, false); err != nil {
		return err
	}

	user, err := s.q.GetUserByEmail(ctx, email)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && user.Status != StatusActive) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("auth: buscar usuário: %w", err)
	}

	return database.InTx(ctx, s.opts.Pool, func(tx pgx.Tx) error {
		token, err := s.issueToken(ctx, tx, user, TokenPasswordReset, passwordResetTTL, meta)
		if err != nil {
			return err
		}
		if err := audit.Record(ctx, tx, audit.Entry{Action: "auth.password_reset_requested", EntityType: "user", EntityID: user.ID}); err != nil {
			return err
		}
		return s.enqueueEmail(ctx, tx, EmailPasswordReset, user.ID, token)
	})
}

// ResetPassword define a senha nova com o token do e-mail de redefinição.
func (s *Service) ResetPassword(ctx context.Context, token, password string, meta ClientMeta) error {
	return s.consumeToken(ctx, TokenPasswordReset, token, password, meta)
}

// AcceptInvite define a senha do convite e ativa a conta.
func (s *Service) AcceptInvite(ctx context.Context, token, password string, meta ClientMeta) error {
	return s.consumeToken(ctx, TokenInvite, token, password, meta)
}

var errInvalidToken = fieldError("token", "invalid_token", "Este link é inválido ou expirou. Peça um novo.")

func (s *Service) consumeToken(ctx context.Context, kind, token, password string, meta ClientMeta) error {
	if meta.IP != "" {
		if err := s.limit(ctx, meta.IP, tokenIPRules, false); err != nil {
			return err
		}
	}
	if token == "" || len(token) > 128 {
		return errInvalidToken
	}

	hash := crypto.HashToken(token)
	var newHash string

	err := database.InTx(ctx, s.opts.Pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		now := s.now()

		row, err := q.GetUserTokenForUpdate(ctx, dbgen.GetUserTokenForUpdateParams{TokenHash: hash, Kind: kind})
		if errors.Is(err, pgx.ErrNoRows) {
			return errInvalidToken
		}
		if err != nil {
			return fmt.Errorf("auth: buscar token: %w", err)
		}
		if row.UsedAt != nil || !row.ExpiresAt.After(now) {
			return errInvalidToken
		}

		user, err := q.GetUserByID(ctx, row.UserID)
		if errors.Is(err, pgx.ErrNoRows) {
			return errInvalidToken
		}
		if err != nil {
			return fmt.Errorf("auth: buscar usuário: %w", err)
		}
		// Convite só para conta pendente; redefinição só para conta ativa.
		if (kind == TokenInvite && user.Status != StatusPending) || (kind == TokenPasswordReset && user.Status != StatusActive) {
			return errInvalidToken
		}

		if fe := CheckPassword("password", password, user.Email, user.Name); fe != nil {
			return &ValidationError{Errors: []httpxFieldError{*fe}}
		}
		if newHash == "" {
			// O hash é calculado dentro da transação, depois de conferir o token: um
			// token inválido não gasta os 64 MiB do Argon2.
			h, err := s.opts.Hasher.Hash(ctx, password)
			if err != nil {
				return fmt.Errorf("auth: calcular hash: %w", err)
			}
			newHash = h
		}

		if err := q.SetUserPassword(ctx, dbgen.SetUserPasswordParams{ID: user.ID, PasswordHash: &newHash}); err != nil {
			return fmt.Errorf("auth: gravar senha: %w", err)
		}
		if err := q.UseUserToken(ctx, dbgen.UseUserTokenParams{ID: row.ID, Now: &now}); err != nil {
			return fmt.Errorf("auth: marcar token: %w", err)
		}
		if err := q.RevokeUserSessions(ctx, dbgen.RevokeUserSessionsParams{UserID: user.ID, Now: &now}); err != nil {
			return fmt.Errorf("auth: revogar sessões: %w", err)
		}
		// Convite aceito e redefinição não deixam outro link vivo.
		if err := q.InvalidateUserTokens(ctx, dbgen.InvalidateUserTokensParams{UserID: user.ID, Kind: TokenPasswordReset, Now: &now}); err != nil {
			return fmt.Errorf("auth: cancelar tokens: %w", err)
		}
		if kind == TokenPasswordReset {
			if err := s.enqueueEmail(ctx, tx, EmailPasswordChanged, user.ID, ""); err != nil {
				return err
			}
		}
		event := "auth.password_reset"
		if kind == TokenInvite {
			event = "auth.invite_accepted"
		}
		s.opts.Logger.InfoContext(ctx, event, "event", event, "user_id", user.ID)
		return audit.Record(ctx, tx, userEntry(event, user.ID))
	})
	return err
}

// ChangePassword troca a senha do próprio usuário. Mantém a sessão atual e
// encerra as demais.
func (s *Service) ChangePassword(ctx context.Context, p Principal, current, next string) error {
	if err := s.limit(ctx, p.User.ID.String(), sensitiveUserRule, true); err != nil {
		return err
	}
	if p.User.PasswordHash == nil {
		return ErrUnauthenticated
	}

	ok, _, err := s.opts.Hasher.Verify(ctx, current, *p.User.PasswordHash)
	if err != nil {
		return fmt.Errorf("auth: verificar senha: %w", err)
	}
	if !ok {
		return fieldError("currentPassword", "incorrect_password", "A senha atual está incorreta.")
	}
	if fe := CheckPassword("newPassword", next, p.User.Email, p.User.Name); fe != nil {
		return &ValidationError{Errors: []httpxFieldError{*fe}}
	}
	if next == current {
		return fieldError("newPassword", "password_unchanged", "A nova senha precisa ser diferente da atual.")
	}

	hash, err := s.opts.Hasher.Hash(ctx, next)
	if err != nil {
		return fmt.Errorf("auth: calcular hash: %w", err)
	}
	return database.InTx(ctx, s.opts.Pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		now := s.now()
		if err := q.SetUserPassword(ctx, dbgen.SetUserPasswordParams{ID: p.User.ID, PasswordHash: &hash}); err != nil {
			return fmt.Errorf("auth: gravar senha: %w", err)
		}
		if err := q.RevokeOtherUserSessions(ctx, dbgen.RevokeOtherUserSessionsParams{UserID: p.User.ID, KeepID: p.Session.ID, Now: &now}); err != nil {
			return fmt.Errorf("auth: revogar sessões: %w", err)
		}
		s.opts.Logger.InfoContext(ctx, "senha trocada", "event", "auth.password_changed", "user_id", p.User.ID)
		if err := audit.Record(ctx, tx, userEntry("auth.password_changed", p.User.ID)); err != nil {
			return err
		}
		return s.enqueueEmail(ctx, tx, EmailPasswordChanged, p.User.ID, "")
	})
}
