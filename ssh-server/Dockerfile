FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY go.mod go.sum* ./
RUN go mod download || go mod tidy

# Copy source
COPY . .

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o luckhack-ssh ./cmd/server

# Runtime image
FROM alpine:latest

WORKDIR /app

# Create .ssh directory for host keys
RUN mkdir -p /app/.ssh

# Copy binary
COPY --from=builder /app/luckhack-ssh .

# Generate host key if not exists (will be overwritten by volume mount)
RUN apk add --no-cache openssh-keygen && \
    ssh-keygen -t ed25519 -f /app/.ssh/id_ed25519 -N "" && \
    apk del openssh-keygen

EXPOSE 2222

CMD ["./luckhack-ssh"]
