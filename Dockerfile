FROM node:22.23.3-bookworm-slim@sha256:c3de60bf2f9dd0ac6370e6117950ff62d6e339527e7472301c9c78a017978392 AS web
WORKDIR /src
COPY package.json package-lock.json ./
COPY apps/web/package.json apps/web/package.json
RUN npm ci --no-audit --no-fund
COPY apps/web apps/web
COPY scripts/write-release.mjs scripts/write-release.mjs
COPY release-metadata.json ./
ARG SOURCE_REVISION
ARG RAILWAY_GIT_COMMIT_SHA
RUN node scripts/write-release.mjs && NEXT_TELEMETRY_DISABLED=1 npm run build
FROM golang:1.26.10-bookworm@sha256:ee3901c61e423732605a51f1b8157c849ec01194ea0a274213b5202b2c11e7bf AS backend
WORKDIR /src
COPY services/api/go.mod services/api/go.sum ./
RUN go mod download
COPY services/api .
COPY --from=web /src/apps/web/public/release.json internal/buildinfo/release.json
RUN CGO_ENABLED=0 go build -trimpath -o /server ./cmd/server && CGO_ENABLED=0 go build -trimpath -o /ops ./cmd/ops
FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
WORKDIR /app
COPY --from=backend /server /ops /app/
COPY --from=web /src/apps/web/out /app/web
ENV WEB_DIR=/app/web LISTEN_ADDR=0.0.0.0:8080 APP_ENV=production DEMO_MODE=false
EXPOSE 8080
ENTRYPOINT ["/app/server"]
