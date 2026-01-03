FROM golang:1.24-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files and source
COPY go.mod go.sum* ./
COPY . .

# Fetch dependencies and build
RUN go mod tidy && \
    go get github.com/charmbracelet/bubbles/textinput && \
    go get github.com/charmbracelet/bubbletea && \
    go get github.com/charmbracelet/lipgloss && \
    go get github.com/charmbracelet/log && \
    go get github.com/charmbracelet/ssh && \
    go get github.com/charmbracelet/wish && \
    go get github.com/charmbracelet/wish/bubbletea && \
    go get github.com/charmbracelet/wish/logging && \
    CGO_ENABLED=0 GOOS=linux go build -o luckhack-ssh ./cmd/server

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
