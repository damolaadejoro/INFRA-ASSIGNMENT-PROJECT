
# ============================================================
# Dockerfile — Multi-stage build for ConfigMirror Operator
# Stage 1: Build the Go binary
# Stage 2: Minimal distroless runtime image (no shell, no OS)
# ============================================================
 
# ------- Stage 1: Builder -------
FROM golang:1.21-alpine AS builder
 
# Install git (needed by go mod for private modules)
RUN apk add --no-cache git ca-certificates
 
WORKDIR /workspace
 
# Copy go.mod and go.sum first — Docker caches this layer
# Only re-downloads deps if these files change
COPY go.mod go.sum ./
RUN go mod download
 
# Copy the rest of the source
COPY . .
 
# Build the operator binary
# CGO_ENABLED=0 → fully static binary (no libc dependency)
# -ldflags="-w -s" → strip debug info to reduce binary size
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build \
      -ldflags="-w -s" \
      -o /workspace/manager \
      ./main.go
 
# ------- Stage 2: Runtime -------
# gcr.io/distroless/static has no shell, package manager, or OS utilities
# This dramatically reduces the attack surface
FROM gcr.io/distroless/static:nonroot
 
WORKDIR /
 
# Copy binary from builder stage
COPY --from=builder /workspace/manager .
 
# Copy CA certificates for HTTPS calls (e.g. AWS API calls)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
 
# Run as non-root user (UID 65532 = "nonroot" in distroless)
USER 65532:65532
 
# Expose ports:
# 8080 = metrics (Prometheus)
# 8081 = health probes (liveness/readiness)
EXPOSE 8080 8081
 
ENTRYPOINT ["/manager"]
 
# Default flags — can be overridden in Helm values
CMD ["--leader-elect=true", "--metrics-bind-address=:8080", "--health-probe-bind-address=:8081"]