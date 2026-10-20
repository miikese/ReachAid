# ReachAid continuation — 20 October 2026

## Latest owner-directed increment

The owner selected Railway **Free only**, then explicitly authorized removing SmartConvert and replacing it with ReachAid. The three old running services were removed and the original PostgreSQL 18 volume retained, unattached, for recovery. A new PostgreSQL 16/PostGIS database and 500 MB volume were provisioned for ReachAid. No paid upgrade occurred; marvellous-motors remains untouched. The target origin is `https://reachaid-production.up.railway.app`; check actual deployment/health and the PR's evidence before claiming availability. See [the Railway pilot runbook](operations/railway.md).

Migration 003 and the operator bootstrap now support explicitly temporary credentials: they are Argon2id-hashed in the database and must be replaced with a 16-character operator password before protected access. Existing passwords remain unchanged when bootstrap is repeated. The authenticated password-change endpoint revokes all sessions and reset links; concurrent reauthentication is serialized so it cannot recreate revoked access. Hosted operators still require MFA and recent authentication. The one-off Railway setup job now provisions a separate authorized operator account in the live database; verify its `PILOT_READY` result and the actual sign-in before reporting completion. The private initial account configuration is ignored by Git. No account password or identity is embedded in source, assets or these docs.

Login offers opt-in remembered email, standard browser password-manager autocomplete, and operator routing to account setup or `/admin/`. Passwords and session tokens are never saved to browser storage. Local validation passed frontend lint/typecheck, three unit checks, the 47-page export, Go race/PostGIS integration and vet, and eight browser workflows including temporary operator onboarding, password replacement, remembered-email removal and admin authorization. Inspect the final commit's Actions result before merge. No merge or permanent deployment is implied.

## Phase 2 baseline and validation history

The following record predates the owner-authorized Railway replacement described above.

Repository: `/home/student/ReachAid`, `miikese/ReachAid`. Baseline main `fb901324c0f3104da04979942e03c586a69426aa`; PR #1 is confirmed merged. Work continues on `feat/real-world-production-readiness`. The old Phase 1 branch, workstation preview address and unrelated project status are historical; do not recreate them or assume they still run. No existing user password has been changed.

## Delivered increment

- Staging/production configuration validation, separate database environment binding, demo refusal including organization provenance, additive migration 002 and migration checksums, runtime schema/least-privilege checks.
- Durable provider-independent transactional mail interface and Resend adapter, bounded retry/lease/idempotency handling, expiring single-use account links, safe status reporting, development capture, security/claim/change/reverification notifications. Public live registration is closed by default and requires approved actual delivery/recovery setup.
- Existing-organization search, duplicate prevention and private ownership claims with independent adjudication; no replacing an existing owner through a claim.
- Scoped staff invitations and roles, recipient-consented independently reviewed ownership transfer, versioned reviewed service updates, reviewer assignment and appeals requiring a different reviewer.
- TOTP enrollment/encrypted secrets, hashed one-time recovery codes, session/CSRF rotation, absolute session expiry, all-device logout and MFA/recent-password checks for live privileged operations.
- Trust Passport field confirmations/expiry, no stale availability or unconfirmed fee/opening-hours claim presented as current; controlled listing restrictions and independent restoration.
- Authorized CSV adapter/import with dry-run, provenance, source idempotency, duplicate checks, atomic writes and safe reversal of untouched drafts. No registry records copied or automatically verified.
- Real mail/review/correction/backup/aggregate error metrics and alert thresholds; backup and restore scripts, production container CI, updated API contract and all required production handoff documents.

## Verification

Final local/browser/CI results and PR metadata are appended after the branch is published. Read the exact latest CI result before merging. The baseline frontend passed before implementation. Local PostgreSQL/PostGIS is an isolated ignored rootless toolchain; production was not provisioned.

Commands:

```sh
npm run check
python3 scripts/local.py test
npm run test:e2e
cd services/api
go run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...
cd ../..
npm audit --omit=dev --audit-level=high
# A Docker-capable environment is required:
bash scripts/container-check.sh
# Approved database connection and PostgreSQL tools required:
python3 scripts/restore-check.py
```

