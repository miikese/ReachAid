FROM node:22.23.3-bookworm-slim AS web
WORKDIR /src
COPY package.json package-lock.json ./
COPY apps/web/package.json apps/web/package.json
RUN npm ci --no-audit --no-fund
COPY apps/web apps/web
RUN NEXT_TELEMETRY_DISABLED=1 npm run build
FROM golang:1.26.10-bookworm AS backend
WORKDIR /src
COPY services/api/go.mod services/api/go.sum ./
RUN go mod download
COPY services/api .
RUN CGO_ENABLED=0 go build -trimpath -o /server ./cmd/server && CGO_ENABLED=0 go build -trimpath -o /ops ./cmd/ops
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=backend /server /ops /app/
COPY --from=web /src/apps/web/out /app/web
ENV WEB_DIR=/app/web LISTEN_ADDR=0.0.0.0:8080 APP_ENV=production DEMO_MODE=false
EXPOSE 8080
ENTRYPOINT ["/app/server"]
