# syntax=docker/dockerfile:1

# Build the application from source
FROM golang:latest AS build-stage

RUN apt-get update
RUN apt-get install --no-install-recommends -y bash

WORKDIR /app/server

COPY server/go.mod server/go.sum ./

RUN go mod download 

COPY server/*.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /shush

# Deploy the application binary into a lean image
FROM gcr.io/distroless/base-debian11 AS build-release-stage

COPY --from=build-stage /shush /shush

COPY ../server ./

COPY ../site/public ./site/public

EXPOSE 2222

USER root:root

ENTRYPOINT ["/shush"]