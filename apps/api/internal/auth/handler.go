package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
)

// Handler implementa as operações de autenticação do OpenAPI.
type Handler struct {
	svc    *Service
	logger *slog.Logger
}

// NewHandler cria o Handler.
func NewHandler(svc *Service, logger *slog.Logger) *Handler {
	return &Handler{svc: svc, logger: logger}
}

func meta(ctx context.Context) ClientMeta {
	return ClientMeta{IP: httpx.ClientIP(ctx), UserAgent: httpx.UserAgent(ctx)}
}

func toAuthUser(u dbgen.User, a Access) apigen.AuthUser {
	roles := make([]apigen.RoleRef, 0, len(a.Roles))
	for _, r := range a.Roles {
		roles = append(roles, apigen.RoleRef{Id: r.ID, Label: r.Label, Slug: r.Slug, Status: apigen.RoleStatus(r.Status)})
	}
	return apigen.AuthUser{
		Roles:             roles,
		Id:                u.ID,
		Name:              u.Name,
		Email:             u.Email,
		IsSuperAdmin:      a.IsSuperAdmin,
		TwoFactorEnabled:  TwoFactorEnabled(u),
		TwoFactorRequired: a.Require2FA,
	}
}

func toLoginResult(res LoginResult) apigen.LoginResult {
	out := apigen.LoginResult{Status: apigen.LoginResultStatus(res.Status)}
	if res.Session != nil {
		out.Session = &apigen.SessionGrant{Token: res.Session.Token, ExpiresAt: res.Session.ExpiresAt.UTC()}
	}
	if res.ChallengeID != "" {
		id := res.ChallengeID
		out.ChallengeId = &id
	}
	if res.User != nil {
		u := toAuthUser(*res.User, res.Access)
		out.User = &u
	}
	return out
}

// problem monta o corpo de erro padrão.
func problem(ctx context.Context, status int, detail string, fields ...httpx.FieldError) apigen.Problem {
	p := httpx.NewProblem(status, detail)
	out := apigen.Problem{Type: p.Type, Title: p.Title, Status: p.Status}
	if detail != "" {
		out.Detail = &detail
	}
	if id := httpx.RequestID(ctx); id != "" {
		out.RequestId = &id
	}
	if len(fields) > 0 {
		list := make([]apigen.FieldError, 0, len(fields))
		for _, f := range fields {
			list = append(list, apigen.FieldError{Field: f.Field, Code: f.Code, Message: f.Message})
		}
		out.Errors = &list
	}
	return out
}

func retryAfter(d time.Duration) *int {
	seconds := int(d.Round(time.Second) / time.Second)
	if seconds < 1 {
		seconds = 1
	}
	return &seconds
}

// Os helpers abaixo produzem os tipos de cada resposta compartilhada do OpenAPI.

func unauthorized(ctx context.Context, detail string) apigen.UnauthorizedApplicationProblemPlusJSONResponse {
	return apigen.UnauthorizedApplicationProblemPlusJSONResponse(problem(ctx, http.StatusUnauthorized, detail))
}

func unprocessable(ctx context.Context, v *ValidationError) apigen.UnprocessableApplicationProblemPlusJSONResponse {
	return apigen.UnprocessableApplicationProblemPlusJSONResponse(problem(ctx, http.StatusUnprocessableEntity, "", v.Errors...))
}

func conflict(ctx context.Context, c *ConflictError) apigen.ConflictApplicationProblemPlusJSONResponse {
	return apigen.ConflictApplicationProblemPlusJSONResponse(problem(ctx, http.StatusConflict, c.Message))
}

func tooMany(ctx context.Context, r *RateLimitedError) apigen.TooManyRequestsApplicationProblemPlusJSONResponse {
	return apigen.TooManyRequestsApplicationProblemPlusJSONResponse{
		Body:    problem(ctx, http.StatusTooManyRequests, "Muitas tentativas. Aguarde um pouco e tente de novo."),
		Headers: apigen.TooManyRequestsResponseHeaders{RetryAfter: retryAfter(r.RetryAfter)},
	}
}

// Login: POST /v1/auth/login.
func (h *Handler) Login(ctx context.Context, req apigen.LoginRequestObject) (apigen.LoginResponseObject, error) {
	res, err := h.svc.Login(ctx, req.Body.Email, req.Body.Password, meta(ctx))

	var limited *RateLimitedError
	switch {
	case err == nil:
		return apigen.Login200JSONResponse(toLoginResult(res)), nil
	case errors.Is(err, ErrInvalidCredentials):
		return apigen.Login401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "E-mail ou senha incorretos, ou acesso temporariamente bloqueado.")}, nil
	case errors.As(err, &limited):
		return apigen.Login429ApplicationProblemPlusJSONResponse{TooManyRequestsApplicationProblemPlusJSONResponse: tooMany(ctx, limited)}, nil
	}
	return nil, err
}

