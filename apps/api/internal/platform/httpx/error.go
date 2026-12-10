package httpx

import "net/http"

// Error é um erro de domínio que já sabe como responder. Um handler que o
// devolve vira problem+json na borda (ver server.NewHandler), sem precisar
// montar cada resposta do contrato à mão.
type Error struct {
	Status int
	Detail string
	Fields []FieldError
}

func (e *Error) Error() string {
	if e.Detail != "" {
		return e.Detail
	}
	_, title := classify(e.Status)
	return title
}

// NotFound: o registro não existe ou foi excluído (404).
func NotFound(detail string) *Error { return &Error{Status: http.StatusNotFound, Detail: detail} }

// Conflict: a operação não vale no estado atual (409).
func Conflict(detail string) *Error { return &Error{Status: http.StatusConflict, Detail: detail} }

// Forbidden: sem permissão para isto (403).
func Forbidden(detail string) *Error { return &Error{Status: http.StatusForbidden, Detail: detail} }

// Invalid: um campo inválido (422).
func Invalid(field, code, message string) *Error {
	return &Error{Status: http.StatusUnprocessableEntity, Fields: []FieldError{{Field: field, Code: code, Message: message}}}
}

// Taken: valor já usado por outro registro (409, apontando o campo).
func Taken(field, message string) *Error {
	return &Error{Status: http.StatusConflict, Detail: message, Fields: []FieldError{{Field: field, Code: "taken", Message: message}}}
}
