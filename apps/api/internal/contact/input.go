// Package contact recebe as mensagens do formulário de contato da landing e
// avisa o ateliê por e-mail.
package contact

import (
	"regexp"
	"strings"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

// Interesses aceitos (iguais ao CHECK da tabela e ao enum do OpenAPI).
const (
	InterestKit           = "kit"
	InterestAvulso        = "avulso"
	InterestPersonalizado = "personalizado"
	InterestOutro         = "outro"
)

// DefaultSource é a origem quando o cliente não informa.
const DefaultSource = "landing-page"

// Limites de tamanho (em caracteres), iguais ao CHECK da tabela e ao front.
const (
	nameMin, nameMax       = 2, 80
	messageMin, messageMax = 10, 1000
)

var (
	sourcePattern  = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
	versionPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,32}$`)
)

// Input é o que chega do cliente, ainda sem validar.
type Input struct {
	Name               string
	Phone              string
	Email              *string
	Interest           string
	Message            string
	Consent            bool
	ConsentTextVersion string
	Source             *string
}

// Clean é a mensagem validada e normalizada, pronta para gravar.
type Clean struct {
	Name               string
	Phone              string // só dígitos
	Email              *string
	Interest           string
	Message            string
	Source             string
	ConsentTextVersion string
}

// ValidationError carrega os erros por campo (422).
type ValidationError struct {
	Errors []httpx.FieldError
}

func (e *ValidationError) Error() string { return "contact: dados inválidos" }

// Validate repete as regras do front (a API nunca confia nele) e normaliza os valores.
func (in Input) Validate() (Clean, error) {
	var errs validate.Errors
	out := Clean{}

	out.Name = validate.CleanLine(in.Name)
	errs.Length("name", "O nome", out.Name, nameMin, nameMax)

	if digits, ok := validate.Phone(in.Phone); ok {
		out.Phone = digits
	} else {
		errs.Add("phone", validate.CodeInvalidPh, "Informe o WhatsApp com DDD, ex.: (93) 99999-0000.")
	}

	if in.Email != nil && strings.TrimSpace(*in.Email) != "" {
		if email, ok := validate.Email(*in.Email); ok {
			out.Email = &email
		} else {
			errs.Add("email", validate.CodeInvalidEm, "Confira o e-mail digitado.")
		}
	}

	errs.OneOf("interest", "O assunto", in.Interest,
		InterestKit, InterestAvulso, InterestPersonalizado, InterestOutro)
	out.Interest = in.Interest

	out.Message = validate.CleanText(in.Message)
	errs.Length("message", "A mensagem", out.Message, messageMin, messageMax)

	if !in.Consent {
		errs.Add("consent", "consent_required", "Precisamos do seu aceite para responder a mensagem.")
	}

	if !versionPattern.MatchString(in.ConsentTextVersion) {
		errs.Add("consentTextVersion", validate.CodeInvalid, "Versão do texto de consentimento inválida.")
	}
	out.ConsentTextVersion = in.ConsentTextVersion

	out.Source = DefaultSource
	if in.Source != nil && *in.Source != "" {
		if !sourcePattern.MatchString(*in.Source) {
			errs.Add("source", validate.CodeInvalid, "Origem inválida.")
		}
		out.Source = *in.Source
	}

	if errs.Any() {
		return Clean{}, &ValidationError{Errors: errs.List()}
	}
	return out, nil
}
