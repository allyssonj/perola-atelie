// Package mailer envia e-mail transacional por SMTP, atrás da interface Mailer.
// Em desenvolvimento o destino é o Mailpit (compose.yaml); em produção bastam as
// credenciais SMTP e os registros SPF, DKIM e DMARC do domínio remetente.
package mailer

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"time"

	gomail "github.com/wneessen/go-mail"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/config"
)

// Message é um e-mail de texto com versão HTML opcional.
type Message struct {
	To      []string
	ReplyTo string // opcional
	Subject string
	Text    string
	HTML    string // opcional
}

// Mailer envia mensagens. Quem consome declara a interface que precisar; esta é a completa.
type Mailer interface {
	Send(ctx context.Context, msg Message) error
}

// SMTPOptions configura o SMTPMailer.
type SMTPOptions struct {
	Host     string
	Port     int
	User     string
	Password string
	// TLS: config.SMTPTLSNone, config.SMTPTLSStartTLS ou config.SMTPTLSImplicit.
	TLS     string
	From    string
	Timeout time.Duration
}

// SMTPOptionsFrom monta as opções a partir da configuração da API.
func SMTPOptionsFrom(cfg config.Config) SMTPOptions {
	return SMTPOptions{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		User:     cfg.SMTPUser,
		Password: cfg.SMTPPassword,
		TLS:      cfg.SMTPTLS,
		From:     cfg.MailFrom,
	}
}

// SMTPMailer envia por SMTP. Abre uma conexão por mensagem: o volume é baixo e
// isso evita lidar com conexão ociosa derrubada pelo servidor.
type SMTPMailer struct {
	opts SMTPOptions
}

// NewSMTP valida as opções e devolve o Mailer. Não conecta ainda.
func NewSMTP(opts SMTPOptions) (*SMTPMailer, error) {
	if opts.Host == "" {
		return nil, errors.New("mailer: SMTP_HOST vazio")
	}
	if _, err := mail.ParseAddress(opts.From); err != nil {
		return nil, fmt.Errorf("mailer: remetente inválido: %w", err)
	}
	if opts.Timeout <= 0 {
		opts.Timeout = 15 * time.Second
	}
	if _, err := buildClient(opts); err != nil {
		return nil, err
	}
	return &SMTPMailer{opts: opts}, nil
}

// Send monta e envia a mensagem. Erros de rede são devolvidos para a fila tentar de novo.
func (m *SMTPMailer) Send(ctx context.Context, msg Message) error {
	if len(msg.To) == 0 {
		return errors.New("mailer: sem destinatário")
	}

	email := gomail.NewMsg()
	if err := email.From(m.opts.From); err != nil {
		return fmt.Errorf("mailer: remetente: %w", err)
	}
	for _, to := range msg.To {
		if err := email.AddTo(to); err != nil {
			return fmt.Errorf("mailer: destinatário %q: %w", to, err)
		}
	}
	if msg.ReplyTo != "" {
		if err := email.ReplyTo(msg.ReplyTo); err != nil {
			return fmt.Errorf("mailer: reply-to %q: %w", msg.ReplyTo, err)
		}
	}
	email.Subject(msg.Subject)
	email.SetMessageID()
	email.SetDate()
	email.SetBodyString(gomail.TypeTextPlain, msg.Text)
	if msg.HTML != "" {
		email.AddAlternativeString(gomail.TypeTextHTML, msg.HTML)
	}

	client, err := buildClient(m.opts)
	if err != nil {
		return err
	}
	if err := client.DialAndSendWithContext(ctx, email); err != nil {
		return fmt.Errorf("mailer: enviar: %w", err)
	}
	return nil
}

func buildClient(opts SMTPOptions) (*gomail.Client, error) {
	clientOpts := []gomail.Option{
		gomail.WithPort(opts.Port),
		gomail.WithTimeout(opts.Timeout),
	}

	switch opts.TLS {
	case config.SMTPTLSNone:
		clientOpts = append(clientOpts, gomail.WithTLSPolicy(gomail.NoTLS))
	case config.SMTPTLSStartTLS:
		clientOpts = append(clientOpts, gomail.WithTLSPolicy(gomail.TLSMandatory))
	case config.SMTPTLSImplicit:
		clientOpts = append(clientOpts, gomail.WithSSL())
	default:
		return nil, fmt.Errorf("mailer: modo de TLS desconhecido %q", opts.TLS)
	}

	if opts.User != "" {
		clientOpts = append(clientOpts,
			gomail.WithSMTPAuth(gomail.SMTPAuthAutoDiscover),
			gomail.WithUsername(opts.User),
			gomail.WithPassword(opts.Password),
		)
	}

	client, err := gomail.NewClient(opts.Host, clientOpts...)
	if err != nil {
		return nil, fmt.Errorf("mailer: configurar SMTP: %w", err)
	}
	return client, nil
}
