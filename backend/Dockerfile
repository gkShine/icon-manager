FROM golang:1.26-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata \
  && addgroup -S app && adduser -S -G app app \
  && mkdir -p /data && chown -R app:app /data
WORKDIR /app
COPY --from=build /out/server /app/server
USER app
ENV APP_ENV=prod API_ADDR=:8080 STORAGE_ROOT=/data
EXPOSE 8080
ENTRYPOINT ["/app/server"]