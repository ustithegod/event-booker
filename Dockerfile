FROM golang:1.25.5-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/event-booker ./cmd/server

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /bin/event-booker /app/event-booker
COPY config /app/config

EXPOSE 8080

CMD ["/app/event-booker"]
