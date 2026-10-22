# ReachAid continuation — 22 October 2026

## Current login/deployment recovery

PR [#4](https://github.com/miikese/ReachAid/pull/4) is merged into `main` as `f728cbe243a1733ef53cd545fc79c4704eee5934`. Its head and the merged revision passed validation, security and container checks, including all 17 browser scenarios. It adds authentication outage/timeout recovery, optional-password/MFA navigation, a public build revision manifest and a GitHub-hosted deployment workflow. The local checkout is synchronized with GitHub. See [login recovery](production/LOGIN-SECURITY-RECOVERY.md) and [runner-only deployment](operations/railway.md).

The [production run](https://github.com/miikese/ReachAid/actions/runs/39806688134) passed its revision and all three validation jobs, then failed **before upload** because `RAILWAY_PROJECT_ID` is not configured. The job environment also confirmed empty `RAILWAY_ENVIRONMENT_ID`, `RAILWAY_SERVICE_ID` and `RAILWAY_TOKEN`. Add these directly to GitHub's `production` environment using the existing Railway project/service, then rerun **Deploy production** for the merged SHA. Current GitHub tools cannot write secrets/settings, and Railway still returns an authentication error after the owner reported reconnecting. The installed Railway plugin is enabled; there is no available reconnection control in this session. Do not reinstall tooling or invent credentials/target IDs.

Live read-only health checks pass, but `/release.json` returns 404 and the old version endpoint still reports only `0.2.0`/production. The exact hosted SHA and owner sign-in remain unverified. No production upload, account/password/database, infrastructure or billing change occurred. Documentation-only status commits use `[skip ci]` to avoid repeating the tested application build; the intended application release remains the merged SHA above.

The following sections preserve 21 October history; their branch/commit/deployment references are historical. Use current GitHub and host evidence for release decisions.

## Current deployment

Latest owner steering, 21 October: the owner confirmed the hosting connection was restored and requested optional password changes. Initial-password advice now permits retaining the current credential; it does not block directory/provider access, administrator eligibility or authenticator enrollment. The compatibility `password_change_required` API field stays false; the existing database flag records a dismissible recommendation. MFA and recent authentication remain mandatory for live operations. Existing passwords and sessions are not changed by choosing “Keep my current password.” The optional-change regression extends the existing operator browser/integration tests. Verify the resulting commit's CI and live deployment before reporting this behavior available.

ReachAid is hosted at **https://reachaid-production.up.railway.app/** on Railway, using the existing Go container serving Next.js static assets and a separate persistent PostgreSQL 16/PostGIS service. This is a **closed pilot**, not approval to operate or advertise a public healthcare directory. The homepage is accessible; directory APIs require approved accounts. No real facilities have been onboarded or independently verified.

The first successful application deployment is `c2f63b4b-a3aa-41e8-91b9-4fa60ef82e57`, from `ab73fbf64966d6da24790db7917075db18372061`. Follow-up fixes clarify the pilot homepage. Check Railway's exact current source and deployment status before claiming a later revision is live. HTTPS, readiness, noindex, registration refusal and anonymous admin/directory exclusion were checked against the actual host. Desktop/mobile browser smoke checks passed. Restarting only the stateless application preserved database connectivity and startup validation; the database was not restarted or replaced.

The owner previously provisioned ReachAid services in the Railway project still labelled SmartConvert. This session reused them. The old unattached PostgreSQL volume and marvellous-motors were not changed. Creating a separate project was refused by the Free provisioning limit. No upgrade, domain purchase or paid resource was enabled. Railway Free has a small monthly credit, so this deployment does not guarantee uninterrupted operation indefinitely.

## Source and review

Repository: `/home/student/ReachAid`, `miikese/ReachAid`. Main is `fb901324c0f3104da04979942e03c586a69426aa`; PR #1 is merged. Work continues on `feat/real-world-production-readiness` and the existing open PR: https://github.com/miikese/ReachAid/pull/2. Nothing was merged. The initial checkout was on old main; the existing Phase 2 branch was recovered and verified instead of recreating completed work. Shell Git authentication is unavailable; use the authenticated GitHub connection. Local Git objects and upstream are synchronized with the pushed branch.

The web source is pinned to a reviewed deployment candidate. Branch pushes do not automatically deploy. Configure the next exact commit through Railway's source connection after validation. Keep migration-owner credentials out of the runtime web service; the prepared database has a separate restricted application login.

## Implemented foundation and Phase 2

- Original responsive directory, filters, HelpPath, Trust Passport, corrections, accounts, bookmarks, export/deletion and opt-in public-detail offline cache.
- Live configuration validation, empty-database binding, demo/provenance exclusion, checksummed migrations and least-privilege startup checks.
- Private ownership claims, independent claim/change decisions, scoped staff invitations and roles, consented ownership transfers, review assignment, appeals and restrictions.
- Durable provider-independent email outbox/Resend adapter, bounded retries, single-use expiring verification/reset links, notifications and local capture. Live registration remains closed pending verified actual delivery/recovery.
- Encrypted TOTP, one-use recovery codes, session rotation/revocation, privileged MFA and recent-password checks. Existing account passwords were not modified.
- Field-specific freshness, authorized CSV previews/imports/provenance/idempotency/reversal, operational counters, backup/restore tooling and CI container checks.
- CI now reapplies migrations after destructive integration tests before seeding browser fixtures. The previously failing latest-head validation job is fixed.
- The homepage now distinguishes controlled access from a connection failure and avoids claiming account-free access during a closed pilot.

## Verification

The CI run for `ab73fbf` passed validation, security and container jobs: https://github.com/miikese/ReachAid/actions/runs/39559376189. The final application revision `9039a99c1948b8fd2a8840c976d112daa0b53298` also passed all three jobs at https://github.com/miikese/ReachAid/actions/runs/39560561567, including all nine browser workflows, real PostGIS race tests, frontend checks, vulnerability scanning and image/TLS/cookie/restart/restore checks. Local lint/typecheck, three frontend unit tests, the 47-page build, the new browser regression, Go tests/vet and npm production audit (zero vulnerabilities) passed. Without `TEST_DATABASE_URL`, local integration tests skip rather than supply independent database evidence. Docker socket access is denied on this workstation; actual image checks run in CI and Railway.

Deployment history: Railway deployed `ab73fbf`, then initially rejected updating the source pin to tested `9039a99` with repository-access/invalid-authentication responses. The owner subsequently reported reconnecting the app. Reconnect the existing `reachaid` service source to the resulting tested revision, follow deployment status, and repeat the hosted homepage/security smoke checks. Do not report a pushed fix live before that succeeds. No password reset, billing change or alternative public source publication was attempted.

The deployed smoke check covers HTTPS pages, security headers, mobile overflow, JavaScript errors, readiness, anonymous authorization and disabled registration. Owner sign-in, MFA enrollment and real inbox delivery were not tested in this session because their private credentials are not available. No temporary tunnel is needed for this host.

## Remaining launch gates and next work

1. Sign in with the already provisioned operator account; password changes are optional. Enroll MFA and retain recovery codes privately. Do not reset credentials to simplify testing.
2. Configure an owned/verified email sender and test actual inbox verification/recovery before opening registration.
3. Approve sources and outreach; independently confirm 20–30 genuine Otukpo facilities. Do not seed or publish fictional facilities.
4. Configure external monitoring, approved offsite encrypted backups, a real hosted restore/rollback drill and responsible operators. CI restoration is not offsite production recovery evidence.
5. Complete policy/controller/contact/retention review and real pilot usability work before public release.
6. Continue richer organization/location/fee/notice maintenance, invitation lifecycle usability, bounce monitoring and approved evidence disposal. These remain partial, not silently complete.

All fourteen requested production documents are under `docs/production/`. Start with `DEPLOYMENT-STATUS.md`, `OWNER-ACTIONS.md` and `PRELAUNCH-CHECKLIST.md`. Use the existing Railway pilot runbook for the infrastructure.

## Development

```sh
npm ci
npm run check
cd services/api
go test ./...
go vet ./...
# Real database tests require an isolated database whose name contains reachaid_test:
TEST_DATABASE_URL='YOUR_ISOLATED_TEST_DATABASE_URL' go test -race ./...
```

Node 22.23.3 was checksum-verified under ignored `.runtime/tools/node-v22.23.3-linux-x64/bin`; add that directory to PATH if Node is absent. Go automatically downloads the version in `services/api/go.mod`. There is no preserved local development database or operator credential file in this checkout. Do not assume machine-specific Phase 1 tooling/data still exists. Configure an isolated PostgreSQL/PostGIS instance before using local integration helpers. Runtime secrets belong in Railway or private ignored configuration, never Git or chat output.
