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

RUN apt-get update
RUN apt-get install -y postgresql-client
COPY wait-for-postgres.sh ./wait-for-postgres.sh
RUN chmod +x wait-for-postgres.sh

COPY entrypoint.sh ./entrypoint.sh
RUN chmod +x entrypoint.sh
