# REACHAID DEVELOPMENT REPORT — 19 October 2026

## Phase

Phase 0 foundation and Phase 1 public discovery; a working accounts and independent-review increment from Phases 2/3. This is a development pilot with fictional data, not a completed public assistance network.

## Completed functionality

Original responsive identity, directory and service detail pages, category/location/cost/accessibility/trust/opening-hour filters, PostGIS proximity search, deterministic HelpPath, Trust Passports with freshness dates, private moderated corrections, Argon2id accounts, sessions/CSRF, bookmarks, profile settings, export/deletion, organization drafts, private evidence references, independent reviewer decisions, administrator queues, append-only audit records and privacy-bounded coverage aggregates. The PWA has an anonymous shell and an explicit opt-in cache of at most 30 public details.

The owner's requested account is persisted as a verified super administrator in PostgreSQL; the supplied password is stored as an Argon2id hash. Owner sign-in was verified locally. No default password or public administrator setup endpoint exists, and no credentials were committed. Bootstrap is idempotent and retains existing passwords without writing misleading replacement credentials.

## Files changed

`apps/web/` contains the strict TypeScript static frontend and PWA; `services/api/` contains the Go API, policies, migrations and operator commands; `packages/api-contract/openapi.json` documents 41 operations; `tests/` contains browser acceptance flows. `scripts/`, `infra/`, Docker/Compose, CI definitions and the product/architecture/security/operations documents support maintenance and release work. The original brief is preserved under `docs/product/`.

## Architecture decisions

A Go modular monolith serves Next.js static assets and API on the same origin, avoiding cross-site cookie dependencies. PostgreSQL/PostGIS provides transactional reviews, organization scope and indexed geography. Publication, trust, service operation and live availability are separate concepts. Demo records are explicitly selected by server mode; production startup refuses demo mode. Public responses exclude evidence and account data. Mapping is lazy and optional.

## Tests executed and results

- `npm run lint`, `npm run typecheck`, `npm test`: passed; three frontend utility tests.
- `npm run build`: passed; 40 static pages.
- `python3 scripts/local.py test`: passed, including the race detector, real isolated PostGIS integration and `go vet`.
- Five browser journeys passed: guest discovery/HelpPath/reporting/mobile navigation; accounts/bookmarks/authorization/export/deletion; administrator moderation/audit; keyboard/theme/responsive/accessibility; representative submission and independent approval with private evidence excluded from public JSON. Repeated runs exposed and corrected label selectors and actual filter overflow. The suite uses a longer whole-workflow timeout on this memory-constrained desktop; security and accessibility assertions remain enabled.
- An additional offline acceptance journey checks explicit opt-in, sync timestamps, account-data exclusion and cache clearing. It exposed an uncached detail-shell fallback; the worker now preloads the anonymous detail shell and prevents Next.js data/prefetch responses from replacing HTML. The corrected workflow passed, including offline reload, visible sync time, private-data exclusion and cache deletion.
- `python3 scripts/backup-check.py`: passed; restore into a separate fresh database matched account, organization, service and audit counts, including the persisted owner account.
- Fifteen actual public API responses validated against the documented JSON schemas.
- `npm audit --omit=dev --audit-level=high`: zero vulnerabilities reported.
- Initial GitHub CI stopped during container initialization, before checkout: single quotes in `--health-cmd` were split into Docker flags. The health-check argument is corrected to double quotes; see PR #1 for the rerun. Local tests were unaffected.
- Non-production HTTP responses carry `noindex, nofollow`; external HTTPS homepage, health and public-directory checks passed. External HTTPS owner login, Secure session cookies, protected admin access and CSRF logout passed.

## Security checks

Private configuration and runtime databases are ignored. Passwords use salted Argon2id; session secrets are opaque, hashed and HttpOnly. Writes require the exact configured Origin and request marker; authenticated writes also require CSRF. Rate limits, bounded JSON, parameterized SQL, report deduplication, scope checks, conflicting-review protection and self/colleague-approval denial are tested. No private account or evidence content is placed in offline caches. Account deletion retains de-identified audit continuity.

## UI/UX improvements

Original ivory/teal/coral visual system, readable headings, explicit demo notices, mobile navigation, phone-width filter grids, accessible form names, empty/loading/failure states, distinct verification/availability explanations, light/dark persistence and a visible stale-information warning. Live GPS is opt-in. The service directory is open without registration; administration requires sign-in.

## Known limitations and blocked dependencies

There are no actual onboarded facilities. Email is operator-only local capture; SMTP delivery, ownership-claim adjudication, invitations/ownership transfer, approval of proposed listing changes, privileged MFA/reauthentication and richer provider maintenance remain further work. Referrals, payments, AI, translations and subscriptions are disabled or absent. Formal HSDS/WCAG/legal compliance is not claimed.

The Dockerfile is provided, but Docker-capable image validation is unavailable in this workspace. Permanent Go/PostGIS hosting, off-machine encrypted recovery, monitoring, staffed verification, retention/legal review and controlled real-provider onboarding remain release gates. No paid plan, charge or domain purchase was activated.

## Git and deployment status

Repository: private `miikese/ReachAid`. Development branch: `feat/project-foundation`. Verified implementation commit: `71d588090fc34de18e35d4d4d743cbc0a64900c4`. Pull request: [https://github.com/miikese/ReachAid/pull/1](https://github.com/miikese/ReachAid/pull/1). A documentation follow-up records the final handoff; inspect `git log -1` for that current commit. The separately created `ReachAid-s` repository was left untouched.

Local application: http://127.0.0.1:3200/. A working, temporary HTTPS demo is shared through Cloudflare Quick Tunnel; its current URL is in ignored `.runtime/preview.json`. It uses the same persistent local database and a dedicated HTTPS-origin backend on port 3201. This preview requires the computer and tunnel to remain running and changes URL when restarted. It is not permanent production hosting. See the deployment runbook for restart/stop commands and the permanent-host requirements.

## Next implementation phase

Complete controlled organization ownership claims and independent approval of proposed changes, add real email delivery, then prepare an explicitly approved Go/PostGIS host and exercise the deployment/recovery gates. Conduct the Otukpo validation plan and onboard real facilities with documented consent and provenance before opening a real assistance directory.
