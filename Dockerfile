
# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o proxy proxy.go

# Runtime stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/proxy .

EXPOSE 8080

CMD ["./proxy"]
