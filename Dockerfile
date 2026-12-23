# syntax=docker/dockerfile:1

ARG NODE_VERSION=24
ARG GO_VERSION=1.27
ARG ALPINE_VERSION=3.23

FROM node:${NODE_VERSION}-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY tsconfig.json vite.config.ts ./
COPY resources ./resources
RUN npm run build

FROM golang:${GO_VERSION}-alpine AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -tags timetzdata -trimpath -ldflags="-s -w" -o /out/app .

FROM alpine:${ALPINE_VERSION}
ARG UID=1000
ARG GID=1000
RUN apk upgrade --no-cache \
    && addgroup -g ${GID} saki \
    && adduser -D -u ${UID} -G saki saki \
    && mkdir -p /app/storage/app /app/storage/framework/sessions /app/storage/logs \
    && chown -R saki:saki /app

WORKDIR /app
COPY --from=binary /out/app ./app
COPY --chown=saki:saki public ./public
COPY --from=assets /src/public/build ./public/build

USER saki
ENV SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    SERVER_SHUTDOWN_TIMEOUT=30 \
    APP_ENV=production \
    APP_DEBUG=false
VOLUME ["/app/storage"]
EXPOSE 8000

ENTRYPOINT ["/app/app"]
