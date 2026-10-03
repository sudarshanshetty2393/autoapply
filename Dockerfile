# syntax=docker/dockerfile:1
# One image for both processes:  docker run <image> appserver  |  docker run <image> worker
# Configuration comes from environment variables (see backend/.env.example).

FROM golang:1.26-bookworm AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY backend ./backend
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/autoapply ./backend/cmd/main.go

FROM debian:bookworm-slim

# chromium fills application forms (worker), poppler-utils reads resume PDFs (pdftotext)
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates chromium fonts-liberation fonts-noto-color-emoji \
       poppler-utils tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && useradd --system --create-home --uid 10001 autoapply

WORKDIR /app
COPY --from=build /out/autoapply /app/autoapply
COPY backend/seed /app/seed

ENV ENV=prod \
    SERVERADDRESS=0.0.0.0 \
    LOG_ENCODING=json \
    BROWSER_BINPATH=/usr/bin/chromium \
    BROWSER_NOSANDBOX=true \
    AUTH_DEVLOGIN=false

USER autoapply
EXPOSE 8080

ENTRYPOINT ["/app/autoapply"]
CMD ["appserver"]
