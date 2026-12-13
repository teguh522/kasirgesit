# Build bertahap Kasirgesit: frontend -> binary Go (frontend tertanam) -> image kecil.
# Konteks build = akar repositori. Lihat backend/doc/deployment.md.

FROM node:24-alpine AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

FROM golang:1.27.5-alpine AS build
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
# Frontend hasil build ikut tertanam lewat go:embed (internal/web/dist).
COPY --from=web /src/frontend/dist/ ./internal/web/dist/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/kasirgesit ./cmd/server

FROM alpine:3.22
RUN adduser -D -H -u 10001 kasirgesit \
 && mkdir -p /var/log/kasirgesit && chown kasirgesit /var/log/kasirgesit
COPY --from=build /out/kasirgesit /usr/local/bin/kasirgesit
USER kasirgesit
ENV PORT=8080
ENV LOG_FILE=/var/log/kasirgesit/app.log
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/api/health || exit 1
ENTRYPOINT ["kasirgesit"]