// LoginTwoFactor: POST /v1/auth/login/2fa.
func (h *Handler) LoginTwoFactor(ctx context.Context, req apigen.LoginTwoFactorRequestObject) (apigen.LoginTwoFactorResponseObject, error) {
	res, err := h.svc.LoginTwoFactor(ctx, req.Body.ChallengeId, req.Body.Code, meta(ctx))

	var limited *RateLimitedError
	switch {
	case err == nil:
		return apigen.LoginTwoFactor200JSONResponse(toLoginResult(res)), nil
	case errors.Is(err, ErrInvalidCredentials):
		return apigen.LoginTwoFactor401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "Código incorreto ou expirado.")}, nil
	case errors.As(err, &limited):
		return apigen.LoginTwoFactor429ApplicationProblemPlusJSONResponse{TooManyRequestsApplicationProblemPlusJSONResponse: tooMany(ctx, limited)}, nil
	}
	return nil, err
}

// Logout: POST /v1/auth/logout.
func (h *Handler) Logout(ctx context.Context, _ apigen.LogoutRequestObject) (apigen.LogoutResponseObject, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return apigen.Logout401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	if err := h.svc.Logout(ctx, p); err != nil {
		return nil, err
	}
	return apigen.Logout204Response{}, nil
}

// GetMe: GET /v1/auth/me.
func (h *Handler) GetMe(ctx context.Context, _ apigen.GetMeRequestObject) (apigen.GetMeResponseObject, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return apigen.GetMe401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	return apigen.GetMe200JSONResponse{
		User:        toAuthUser(p.User, p.Access),
		Permissions: p.Access.Permissions,
		Session: apigen.SessionInfo{
			Id:         p.Session.ID,
			ExpiresAt:  minTime(p.Session.ExpiresAt, p.Session.IdleExpiresAt).UTC(),
			Restricted: p.Session.Restricted,
		},
	}, nil
}

// ForgotPassword: POST /v1/auth/password/forgot.
func (h *Handler) ForgotPassword(ctx context.Context, req apigen.ForgotPasswordRequestObject) (apigen.ForgotPasswordResponseObject, error) {
	err := h.svc.ForgotPassword(ctx, req.Body.Email, meta(ctx))

	var (
		limited    *RateLimitedError
		validation *ValidationError
	)
	switch {
	case err == nil:
		return apigen.ForgotPassword202Response{}, nil
	case errors.As(err, &validation):
		return apigen.ForgotPassword422ApplicationProblemPlusJSONResponse{UnprocessableApplicationProblemPlusJSONResponse: unprocessable(ctx, validation)}, nil
	case errors.As(err, &limited):
		return apigen.ForgotPassword429ApplicationProblemPlusJSONResponse{TooManyRequestsApplicationProblemPlusJSONResponse: tooMany(ctx, limited)}, nil
	}
	return nil, err
}

// ResetPassword: POST /v1/auth/password/reset.
func (h *Handler) ResetPassword(ctx context.Context, req apigen.ResetPasswordRequestObject) (apigen.ResetPasswordResponseObject, error) {
	err := h.svc.ResetPassword(ctx, req.Body.Token, req.Body.Password, meta(ctx))

	var (
		limited    *RateLimitedError
		validation *ValidationError
	)
	switch {
	case err == nil:
		return apigen.ResetPassword204Response{}, nil
	case errors.As(err, &validation):
		return apigen.ResetPassword422ApplicationProblemPlusJSONResponse{UnprocessableApplicationProblemPlusJSONResponse: unprocessable(ctx, validation)}, nil
	case errors.As(err, &limited):
		return apigen.ResetPassword429ApplicationProblemPlusJSONResponse{TooManyRequestsApplicationProblemPlusJSONResponse: tooMany(ctx, limited)}, nil
	}
	return nil, err
}

