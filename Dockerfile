
# Build stage
FROM golang:1.27.3-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY proxy.go .

RUN CGO_ENABLED=0 GOOS=linux go build -o proxy proxy.go

# Runtime stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/proxy .

EXPOSE 8080

CMD ["./proxy"]
