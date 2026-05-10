# syntax=docker/dockerfile:1

# Multi-stage build. The same Dockerfile builds any binary in the module via
# the TARGET build arg, so Kompass and the example mock-service share one image
# definition.
FROM golang:1.24 AS build
WORKDIR /src

# Cache dependencies first for faster incremental builds.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG TARGET=./cmd/kompass
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/app ${TARGET}

# Minimal, non-root runtime image.
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /
COPY --from=build /out/app /app
COPY config.yaml /config.yaml
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app"]
