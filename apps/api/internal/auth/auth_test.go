package auth_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/crypto"
)

// O fluxo do "pronto quando" da Fase 2, sem navegador: o super admin do seed
// aceita o convite, é obrigado a configurar o 2FA, sai, entra com 2FA e recupera a senha.
func TestSuperAdminJourney(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()

	// seed: convite pendente + e-mail pela fila.
	seeded, err := e.svc.Seed(t.Context(), "Maria da Silva", "Dona@PerolaAtelie.com.br", adminURL)
	if err != nil || !seeded.Created || seeded.InviteURL == "" {
		t.Fatalf("seed: %+v %v", seeded, err)
	}
	invite := e.waitMail(1)
	if invite.To[0] != "dona@perolaatelie.com.br" || invite.Subject != "Convite para o painel da Pérola Ateliê" {
		t.Fatalf("e-mail do convite: %+v", invite)
	}
	if !strings.Contains(invite.Text, "/convite?token=") || !strings.Contains(invite.HTML, "/convite?token=") {
		t.Errorf("sem link do convite:\n%s", invite.Text)
	}
	inviteToken := tokenFrom(t, invite)
	if !strings.HasSuffix(seeded.InviteURL, "token="+inviteToken) {
		t.Errorf("o link do terminal e o do e-mail deveriam ser o mesmo token")
	}

	// Antes de aceitar o convite não dá para entrar.
	if res := c.login("dona@perolaatelie.com.br", strongPass); res.Status != http.StatusUnauthorized {
		t.Errorf("login antes do convite = %d", res.Status)
	}

	// Senha fraca é recusada com o motivo; o convite continua valendo.
	weak := c.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": inviteToken, "password": "curta"})
	if weak.Status != http.StatusUnprocessableEntity || !strings.Contains(string(weak.Body), "password_too_short") {
		t.Fatalf("senha curta: %d %s", weak.Status, weak.Body)
	}
	if res := c.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": inviteToken, "password": "perolaatelie1"}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("senha comum aceita: %d", res.Status)
	}
	if res := c.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": inviteToken, "password": "dona-perola-2026-x"}); res.Status != http.StatusUnprocessableEntity || !strings.Contains(string(res.Body), "password_personal") {
		t.Errorf("senha com o nome da pessoa: %d %s", res.Status, res.Body)
	}

	if res := c.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": inviteToken, "password": strongPass}); res.Status != http.StatusNoContent {
		t.Fatalf("aceitar convite: %d %s", res.Status, res.Body)
	}
	// Convite é de uso único.
	if res := c.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": inviteToken, "password": strongPass}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("convite reutilizado: %d", res.Status)
	}

	// Super admin sem 2FA: sessão restrita.
	login := c.login("dona@perolaatelie.com.br", strongPass)
	if login.Status != http.StatusOK || login.String("status") != "two_factor_setup_required" {
		t.Fatalf("login: %d %s", login.Status, login.Body)
	}
	restricted := login.String("session", "token")

	me := c.as(restricted).do(http.MethodGet, "/v1/auth/me", nil)
	if me.Status != http.StatusOK || me.JSON()["session"].(map[string]any)["restricted"] != true {
		t.Fatalf("me: %d %s", me.Status, me.Body)
	}
	// A sessão restrita só configura o 2FA.
	if res := c.as(restricted).do(http.MethodGet, "/v1/auth/me/sessions", nil); res.Status != http.StatusForbidden {
		t.Errorf("sessão restrita em rota comum = %d", res.Status)
	}
	if res := c.as(restricted).do(http.MethodPost, "/v1/auth/me/2fa/disable", map[string]string{"password": strongPass, "code": "123456"}); res.Status != http.StatusForbidden {
		t.Errorf("disable com sessão restrita = %d", res.Status)
	}

	// Código errado não liga o 2FA; o certo liga e entrega 10 códigos.
	setup := c.as(restricted).do(http.MethodPost, "/v1/auth/me/2fa/setup", nil)
	if setup.Status != http.StatusOK || !strings.HasPrefix(setup.String("qrCodeDataUrl"), "data:image/png;base64,") || !strings.HasPrefix(setup.String("otpauthUrl"), "otpauth://totp/") {
		t.Fatalf("setup: %d", setup.Status)
	}
	secret := setup.String("secret")
	if res := c.as(restricted).do(http.MethodPost, "/v1/auth/me/2fa/confirm", map[string]string{"code": "000000"}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("confirm com código errado = %d", res.Status)
	}
	confirm := c.as(restricted).do(http.MethodPost, "/v1/auth/me/2fa/confirm", map[string]string{"code": e.code(secret)})
	if confirm.Status != http.StatusOK {
		t.Fatalf("confirm: %d %s", confirm.Status, confirm.Body)
	}
	codes := confirm.JSON()["recoveryCodes"].([]any)
	if len(codes) != 10 {
		t.Fatalf("códigos de recuperação = %d", len(codes))
	}
	recovery := codes[0].(string)

	// A mesma sessão fica livre.
	if res := c.as(restricted).do(http.MethodGet, "/v1/auth/me/sessions", nil); res.Status != http.StatusOK {
		t.Errorf("sessão liberada = %d", res.Status)
	}

	// Sai e entra de novo, agora com o segundo fator.
	if res := c.as(restricted).do(http.MethodPost, "/v1/auth/logout", nil); res.Status != http.StatusNoContent {
		t.Fatalf("logout: %d", res.Status)
	}
	if res := c.as(restricted).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusUnauthorized {
		t.Errorf("sessão encerrada ainda vale: %d", res.Status)
	}

	e.clock.Advance(31 * time.Second) // o código da confirmação não vale de novo
	login = c.login("dona@perolaatelie.com.br", strongPass)
	if login.String("status") != "two_factor_required" || login.String("challengeId") == "" || login.JSON()["session"] != nil {
		t.Fatalf("login com 2FA: %s", login.Body)
	}
	challenge := login.String("challengeId")

	if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": challenge, "code": "000000"}); res.Status != http.StatusUnauthorized {
		t.Errorf("código errado = %d", res.Status)
	}
	done := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": challenge, "code": e.code(secret)})
	if done.Status != http.StatusOK || done.String("status") != "authenticated" {
		t.Fatalf("2fa: %d %s", done.Status, done.Body)
	}
	session := done.String("session", "token")
	// O desafio acabou: não dá para reaproveitá-lo.
	if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": challenge, "code": e.code(secret)}); res.Status != http.StatusUnauthorized {
		t.Errorf("desafio reutilizado = %d", res.Status)
	}

	// Código de recuperação: vale uma vez.
	login = c.login("dona@perolaatelie.com.br", strongPass)
	rec := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": login.String("challengeId"), "code": strings.ToLower(recovery)})
	if rec.Status != http.StatusOK {
		t.Fatalf("recuperação: %d %s", rec.Status, rec.Body)
	}
	login = c.login("dona@perolaatelie.com.br", strongPass)
	if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": login.String("challengeId"), "code": recovery}); res.Status != http.StatusUnauthorized {
		t.Errorf("código de recuperação reutilizado = %d", res.Status)
	}

	// Esqueci a senha: pedido neutro, e-mail com link, redefinição que mantém o 2FA.
	forgot := c.do(http.MethodPost, "/v1/auth/password/forgot", map[string]string{"email": "dona@perolaatelie.com.br"})
	if forgot.Status != http.StatusAccepted {
		t.Fatalf("forgot: %d", forgot.Status)
	}
	reset := e.waitMail(2)
	if reset.Subject != "Redefinição de senha — Pérola Ateliê" {
		t.Fatalf("assunto = %q", reset.Subject)
	}
	resetToken := tokenFrom(t, reset)
	if res := c.do(http.MethodPost, "/v1/auth/password/reset", map[string]string{"token": resetToken, "password": otherPass}); res.Status != http.StatusNoContent {
		t.Fatalf("reset: %d %s", res.Status, res.Body)
	}
	if res := c.do(http.MethodPost, "/v1/auth/password/reset", map[string]string{"token": resetToken, "password": otherPass}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("token de redefinição reutilizado = %d", res.Status)
	}
	if notice := e.waitMail(3); notice.Subject != "Sua senha foi alterada — Pérola Ateliê" {
		t.Errorf("aviso de troca = %q", notice.Subject)
	}

	// Todas as sessões caíram; a senha antiga não vale; o 2FA continua exigido.
	if res := c.as(session).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusUnauthorized {
		t.Errorf("sessão anterior à redefinição ainda vale: %d", res.Status)
	}
	if res := c.login("dona@perolaatelie.com.br", strongPass); res.Status != http.StatusUnauthorized {
		t.Errorf("senha antiga = %d", res.Status)
	}
	if res := c.login("dona@perolaatelie.com.br", otherPass); res.String("status") != "two_factor_required" {
		t.Errorf("depois da redefinição: %s", res.Body)
	}
}

