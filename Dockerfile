FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /observer ./cmd/server
FROM alpine:3.21
RUN adduser -D -H -u 10001 observer
WORKDIR /app
COPY --from=build /observer /app/observer
COPY sample /app/sample
USER observer
EXPOSE 8080
ENV LISTEN_ADDR=:8080 OBSERVER_DATA_FILE=/app/sample/health.json
ENTRYPOINT ["/app/observer"]
