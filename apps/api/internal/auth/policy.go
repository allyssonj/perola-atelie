package auth

import (
	_ "embed"
	"strings"
	"unicode/utf8"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
)

// Política de senha: tamanho mínimo, sem regra de composição (que só estimula
// "Senha@123"), recusando as mais comuns e as que contêm dados da própria pessoa.
const (
	MinPasswordLength = 12
	MaxPasswordLength = 128
)

//go:embed commonpasswords.txt
var commonPasswordsFile string

var commonPasswords = func() map[string]struct{} {
	set := map[string]struct{}{}
	for line := range strings.SplitSeq(commonPasswordsFile, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			set[strings.ToLower(line)] = struct{}{}
		}
	}
	return set
}()

// Códigos de erro da política de senha.
const (
	codePasswordTooShort = "password_too_short"
	codePasswordTooLong  = "password_too_long"
	codePasswordCommon   = "password_common"
	codePasswordPersonal = "password_personal"
	codePasswordPattern  = "password_pattern"
)

// CheckPassword confere a política. personal traz dados da pessoa (e-mail, nome)
// que não podem aparecer na senha. Devolve nil se a senha serve.
func CheckPassword(field, password string, personal ...string) *httpx.FieldError {
	fail := func(code, msg string) *httpx.FieldError {
		return &httpx.FieldError{Field: field, Code: code, Message: msg}
	}

	length := utf8.RuneCountInString(password)
	switch {
	case length < MinPasswordLength:
		return fail(codePasswordTooShort, "Use pelo menos 12 caracteres.")
	case length > MaxPasswordLength:
		return fail(codePasswordTooLong, "Use no máximo 128 caracteres.")
	}

	lower := strings.ToLower(password)
	if _, common := commonPasswords[lower]; common {
		return fail(codePasswordCommon, "Essa senha é muito comum. Escolha outra.")
	}
	if isRepetitive(lower) {
		return fail(codePasswordPattern, "Evite repetições e sequências óbvias.")
	}

	for _, item := range personal {
		for _, token := range personalTokens(item) {
			if strings.Contains(lower, token) {
				return fail(codePasswordPersonal, "A senha não pode conter seu nome ou e-mail.")
			}
		}
	}
	return nil
}

// isRepetitive pega "aaaaaaaaaaaa", "abababababab", "123123123123" e sequências
// crescentes de dígitos ou letras ("123456789012", "abcdefghijkl").
func isRepetitive(s string) bool {
	runes := []rune(s)
	for size := 1; size <= 4 && size <= len(runes)/3; size++ {
		repeated := true
		for i := size; i < len(runes); i++ {
			if runes[i] != runes[i%size] {
				repeated = false
				break
			}
		}
		if repeated {
			return true
		}
	}

	ascending := true
	for i := 1; i < len(runes); i++ {
		if runes[i] != runes[i-1]+1 {
			ascending = false
			break
		}
	}
	return ascending
}

// personalTokens extrai pedaços de pelo menos 4 letras do e-mail (parte local) e do nome.
func personalTokens(item string) []string {
	item = strings.ToLower(strings.TrimSpace(item))
	if at := strings.IndexByte(item, '@'); at > 0 {
		item = item[:at]
	}
	var tokens []string
	for _, part := range strings.FieldsFunc(item, func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9') && r <= 127
	}) {
		if utf8.RuneCountInString(part) >= 4 {
			tokens = append(tokens, part)
		}
	}
	return tokens
}
