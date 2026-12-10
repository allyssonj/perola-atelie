# syntax=docker/dockerfile:1

# ---- compilação ----
FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X github.com/allyssonj/perola-atelie/apps/api/internal/version.Version=${VERSION}" \
    -o /out/api ./cmd/api

# ---- imagem final: só o binário estático, sem shell, usuário sem privilégios ----
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api

# Sem isto a API aceitaria os segredos de desenvolvimento.
ENV HTTP_ADDR=:8080 APP_ENV=production
EXPOSE 8080
USER nonroot:nonroot

HEALTHCHECK --interval=15s --timeout=5s --start-period=10s --retries=3 \
  CMD ["/api", "healthcheck"]

ENTRYPOINT ["/api"]
CMD ["serve"]