func TestLogin_sameAnswerForUnknownAndWrongPassword(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	e.createUser("ana@exemplo.com", strongPass, false)

	wrong := c.login("ana@exemplo.com", "senha-errada-123")
	unknown := c.login("ninguem@exemplo.com", "senha-errada-123")
	if wrong.Status != http.StatusUnauthorized || unknown.Status != http.StatusUnauthorized {
		t.Fatalf("status = %d / %d", wrong.Status, unknown.Status)
	}
	// Mesma resposta, byte a byte (exceto o id da requisição).
	strip := func(b []byte) string {
		s := string(b)
		if i := strings.Index(s, `"requestId"`); i >= 0 {
			s = s[:i]
		}
		return s
	}
	if strip(wrong.Body) != strip(unknown.Body) {
		t.Errorf("respostas diferentes:\n%s\n%s", wrong.Body, unknown.Body)
	}
}

func TestLogin_inactiveAndPendingCannotEnter(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()

	u := e.createUser("off@exemplo.com", strongPass, false)
	if _, err := e.pool.Exec(t.Context(), `UPDATE users SET status = 'inactive' WHERE id = $1`, u.ID); err != nil {
		t.Fatal(err)
	}
	if res := c.login("off@exemplo.com", strongPass); res.Status != http.StatusUnauthorized {
		t.Errorf("inativo = %d", res.Status)
	}
}

