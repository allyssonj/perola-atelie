package contact

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
)

// Creator é o que o Handler usa do Service (facilita testar a camada HTTP).
type Creator interface {
	Create(ctx context.Context, in Input, ip string) (Created, error)
}

// Handler implementa a operação createContactMessage do OpenAPI.
type Handler struct {
	service Creator
	logger  *slog.Logger
}

// NewHandler cria o Handler.
func NewHandler(service Creator, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// CreateContactMessage: POST /v1/contact-messages.
func (h *Handler) CreateContactMessage(ctx context.Context, req apigen.CreateContactMessageRequestObject) (apigen.CreateContactMessageResponseObject, error) {
	in := Input{
		Name:               req.Body.Name,
		Phone:              req.Body.Phone,
		Email:              req.Body.Email,
		Interest:           string(req.Body.Interest),
		Message:            req.Body.Message,
		Consent:            req.Body.Consent,
		ConsentTextVersion: req.Body.ConsentTextVersion,
		Source:             req.Body.Source,
	}

	created, err := h.service.Create(ctx, in, httpx.ClientIP(ctx))

	var validation *ValidationError
	var limited *RateLimitedError
	switch {
	case err == nil:
		return apigen.CreateContactMessage201JSONResponse{
			Id:        created.ID,
			CreatedAt: created.CreatedAt.UTC(),
		}, nil

	case errors.As(err, &validation):
		p := httpx.NewProblem(http.StatusUnprocessableEntity, "")
		p.Errors = validation.Errors
		return apigen.CreateContactMessage422ApplicationProblemPlusJSONResponse{
			UnprocessableApplicationProblemPlusJSONResponse: apigen.UnprocessableApplicationProblemPlusJSONResponse(toProblem(ctx, p)),
		}, nil

	case errors.As(err, &limited):
		seconds := int(limited.RetryAfter.Round(time.Second) / time.Second)
		if seconds < 1 {
			seconds = 1
		}
		h.logger.InfoContext(ctx, "mensagem de contato barrada pelo limite", "client_ip", httpx.ClientIP(ctx), "retry_after_s", seconds)
		p := httpx.NewProblem(http.StatusTooManyRequests, "Muitas mensagens em pouco tempo. Tente de novo mais tarde.")
		return apigen.CreateContactMessage429ApplicationProblemPlusJSONResponse{
			TooManyRequestsApplicationProblemPlusJSONResponse: apigen.TooManyRequestsApplicationProblemPlusJSONResponse{
				Body:    toProblem(ctx, p),
				Headers: apigen.TooManyRequestsResponseHeaders{RetryAfter: &seconds},
			},
		}, nil
	}

	// Erro inesperado: a borda registra e responde 500 sem detalhes.
	return nil, err
}

func toProblem(ctx context.Context, p httpx.Problem) apigen.Problem {
	out := apigen.Problem{Type: p.Type, Title: p.Title, Status: p.Status}
	if p.Detail != "" {
		out.Detail = &p.Detail
	}
	if id := httpx.RequestID(ctx); id != "" {
		out.RequestId = &id
	}
	if len(p.Errors) > 0 {
		fields := make([]apigen.FieldError, 0, len(p.Errors))
		for _, e := range p.Errors {
			fields = append(fields, apigen.FieldError{Field: e.Field, Code: e.Code, Message: e.Message})
		}
		out.Errors = &fields
	}
	return out
}
