FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY . .

RUN go mod download
RUN go build -o user-service main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/user-service .
COPY .env .
EXPOSE 8080
CMD ["./user-service"]