package contact_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/allyssonj/perola-atelie/apps/api/internal/contact"
)

func ptr[T any](v T) *T { return &v }

func validInput() contact.Input {
	return contact.Input{
		Name:               "Maria Silva",
		Phone:              "(93) 99999-0000",
		Interest:           "kit",
		Message:            "Quero 4 kits para presente.",
		Consent:            true,
		ConsentTextVersion: "2026-12-10",
	}
}

func TestValidate_normalizes(t *testing.T) {
	t.Parallel()

	in := validInput()
	in.Name = "  Maria \r\n  Silva "
	in.Email = ptr("  Maria@Exemplo.COM ")
	in.Message = "  Quero 4 kits\r\npara presente.\x00  "
	in.Source = ptr("site-novo")

	got, err := in.Validate()
	if err != nil {
		t.Fatal(err)
	}

	if got.Name != "Maria Silva" || got.Phone != "93999990000" {
		t.Errorf("nome/telefone = %q / %q", got.Name, got.Phone)
	}
	if got.Email == nil || *got.Email != "maria@exemplo.com" {
		t.Errorf("email = %v", got.Email)
	}
	if got.Message != "Quero 4 kits\npara presente." {
		t.Errorf("message = %q", got.Message)
	}
	if got.Source != "site-novo" || got.ConsentTextVersion != "2026-12-10" || got.Interest != "kit" {
		t.Errorf("clean = %+v", got)
	}
}

func TestValidate_defaultsAndEmptyEmail(t *testing.T) {
	t.Parallel()

	in := validInput()
	in.Email = ptr("   ")

	got, err := in.Validate()
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != nil {
		t.Errorf("email vazio deveria virar nulo, veio %q", *got.Email)
	}
	if got.Source != contact.DefaultSource {
		t.Errorf("source = %q", got.Source)
	}
}

func TestValidate_errors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		mutate    func(*contact.Input)
		wantField string
		wantCode  string
	}{
		{"nome vazio", func(i *contact.Input) { i.Name = "  " }, "name", "required"},
		{"nome curto", func(i *contact.Input) { i.Name = "M" }, "name", "too_short"},
		{"nome longo", func(i *contact.Input) { i.Name = strings.Repeat("a", 81) }, "name", "too_long"},
		{"telefone sem DDD", func(i *contact.Input) { i.Phone = "999990000" }, "phone", "invalid_phone"},
		{"celular sem 9", func(i *contact.Input) { i.Phone = "93899990000" }, "phone", "invalid_phone"},
		{"e-mail inválido", func(i *contact.Input) { i.Email = ptr("maria@") }, "email", "invalid_email"},
		{"e-mail com cabeçalho", func(i *contact.Input) { i.Email = ptr("a@b.com\r\nBcc: x@y.com") }, "email", "invalid_email"},
		{"assunto desconhecido", func(i *contact.Input) { i.Interest = "jogos" }, "interest", "not_allowed"},
		{"mensagem curta", func(i *contact.Input) { i.Message = "oi" }, "message", "too_short"},
		{"mensagem longa", func(i *contact.Input) { i.Message = strings.Repeat("a", 1001) }, "message", "too_long"},
		{"mensagem só de espaços", func(i *contact.Input) { i.Message = strings.Repeat(" ", 20) }, "message", "required"},
		{"sem consentimento", func(i *contact.Input) { i.Consent = false }, "consent", "consent_required"},
		{"versão do texto vazia", func(i *contact.Input) { i.ConsentTextVersion = "" }, "consentTextVersion", "invalid"},
		{"versão do texto com espaço", func(i *contact.Input) { i.ConsentTextVersion = "v 1" }, "consentTextVersion", "invalid"},
		{"origem inválida", func(i *contact.Input) { i.Source = ptr("Site Novo") }, "source", "invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			in := validInput()
			tt.mutate(&in)

			_, err := in.Validate()

			var verr *contact.ValidationError
			if !errors.As(err, &verr) {
				t.Fatalf("esperava ValidationError, veio %v", err)
			}
			if len(verr.Errors) != 1 || verr.Errors[0].Field != tt.wantField || verr.Errors[0].Code != tt.wantCode {
				t.Errorf("erros = %+v; esperado %s/%s", verr.Errors, tt.wantField, tt.wantCode)
			}
			if verr.Errors[0].Message == "" {
				t.Error("mensagem vazia")
			}
		})
	}
}

func TestValidate_collectsAllErrors(t *testing.T) {
	t.Parallel()

	_, err := contact.Input{}.Validate()

	var verr *contact.ValidationError
	if !errors.As(err, &verr) {
		t.Fatalf("err = %v", err)
	}
	fields := map[string]bool{}
	for _, e := range verr.Errors {
		fields[e.Field] = true
	}
	for _, want := range []string{"name", "phone", "interest", "message", "consent", "consentTextVersion"} {
		if !fields[want] {
			t.Errorf("faltou erro para %s: %+v", want, verr.Errors)
		}
	}
}

func TestValidate_countsCharactersNotBytes(t *testing.T) {
	t.Parallel()

	in := validInput()
	in.Name = strings.Repeat("ã", 80) // 160 bytes, 80 caracteres
	if _, err := in.Validate(); err != nil {
		t.Errorf("80 caracteres acentuados deveriam passar: %v", err)
	}
}
