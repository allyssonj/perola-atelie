package contact

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/mailer"
)

// NotifyArgs é a tarefa "avisar o ateliê de uma mensagem nova". Leva só o ID: os
// dados pessoais ficam na tabela (e somem com ela), não na fila.
type NotifyArgs struct {
	MessageID uuid.UUID `json:"messageId"`
}

// Kind identifica a tarefa no River.
func (NotifyArgs) Kind() string { return "contact.notify" }

// InsertOpts: o e-mail pode falhar por horas (SMTP fora); a fila tenta de novo com recuo crescente.
func (NotifyArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: 12}
}

// MessageReader é o que o worker precisa do Store.
type MessageReader interface {
	Get(ctx context.Context, id uuid.UUID) (Message, error)
	MarkNotified(ctx context.Context, id uuid.UUID) error
}

// NotifyWorker envia o e-mail de aviso. A entrega é "pelo menos uma vez": se o
// envio der certo e a marcação no banco falhar, a tarefa repete e o e-mail sai
// duas vezes; é preferível a perder o aviso.
type NotifyWorker struct {
	river.WorkerDefaults[NotifyArgs]

	Store    MessageReader
	Mailer   mailer.Mailer
	To       []string
	Location *time.Location
}

// Work carrega a mensagem e envia o aviso.
func (w *NotifyWorker) Work(ctx context.Context, job *river.Job[NotifyArgs]) error {
	msg, err := w.Store.Get(ctx, job.Args.MessageID)
	if errors.Is(err, ErrNotFound) {
		// Excluída antes do envio (pedido do titular): nada a avisar.
		return river.JobCancel(err)
	}
	if err != nil {
		return err
	}
	if msg.NotifiedAt != nil || msg.Anonymized {
		return nil
	}

	email, err := BuildNotification(msg, w.To, w.location())
	if err != nil {
		return river.JobCancel(err)
	}
	if err := w.Mailer.Send(ctx, email); err != nil {
		return err
	}
	return w.Store.MarkNotified(ctx, msg.ID)
}

func (w *NotifyWorker) location() *time.Location {
	if w.Location == nil {
		return time.UTC
	}
	return w.Location
}

// InterestLabel traduz o interesse para o texto mostrado ao ateliê.
func InterestLabel(interest string) string {
	switch interest {
	case InterestKit:
		return "Kit sousplat + xícara"
	case InterestAvulso:
		return "Sousplat avulso"
	case InterestPersonalizado:
		return "Encomenda personalizada"
	case InterestOutro:
		return "Outro assunto"
	}
	return interest
}

// FormatPhone mostra (93) 99999-0000 a partir dos dígitos.
func FormatPhone(digits string) string {
	switch len(digits) {
	case 11:
		return fmt.Sprintf("(%s) %s-%s", digits[:2], digits[2:7], digits[7:])
	case 10:
		return fmt.Sprintf("(%s) %s-%s", digits[:2], digits[2:6], digits[6:])
	}
	return digits
}

var notificationHTML = template.Must(template.New("notification").Parse(`<!doctype html>
<html lang="pt-BR"><body style="font-family:system-ui,sans-serif;color:#4a1030;line-height:1.5">
<h2 style="margin:0 0 12px">Nova mensagem pelo site</h2>
<table cellpadding="4" style="border-collapse:collapse">
<tr><td><strong>Nome</strong></td><td>{{.Name}}</td></tr>
<tr><td><strong>WhatsApp</strong></td><td><a href="{{.WhatsAppURL}}">{{.Phone}}</a></td></tr>
{{if .Email}}<tr><td><strong>E-mail</strong></td><td>{{.Email}}</td></tr>{{end}}
<tr><td><strong>Assunto</strong></td><td>{{.Interest}}</td></tr>
<tr><td><strong>Recebida em</strong></td><td>{{.ReceivedAt}}</td></tr>
</table>
<p style="white-space:pre-wrap;background:#fff3f7;border-radius:8px;padding:12px">{{.Body}}</p>
<p style="color:#7a4259;font-size:14px">Para responder, toque no número do WhatsApp{{if .Email}} ou responda este e-mail{{end}}.</p>
</body></html>
`))

// BuildNotification monta o e-mail de aviso ao ateliê. Nenhum campo digitado
// pela pessoa vai para um cabeçalho sem passar por limpeza (o assunto usa o
// nome, que já vem sem quebras de linha); o HTML escapa tudo.
func BuildNotification(msg Message, to []string, loc *time.Location) (mailer.Message, error) {
	if len(to) == 0 {
		return mailer.Message{}, errors.New("contact: sem destinatário para o aviso")
	}

	phone := FormatPhone(msg.Phone)
	whatsapp := "https://wa.me/55" + msg.Phone
	received := msg.CreatedAt.In(loc).Format("02/01/2006 15:04")
	email := ""
	if msg.Email != nil {
		email = *msg.Email
	}

	var text strings.Builder
	text.WriteString("Nova mensagem pelo formulário do site\n\n")
	fmt.Fprintf(&text, "Nome: %s\n", msg.Name)
	fmt.Fprintf(&text, "WhatsApp: %s (%s)\n", phone, whatsapp)
	if email != "" {
		fmt.Fprintf(&text, "E-mail: %s\n", email)
	}
	fmt.Fprintf(&text, "Assunto: %s\n", InterestLabel(msg.Interest))
	fmt.Fprintf(&text, "Recebida em: %s\n\n", received)
	text.WriteString("Mensagem:\n")
	text.WriteString(msg.Body)
	text.WriteString("\n\nPara responder, use o WhatsApp")
	if email != "" {
		text.WriteString(" ou responda este e-mail")
	}
	text.WriteString(".\n")

	var html bytes.Buffer
	err := notificationHTML.Execute(&html, map[string]string{
		"Name":        msg.Name,
		"Phone":       phone,
		"WhatsAppURL": whatsapp,
		"Email":       email,
		"Interest":    InterestLabel(msg.Interest),
		"ReceivedAt":  received,
		"Body":        msg.Body,
	})
	if err != nil {
		return mailer.Message{}, fmt.Errorf("contact: montar HTML do aviso: %w", err)
	}

	return mailer.Message{
		To:      to,
		ReplyTo: email,
		Subject: fmt.Sprintf("Nova mensagem de %s — %s", msg.Name, InterestLabel(msg.Interest)),
		Text:    text.String(),
		HTML:    html.String(),
	}, nil
}
