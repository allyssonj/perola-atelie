package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
)

func TestCheckPassword(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		password string
		personal []string
		want     string // código do erro; vazio = aceita
	}{
		{"boa", "ferrugem-azul-cavalo-77", nil, ""},
		{"frase longa sem símbolos", "minha casa fica perto do rio xingu", nil, ""},
		{"acentos contam como um caractere", "çççççççççç1a", nil, ""},
		{"curta", "abc123", nil, codePasswordTooShort},
		{"onze caracteres", "abcdefghij1", nil, codePasswordTooShort},
		{"doze caracteres ok", "x7k2m9q4w8zp", nil, ""},
		{"longa demais", strings.Repeat("ab1", 50), nil, codePasswordTooLong},
		{"comum", "perolaatelie1", nil, codePasswordCommon},
		{"comum em maiúsculas", "PASSWORD1234", nil, codePasswordCommon},
		{"repetição", "aaaaaaaaaaaaaa", nil, codePasswordPattern},
		{"par repetido", "abababababab", nil, codePasswordPattern},
		{"trio repetido", "123123123123", nil, codePasswordPattern},
		{"sequência de letras", "mnopqrstuvwx", nil, codePasswordPattern},
		{"com o nome", "dona-perola-2026-x", []string{"Dona Pérola"}, codePasswordPersonal},
		{"com o e-mail", "maria.souza@x.com!!", []string{"maria.souza@x.com"}, codePasswordPersonal},
		{"sem relação com os dados", "ferrugem-azul-cavalo-77", []string{"Dona Pérola", "dona@x.com"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := CheckPassword("password", tt.password, tt.personal...)
			switch {
			case tt.want == "" && got != nil:
				t.Errorf("recusou: %+v", got)
			case tt.want != "" && got == nil:
				t.Errorf("aceitou; esperava %s", tt.want)
			case got != nil && (got.Code != tt.want || got.Field != "password" || got.Message == ""):
				t.Errorf("erro = %+v, esperava %s", got, tt.want)
			}
		})
	}
}

func TestLockDuration(t *testing.T) {
	t.Parallel()

	want := map[int]time.Duration{
		0: 0, 4: 0,
		5: time.Minute, 6: 2 * time.Minute, 7: 4 * time.Minute, 8: 8 * time.Minute, 9: 16 * time.Minute,
		10: 30 * time.Minute, 11: 30 * time.Minute, 1000: 30 * time.Minute,
	}
	for failures, d := range want {
		if got := lockDuration(failures); got != d {
			t.Errorf("lockDuration(%d) = %v, esperava %v", failures, got, d)
		}
	}
}

func TestTOTPStep_window(t *testing.T) {
	t.Parallel()

	key, err := newTOTPKey("Pérola Ateliê", "dona@exemplo.com")
	if err != nil {
		t.Fatal(err)
	}
	secret := key.Secret()
	now := time.Unix(1_800_000_000, 0)
	current := now.Unix() / 30

	codeAt := func(step int64) string {
		c, err := hotp.GenerateCodeCustom(secret, uint64(step), hotp.ValidateOpts{Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	for offset := int64(-1); offset <= 1; offset++ {
		step, ok := totpStep(secret, codeAt(current+offset), now)
		if !ok || step != current+offset {
			t.Errorf("offset %d: step=%d ok=%v", offset, step, ok)
		}
	}
	for _, offset := range []int64{-3, 3, 10} {
		if _, ok := totpStep(secret, codeAt(current+offset), now); ok {
			t.Errorf("offset %d deveria ser recusado", offset)
		}
	}
	for _, bad := range []string{"", "12345", "1234567", "abcdef", "      "} {
		if _, ok := totpStep(secret, bad, now); ok {
			t.Errorf("%q aceito", bad)
		}
	}
	if _, ok := totpStep(secret, " "+codeAt(current)+" ", now); !ok {
		t.Error("espaços ao redor deveriam ser tolerados")
	}
}

func TestLooksLikeTOTP(t *testing.T) {
	t.Parallel()

	for code, want := range map[string]bool{"123456": true, "000000": true, "12345": false, "1234567": false, "12345a": false, "ABCD-EFGH-IJKL": false, "": false} {
		if got := looksLikeTOTP(code); got != want {
			t.Errorf("looksLikeTOTP(%q) = %v", code, got)
		}
	}
}

func TestBuildEmail(t *testing.T) {
	t.Parallel()

	user := dbgen.User{Name: "Dona Pérola", Email: "dona@exemplo.com"}
	tests := []struct {
		tmpl    string
		subject string
		link    string
	}{
		{EmailInvite, "Convite para o painel da Pérola Ateliê", "https://painel.exemplo.com.br/convite?token=a%2Bb"},
		{EmailPasswordReset, "Redefinição de senha — Pérola Ateliê", "https://painel.exemplo.com.br/redefinir-senha?token=a%2Bb"},
		{EmailPasswordChanged, "Sua senha foi alterada — Pérola Ateliê", ""},
	}
	for _, tt := range tests {
		// A barra final do ADMIN_URL não gera "//" no link.
		msg, err := BuildEmail(tt.tmpl, user, "a+b", "https://painel.exemplo.com.br/")
		if err != nil {
			t.Fatalf("%s: %v", tt.tmpl, err)
		}
		if msg.Subject != tt.subject || len(msg.To) != 1 || msg.To[0] != "dona@exemplo.com" {
			t.Errorf("%s: %+v", tt.tmpl, msg)
		}
		if !strings.Contains(msg.Text, "Dona") || strings.Contains(msg.Text, "Dona Pérola") {
			t.Errorf("%s: deveria usar só o primeiro nome:\n%s", tt.tmpl, msg.Text)
		}
		if tt.link != "" && (!strings.Contains(msg.Text, tt.link) || !strings.Contains(msg.HTML, tt.link)) {
			t.Errorf("%s: sem o link %s:\n%s", tt.tmpl, tt.link, msg.Text)
		}
		if tt.link == "" && strings.Contains(msg.Text, "token=") {
			t.Errorf("%s: não deveria ter link com token", tt.tmpl)
		}
	}

	if _, err := BuildEmail("inexistente", user, "t", "https://x"); err == nil {
		t.Error("modelo desconhecido deveria falhar")
	}
	if _, err := BuildEmail(EmailInvite, user, "", "https://x"); err == nil {
		t.Error("convite sem token deveria falhar")
	}

	// Nomes com HTML não escapam do e-mail HTML.
	evil, err := BuildEmail(EmailPasswordChanged, dbgen.User{Name: "<script>alert(1)</script>", Email: "x@y.com"}, "", "https://x")
	if err != nil || strings.Contains(evil.HTML, "<script>") {
		t.Errorf("HTML sem escape: %v\n%s", err, evil.HTML)
	}
}