// AcceptInvite: POST /v1/auth/invite/accept.
func (h *Handler) AcceptInvite(ctx context.Context, req apigen.AcceptInviteRequestObject) (apigen.AcceptInviteResponseObject, error) {
	err := h.svc.AcceptInvite(ctx, req.Body.Token, req.Body.Password, meta(ctx))

	var (
		limited    *RateLimitedError
		validation *ValidationError
	)
	switch {
	case err == nil:
		return apigen.AcceptInvite204Response{}, nil
	case errors.As(err, &validation):
		return apigen.AcceptInvite422ApplicationProblemPlusJSONResponse{UnprocessableApplicationProblemPlusJSONResponse: unprocessable(ctx, validation)}, nil
	case errors.As(err, &limited):
		return apigen.AcceptInvite429ApplicationProblemPlusJSONResponse{TooManyRequestsApplicationProblemPlusJSONResponse: tooMany(ctx, limited)}, nil
	}
	return nil, err
}

// ChangePassword: PUT /v1/auth/me/password.
func (h *Handler) ChangePassword(ctx context.Context, req apigen.ChangePasswordRequestObject) (apigen.ChangePasswordResponseObject, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return apigen.ChangePassword401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	err := h.svc.ChangePassword(ctx, p, req.Body.CurrentPassword, req.Body.NewPassword)

	var (
		limited    *RateLimitedError
		validation *ValidationError
	)
	switch {
	case err == nil:
		return apigen.ChangePassword204Response{}, nil
	case errors.As(err, &validation):
		return apigen.ChangePassword422ApplicationProblemPlusJSONResponse{UnprocessableApplicationProblemPlusJSONResponse: unprocessable(ctx, validation)}, nil
	case errors.As(err, &limited):
		return apigen.ChangePassword429ApplicationProblemPlusJSONResponse{TooManyRequestsApplicationProblemPlusJSONResponse: tooMany(ctx, limited)}, nil
	case errors.Is(err, ErrUnauthenticated):
		return apigen.ChangePassword401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	return nil, err
}

// SetupTwoFactor: POST /v1/auth/me/2fa/setup.
func (h *Handler) SetupTwoFactor(ctx context.Context, _ apigen.SetupTwoFactorRequestObject) (apigen.SetupTwoFactorResponseObject, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return apigen.SetupTwoFactor401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	setup, err := h.svc.SetupTwoFactor(ctx, p)

	var conflicted *ConflictError
	switch {
	case err == nil:
		return apigen.SetupTwoFactor200JSONResponse{Secret: setup.Secret, OtpauthUrl: setup.OTPAuthURL, QrCodeDataUrl: setup.QRCodeDataURL}, nil
	case errors.As(err, &conflicted):
		return apigen.SetupTwoFactor409ApplicationProblemPlusJSONResponse{ConflictApplicationProblemPlusJSONResponse: conflict(ctx, conflicted)}, nil
	}
	return nil, err
}

// ConfirmTwoFactor: POST /v1/auth/me/2fa/confirm.
func (h *Handler) ConfirmTwoFactor(ctx context.Context, req apigen.ConfirmTwoFactorRequestObject) (apigen.ConfirmTwoFactorResponseObject, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return apigen.ConfirmTwoFactor401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	codes, err := h.svc.ConfirmTwoFactor(ctx, p, req.Body.Code)

	var (
		limited    *RateLimitedError
		validation *ValidationError
		conflicted *ConflictError
	)
	switch {
	case err == nil:
		return apigen.ConfirmTwoFactor200JSONResponse{RecoveryCodes: codes}, nil
	case errors.As(err, &validation):
		return apigen.ConfirmTwoFactor422ApplicationProblemPlusJSONResponse{UnprocessableApplicationProblemPlusJSONResponse: unprocessable(ctx, validation)}, nil
	case errors.As(err, &conflicted):
		return apigen.ConfirmTwoFactor409ApplicationProblemPlusJSONResponse{ConflictApplicationProblemPlusJSONResponse: conflict(ctx, conflicted)}, nil
	case errors.As(err, &limited):
		return apigen.ConfirmTwoFactor429ApplicationProblemPlusJSONResponse{TooManyRequestsApplicationProblemPlusJSONResponse: tooMany(ctx, limited)}, nil
	case errors.Is(err, ErrUnauthenticated):
		return apigen.ConfirmTwoFactor401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	return nil, err
}

// DisableTwoFactor: POST /v1/auth/me/2fa/disable.
func (h *Handler) DisableTwoFactor(ctx context.Context, req apigen.DisableTwoFactorRequestObject) (apigen.DisableTwoFactorResponseObject, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return apigen.DisableTwoFactor401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	err := h.svc.DisableTwoFactor(ctx, p, req.Body.Password, req.Body.Code)

	var (
		limited    *RateLimitedError
		validation *ValidationError
		conflicted *ConflictError
	)
	switch {
	case err == nil:
		return apigen.DisableTwoFactor204Response{}, nil
	case errors.As(err, &validation):
		return apigen.DisableTwoFactor422ApplicationProblemPlusJSONResponse{UnprocessableApplicationProblemPlusJSONResponse: unprocessable(ctx, validation)}, nil
	case errors.As(err, &conflicted):
		return apigen.DisableTwoFactor409ApplicationProblemPlusJSONResponse{ConflictApplicationProblemPlusJSONResponse: conflict(ctx, conflicted)}, nil
	case errors.As(err, &limited):
		return apigen.DisableTwoFactor429ApplicationProblemPlusJSONResponse{TooManyRequestsApplicationProblemPlusJSONResponse: tooMany(ctx, limited)}, nil
	case errors.Is(err, ErrUnauthenticated):
		return apigen.DisableTwoFactor401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	return nil, err
}

// RegenerateRecoveryCodes: POST /v1/auth/me/2fa/recovery-codes.
func (h *Handler) RegenerateRecoveryCodes(ctx context.Context, req apigen.RegenerateRecoveryCodesRequestObject) (apigen.RegenerateRecoveryCodesResponseObject, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return apigen.RegenerateRecoveryCodes401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	codes, err := h.svc.RegenerateRecoveryCodes(ctx, p, req.Body.Password, req.Body.Code)

	var (
		limited    *RateLimitedError
		validation *ValidationError
		conflicted *ConflictError
	)
	switch {
	case err == nil:
		return apigen.RegenerateRecoveryCodes200JSONResponse{RecoveryCodes: codes}, nil
	case errors.As(err, &validation):
		return apigen.RegenerateRecoveryCodes422ApplicationProblemPlusJSONResponse{UnprocessableApplicationProblemPlusJSONResponse: unprocessable(ctx, validation)}, nil
	case errors.As(err, &conflicted):
		return apigen.RegenerateRecoveryCodes409ApplicationProblemPlusJSONResponse{ConflictApplicationProblemPlusJSONResponse: conflict(ctx, conflicted)}, nil
	case errors.As(err, &limited):
		return apigen.RegenerateRecoveryCodes429ApplicationProblemPlusJSONResponse{TooManyRequestsApplicationProblemPlusJSONResponse: tooMany(ctx, limited)}, nil
	case errors.Is(err, ErrUnauthenticated):
		return apigen.RegenerateRecoveryCodes401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	return nil, err
}

// ListMySessions: GET /v1/auth/me/sessions.
func (h *Handler) ListMySessions(ctx context.Context, _ apigen.ListMySessionsRequestObject) (apigen.ListMySessionsResponseObject, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return apigen.ListMySessions401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	sessions, err := h.svc.ListSessions(ctx, p)
	if err != nil {
		return nil, err
	}
	data := make([]apigen.SessionSummary, 0, len(sessions))
	for _, s := range sessions {
		data = append(data, apigen.SessionSummary{
			Id: s.ID, CreatedAt: s.CreatedAt.UTC(), LastSeenAt: s.LastSeenAt.UTC(),
			ExpiresAt: s.ExpiresAt.UTC(), Ip: s.IP, UserAgent: s.UserAgent, Current: s.Current,
		})
	}
	return apigen.ListMySessions200JSONResponse{Data: data}, nil
}

// RevokeMySession: DELETE /v1/auth/me/sessions/{id}.
func (h *Handler) RevokeMySession(ctx context.Context, req apigen.RevokeMySessionRequestObject) (apigen.RevokeMySessionResponseObject, error) {
	p, ok := PrincipalFrom(ctx)
	if !ok {
		return apigen.RevokeMySession401ApplicationProblemPlusJSONResponse{UnauthorizedApplicationProblemPlusJSONResponse: unauthorized(ctx, "")}, nil
	}
	err := h.svc.RevokeSession(ctx, p, req.Id)
	switch {
	case err == nil:
		return apigen.RevokeMySession204Response{}, nil
	case errors.Is(err, ErrNotFound):
		return apigen.RevokeMySession404ApplicationProblemPlusJSONResponse{NotFoundApplicationProblemPlusJSONResponse: apigen.NotFoundApplicationProblemPlusJSONResponse(problem(ctx, http.StatusNotFound, "Sessão não encontrada."))}, nil
	}
	return nil, err
}
