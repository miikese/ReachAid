# Production readiness audit — 20 October 2026

**21 October administration/complaints increment:** recovered and inspected the existing production-readiness head `c50155f` instead of repeating completed provider work. Added the missing maximum-three seat constraint, reviewed staff access, private complaints, dedicated oversight screens and in-app notifications. Existing owner ID/hash preservation, object isolation, internal-note exclusion, assignment, valid transitions, session revocation and concurrent seat allocation are covered by real PostGIS integration tests. Final executed validation is recorded in `docs/CONTINUE.md`. This increment does not enable complaint attachments, provider disclosure, public registration, real inbox delivery or public casework. Railway source updates still return `User does not have access to the repo` after the owner refreshed its GitHub installation; a stale Railway account link/cache is suspected, not proven. No production account or schema was modified.

**21 October update:** the existing Phase 2 branch was recovered, its latest CI failure was fixed by remigrating the isolated database before browser fixtures, and the closed pilot was deployed on the already provisioned Railway web/PostGIS services. HTTPS/readiness/security/access and desktop/mobile smoke checks passed. This supersedes historical statements below that all hosting is blocked. Real email, verified providers, offsite recovery, policy review and public release remain open; see [deployment status](DEPLOYMENT-STATUS.md).

Scope: repository `miikese/ReachAid`, baseline `fb901324c0f3104da04979942e03c586a69426aa`. GitHub confirms PR #1 merged on 19 October; local HEAD equals remote main. No open PRs or issues at audit start. Git HTTPS credentials are unavailable; authenticated GitHub connector provides repository access. No real production services or providers are asserted.

## Baseline findings

| Feature | Baseline classification | Evidence / launch risk |
| --- | --- | --- |
| Directory, filters, HelpPath, public details | Complete and tested in Phase 1; revalidation required here | Existing Go integration and six browser workflows |
| Accounts, CSRF, password hashing | Implemented but insufficiently tested | Argon2id; no privileged MFA, session rotation or account-keyed login throttle |
| Email verification and recovery | Partially implemented | Only local capture; production registration incorrectly creates unrecoverable accounts |
| Database migrations | Implemented but insufficiently tested | Transaction/advisory lock present; no startup migration completeness or environment binding |
| Demo isolation | Partially implemented | Service flags enforced; organizations lack fixture provenance; staging unguarded |
| Provider drafts and evidence | Partially implemented | Real records and scoped writes; facility metadata and duplicate prevention incomplete |
| Existing ownership claims | Missing | No adjudication or existing listing discovery |
| Service changes | Partially implemented | Proposed updates saved but no reviewer decision/apply path |
| Independent verification | Partially implemented | Self/membership checks exist; generic freshness and reviewer decision bounds insufficient |
| Trust Passport | Partially implemented | Generic review dates; granular field confirmation absent |
| Team invitations, transfers, appeals | Missing | Must remain explicit follow-up work |
| Operations | Partially implemented | Queue counts and health; email jobs/alerts absent |
| Container, restart and recovery | Blocked by external dependency locally | Docker installed but socket denied; isolated CI Docker checks needed |
| Permanent hosting, TLS, real email | Blocked by external dependency | No approved infrastructure/domain/provider credentials |
| Genuine pilot listings | Blocked by external dependency | Zero independently contacted facilities; never import fictional data |
| Policies and pilot testing | Partially implemented | Drafts exist; responsible operator, legal review, outreach and real participant evidence absent |

## Minimum trustworthy pilot

Fail closed on production configuration, demo contamination, incomplete schema and unusable registration. Add durable transactional email, independent existing-organization claims and reviewed updates, protected reviewer authentication, field-level freshness, controlled authorized import and operational visibility. Validate the whole existing suite, database restore and production container in CI. Human release gates: permanent HTTPS host, separate databases, verified sender/recovery delivery, approved evidence handling, real provider checks, legal/privacy review, restore drill, staffed moderation and explicit owner release approval.

## Validation record

Baseline validation and final implementation results are recorded in `docs/CONTINUE.md` after execution. A successful build alone does not authorize pilot or public launch. See `PRELAUNCH-CHECKLIST.md` and `OWNER-ACTIONS.md`.

## Current increment after implementation

| Area | Current classification | Evidence / remaining boundary |
| --- | --- | --- |
| Binding, startup, demo isolation, checksummed upgrade | Complete and tested locally | Phase 1 upgrade/idempotency/tamper refusal and environment guard integration |
| Ownership, reviewed updates, invitations/roles/transfers | Complete and tested for main API paths | Independent actors, role boundaries, consent, stale versions; expanded browser workflow |
| MFA/session protection | Implemented and tested locally; independent security review required | RFC vectors, replay, recovery codes, reauthentication/rotation/revocation; live-host checks pending |
| Email adapter/outbox | Implemented and tested with controlled adapter | Real sender/domain/inbox delivery blocked externally; registration stays closed |
| Verification scopes, assignment, appeals, restrictions | Implemented and tested locally | Different appeal officer, assigned-review boundary, restricted/restored publication, conservative freshness |
| Authorized CSV import | Implemented and tested locally | Preview/idempotency/source/duplicate guards; real data licence and human review pending |
| Operational metrics and backup tooling | Partially implemented | Actual in-app queue/error/backup counts; external alerts, offsite restic and public-host drills pending |
| Production container checks | Complete and tested in CI | Run 39413463431 passed the image, actual HTTPS/Secure cookies, fixture refusal, app/database restart and restore; permanent-host deployment remains external |
| Provider profile/location/notices and retention lifecycle | Partially implemented | Richer maintenance and approved long-term disposal still required |
| Permanent deployment, actual verified facilities, legal approval, real user findings | Blocked by external dependency | Owner actions and release gates remain open |

No audit status means publicly released or legally certified. Final validation and GitHub references are recorded in `docs/CONTINUE.md`.