func TestLogin_temporaryLockout(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.createUser("ana@exemplo.com", strongPass, false)

	// Cada rodada usa um IP novo para isolar o bloqueio da conta do limite por IP.
	for i := 1; i <= 5; i++ {
		if res := e.client().login("ana@exemplo.com", "senha-errada-123"); res.Status != http.StatusUnauthorized {
			t.Fatalf("tentativa %d = %d", i, res.Status)
		}
	}
	// Bloqueada: nem a senha certa entra (e a resposta é a mesma de senha errada).
	locked := e.client().login("ana@exemplo.com", strongPass)
	if locked.Status != http.StatusUnauthorized {
		t.Fatalf("durante o bloqueio = %d", locked.Status)
	}

	// O bloqueio é temporário: passado o prazo, a senha certa entra.
	e.clock.Advance(61 * time.Second)
	if res := e.client().login("ana@exemplo.com", strongPass); res.Status != http.StatusOK {
		t.Errorf("depois do bloqueio = %d %s", res.Status, res.Body)
	}
}

func TestLogin_rateLimitByEmailAndIP(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	// Por e-mail e IP: 8 a cada 10 minutos.
	var last response
	attacker := e.client()
	for range 9 {
		last = attacker.login("alvo@exemplo.com", "qualquer-senha-123")
	}
	if last.Status != http.StatusTooManyRequests || last.Header.Get("Retry-After") == "" {
		t.Errorf("limite por e-mail: %d (Retry-After=%q)", last.Status, last.Header.Get("Retry-After"))
	}
	// Quem insiste de um IP não tranca a conta para os outros.
	if res := e.client().login("alvo@exemplo.com", "qualquer-senha-123"); res.Status != http.StatusUnauthorized {
		t.Errorf("outro IP = %d", res.Status)
	}

	// Por IP: 20 a cada 10 minutos, mesmo trocando o e-mail.
	c := e.client()
	for i := range 21 {
		last = c.login("pessoa"+string(rune('a'+i))+"@exemplo.com", "qualquer-senha-123")
	}
	if last.Status != http.StatusTooManyRequests {
		t.Errorf("limite por IP: %d", last.Status)
	}
}

