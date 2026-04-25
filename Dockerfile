# =============================================================================
# STAGE 1: Build Base
# =============================================================================
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /src

# Leverage Docker layer caching: copy only dependency files first
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# =============================================================================
# STAGE 2: Server Binary
# =============================================================================
FROM builder AS server-builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG SERVER_CMD=./cmd/api

RUN CGO_ENABLED=0 \
    GOOS=${TARGETOS} \
    GOARCH=${TARGETARCH} \
    go build -ldflags="-s -w" -o /build/server ${SERVER_CMD}

# =============================================================================
# STAGE 3: Migrator Binary
# =============================================================================
FROM builder AS migrator-builder

ARG TARGETOS=linux
ARG TARGETARCH=amd64
ARG MIGRATOR_CMD=./cmd/migrator

RUN CGO_ENABLED=0 \
    GOOS=${TARGETOS} \
    GOARCH=${TARGETARCH} \
    go build -ldflags="-s -w" -o /build/migrator ${MIGRATOR_CMD}

# =============================================================================
# STAGE 4: Production Server Image (Distroless)
# =============================================================================
FROM gcr.io/distroless/static-debian12:nonroot AS server

LABEL org.opencontainers.image.source="https://github.com/aburizalpurnama/project-structure"
LABEL org.opencontainers.image.description="Modular Monolith API Server"
LABEL org.opencontainers.image.licenses="MIT"

# Copy CA certificates and timezone data from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

# Copy the compiled binary
COPY --from=server-builder /build/server /app/server

EXPOSE 3000

USER nonroot:nonroot

ENTRYPOINT ["/app/server"]

# =============================================================================
# STAGE 5: Production Migrator Image (Distroless)
# =============================================================================
FROM gcr.io/distroless/static-debian12:nonroot AS migrator

LABEL org.opencontainers.image.source="https://github.com/aburizalpurnama/project-structure"
LABEL org.opencontainers.image.description="Database Migrator for Modular Monolith"
LABEL org.opencontainers.image.licenses="MIT"

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo

COPY --from=migrator-builder /build/migrator /app/migrator

USER nonroot:nonroot

ENTRYPOINT ["/app/migrator"]
CMD ["-cmd=up"]
