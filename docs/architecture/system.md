# Modular monolith architecture

```mermaid
flowchart LR
 A[Browser: Next.js static export] -->|same-origin JSON + HttpOnly cookie| B[Go net/http modular monolith]
 B --> C[(PostgreSQL + PostGIS)]
 B --> D[Operator-only mail capture]
 E[CLI migration / cleanup / bootstrap] --> C
 A -->|only after Map is chosen| F[Replaceable OSM tile source]
```

The Go process serves static `apps/web/out` and `/api/v1` under one origin. This avoids third-party cookies and CORS weakening. Next server actions and request-time SSR are not used. Shareable service identifiers use a query string so an export can serve records added after its build. Indexable service-specific HTML is a future SSR tradeoff.

Domain policies are in `internal/auth`, `directory`, `verification` and `reports`; HTTP orchestration and parameterized repositories are in `internal/platform`. PostgreSQL is the source of truth. No Redis, broker, paid AI or microservice dependency is introduced.

Migrations run with a separate owner role, in a transaction with an advisory lock. The runtime role should use `infra/least-privilege.sql`; it must not own schema objects. Static assets can be compressed at the TLS reverse proxy. Context deadlines, body bounds and stable problem responses limit failures.

Operator capture is development-only. Real mail delivery, scheduled jobs and a trusted-proxy rate-limiting configuration are prelaunch dependencies. Direct IP identification uses a secret-derived, time-bucketed digest and is never a search history.
