# Multi-stage build for hello-service
#
# Stage 1 (builder): Compiles the Go binary using the full Go toolchain.
# Stage 2 (runtime): Copies only the binary into a minimal base image.
#
# The final image contains ONLY:
#   - The hello-service binary
#   - CA certificates (for HTTPS calls to external services)
#   - Timezone data
#   - A non-root user (UID 65532)
#
# There is no shell, no package manager, no OS utilities.
# Attack surface is minimal.

# ---- Stage 1: Build ----
FROM golang:1.22-alpine AS builder

WORKDIR /src

# Copy dependency manifests first.
# Docker caches layers — if go.mod and go.sum are unchanged, the
# 'go mod download' layer is reused, speeding up subsequent builds.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code.
COPY . .

# Build the binary.
#   CGO_ENABLED=0  — pure Go binary, no libc dependency (required for distroless)
#   GOOS=linux     — target OS (important if building on macOS)
#   -trimpath      — remove local filesystem paths from the binary (reproducibility + security)
#   -w -s          — strip DWARF debug info and symbol table (smaller binary)
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-w -s" \
    -o /out/hello-service \
    ./cmd/server

# ---- Stage 2: Runtime ----
# distroless/static:nonroot is maintained by Google.
# It contains CA certs, tzdata, and a nonroot user — nothing else.
FROM gcr.io/distroless/static:nonroot

# Copy the compiled binary from the builder stage.
COPY --from=builder /out/hello-service /hello-service

# The nonroot user in distroless/static has UID 65532.
# Never run containers as root unless absolutely necessary.
USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/hello-service"]
