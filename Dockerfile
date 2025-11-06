FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o subscriptions-service ./main.go

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/subscriptions-service /app/subscriptions-service
COPY --from=builder app/migrations /app/migrations
COPY --from=builder /app/.env /app/.env
COPY --from=builder /app/swagger /app/swagger

EXPOSE 8080
CMD ["/app/subscriptions-service"]