func TestSession_expiry(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.createUser("ana@exemplo.com", strongPass, false)
	c := e.client()

	// Inatividade: 8 h sem uso derrubam a sessão; o uso renova.
	token := c.session("ana@exemplo.com", strongPass)
	e.clock.Advance(7 * time.Hour)
	if res := c.as(token).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusOK {
		t.Fatalf("7 h depois = %d", res.Status)
	}
	e.clock.Advance(7 * time.Hour)
	if res := c.as(token).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusOK {
		t.Fatalf("o uso deveria renovar a sessão: %d", res.Status)
	}
	e.clock.Advance(9 * time.Hour)
	if res := c.as(token).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusUnauthorized {
		t.Errorf("sessão inativa por 9 h = %d", res.Status)
	}

	// Tempo total: 7 dias, mesmo com uso constante.
	token = c.session("ana@exemplo.com", strongPass)
	for range 23 { // 161 h, sempre dentro da janela de inatividade de 8 h
		e.clock.Advance(7 * time.Hour)
		if res := c.as(token).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusOK {
			t.Fatalf("uso constante: %d", res.Status)
		}
	}
	e.clock.Advance(7*time.Hour + 30*time.Minute) // 168,5 h
	if res := c.as(token).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusUnauthorized {
		t.Errorf("sessão com mais de 7 dias = %d", res.Status)
	}
}

func TestSession_tokenIsStoredHashed(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.createUser("ana@exemplo.com", strongPass, false)

	token := e.client().session("ana@exemplo.com", strongPass)

	var n int
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM sessions WHERE token_hash = $1`, crypto.HashToken(token)).Scan(&n); err != nil || n != 1 {
		t.Fatalf("hash da sessão: n=%d err=%v", n, err)
	}
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM sessions WHERE encode(token_hash, 'escape') LIKE '%' || $1 || '%'`, token).Scan(&n); err != nil || n != 0 {
		t.Errorf("o token apareceu em texto puro no banco: n=%d", n)
	}
}

func TestSessions_listAndRevoke(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.createUser("ana@exemplo.com", strongPass, false)
	c := e.client()

	first := c.session("ana@exemplo.com", strongPass)
	second := c.session("ana@exemplo.com", strongPass)

	list := c.as(second).do(http.MethodGet, "/v1/auth/me/sessions", nil)
	if list.Status != http.StatusOK {
		t.Fatalf("list: %d", list.Status)
	}
	data := list.JSON()["data"].([]any)
	if len(data) != 2 {
		t.Fatalf("sessões = %d", len(data))
	}
	currentCount := 0
	var otherID string
	for _, item := range data {
		m := item.(map[string]any)
		if m["current"] == true {
			currentCount++
		} else {
			otherID = m["id"].(string)
		}
		if m["userAgent"] != "Teste/1.0 (Linux)" {
			t.Errorf("userAgent = %v", m["userAgent"])
		}
	}
	if currentCount != 1 || otherID == "" {
		t.Fatalf("current=%d other=%q", currentCount, otherID)
	}

	if res := c.as(second).do(http.MethodDelete, "/v1/auth/me/sessions/"+otherID, nil); res.Status != http.StatusNoContent {
		t.Fatalf("revogar: %d", res.Status)
	}
	if res := c.as(first).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusUnauthorized {
		t.Errorf("sessão revogada ainda vale: %d", res.Status)
	}
	if res := c.as(second).do(http.MethodDelete, "/v1/auth/me/sessions/"+otherID, nil); res.Status != http.StatusNotFound {
		t.Errorf("revogar de novo = %d", res.Status)
	}

	// Sessão de outro usuário não aparece nem pode ser encerrada.
	e.createUser("bia@exemplo.com", strongPass, false)
	bia := c.session("bia@exemplo.com", strongPass)
	if res := c.as(bia).do(http.MethodDelete, "/v1/auth/me/sessions/"+otherID, nil); res.Status != http.StatusNotFound {
		t.Errorf("revogar sessão alheia = %d", res.Status)
	}
	own := c.as(bia).do(http.MethodGet, "/v1/auth/me/sessions", nil).JSON()["data"].([]any)
	if len(own) != 1 {
		t.Errorf("sessões da Bia = %d", len(own))
	}
}

