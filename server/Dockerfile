FROM golang:1.24.4-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /strela-backend ./cmd/strela

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /strela-backend /usr/local/bin/strela-backend

EXPOSE 8080

CMD ["strela-backend"]
