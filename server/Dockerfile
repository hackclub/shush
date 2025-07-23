# syntax=docker/dockerfile:1

# Build the application from source
FROM golang:1.24.4 AS build-stage

WORKDIR /app/server
COPY server/go.mod server/go.sum ./
RUN go mod download 

COPY server/*.go ./


RUN CGO_ENABLED=0 GOOS=linux go build -o /shush

# Deploy the application binary into a lean image
FROM gcr.io/distroless/base-debian11 AS build-release-stage

COPY --from=build-stage /shush /shush

# COPY server/id_ed25519 ./

COPY ../site/public ./site/public

EXPOSE 2222

USER root:root

ENTRYPOINT ["/shush"]