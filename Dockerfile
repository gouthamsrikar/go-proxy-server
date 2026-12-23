FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY proxy.go .

RUN CGO_ENABLED=0 GOOS=linux go build -o proxy proxy.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/proxy .

EXPOSE 8080

CMD ["./proxy"]