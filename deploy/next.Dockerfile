# syntax=docker/dockerfile:1
# Imagem do site (APP=web) e do painel (APP=admin). Contexto: raiz do repositório.

FROM node:22-alpine AS build
ARG APP
# Só o site precisa: o Next fixa no build o domínio das fotos e a URL pública.
ARG MEDIA_HOSTS=""
ARG NEXT_PUBLIC_SITE_URL=""
ENV MEDIA_HOSTS=$MEDIA_HOSTS NEXT_PUBLIC_SITE_URL=$NEXT_PUBLIC_SITE_URL \
    NEXT_STANDALONE=1 NEXT_TELEMETRY_DISABLED=1
WORKDIR /repo
RUN corepack enable
COPY . .
RUN --mount=type=cache,target=/pnpm-store \
    pnpm install --frozen-lockfile --store-dir /pnpm-store --filter "@perola-atelie/${APP}..." \
    && pnpm --filter "@perola-atelie/${APP}" build \
    && mkdir -p "apps/${APP}/public"

FROM node:22-alpine
ARG APP
ENV APP=$APP NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 HOSTNAME=0.0.0.0 PORT=3000
WORKDIR /app
COPY --from=build --chown=node:node /repo/apps/${APP}/.next/standalone ./
COPY --from=build --chown=node:node /repo/apps/${APP}/.next/static ./apps/${APP}/.next/static
COPY --from=build --chown=node:node /repo/apps/${APP}/public ./apps/${APP}/public
USER node
EXPOSE 3000
CMD ["sh", "-c", "exec node apps/$APP/server.js"]
