# syntax=docker/dockerfile:1

# Build the application from source
FROM golang:latest AS build-stage

WORKDIR /github.com/phthallo/shush/server

COPY server/go.mod server/go.sum ./

RUN go mod download 

COPY server/*.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /shush

# Deploy the application binary into a lean image
FROM alpine:latest AS build-release-stage

COPY --from=build-stage /shush /shush

EXPOSE 2222

USER root:root

WORKDIR /github.com/phthallo/shush/server

ENTRYPOINT ["/shush"]