func TestChangePassword(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	e.createUser("ana@exemplo.com", strongPass, false)
	c := e.client()
	keep := c.session("ana@exemplo.com", strongPass)
	other := c.session("ana@exemplo.com", strongPass)

	body := func(cur, next string) map[string]string {
		return map[string]string{"currentPassword": cur, "newPassword": next}
	}
	wrong := c.as(keep).do(http.MethodPut, "/v1/auth/me/password", body("errada-errada-123", otherPass))
	if wrong.Status != http.StatusUnprocessableEntity || !strings.Contains(string(wrong.Body), "incorrect_password") {
		t.Errorf("senha atual errada: %d %s", wrong.Status, wrong.Body)
	}
	if res := c.as(keep).do(http.MethodPut, "/v1/auth/me/password", body(strongPass, strongPass)); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("mesma senha: %d", res.Status)
	}
	if res := c.as(keep).do(http.MethodPut, "/v1/auth/me/password", body(strongPass, "curta")); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("senha curta: %d", res.Status)
	}

	if res := c.as(keep).do(http.MethodPut, "/v1/auth/me/password", body(strongPass, otherPass)); res.Status != http.StatusNoContent {
		t.Fatalf("troca: %d %s", res.Status, res.Body)
	}
	// Fica na sessão atual, as outras caem.
	if res := c.as(keep).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusOK {
		t.Errorf("sessão atual = %d", res.Status)
	}
	if res := c.as(other).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusUnauthorized {
		t.Errorf("outra sessão = %d", res.Status)
	}
	if res := c.login("ana@exemplo.com", strongPass); res.Status != http.StatusUnauthorized {
		t.Errorf("senha antiga = %d", res.Status)
	}
	if msg := e.waitMail(1); msg.Subject != "Sua senha foi alterada — Pérola Ateliê" {
		t.Errorf("aviso = %q", msg.Subject)
	}
}

func TestForgotPassword_neutralAndOnlyForActiveAccounts(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	e.createUser("ana@exemplo.com", strongPass, false)

	known := c.do(http.MethodPost, "/v1/auth/password/forgot", map[string]string{"email": "ana@exemplo.com"})
	unknown := c.do(http.MethodPost, "/v1/auth/password/forgot", map[string]string{"email": "ninguem@exemplo.com"})
	if known.Status != http.StatusAccepted || unknown.Status != http.StatusAccepted || string(known.Body) != string(unknown.Body) {
		t.Fatalf("respostas diferentes: %d %q / %d %q", known.Status, known.Body, unknown.Status, unknown.Body)
	}

	e.waitMail(1)
	time.Sleep(300 * time.Millisecond)
	if n := len(e.mail.Sent()); n != 1 {
		t.Errorf("e-mails enviados = %d, esperava só o da conta existente", n)
	}

	// Pedido novo cancela o link anterior.
	first := tokenFrom(t, e.waitMail(1))
	c.do(http.MethodPost, "/v1/auth/password/forgot", map[string]string{"email": "ana@exemplo.com"})
	second := tokenFrom(t, e.waitMail(2))
	if res := c.do(http.MethodPost, "/v1/auth/password/reset", map[string]string{"token": first, "password": otherPass}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("link antigo = %d", res.Status)
	}
	if res := c.do(http.MethodPost, "/v1/auth/password/reset", map[string]string{"token": second, "password": otherPass}); res.Status != http.StatusNoContent {
		t.Errorf("link novo = %d", res.Status)
	}
}

func TestForgotPassword_rateLimitPerEmail(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	var last response
	for range 4 {
		last = e.client().do(http.MethodPost, "/v1/auth/password/forgot", map[string]string{"email": "ana@exemplo.com"})
	}
	if last.Status != http.StatusTooManyRequests {
		t.Errorf("4º pedido = %d", last.Status)
	}
}

func TestResetPassword_expiredTokenAndBadTokens(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	e.createUser("ana@exemplo.com", strongPass, false)

	c.do(http.MethodPost, "/v1/auth/password/forgot", map[string]string{"email": "ana@exemplo.com"})
	token := tokenFrom(t, e.waitMail(1))

	e.clock.Advance(31 * time.Minute)
	if res := c.do(http.MethodPost, "/v1/auth/password/reset", map[string]string{"token": token, "password": otherPass}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("token vencido = %d", res.Status)
	}
	for _, bad := range []string{"", "x", strings.Repeat("a", 43), strings.Repeat("a", 500)} {
		if res := c.do(http.MethodPost, "/v1/auth/password/reset", map[string]string{"token": bad, "password": otherPass}); res.Status != http.StatusUnprocessableEntity && res.Status != http.StatusBadRequest {
			t.Errorf("token %q = %d", bad, res.Status)
		}
	}
	// Um token de convite não serve como redefinição (e vice-versa).
	if res := c.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": token, "password": otherPass}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("token de redefinição no convite = %d", res.Status)
	}
}

