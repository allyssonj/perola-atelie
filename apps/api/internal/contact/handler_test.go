package contact_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

type fakeCreator struct {
	created contact.Created
	err     error
	gotIn   contact.Input
	gotIP   string
}

func (f *fakeCreator) Create(_ context.Context, in contact.Input, ip string) (contact.Created, error) {
	f.gotIn, f.gotIP = in, ip
	return f.created, f.err
}

func newRequest() apigen.CreateContactMessageRequestObject {
	return apigen.CreateContactMessageRequestObject{Body: &apigen.ContactMessageInput{
		Name:               "Maria Silva",
		Phone:              "93999990000",
		Interest:           apigen.ContactInterestKit,
		Message:            "Quero 4 kits para presente.",
		Consent:            true,
		ConsentTextVersion: "2026-12-10",
	}}
}

func TestHandler_created(t *testing.T) {
	t.Parallel()

	id := uuid.New()
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	creator := &fakeCreator{created: contact.Created{ID: id, CreatedAt: at}}
	h := contact.NewHandler(creator, slog.New(slog.DiscardHandler))

	resp, err := h.CreateContactMessage(t.Context(), newRequest())
	if err != nil {
		t.Fatal(err)
	}

	got, ok := resp.(apigen.CreateContactMessage201JSONResponse)
	if !ok || got.Id != id || !got.CreatedAt.Equal(at) {
		t.Fatalf("resposta = %#v", resp)
	}
	if creator.gotIn.Interest != "kit" || creator.gotIn.Phone != "93999990000" || !creator.gotIn.Consent {
		t.Errorf("entrada repassada = %+v", creator.gotIn)
	}
}

func TestHandler_validationError(t *testing.T) {
	t.Parallel()

	creator := &fakeCreator{err: &contact.ValidationError{Errors: []httpx.FieldError{
		{Field: "phone", Code: validate.CodeInvalidPh, Message: "Informe o WhatsApp com DDD."},
	}}}
	h := contact.NewHandler(creator, slog.New(slog.DiscardHandler))

	resp, err := h.CreateContactMessage(t.Context(), newRequest())
	if err != nil {
		t.Fatal(err)
	}

	got, ok := resp.(apigen.CreateContactMessage422ApplicationProblemPlusJSONResponse)
	if !ok {
		t.Fatalf("resposta = %#v", resp)
	}
	if got.Status != 422 || got.Errors == nil || len(*got.Errors) != 1 || (*got.Errors)[0].Field != "phone" {
		t.Errorf("problem = %+v", got)
	}
	if !strings.HasSuffix(got.Type, "/validacao") {
		t.Errorf("type = %q", got.Type)
	}
}

func TestHandler_rateLimited(t *testing.T) {
	t.Parallel()

	creator := &fakeCreator{err: &contact.RateLimitedError{RetryAfter: 90*time.Second + 400*time.Millisecond}}
	h := contact.NewHandler(creator, slog.New(slog.DiscardHandler))

	resp, err := h.CreateContactMessage(t.Context(), newRequest())
	if err != nil {
		t.Fatal(err)
	}

	got, ok := resp.(apigen.CreateContactMessage429ApplicationProblemPlusJSONResponse)
	if !ok {
		t.Fatalf("resposta = %#v", resp)
	}
	if got.Headers.RetryAfter == nil || *got.Headers.RetryAfter != 90 {
		t.Errorf("Retry-After = %v", got.Headers.RetryAfter)
	}
	if got.Body.Status != 429 {
		t.Errorf("problem = %+v", got.Body)
	}

	// Mesmo na resposta HTTP de verdade o cabeçalho sai.
	rec := httptest.NewRecorder()
	if err := got.VisitCreateContactMessageResponse(rec); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "90" {
		t.Errorf("HTTP = %d, Retry-After = %q", rec.Code, rec.Header().Get("Retry-After"))
	}
}

func TestHandler_retryAfterIsAtLeastOneSecond(t *testing.T) {
	t.Parallel()

	h := contact.NewHandler(&fakeCreator{err: &contact.RateLimitedError{RetryAfter: 10 * time.Millisecond}}, slog.New(slog.DiscardHandler))

	resp, _ := h.CreateContactMessage(t.Context(), newRequest())
	got := resp.(apigen.CreateContactMessage429ApplicationProblemPlusJSONResponse)
	if *got.Headers.RetryAfter != 1 {
		t.Errorf("Retry-After = %d", *got.Headers.RetryAfter)
	}
}

func TestHandler_unexpectedErrorBubblesUp(t *testing.T) {
	t.Parallel()

	boom := errors.New("banco caiu")
	h := contact.NewHandler(&fakeCreator{err: boom}, slog.New(slog.DiscardHandler))

	resp, err := h.CreateContactMessage(t.Context(), newRequest())
	if !errors.Is(err, boom) || resp != nil {
		t.Errorf("resp = %v, err = %v", resp, err)
	}
}
