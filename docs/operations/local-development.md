# Local development

Portable route: install Node 22+, Go 1.26+, Docker Compose. Privately configure database password and rate secret, run `docker compose up -d db`, export `.env.example` values, apply `go run ./cmd/ops migrate` from `services/api`, build with `npm ci && npm run build`, and start Go with an absolute WEB_DIR pointing to `apps/web/out`. The default same-origin URL is http://127.0.0.1:3200.

Demo seed requires `APP_ENV=development DEMO_MODE=true`. Production refuses demo mode; production search excludes all demo records. Bootstrap operators only through the CLI with a unique password. Registration creates no privileged roles. Captured email links are visible only through `ops mail` to the terminal operator; do not paste them into issues.

Original restricted Ubuntu route: the ignored `.runtime/tools/root` contains extracted distro PostgreSQL/PostGIS packages; `scripts/postgres-local.sh` initializes a loopback-only server on 55436 and an owner-only data directory. `python3 scripts/local.py init` prepares development and isolated test databases. `bootstrap`, `run`, `test`, and `ops` reuse private generated configuration. No root configuration or existing website repository is changed.

Stop the API with SIGTERM; stop the rootless database with `pg_ctl -D .runtime/postgres stop` using the toolchain PATH/LD_LIBRARY_PATH. Do not remove `.runtime` if you want to preserve local accounts and drafts. Frontend changes require another static build. Back up before schema work.