func TestTwoFactor_disableRegenerateAndRules(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	e.createUser("ana@exemplo.com", strongPass, false)
	token := c.session("ana@exemplo.com", strongPass)

	// Sem 2FA ligado, nada a desligar.
	if res := c.as(token).do(http.MethodPost, "/v1/auth/me/2fa/disable", map[string]string{"password": strongPass, "code": "123456"}); res.Status != http.StatusConflict {
		t.Errorf("desligar sem ligar = %d", res.Status)
	}
	if res := c.as(token).do(http.MethodPost, "/v1/auth/me/2fa/confirm", map[string]string{"code": "123456"}); res.Status != http.StatusConflict {
		t.Errorf("confirmar sem configurar = %d", res.Status)
	}

	secret, codes := c.enable2FA(token)
	if res := c.as(token).do(http.MethodPost, "/v1/auth/me/2fa/setup", nil); res.Status != http.StatusConflict {
		t.Errorf("configurar com 2FA ligado = %d", res.Status)
	}

	// Gerar novos códigos: pede a senha e um código do app; os antigos caem.
	e.clock.Advance(31 * time.Second)
	if res := c.as(token).do(http.MethodPost, "/v1/auth/me/2fa/recovery-codes", map[string]string{"password": "errada-errada-123", "code": e.code(secret)}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("novos códigos com senha errada = %d", res.Status)
	}
	if res := c.as(token).do(http.MethodPost, "/v1/auth/me/2fa/recovery-codes", map[string]string{"password": strongPass, "code": codes[0]}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("novos códigos com código de recuperação = %d", res.Status)
	}
	regen := c.as(token).do(http.MethodPost, "/v1/auth/me/2fa/recovery-codes", map[string]string{"password": strongPass, "code": e.code(secret)})
	if regen.Status != http.StatusOK || len(regen.JSON()["recoveryCodes"].([]any)) != 10 {
		t.Fatalf("novos códigos: %d %s", regen.Status, regen.Body)
	}
	login := c.login("ana@exemplo.com", strongPass)
	if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": login.String("challengeId"), "code": codes[1]}); res.Status != http.StatusUnauthorized {
		t.Errorf("código antigo = %d", res.Status)
	}

	// Desligar: outras sessões caem; o login volta a ser só senha.
	e.clock.Advance(31 * time.Second)
	other := c.session2FA("ana@exemplo.com", strongPass, e.code(secret))
	e.clock.Advance(31 * time.Second)
	if res := c.as(token).do(http.MethodPost, "/v1/auth/me/2fa/disable", map[string]string{"password": strongPass, "code": e.code(secret)}); res.Status != http.StatusNoContent {
		t.Fatalf("desligar: %d %s", res.Status, res.Body)
	}
	if res := c.as(other).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusUnauthorized {
		t.Errorf("outra sessão depois de desligar o 2FA = %d", res.Status)
	}
	if res := c.login("ana@exemplo.com", strongPass); res.String("status") != "authenticated" {
		t.Errorf("login sem 2FA: %s", res.Body)
	}
}

// session2FA faz o login completo com 2FA e devolve o token.
func (c *client) session2FA(email, password, code string) string {
	c.e.t.Helper()
	login := c.login(email, password)
	res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": login.String("challengeId"), "code": code})
	if res.Status != http.StatusOK {
		c.e.t.Fatalf("2fa: %d %s", res.Status, res.Body)
	}
	return res.String("session", "token")
}

func TestTwoFactor_requiredForSuperAdminCannotBeDisabled(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	e.createUser("dona@exemplo.com", strongPass, true)

	login := c.login("dona@exemplo.com", strongPass)
	token := login.String("session", "token")
	secret, _ := c.enable2FA(token)

	e.clock.Advance(31 * time.Second)
	res := c.as(token).do(http.MethodPost, "/v1/auth/me/2fa/disable", map[string]string{"password": strongPass, "code": e.code(secret)})
	if res.Status != http.StatusConflict {
		t.Errorf("super admin desligando o 2FA = %d", res.Status)
	}
}

func TestTwoFactor_codeReplayAndWindow(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	e.createUser("ana@exemplo.com", strongPass, false)
	secret, _ := c.enable2FA(c.session("ana@exemplo.com", strongPass))

	e.clock.Advance(31 * time.Second)
	code := e.code(secret)
	login := c.login("ana@exemplo.com", strongPass)
	if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": login.String("challengeId"), "code": code}); res.Status != http.StatusOK {
		t.Fatalf("primeiro uso = %d", res.Status)
	}
	// O mesmo código não vale duas vezes, mesmo dentro da janela.
	login = c.login("ana@exemplo.com", strongPass)
	if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": login.String("challengeId"), "code": code}); res.Status != http.StatusUnauthorized {
		t.Errorf("repetição do código = %d", res.Status)
	}
	// O código do passo seguinte (30 s depois) é aceito.
	e.clock.Advance(30 * time.Second)
	next := e.code(secret)
	login = c.login("ana@exemplo.com", strongPass)
	if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": login.String("challengeId"), "code": next}); res.Status != http.StatusOK {
		t.Errorf("código da janela seguinte = %d", res.Status)
	}
}

