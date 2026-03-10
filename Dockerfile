# Build stage
FROM golang:1.24-alpine AS builder

ENV GOTOOLCHAIN=auto
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o darkcli .

# Runtime stage
FROM alpine:3.21

RUN apk add --no-cache ca-certificates
WORKDIR /app

COPY --from=builder /app/darkcli .

# SSH host keys will be auto-generated here
RUN mkdir -p .ssh

EXPOSE 22

CMD ["./darkcli"]
