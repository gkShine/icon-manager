# Build context = repo root (monorepo lockfile + frontend source).
FROM node:22-alpine AS webbuild
RUN corepack enable && corepack prepare pnpm@10.30.2 --activate
WORKDIR /repo
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY frontend ./frontend
RUN pnpm install --frozen-lockfile --filter @icon-manager/frontend
RUN pnpm --filter @icon-manager/frontend build

FROM golang:1.26-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
# 前端产物注入 go:embed 目录，随二进制一起发布。
COPY --from=webbuild /repo/frontend/dist ./internal/webui/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20
# uid/gid 1000 与 engine 的 node 用户一致：共享卷 icon-data 双方都可写。
RUN apk add --no-cache ca-certificates tzdata \
  && addgroup -g 1000 app && adduser -u 1000 -G app -S app \
  && mkdir -p /data && chown -R app:app /data
WORKDIR /app
COPY --from=build /out/server /app/server
USER app
ENV APP_ENV=prod API_ADDR=:8080 STORAGE_ROOT=/data
EXPOSE 8080
ENTRYPOINT ["/app/server"]