# syntax=docker/dockerfile:1
# The public front door: Caddy with the built web app. It serves the app, sends /api and /health to the
# appserver and gets the HTTPS certificate for SITE_DOMAIN by itself. Built by compose.yaml.

FROM node:24-bookworm-slim AS build
WORKDIR /web

COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY web ./
# source maps stay out of the public site
RUN npm run build && find dist -name '*.map' -delete

# the browser extension, offered for download in Settings → Extension
FROM node:24-bookworm-slim AS extension
WORKDIR /extension

COPY extension/package.json extension/package-lock.json ./
RUN npm ci --no-audit --no-fund

COPY extension ./
RUN npm test && node build.mjs --zip /out/jobstride-extension.zip

FROM caddy:2-alpine
COPY deploy/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /web/dist /srv
COPY --from=extension /out/jobstride-extension.zip /srv/downloads/jobstride-extension.zip
