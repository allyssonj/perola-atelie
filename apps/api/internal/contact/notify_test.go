package contact_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/mailer"
)

func sampleMessage() contact.Message {
	return contact.Message{
		ID:        uuid.New(),
		Name:      "Maria Silva",
		Phone:     "93999990000",
		Email:     ptr("maria@exemplo.com"),
		Interest:  "kit",
		Body:      "Quero 4 kits\npara presente <b>urgente</b>.",
		CreatedAt: time.Date(2026, 12, 10, 12, 30, 0, 0, time.UTC),
	}
}

func TestBuildNotification(t *testing.T) {
	t.Parallel()

	loc, err := time.LoadLocation("America/Belem")
	if err != nil {
		t.Fatal(err)
	}

	got, err := contact.BuildNotification(sampleMessage(), []string{"contato@perolaatelie.com.br"}, loc)
	if err != nil {
		t.Fatal(err)
	}

	if got.Subject != "Nova mensagem de Maria Silva — Kit sousplat + xícara" {
		t.Errorf("Subject = %q", got.Subject)
	}
	if got.ReplyTo != "maria@exemplo.com" {
		t.Errorf("ReplyTo = %q", got.ReplyTo)
	}
	for _, want := range []string{
		"Nome: Maria Silva",
		"WhatsApp: (93) 99999-0000 (https://wa.me/5593999990000)",
		"E-mail: maria@exemplo.com",
		"Assunto: Kit sousplat + xícara",
		"Recebida em: 10/12/2026 09:30", // 12:30 UTC = 09:30 em Belém
		"Quero 4 kits\npara presente <b>urgente</b>.",
	} {
		if !strings.Contains(got.Text, want) {
			t.Errorf("texto sem %q:\n%s", want, got.Text)
		}
	}

	// O HTML escapa o que a pessoa digitou.
	if strings.Contains(got.HTML, "<b>urgente</b>") || !strings.Contains(got.HTML, "&lt;b&gt;urgente&lt;/b&gt;") {
		t.Errorf("HTML não escapou a mensagem:\n%s", got.HTML)
	}
	if !strings.Contains(got.HTML, `href="https://wa.me/5593999990000"`) {
		t.Errorf("HTML sem o link do WhatsApp:\n%s", got.HTML)
	}
}

func TestBuildNotification_withoutEmail(t *testing.T) {
	t.Parallel()

	msg := sampleMessage()
	msg.Email = nil
	got, err := contact.BuildNotification(msg, []string{"a@b.com"}, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	if got.ReplyTo != "" || strings.Contains(got.Text, "E-mail:") || strings.Contains(got.Text, "responda este e-mail") {
		t.Errorf("e-mail ausente apareceu no texto:\n%s", got.Text)
	}
}

func TestBuildNotification_requiresRecipient(t *testing.T) {
	t.Parallel()

	if _, err := contact.BuildNotification(sampleMessage(), nil, time.UTC); err == nil {
		t.Error("esperava erro sem destinatário")
	}
}

func TestFormatPhone(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"93999990000": "(93) 99999-0000",
		"9335151234":  "(93) 3515-1234",
		"123":         "123",
	}
	for in, want := range tests {
		if got := contact.FormatPhone(in); got != want {
			t.Errorf("FormatPhone(%q) = %q; esperado %q", in, got, want)
		}
	}
}

type fakeReader struct {
	msg         contact.Message
	err         error
	markedCalls int
	markErr     error
}

func (f *fakeReader) Get(context.Context, uuid.UUID) (contact.Message, error) { return f.msg, f.err }

func (f *fakeReader) MarkNotified(context.Context, uuid.UUID) error {
	f.markedCalls++
	return f.markErr
}

func newJob(id uuid.UUID) *river.Job[contact.NotifyArgs] {
	return &river.Job[contact.NotifyArgs]{Args: contact.NotifyArgs{MessageID: id}}
}

func TestNotifyWorker_sendsAndMarks(t *testing.T) {
	t.Parallel()

	store := &fakeReader{msg: sampleMessage()}
	rec := &mailer.Recorder{}
	w := &contact.NotifyWorker{Store: store, Mailer: rec, To: []string{"contato@perolaatelie.com.br"}}

	if err := w.Work(t.Context(), newJob(store.msg.ID)); err != nil {
		t.Fatal(err)
	}
	if len(rec.Sent()) != 1 || store.markedCalls != 1 {
		t.Errorf("enviados = %d, marcados = %d", len(rec.Sent()), store.markedCalls)
	}
}

func TestNotifyWorker_retriesWhenSendFails(t *testing.T) {
	t.Parallel()

	store := &fakeReader{msg: sampleMessage()}
	boom := errors.New("smtp fora do ar")
	w := &contact.NotifyWorker{Store: store, Mailer: &mailer.Recorder{Err: boom}, To: []string{"a@b.com"}}

	err := w.Work(t.Context(), newJob(store.msg.ID))
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	var cancel *river.JobCancelError
	if errors.As(err, &cancel) {
		t.Error("falha de envio não pode cancelar a tarefa: precisa tentar de novo")
	}
	if store.markedCalls != 0 {
		t.Error("marcou como enviada sem enviar")
	}
}

func TestNotifyWorker_skips(t *testing.T) {
	t.Parallel()

	now := time.Now()
	notified := sampleMessage()
	notified.NotifiedAt = &now
	anonymized := sampleMessage()
	anonymized.Anonymized = true

	for name, msg := range map[string]contact.Message{"já avisada": notified, "anonimizada": anonymized} {
		store := &fakeReader{msg: msg}
		rec := &mailer.Recorder{}
		w := &contact.NotifyWorker{Store: store, Mailer: rec, To: []string{"a@b.com"}}

		if err := w.Work(t.Context(), newJob(msg.ID)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if len(rec.Sent()) != 0 {
			t.Errorf("%s: enviou e-mail", name)
		}
	}
}

func TestNotifyWorker_cancelsWhenMessageWasDeleted(t *testing.T) {
	t.Parallel()

	store := &fakeReader{err: contact.ErrNotFound}
	w := &contact.NotifyWorker{Store: store, Mailer: &mailer.Recorder{}, To: []string{"a@b.com"}}

	err := w.Work(t.Context(), newJob(uuid.New()))

	var cancel *river.JobCancelError
	if !errors.As(err, &cancel) {
		t.Errorf("esperava cancelamento, veio %v", err)
	}
}
