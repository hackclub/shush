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

FROM busybox:1.35 as runtime

COPY --from=build /app/dist ./dist

WORKDIR /app/dist

RUN bun run astro preview --host 0.0.0.0

CMD ["busybox", "httpd", "-f", "-v", "-p", "3000"]

