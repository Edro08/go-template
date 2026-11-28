# ----------------------------------------------------------------------------------------------------------------------
# 1. Build stage
FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download && go mod verify

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/server "./cmd"

# ----------------------------------------------------------------------------------------------------------------------
# 2. Runtime stage (minimal, shell-less, non-root, includes ca-certificates & tzdata)
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/server /app/server
COPY --chown=nonroot:nonroot config.yaml /app/config.yaml

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT ["/app/server"]
