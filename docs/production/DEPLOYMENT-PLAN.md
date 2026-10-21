# Deployment plan

Status: the owner authorized a controlled Railway Free pilot replacing SmartConvert. A separate PostgreSQL/PostGIS service is running; the application deployment is verified through its real health, authentication and CI checks. See [the Railway runbook](../operations/railway.md). Real sender setup and general public release remain gated. Preserve Go serving the Next.js export and API under one HTTPS origin.

## Architecture and environments

Use one small approved VM with Caddy, the Go image and PostgreSQL 16/PostGIS on a private Docker network; store PostgreSQL data and Caddy certificates on persistent volumes. Build assets in CI; do not run Node in production. Send encrypted restic backups to an independently controlled repository. A single VM remains a single point of failure; choose a managed database later if operational capacity or recovery targets justify its cost.

Development uses explicit fictional fixtures. Staging and production each require a separate database, credentials, MFA encryption key, sender configuration, origin and backup repository. Never reuse the prior temporary preview database. Do not expose PostgreSQL to the public internet. Remote managed databases require `sslmode=verify-full`; `DATABASE_PRIVATE_NETWORK=true` is only for a documented isolated local/container network.

## Controlled release

1. Owner approves a host, spending limit, domain and accountable operator. Create staging first; record infrastructure identifiers privately.
2. Build `docker build -t reachaid:RELEASE .`; preserve its immutable image digest and the previous release digest. CI runs `scripts/container-check.sh` for a production-style image, TLS, cookies, migration, restart and restore check.
3. As the migration owner, take a verified backup, run `/app/ops migrate`, then `APP_ENV=staging /app/ops bind-environment`. First production setup separately uses `APP_ENV=production`. First live binding requires a new empty database; subsequent binding refuses another environment or fictional fixtures. Never edit applied migration files; checksum mismatches fail closed.
4. Create a distinct `reachaid_app` login with a secret managed outside Git. Adapt `infra/least-privilege.sql` to the actual database name. Runtime startup refuses a superuser or an account owning application tables. Migration and backup credentials must not enter the web container.
5. Set `APP_ENV`, `DEMO_MODE=false`, `PUBLIC_ORIGIN=https://ACTUAL_HOST`, `DATABASE_URL`, `RATE_LIMIT_SECRET`, `MFA_ENCRYPTION_KEY`, `WEB_DIR=/app/web`, `LISTEN_ADDR=0.0.0.0:8080`. Generate secrets independently per environment. Configure only actual proxy CIDRs in `TRUSTED_PROXY_CIDRS`; forwarded addresses from other clients are ignored.
6. Persist Caddy `/data` and `/config`, configure the actual domain in `infra/Caddyfile`, open only HTTP/HTTPS and restricted operator SSH. Caddy's automatic HTTPS requires working DNS and ACME reachability. See [Caddy documentation](https://caddyserver.com/docs/automatic-https).
7. Leave `PUBLIC_REGISTRATION=false`. Bootstrap the operator through an authorized CLI, enroll MFA, save one-time recovery codes privately, and confirm the 15-minute privileged reauthentication boundary.
8. Configure `MAIL_PROVIDER=resend`, `MAIL_FROM`, `RESEND_API_KEY` and verify the owned sender domain. Test a real inbox confirmation, reset, invalidation of old sessions, expiry and delivery failures. Only then set `MAIL_DELIVERY_APPROVED=true` and `PUBLIC_REGISTRATION=true`. These values document operator approval; credentials alone do not prove deliverability. Provider acceptance is displayed separately from inbox delivery.
9. Schedule `ops cleanup` hourly and `ops reminders` daily. The bounded outbox worker runs in the server and recovers abandoned leases. Schedule `scripts/backup.py` daily, check the offsite artifact, and perform `scripts/restore-check.py` against a controlled backup/maintenance window. Keep its evidence privately.
10. Check `/health/live`, `/health/ready`, empty public listings, private evidence exclusion, scoped roles, MFA, abuse limits and operational alerts. External monitoring must check TLS and availability from outside the VM; in-app metrics cannot alert during a total outage.
11. Run controlled real-data pilot gates, then obtain explicit owner approval. This document authorizes no automatic deployment or public launch.

## Rollback

Replace only the application image with the previous recorded digest; retain the database and encryption key. Migration 002 adds tables and defaulted columns without removing Phase 1 fields. Test the previous release against a staging clone before an actual rollback; that cross-version drill is a release gate. For corruption, restore to a separate database, compare complete table content, review publication/roles, and explicitly change the connection. Never run destructive down migrations or replace the live database in place.

The workspace Docker socket is unavailable. CI is the Docker-capable validation path; inspect the exact branch run before claiming the image check passed. The CI certificate uses an isolated private CA; public certificate issuance remains an external deployment check.

## Controlled access state

Set `RELEASE_STATE=staging`, `pilot` or `public` separately from `APP_ENV`. Production defaults to `pilot`. Staging/pilot directory APIs require a verified account with explicit operator-approved pilot access (privileged operators can inspect the directory). Registration or ownership alone grants no pilot admission. Grant/revoke with private `PILOT_EMAIL`, `PILOT_ACCESS=grant|revoke` and `ops pilot-access`; the change is audited. `RELEASE_STATE=public` opens approved directory information to guests and requires the owner's separate release approval. The container CI explicitly selects public mode only inside its disposable test network to verify an empty production directory.
