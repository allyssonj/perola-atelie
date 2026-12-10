package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	htmltemplate "html/template"
	"net/url"
	"strings"
	"text/template"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/crypto"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/mailer"
)

// Modelos de e-mail de autenticação.
const (
	EmailInvite          = "invite"
	EmailPasswordReset   = "password_reset"
	EmailPasswordChanged = "password_changed"
)

// EmailArgs é a tarefa "enviar um e-mail de autenticação". O token (convite ou
// redefinição) viaja CIFRADO: a tabela da fila não pode guardar um link ativo em texto puro.
type EmailArgs struct {
	Template string    `json:"template"`
	UserID   uuid.UUID `json:"userId"`
	TokenEnc []byte    `json:"tokenEnc,omitempty"`
}

// Kind identifica a tarefa no River.
func (EmailArgs) Kind() string { return "auth.email" }

// InsertOpts: o SMTP pode ficar fora por horas; a fila repete com recuo crescente.
func (EmailArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 12}
}

// emailAAD amarra o token cifrado ao usuário e ao modelo.
func emailAAD(userID uuid.UUID, tmpl string) []byte {
	return []byte(userID.String() + ":" + tmpl)
}

// enqueueEmail enfileira o e-mail na transação recebida (token vazio quando o modelo não usa).
func (s *Service) enqueueEmail(ctx context.Context, tx pgx.Tx, tmpl string, userID uuid.UUID, token string) error {
	args := EmailArgs{Template: tmpl, UserID: userID}
	if token != "" {
		sealed, err := s.opts.AEAD.Seal([]byte(token), emailAAD(userID, tmpl))
		if err != nil {
			return fmt.Errorf("auth: cifrar token do e-mail: %w", err)
		}
		args.TokenEnc = sealed
	}
	if _, err := s.opts.Jobs.InsertTx(ctx, tx, args, nil); err != nil {
		return fmt.Errorf("auth: enfileirar e-mail: %w", err)
	}
	return nil
}

// EmailWorker monta e envia os e-mails de autenticação.
type EmailWorker struct {
	river.WorkerDefaults[EmailArgs]

	Queries  *dbgen.Queries
	Mailer   mailer.Mailer
	AEAD     *crypto.AEAD
	AdminURL string
}

// Work envia o e-mail. Entrega "pelo menos uma vez".
func (w *EmailWorker) Work(ctx context.Context, job *river.Job[EmailArgs]) error {
	args := job.Args

	user, err := w.Queries.GetUserByID(ctx, args.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return river.JobCancel(errors.New("usuário não existe mais"))
	}
	if err != nil {
		return err
	}

	token := ""
	if len(args.TokenEnc) > 0 {
		plain, err := w.AEAD.Open(args.TokenEnc, emailAAD(args.UserID, args.Template))
		if err != nil {
			return river.JobCancel(err)
		}
		token = string(plain)
	}

	msg, err := BuildEmail(args.Template, user, token, w.AdminURL)
	if err != nil {
		return river.JobCancel(err)
	}
	return w.Mailer.Send(ctx, msg)
}

type emailData struct {
	Name    string
	LinkURL string
	Panel   string
}

type emailTemplate struct {
	subject string
	text    *template.Template
	html    *htmltemplate.Template
}

const emailFooterText = "\n--\nPérola Ateliê · painel administrativo\nSe você não esperava este e-mail, pode ignorá-lo."

