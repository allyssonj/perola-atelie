package validate_test

import (
	"strings"
	"testing"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

func TestPhone(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in     string
		want   string
		wantOK bool
	}{
		{"93999990000", "93999990000", true},
		{"(93) 99999-0000", "93999990000", true},
		{"+55 (93) 99999-0000", "93999990000", true},
		{"5593999990000", "93999990000", true},
		{"(93) 3515-1234", "9335151234", true}, // fixo
		{"93899990000", "93899990000", false},  // 11 dígitos sem o 9
		{"999990000", "999990000", false},      // sem DDD
		{"", "", false},
		{"abc", "", false},
		{"939999900001", "939999900001", false}, // 12 dígitos
	}
	for _, tt := range tests {
		got, ok := validate.Phone(tt.in)
		if got != tt.want || ok != tt.wantOK {
			t.Errorf("Phone(%q) = %q, %v; esperado %q, %v", tt.in, got, ok, tt.want, tt.wantOK)
		}
	}
}

func TestEmail(t *testing.T) {
	t.Parallel()

	good := map[string]string{
		"maria@exemplo.com":            "maria@exemplo.com",
		"Maria.Silva@Exemplo.COM":      "maria.silva@exemplo.com",
		"  maria+loja@exemplo.com.br ": "maria+loja@exemplo.com.br",
	}
	for in, want := range good {
		if got, ok := validate.Email(in); !ok || got != want {
			t.Errorf("Email(%q) = %q, %v; esperado %q", in, got, ok, want)
		}
	}

	bad := []string{
		"", "maria", "maria@", "@exemplo.com", "maria@exemplo", "maria@.com", "maria@exemplo.",
		"Maria <maria@exemplo.com>", "maria@exemplo.com, outra@exemplo.com", "maria @exemplo.com",
		"maria@exemplo.com\r\nBcc: x@y.com", `"maria"@exemplo.com`, strings.Repeat("a", 250) + "@exemplo.com",
	}
	for _, in := range bad {
		if got, ok := validate.Email(in); ok {
			t.Errorf("Email(%q) aceitou (%q)", in, got)
		}
	}
}

func TestCleanLine(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"  Maria   Silva ":             "Maria Silva",
		"Maria\r\nBcc: x@y.com":        "Maria Bcc: x@y.com",
		"Ma\x00ria":                    "Maria",
		"Maria\xe2\x80\xa8Silva":       "Maria Silva",
		"\xef\xbb\xbfMaria":            "Maria",
		"João da Conceição":            "João da Conceição",
		string([]byte{'a', 0xff, 'b'}): "ab",
		"\t\n ":                        "",
	}
	for in, want := range tests {
		if got := validate.CleanLine(in); got != want {
			t.Errorf("CleanLine(%q) = %q; esperado %q", in, got, want)
		}
	}
}

func TestCleanText(t *testing.T) {
	t.Parallel()

	in := "  Olá!\r\nQuero 4 kits.\rObrigada\x00\x07\t:)  "
	want := "Olá!\nQuero 4 kits.\nObrigada\t:)"
	if got := validate.CleanText(in); got != want {
		t.Errorf("CleanText = %q; esperado %q", got, want)
	}
}

func TestErrors(t *testing.T) {
	t.Parallel()

	var errs validate.Errors
	if errs.Any() {
		t.Fatal("Any em vazio")
	}

	if errs.Length("name", "O nome", "Ma", 2, 5) != true {
		t.Error("tamanho válido recusado")
	}
	if errs.Length("name", "O nome", "", 2, 5) || errs.Length("name", "O nome", "M", 2, 5) || errs.Length("name", "O nome", "Mariana", 2, 5) {
		t.Error("tamanho inválido aceito")
	}
	// conta caracteres, não bytes
	if !errs.Length("name", "O nome", "Ação", 2, 4) {
		t.Error("contou bytes em vez de caracteres")
	}
	if errs.OneOf("interest", "O interesse", "xis", "kit", "avulso") || !errs.OneOf("interest", "O interesse", "kit", "kit", "avulso") {
		t.Error("OneOf incorreto")
	}

	got := errs.List()
	codes := []string{validate.CodeRequired, validate.CodeTooShort, validate.CodeTooLong, validate.CodeNotAllow}
	if len(got) != len(codes) {
		t.Fatalf("erros = %+v", got)
	}
	for i, code := range codes {
		if got[i].Code != code {
			t.Errorf("erro %d: código %q, esperado %q", i, got[i].Code, code)
		}
	}
	if !strings.Contains(got[2].Message, "no máximo 5") {
		t.Errorf("mensagem = %q", got[2].Message)
	}
}
