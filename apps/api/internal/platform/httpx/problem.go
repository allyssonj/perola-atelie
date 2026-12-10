// Package httpx reúne o que toda rota HTTP da API compartilha: erros
// application/problem+json, request_id, IP real, autenticação interna e logs.
package httpx

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// ProblemTypeBase é o prefixo dos tipos de erro (RFC 9457).
const ProblemTypeBase = "https://perolaatelie.com.br/erros/"

// ProblemContentType é o tipo de mídia dos erros.
const ProblemContentType = "application/problem+json"

// Tipos de erro conhecidos. O sufixo vai depois de ProblemTypeBase.
const (
	TypeBadRequest      = "requisicao-invalida"
	TypeUnauthenticated = "nao-autenticado"
	TypeForbidden       = "sem-permissao"
	TypeNotFound        = "nao-encontrado"
	TypeMethodNotAllow  = "metodo-nao-permitido"
	TypeConflict        = "conflito"
	TypeValidation      = "validacao"
	TypeRateLimited     = "muitas-requisicoes"
	TypeInternal        = "erro-interno"
	TypeUnavailable     = "indisponivel"
)

// FieldError descreve um campo inválido (422).
type FieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Problem é o corpo de erro da API (RFC 9457).
type Problem struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail,omitempty"`
	RequestID string       `json:"requestId,omitempty"`
	Errors    []FieldError `json:"errors,omitempty"`
}

// NewProblem monta um erro com título e tipo coerentes com o status HTTP.
func NewProblem(status int, detail string) Problem {
	kind, title := classify(status)
	return Problem{
		Type:   ProblemTypeBase + kind,
		Title:  title,
		Status: status,
		Detail: detail,
	}
}

// WriteProblem grava o erro, anexando o request_id da requisição.
func WriteProblem(w http.ResponseWriter, r *http.Request, p Problem) {
	if p.RequestID == "" {
		p.RequestID = RequestID(r.Context())
	}
	if p.Status == 0 {
		p.Status = http.StatusInternalServerError
	}

	w.Header().Set("Content-Type", ProblemContentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(p.Status)
	if err := json.NewEncoder(w).Encode(p); err != nil {
		slog.ErrorContext(r.Context(), "falha ao gravar erro", "error", err)
	}
}

// Fail grava um erro simples com o status e o detalhe dados.
func Fail(w http.ResponseWriter, r *http.Request, status int, detail string) {
	WriteProblem(w, r, NewProblem(status, detail))
}

func classify(status int) (kind, title string) {
	switch status {
	case http.StatusBadRequest:
		return TypeBadRequest, "Requisição inválida"
	case http.StatusUnauthorized:
		return TypeUnauthenticated, "Não autenticado"
	case http.StatusForbidden:
		return TypeForbidden, "Sem permissão"
	case http.StatusNotFound:
		return TypeNotFound, "Não encontrado"
	case http.StatusMethodNotAllowed:
		return TypeMethodNotAllow, "Método não permitido"
	case http.StatusConflict:
		return TypeConflict, "Conflito"
	case http.StatusUnprocessableEntity:
		return TypeValidation, "Dados inválidos"
	case http.StatusTooManyRequests:
		return TypeRateLimited, "Muitas requisições"
	case http.StatusServiceUnavailable:
		return TypeUnavailable, "Serviço indisponível"
	default:
		return TypeInternal, "Erro interno"
	}
}