Node/Go are not necessarily on the default workspace PATH. This session installed checksum-verified Node under ignored `.runtime/tools/node`; Go automatically selects the patched version required by `services/api/go.mod`. Scripts no longer hardcode another user's email/password or old toolchain paths. `python3 scripts/local.py init` creates private local configuration if absent, starts an available extracted PostgreSQL toolchain and migrates. Demo seeding is explicit: `DEMO_MODE=true python3 scripts/local.py ops seed-demo`. Bootstrap requires private `OPERATOR_EMAIL`/`OPERATOR_PASSWORD` and never resets an existing password.

## Deployment and real-world status

**Not publicly deployed or approved. No genuine facilities or participant outcomes were created.** The local temporary preview from Phase 1 is not permanent hosting. Docker socket access is denied locally; CI provides the actual image check. The CI private test CA is not public certificate issuance. Real sender/domain/inbox delivery, permanent HTTPS host, separate production database, offsite encrypted backup/restore, real data permissions, independent security/legal review and staffed local verification remain human/external gates.

Read `docs/production/OWNER-ACTIONS.md` and `PRELAUNCH-CHECKLIST.md`. No paid resources, domain purchases, unsolicited outreach, automatic merge or public launch were performed. The official HFR developer page documents API-key access but does not establish unrestricted reuse permission; the implemented importer uses authorized offline CSV only.

## Next engineering work

1. Review the final PR/CI and independently review the new authentication/authorization paths.
2. Complete richer organization profile/location/notice maintenance, invitation lifecycle usability, email bounce monitoring and the approved evidence disposal lifecycle. Retention targets are policy drafts, not implemented automatic deletion.
3. Provision approved staging and run real sender, public TLS, proxy throttling, off-machine recovery and previous-release rollback drills. Do not use the old preview database.
4. Conduct authorized local outreach, independently verify actual pilot facilities, collect real usability findings and satisfy the release checklist before requesting explicit pilot approval.

## Verified local results for this increment

Passed: frontend ESLint/typecheck, all 3 frontend utility tests, production export of 47 pages; Go race suite against real isolated PostgreSQL/PostGIS plus `go vet`; all **7 browser workflows (48.4 seconds)** including reviewed changes/claims, MFA, accessibility/mobile and offline privacy; production npm audit (zero vulnerabilities); patched-toolchain `govulncheck` (zero reachable/imported-package findings; the unimported OpenPGP module advisory is documented); Python/shell syntax checks; API contract JSON/internal-reference checks (67 paths). A fresh restore compared complete content digests and row counts across all **28 application tables**. The final public-host/offsite drills remain external gates.

Implementation pushed as `34a036eb6e88d3a20291581daa4459467f4bee17`. Pull request: https://github.com/miikese/ReachAid/pull/2. GitHub Actions results are recorded below after the final run. No deployment or owner release approval is implied by these results.


Initial GitHub run 39412865392 passed application validation (including all browser tests) and the security scan. Its Docker job built the image successfully, then exposed a PostgreSQL initialization race: Unix-socket readiness can succeed on the temporary initialization server before the real TCP listener is ready. Compose/CI checks now explicitly probe `127.0.0.1` TCP. The follow-up also exposes real API error/backup results in the operations UI and requires an empty database for first live environment binding. The corrected run passed; see the verified GitHub record below.


## Verified GitHub record

PR: https://github.com/miikese/ReachAid/pull/2 (open, unmerged). Corrected implementation `a4d6688ca8b11454b961a5cf20ff0b70b6859dee` passed all three jobs in https://github.com/miikese/ReachAid/actions/runs/39413463431: application/browser validation, security and actual Docker image/HTTPS/cookie/fixture/restart/restore checks. The follow-up live-publication eligibility guard is covered by the passing real-PostGIS race suite; it requires identity, public contact, service scopes and a recent contact check. Read the PR's latest-head checks for its final result.

Also passed: 18 actual public/authenticated API responses validated against the published schemas, the expanded operational-health browser flow, and a repeat all-28-table restore/content comparison. The database on this workspace was initially empty of user accounts; only this task's six fictional development fixtures were refreshed from backup and explicitly bound to development. No real account, password, production data or real provider was reset or imported.

Permanent hosting, real inbox delivery, authorized source access, independently contacted providers, offsite encrypted recovery, policy approval, richer organization/profile/notice maintenance and independent review remain outstanding. Next implementation step: finish that provider-maintenance scope and approved retention handling while the owner completes staging credentials and real verification operations. Nothing has been merged or publicly deployed.
