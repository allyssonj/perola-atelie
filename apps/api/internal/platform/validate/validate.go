// Package validate reúne as regras de campo usadas pelos módulos: elas devolvem
// os erros no formato 422 da API (campo, código estável e mensagem em português).
package validate

import (
	"net/mail"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
)

// Códigos de erro estáveis (o front pode traduzir ou tratar por código).
const (
	CodeRequired  = "required"
	CodeTooShort  = "too_short"
	CodeTooLong   = "too_long"
	CodeInvalid   = "invalid"
	CodeInvalidPh = "invalid_phone"
	CodeInvalidEm = "invalid_email"
	CodeNotAllow  = "not_allowed"
)

// Errors acumula erros de campo.
type Errors struct {
	list []httpx.FieldError
}

// Add registra um erro.
func (e *Errors) Add(field, code, message string) {
	e.list = append(e.list, httpx.FieldError{Field: field, Code: code, Message: message})
}

// Any diz se há erros.
func (e *Errors) Any() bool { return len(e.list) > 0 }

// List devolve os erros registrados.
func (e *Errors) List() []httpx.FieldError { return e.list }

// CleanLine limpa um texto de uma linha: troca qualquer sequência de espaços e
// quebras por um espaço só, tira as pontas e remove caracteres de controle.
// Serve para nomes e qualquer valor que vá para cabeçalhos de e-mail ou logs.
func CleanLine(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r):
			return ' '
		case isInvisible(r):
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// CleanText limpa um texto de várias linhas: normaliza quebras de linha para
// "\n", remove NUL e caracteres de controle (menos \n e \t) e apara as pontas.
func CleanText(s string) string {
	s = strings.ToValidUTF8(s, "")
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if isInvisible(r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(s)
}

// isInvisible: controle (inclui NUL), separadores de linha/parágrafo Unicode e BOM.
func isInvisible(r rune) bool {
	return unicode.IsControl(r) || r == 0x2028 || r == 0x2029 || r == 0xFEFF
}

// Length confere o tamanho em caracteres (não em bytes). Devolve true se passou.
func (e *Errors) Length(field, label, value string, minLen, maxLen int) bool {
	n := utf8.RuneCountInString(value)
	switch {
	case n == 0 && minLen > 0:
		e.Add(field, CodeRequired, label+" é obrigatório.")
	case n < minLen:
		e.Add(field, CodeTooShort, label+" deve ter pelo menos "+strconv.Itoa(minLen)+" caracteres.")
	case n > maxLen:
		e.Add(field, CodeTooLong, label+" deve ter no máximo "+strconv.Itoa(maxLen)+" caracteres.")
	default:
		return true
	}
	return false
}

// OneOf confere se value está entre os permitidos.
func (e *Errors) OneOf(field, label, value string, allowed ...string) bool {
	for _, a := range allowed {
		if value == a {
			return true
		}
	}
	e.Add(field, CodeNotAllow, label+" não é uma opção válida.")
	return false
}

// Phone normaliza um telefone brasileiro para só dígitos (aceita máscara e +55)
// e confere DDD: 10 dígitos (fixo) ou 11 (celular, começando com 9 depois do DDD).
func Phone(s string) (digits string, ok bool) {
	var b strings.Builder
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits = b.String()
	if len(digits) > 11 && strings.HasPrefix(digits, "55") {
		digits = digits[2:]
	}

	switch len(digits) {
	case 11:
		ok = digits[2] == '9'
	case 10:
		ok = true
	}
	return digits, ok
}

// Email confere um e-mail simples (sem nome de exibição, sem comentários) e o
// devolve em minúsculas.
func Email(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" || len(s) > 254 || strings.ContainsAny(s, " <>,;\"") {
		return "", false
	}
	addr, err := mail.ParseAddress(s)
	if err != nil || addr.Address != s {
		return "", false
	}
	at := strings.LastIndex(s, "@")
	domain := s[at+1:]
	if !strings.Contains(domain, ".") || strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", false
	}
	return strings.ToLower(s), true
}
