ARG BUN_VERSION=1.2.2
ARG NODE_VERSION=23.7.0
FROM imbios/bun-node:${BUN_VERSION}-${NODE_VERSION}-slim AS build

RUN apt-get update
RUN apt-get install --no-install-recommends -y curl wget

WORKDIR /app
COPY package.json bun.lock ./

RUN bun install 

WORKDIR /app
COPY . . 

RUN bun run build

FROM nginx:stable-alpine3.17 as final

COPY nginx.conf /etc/nginx/nginx.conf

COPY --from=build /app/dist /usr/share/nginx/html

EXPOSE 4321