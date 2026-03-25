FROM golang:latest AS builder

WORKDIR /build

COPY ./go.mod ./go.mod
COPY ./go.sum ./go.sum
RUN go mod download

COPY ./ ./
RUN go build -o booker ./cmd/main.go

FROM debian:stable-slim

WORKDIR /app
COPY --from=builder /build/booker ./booker
COPY ./migrations ./migrations

RUN apt-get update && \
    apt-get install -y postgresql-client curl && \
    rm -rf /var/lib/apt/lists/*

COPY wait-for-postgres.sh ./wait-for-postgres.sh
RUN chmod +x wait-for-postgres.sh

RUN curl -L https://github.com/golang-migrate/migrate/releases/download/v4.17.0/migrate.linux-amd64.tar.gz | tar xz && \
    mv migrate /usr/local/bin/migrate && \
    chmod +x /usr/local/bin/migrate

COPY entrypoint.sh ./entrypoint.sh
RUN chmod +x entrypoint.sh
