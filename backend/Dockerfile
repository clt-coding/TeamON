# Production image of the API: a static Go binary on distroless (no shell, no
# package manager, runs as a non-root user). Build from backend/:
#
#   docker build -t teamon-api .
#   docker run --rm -p 8080:8080 --env-file .env.local teamon-api
#
# Config comes only from environment variables: .env files are not copied in
# (and --env-file doesn't strip inline "# comments", so keep them out of it).

FROM golang:1.26 AS build
WORKDIR /src

# Dependencies first, so this layer is cached until go.mod / go.sum change.
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# static-debian12 includes CA certificates (TLS to Supabase and Resend) and tzdata.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api

# Cloud Run sends traffic to 8080 by default, which is also SERVER_PORT's default.
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
