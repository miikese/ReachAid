# Deployment status — 22 October 2026

## Latest measured status

The existing host returned 200 for liveness, readiness, version, anonymous session and configuration checks on 22 October. Anonymous `/api/v1/auth/security` returned the expected 401. The old version endpoint has no Git SHA: **the current deployed revision and authenticated owner access remain unverified**. Railway's connection requires reauthentication, preventing source-pin/log inspection. The initial release ID below is historical evidence, not a current-version claim.

PR [#4](https://github.com/miikese/ReachAid/pull/4) is now merged as `f728cbe243a1733ef53cd545fc79c4704eee5934`. Both [PR validation](https://github.com/miikese/ReachAid/actions/runs/39801246429) and the merged revision's three checks passed, including all 17 browser scenarios, Go race/integration/vet, frontend build, vulnerability scanning and container/TLS/cookie/restart/restore validation.

The [production workflow](https://github.com/miikese/ReachAid/actions/runs/39806688134) failed before deployment with `Configure RAILWAY_PROJECT_ID for the existing Railway service in GitHub's production environment.` The deployment job also received empty `RAILWAY_ENVIRONMENT_ID`, `RAILWAY_SERVICE_ID` and `RAILWAY_TOKEN`. There was no upload or production mutation. The live host still returns 404 for `/release.json`; the new revision is **not verified live**.

Configure the four fields using the [GitHub-hosted deployment runbook](../operations/railway.md), then rerun **Deploy production** for the merged SHA. Railway's ChatGPT connection still returns an authentication error despite the owner's reconnection report. The plugin is installed/enabled, but current tools cannot renew its authorization or write GitHub secrets. No local Railway install or infrastructure replacement resolves that access boundary. No production account/password/database, billing or infrastructure changes were made.

## Historical deployment inventory (21 October)

| Area | Actual status |
| --- | --- |
| Application hosting | ReachAid deployed on Railway at https://reachaid-production.up.railway.app/; Go serves the existing Next.js export and API under one HTTPS origin |
| Release audience | Closed pilot; homepage/login visible, directory access requires approved accounts; noindex enabled |
| Database | Dedicated PostgreSQL 16/PostGIS service, 500 MB persistent volume, private network, separate runtime login; startup validates migration checksums, binding, least privilege and fixture absence |
| Authentication | Existing operator account preserved; no password reset or credential replacement performed; owner sign-in/MFA still needs a credentialed check |
| Email | Adapter/outbox implemented; capture selected, actual inbox delivery unconfigured; public registration correctly returns 503 |
| Genuine providers | None independently verified or published by this session |
| Validation | Initial release CI passed all three jobs; public HTTPS/API/header and real desktop/mobile browser checks passed; stateless application restart returned healthy |
| Backups/recovery | Image/PostGIS restore and restart checks passed in CI; independent offsite hosted backup/restore and operational alerts remain open |
| Costs | Existing Free resources reused; no paid upgrade or domain purchase; monthly credits and capacity can interrupt service |
| Public healthcare launch | Not approved; verification, privacy, email, recovery and operational gates remain open |

The initial deployment ID is `c2f63b4b-a3aa-41e8-91b9-4fa60ef82e57`, built from `ab73fbf64966d6da24790db7917075db18372061`. The runtime image digest reported by Railway is `sha256:31ce9e9e4090c06bd6543dc4513b186dca26eb66d727c3e3e0bac836b88b0b4c`. Follow-up source fixes must be deployed explicitly; a pushed branch or green build alone is not a live update.

The homepage correction at `9039a99c1948b8fd2a8840c976d112daa0b53298` is pushed and passed all three CI jobs, including nine browser workflows: [verified run](https://github.com/miikese/ReachAid/actions/runs/39560561567). Railway rejected the source update with repository-access/authentication errors. The working initial deployment remains online. Reconnect Railway/GitHub access before publishing this final correction; preserve the current database and service audience.

## Why this host

Reusing the already provisioned Railway application slot and dedicated PostGIS database is the simplest viable option available in this account today. It preserves the tested architecture and stable HTTPS origin, avoids a database migration to another supplier, and needs no paid upgrade. The service is pinned to an exact commit and has a readiness check, bounded restart policy and application sleeping enabled. The old unused volume and unrelated application were untouched.

This is persistent hosting rather than a workstation tunnel. It is not a promise of unlimited free uptime: [Railway pricing](https://railway.com/pricing) lists $1 monthly Free credit, 0.5 GB RAM/service and 0.5 GB volume allowance after trial. Public operations require an approved sustainable budget and recovery plan. Render/Neon remain alternatives documented in the comparison, not resources created by this session.

## Actual host checks

- Homepage, login, security shell and explore shell return HTTPS 200.
- `/health/live` and `/health/ready` return 200.
- `/api/v1/config`: production, pilot, no demo, registration closed, capture mail.
- Anonymous directory and administration requests return 401.
- Same-origin registration returns 503; cross-origin writes remain rejected.
- HSTS, frame denial, MIME protection and noindex present.
- Desktop and mobile rendering, login inputs and JavaScript smoke checks passed; no horizontal mobile overflow.
- The application process was restarted while leaving PostgreSQL running; readiness and startup database checks passed again.

The checks did not create a user, alter an existing password, bypass MFA, fabricate a facility or prove actual inbox delivery. See `OWNER-ACTIONS.md` for the remaining owner work and `CONTINUE.md` for final source/CI references.
