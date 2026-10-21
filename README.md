# ReachAid

Find help. Build hope. Connect communities.

ReachAid connects people with explainable essential-service information, starting with healthcare in Otukpo, Benue, Nigeria. **Hosted closed pilot:** https://reachaid-production.up.railway.app/. Directory access requires an approved account; public registration remains closed pending real email verification and recovery. No genuine providers have been verified by this development work. Fictional fixtures are restricted to isolated development/test databases and are forbidden on the hosted pilot.

## Working software

- Responsive original identity; light/dark themes, keyboard navigation, mobile navigation.
- Guest directory and detail pages, keyword/category/country/state/city/trust/cost/accessibility/hours filters, bounded pagination, optional indexed PostGIS distance search and lazy OpenStreetMap map.
- Deterministic three-step HelpPath. Trust Passport exposes sources, review dates, staleness and unknown availability.
- Private guest corrections with rate limits, transactional deduplication, moderation states and audit events.
- Argon2id accounts, HttpOnly sessions, CSRF protection, bookmarks, settings, export and password-confirmed account deletion.
- Transactional email adapter with a durable, bounded-retry outbox and operator-only capture for development. Real delivery still needs a verified sender domain and credentials.
- Organization-scoped drafts, existing-listing ownership claims, staff invitations, recipient-consented reviewed transfers, versioned service changes, verification assignment/appeals, field-level freshness, restricted evidence, moderation and real operational counts.
- Encrypted TOTP setup, one-time recovery codes, session rotation/all-device logout, privileged live MFA and password reauthentication.
- Reviewed platform staff invitations, fixed roles/scopes, three physical super-admin seat slots including pending reservations, and independent appointment approvals.
- Private complaints with citizen tracking, assigned scoped casework, audited oversight, internal-note isolation, versioned transitions/history and generic account notifications.
- Authorized CSV import with dry-run, provenance, idempotency and safe draft reversal; no registry scraping or automatic verification.
- Installable PWA shell and explicit opt-in caching of at most 30 public service details. No private account or search-history caching.

## Requirements and first run

Node 22.23.3+, npm, Go 1.26.10+, PostgreSQL 16 with PostGIS, Python 3 for optional local tooling. Run `npm ci` from this repository. With Docker access, set unique `POSTGRES_PASSWORD` and `RATE_LIMIT_SECRET`, then run `docker compose up -d db`. Create a separate `reachaid_test` database for destructive integration fixtures. Export the values from `.env.example` privately, then:

```sh
cd services/api
go run ./cmd/ops migrate
# Optional, explicitly fictional development data only:
DEMO_MODE=true go run ./cmd/ops seed-demo
cd ../..
npm run build
cd services/api
WEB_DIR=../../apps/web/out go run ./cmd/server
```

Open http://127.0.0.1:3200/. Use the same origin for cookies and API traffic. Next.js is statically exported; Go serves both the frontend and `/api/v1`. Rebuild the frontend after source changes. The `npm run dev` frontend-only server does not provide the Go API; use the production-style workflow above for full-stack validation.

On the original restricted Ubuntu workspace, PostgreSQL/PostGIS have been extracted under ignored `.runtime/tools/` without modifying system files. `python3 scripts/local.py init`, `python3 scripts/local.py bootstrap`, and `python3 scripts/local.py run` reuse that private local configuration. This convenience path is machine-specific; Docker Compose is the portable path.

## Operator access

There is no default administrator password or setup URL. Run `go run ./cmd/ops bootstrap` with private `OPERATOR_EMAIL` and a unique `OPERATOR_PASSWORD` of at least 16 characters. This provisions the first verified owner and audits the action. Repeating it preserves that existing account; it cannot create another owner or elevate an ordinary account. Additional operators use the reviewed staff/seat workflow. The local convenience bootstrap saves credentials only for a newly created account to ignored `.runtime/operator.json` with mode 0600. An existing account retains its password; no replacement credential file is written. Never commit this file.

`go run ./cmd/ops mail` displays development capture only to an authorized terminal operator. `ops cleanup` removes expired ephemeral records; `ops reminders` queues deduplicated reverification messages. The server processes configured real email with bounded retries. Configure hourly cleanup, daily reminders and encrypted backups before pilot use.

For staging/production, run controlled migrations and `ops bind-environment` against a new separate database. Use a non-owner runtime database role, HTTPS, a private MFA encryption key and an approved real sender. Registration stays closed until delivery and recovery are tested and explicitly enabled. See [.env.example](.env.example) and [deployment plan](docs/production/DEPLOYMENT-PLAN.md).

## Validation

```sh
npm run lint
npm run typecheck
npm test
npm run build
cd services/api
go test ./...
go vet ./...
TEST_DATABASE_URL='YOUR_ISOLATED_reachaid_test_URL' go test -race ./...
cd ../..
npm run test:e2e
```

Playwright uses installed Chrome by default; set `CHROME_BIN` when needed. Start the full-stack server first. Operator E2E tests use `.runtime/operator.json` locally, or explicit E2E environment variables in CI. `python3 scripts/local.py test` runs the local isolated database suite; `python3 scripts/backup-check.py` verifies backup restoration. See [test plan](docs/testing/test-plan.md).

## Status and limits

The staff/complaint increment is on `feat/super-admin-complaints-production` in [PR #3](https://github.com/miikese/ReachAid/pull/3), targeting the existing production-readiness branch. Local checks and all eleven browser workflows passed. It has not been migrated or deployed to the hosted pilot. Complaint attachments and provider disclosure are unavailable. Railway source updates to the independently tested optional-password fix are still rejected by its repository authorization; the live site remains on an older revision. See [continuation](docs/CONTINUE.md) for exact source, validation and deployment evidence.

The directory and production-readiness increment have working database/API/UI paths and a hosted closed pilot. Real sender credentials and inbox verification, offsite recovery, independent security/privacy review, richer organization maintenance and genuine local provider onboarding remain release gates. Referrals, payments, AI recommendations and live emergency response are disabled or absent. No real listings have been onboarded. No legal compliance, formal HSDS conformance or WCAG certification is claimed.

The working source is maintained in the private `miikese/ReachAid` repository. Railway now serves the closed pilot using a dedicated persistent PostGIS database and managed HTTPS. Its free credit is finite; see [deployment status](docs/production/DEPLOYMENT-STATUS.md) for evidence and limits. The optional development tunnel requires separately configured local tooling and is not used for this hosted deployment. See [roadmap](docs/product/roadmap.md), [deployment](docs/operations/deployment.md), and [continuation](docs/CONTINUE.md) for the current state.

Screenshot outputs are generated by browser validation into ignored `.runtime/`. Review the running app for the current design.

Start the production handoff at [owner actions](docs/production/OWNER-ACTIONS.md), [readiness audit](docs/production/PRODUCTION-READINESS-AUDIT.md) and [release gates](docs/production/PRELAUNCH-CHECKLIST.md). Code completion, deployed services, independently verified data and approval are tracked separately. Nothing is automatically merged or launched.
