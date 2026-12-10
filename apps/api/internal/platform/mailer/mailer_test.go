package mailer_test

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/config"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/mailer"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/testenv"
)

type mailpitMessage struct {
	ID      string
	Subject string
	To      []struct{ Address string }
	ReplyTo []struct{ Address string }
	From    struct{ Address, Name string }
	Text    string
	HTML    string
}

func fetch(t *testing.T, url string, out any) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if err := json.Unmarshal(body, out); err != nil {
		t.Fatalf("%s: %v\n%s", url, err, body)
	}
}

func TestSMTPMailer_sendsToMailpit(t *testing.T) {
	mp := testenv.Mailpit(t)

	m, err := mailer.NewSMTP(mailer.SMTPOptions{
		Host: mp.Host, Port: mp.SMTPPort, TLS: config.SMTPTLSNone,
		From: "Pérola Ateliê <nao-responda@perolaatelie.com.br>",
	})
	if err != nil {
		t.Fatal(err)
	}

	err = m.Send(t.Context(), mailer.Message{
		To:      []string{"contato@perolaatelie.com.br", "dona@perolaatelie.com.br"},
		ReplyTo: "maria@exemplo.com",
		Subject: "Nova mensagem de Maria — Kit sousplat + xícara",
		Text:    "Olá, ateliê!\nAcentuação: ção ã é.",
		HTML:    "<p>Olá, <strong>ateliê</strong>!</p>",
	})
	if err != nil {
		t.Fatal(err)
	}

	var list struct {
		Messages []struct{ ID string } `json:"messages"`
	}
	fetch(t, mp.APIURL+"/api/v1/messages", &list)
	if len(list.Messages) != 1 {
		t.Fatalf("mensagens na caixa = %d", len(list.Messages))
	}

	var got mailpitMessage
	fetch(t, mp.APIURL+"/api/v1/message/"+list.Messages[0].ID, &got)

	if got.Subject != "Nova mensagem de Maria — Kit sousplat + xícara" {
		t.Errorf("Subject = %q", got.Subject)
	}
	if got.From.Address != "nao-responda@perolaatelie.com.br" || got.From.Name != "Pérola Ateliê" {
		t.Errorf("From = %+v", got.From)
	}
	if len(got.To) != 2 || len(got.ReplyTo) != 1 || got.ReplyTo[0].Address != "maria@exemplo.com" {
		t.Errorf("To = %+v, ReplyTo = %+v", got.To, got.ReplyTo)
	}
	if !strings.Contains(got.Text, "Acentuação: ção ã é.") || !strings.Contains(got.HTML, "<strong>ateliê</strong>") {
		t.Errorf("corpo = %q / %q", got.Text, got.HTML)
	}
}

func TestSMTPMailer_errors(t *testing.T) {
	t.Parallel()

	ok := mailer.SMTPOptions{Host: "localhost", Port: 1, TLS: config.SMTPTLSNone, From: "a@b.com", Timeout: time.Second}

	if _, err := mailer.NewSMTP(mailer.SMTPOptions{}); err == nil {
		t.Error("sem host deveria falhar")
	}
	bad := ok
	bad.From = "isso nao e email"
	if _, err := mailer.NewSMTP(bad); err == nil {
		t.Error("remetente inválido deveria falhar")
	}
	bad = ok
	bad.TLS = "talvez"
	if _, err := mailer.NewSMTP(bad); err == nil {
		t.Error("TLS desconhecido deveria falhar")
	}

	m, err := mailer.NewSMTP(ok)
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Send(t.Context(), mailer.Message{Subject: "x", Text: "y"}); err == nil {
		t.Error("sem destinatário deveria falhar")
	}
	// Servidor inacessível: erro devolvido (a fila tenta de novo).
	if err := m.Send(t.Context(), mailer.Message{To: []string{"a@b.com"}, Subject: "x", Text: "y"}); err == nil {
		t.Error("servidor inacessível deveria falhar")
	}
}

func TestRecorder(t *testing.T) {
	t.Parallel()

	r := &mailer.Recorder{}
	if err := r.Send(t.Context(), mailer.Message{Subject: "a"}); err != nil {
		t.Fatal(err)
	}
	if got := r.Sent(); len(got) != 1 || got[0].Subject != "a" {
		t.Errorf("Sent = %+v", got)
	}

	r.Err = io.ErrClosedPipe
	if err := r.Send(t.Context(), mailer.Message{Subject: "b"}); err == nil || len(r.Sent()) != 1 {
		t.Error("com Err definido não deveria gravar")
	}
}