var emailTemplates = map[string]emailTemplate{
	EmailInvite: {
		subject: "Convite para o painel da Pérola Ateliê",
		text: template.Must(template.New("invite").Parse(`Olá, {{.Name}}!

Você foi convidado(a) para acessar o painel da Pérola Ateliê.
Crie sua senha pelo link abaixo (vale por 72 horas e só pode ser usado uma vez):

{{.LinkURL}}
` + emailFooterText + "\n")),
		html: htmltemplate.Must(htmltemplate.New("invite").Parse(emailHTML(
			"Convite para o painel",
			`<p>Olá, {{.Name}}!</p><p>Você foi convidado(a) para acessar o painel da Pérola Ateliê. Crie sua senha pelo botão abaixo (vale por 72 horas e só pode ser usado uma vez).</p>`,
			`{{.LinkURL}}`, "Criar minha senha"))),
	},
	EmailPasswordReset: {
		subject: "Redefinição de senha — Pérola Ateliê",
		text: template.Must(template.New("reset").Parse(`Olá, {{.Name}}!

Recebemos um pedido para redefinir a senha do seu acesso ao painel.
Use o link abaixo (vale por 30 minutos e só pode ser usado uma vez):

{{.LinkURL}}

Se não foi você, ignore este e-mail: sua senha continua a mesma.
` + emailFooterText + "\n")),
		html: htmltemplate.Must(htmltemplate.New("reset").Parse(emailHTML(
			"Redefinição de senha",
			`<p>Olá, {{.Name}}!</p><p>Recebemos um pedido para redefinir a senha do seu acesso ao painel. O link vale por 30 minutos e só pode ser usado uma vez.</p><p>Se não foi você, ignore este e-mail: sua senha continua a mesma.</p>`,
			`{{.LinkURL}}`, "Redefinir minha senha"))),
	},
	EmailPasswordChanged: {
		subject: "Sua senha foi alterada — Pérola Ateliê",
		text: template.Must(template.New("changed").Parse(`Olá, {{.Name}}!

A senha do seu acesso ao painel acaba de ser alterada e as outras sessões foram encerradas.

Se foi você, não precisa fazer nada. Se não foi, redefina a senha agora e avise a equipe:

{{.Panel}}/esqueci-a-senha
` + emailFooterText + "\n")),
		html: htmltemplate.Must(htmltemplate.New("changed").Parse(emailHTML(
			"Senha alterada",
			`<p>Olá, {{.Name}}!</p><p>A senha do seu acesso ao painel acaba de ser alterada e as outras sessões foram encerradas.</p><p>Se foi você, não precisa fazer nada. Se não foi, redefina a senha agora e avise a equipe.</p>`,
			`{{.Panel}}/esqueci-a-senha`, "Redefinir minha senha"))),
	},
}

func emailHTML(title, body, href, button string) string {
	return `<!doctype html>
<html lang="pt-BR"><body style="font-family:system-ui,sans-serif;color:#4a1030;line-height:1.5;max-width:520px">
<h2 style="margin:0 0 12px">` + title + `</h2>
` + body + `
<p><a href="` + href + `" style="display:inline-block;background:#c2185b;color:#fff;text-decoration:none;padding:10px 18px;border-radius:8px">` + button + `</a></p>
<p style="color:#7a4259;font-size:14px">Se o botão não abrir, copie o endereço: ` + href + `</p>
<p style="color:#7a4259;font-size:13px">Se você não esperava este e-mail, pode ignorá-lo.</p>
</body></html>
`
}

// BuildEmail monta o e-mail de um modelo. O link usa ADMIN_URL (sem barra final).
func BuildEmail(tmpl string, user dbgen.User, token, adminURL string) (mailer.Message, error) {
	t, ok := emailTemplates[tmpl]
	if !ok {
		return mailer.Message{}, fmt.Errorf("auth: modelo de e-mail desconhecido %q", tmpl)
	}

	panel := strings.TrimRight(adminURL, "/")
	data := emailData{Name: firstName(user.Name), Panel: panel}
	switch tmpl {
	case EmailInvite:
		data.LinkURL = panel + "/convite?token=" + url.QueryEscape(token)
	case EmailPasswordReset:
		data.LinkURL = panel + "/redefinir-senha?token=" + url.QueryEscape(token)
	}
	if (tmpl == EmailInvite || tmpl == EmailPasswordReset) && token == "" {
		return mailer.Message{}, errors.New("auth: e-mail com link sem token")
	}

	var text, html bytes.Buffer
	if err := t.text.Execute(&text, data); err != nil {
		return mailer.Message{}, fmt.Errorf("auth: montar e-mail: %w", err)
	}
	if err := t.html.Execute(&html, data); err != nil {
		return mailer.Message{}, fmt.Errorf("auth: montar e-mail: %w", err)
	}
	return mailer.Message{To: []string{user.Email}, Subject: t.subject, Text: text.String(), HTML: html.String()}, nil
}

func firstName(name string) string {
	if fields := strings.Fields(name); len(fields) > 0 {
		return fields[0]
	}
	return name
}
