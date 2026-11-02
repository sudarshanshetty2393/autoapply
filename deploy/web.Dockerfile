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

FROM caddy:2-alpine
COPY deploy/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /web/dist /srv
