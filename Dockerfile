# ── Stage 1: Build ────────────────────────────────────────────────────────────
FROM golang:1.22-alpine AS builder

# Install git (needed by some Go modules)
RUN apk add --no-cache git

WORKDIR /app

# Cache dependencies layer separately from source code.
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build a statically linked binary for scratch/alpine targets.
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o /app/server ./cmd/server

# ── Stage 2: Run ──────────────────────────────────────────────────────────────
FROM alpine:3.19

# ca-certificates: for HTTPS outbound calls
# tzdata: for timezone support
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 8080

CMD ["./server"]
