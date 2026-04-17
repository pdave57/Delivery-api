# ---- Build Stage ----
FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o main .
# ---- Run Stage ----
FROM debian:bookworm-slim

#FROM alpine:latest

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/main .

EXPOSE 8000

CMD ["./main"]