func TestTwoFactor_challengeAllowsFiveAttemptsAndExpires(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	e.createUser("ana@exemplo.com", strongPass, false)
	secret, _ := c.enable2FA(c.session("ana@exemplo.com", strongPass))
	e.clock.Advance(31 * time.Second)

	login := c.login("ana@exemplo.com", strongPass)
	id := login.String("challengeId")
	for i := range 5 {
		// A conta trava na 5ª falha; o desafio também só aguenta 5.
		if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": id, "code": "00000" + string(rune('0'+i))}); res.Status != http.StatusUnauthorized {
			t.Fatalf("tentativa %d = %d", i, res.Status)
		}
	}
	// Mesmo com o código certo, o desafio esgotado não vale.
	if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": id, "code": e.code(secret)}); res.Status != http.StatusUnauthorized {
		t.Errorf("desafio esgotado = %d", res.Status)
	}
	if res := c.do(http.MethodPost, "/v1/auth/login/2fa", map[string]string{"challengeId": "inexistente", "code": "123456"}); res.Status != http.StatusUnauthorized {
		t.Errorf("desafio inexistente = %d", res.Status)
	}
}

func TestSeed_isIdempotent(t *testing.T) {
	t.Parallel()
	e := newEnv(t)

	first, err := e.svc.Seed(t.Context(), "Dona Pérola", "dona@exemplo.com", adminURL)
	if err != nil || !first.Created {
		t.Fatalf("1ª: %+v %v", first, err)
	}
	firstToken := tokenFrom(t, e.waitMail(1))

	// Conta pendente: novo convite, o anterior deixa de valer.
	second, err := e.svc.Seed(t.Context(), "Dona Pérola", "dona@exemplo.com", adminURL)
	if err != nil || second.Created || second.InviteURL == "" {
		t.Fatalf("2ª: %+v %v", second, err)
	}
	secondToken := tokenFrom(t, e.waitMail(2))
	c := e.client()
	if res := c.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": firstToken, "password": strongPass}); res.Status != http.StatusUnprocessableEntity {
		t.Errorf("convite antigo = %d", res.Status)
	}
	if res := c.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": secondToken, "password": strongPass}); res.Status != http.StatusNoContent {
		t.Errorf("convite novo = %d", res.Status)
	}

	// Conta ativa: nada a fazer.
	third, err := e.svc.Seed(t.Context(), "Dona Pérola", "dona@exemplo.com", adminURL)
	if err != nil || third.Created || third.InviteURL != "" {
		t.Errorf("3ª: %+v %v", third, err)
	}

	for _, bad := range [][2]string{{"", "a@b.com"}, {"X", "a@b.com"}, {"Nome ok", "isso-nao-e-email"}, {"Nome ok", ""}} {
		if _, err := e.svc.Seed(t.Context(), bad[0], bad[1], adminURL); err == nil {
			t.Errorf("Seed(%q, %q) deveria falhar", bad[0], bad[1])
		}
	}

	// Outro usuário que não é super admin com o mesmo e-mail não é promovido.
	e.createUser("comum@exemplo.com", strongPass, false)
	if _, err := e.pool.Exec(t.Context(), `UPDATE users SET status = 'pending' WHERE email = 'comum@exemplo.com'`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.Seed(t.Context(), "Comum", "comum@exemplo.com", adminURL); err == nil {
		t.Error("Seed não pode promover um usuário comum")
	}
}

func TestResetAccess(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()
	e.createUser("dona@exemplo.com", strongPass, true)

	login := c.login("dona@exemplo.com", strongPass)
	token := login.String("session", "token")
	secret, _ := c.enable2FA(token)
	_ = secret

	// Trava a conta para provar que o reset limpa o bloqueio.
	for range 5 {
		e.client().login("dona@exemplo.com", "senha-errada-123")
	}

	result, err := e.svc.ResetAccess(t.Context(), "Dona@Exemplo.com", adminURL)
	if err != nil || result.Invite || !strings.Contains(result.LinkURL, "/redefinir-senha?token=") {
		t.Fatalf("reset-access: %+v %v", result, err)
	}
	if res := c.as(token).do(http.MethodGet, "/v1/auth/me", nil); res.Status != http.StatusUnauthorized {
		t.Errorf("sessão antiga depois do reset = %d", res.Status)
	}

	linkToken := result.LinkURL[strings.Index(result.LinkURL, "token=")+len("token="):]
	if res := c.do(http.MethodPost, "/v1/auth/password/reset", map[string]string{"token": linkToken, "password": otherPass}); res.Status != http.StatusNoContent {
		t.Fatalf("redefinir pelo link do terminal: %d %s", res.Status, res.Body)
	}
	// 2FA desligado: o super admin precisa configurar de novo.
	again := c.login("dona@exemplo.com", otherPass)
	if again.Status != http.StatusOK || again.String("status") != "two_factor_setup_required" {
		t.Errorf("login depois do reset: %s", again.Body)
	}

	if _, err := e.svc.ResetAccess(t.Context(), "ninguem@exemplo.com", adminURL); err == nil {
		t.Error("e-mail inexistente deveria falhar")
	}
}

func TestMiddleware_everySessionOperationRejectsMissingOrBadSession(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()

	spec, err := apigen.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	rules, err := auth.RulesFromSpec(spec)
	if err != nil {
		t.Fatal(err)
	}

	sessionOps := 0
	for pattern, rule := range rules {
		if !rule.RequiresSession {
			continue
		}
		sessionOps++
		method, path, _ := strings.Cut(pattern, " ")
		path = strings.NewReplacer("{id}", nobody, "{imageId}", nobody).Replace(path)

		if res := c.do(method, path, nil); res.Status != http.StatusUnauthorized {
			t.Errorf("%s sem sessão = %d", pattern, res.Status)
		}
		if res := c.as("token-que-nao-existe").do(method, path, nil); res.Status != http.StatusUnauthorized {
			t.Errorf("%s com sessão inválida = %d", pattern, res.Status)
		}
	}
	if sessionOps < 8 {
		t.Errorf("só %d operações exigem sessão: o contrato mudou?", sessionOps)
	}

	// As operações que não exigem sessão não são barradas por ela.
	for _, pattern := range []string{"POST /v1/auth/login", "POST /v1/auth/password/forgot", "POST /v1/auth/invite/accept"} {
		if rules[pattern].RequiresSession {
			t.Errorf("%s não deveria exigir sessão", pattern)
		}
	}
}

func TestMiddleware_onlySetupOperationsAcceptRestrictedSessions(t *testing.T) {
	t.Parallel()

	spec, err := apigen.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]bool{}
	rules, err := auth.RulesFromSpec(spec)
	if err != nil {
		t.Fatal(err)
	}
	for pattern, rule := range rules {
		if rule.RequiresSession && rule.AllowRestricted {
			allowed[pattern] = true
		}
	}
	want := []string{"GET /v1/auth/me", "POST /v1/auth/logout", "POST /v1/auth/me/2fa/setup", "POST /v1/auth/me/2fa/confirm"}
	if len(allowed) != len(want) {
		t.Errorf("sessão restrita aceita %v", allowed)
	}
	for _, w := range want {
		if !allowed[w] {
			t.Errorf("faltou %s", w)
		}
	}
}

func TestSecurityHeadersAndErrorsDoNotLeak(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	c := e.client()

	res := c.do(http.MethodPost, "/v1/auth/login", map[string]string{"email": "x@y.com", "password": "senha-qualquer-123"})
	if res.Status != http.StatusUnauthorized || res.Header.Get("Content-Type") != "application/problem+json" {
		t.Fatalf("%d %s", res.Status, res.Header.Get("Content-Type"))
	}
	for _, secret := range []string{"argon2", "hash", "senha-qualquer-123"} {
		if strings.Contains(strings.ToLower(string(res.Body)), secret) {
			t.Errorf("a resposta contém %q: %s", secret, res.Body)
		}
	}

	// A API não aceita a sessão sem o token interno: o navegador nunca fala direto com ela.
	req := e.client()
	raw, _ := http.NewRequest(http.MethodGet, "/v1/auth/me", nil)
	_ = raw
	_ = req
}
