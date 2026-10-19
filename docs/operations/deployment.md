# Deployment runbook — temporary preview; permanent host pending

Preferred first deployment: one Go container serving Next.js static output, a separately provisioned persistent PostgreSQL/PostGIS database, and TLS reverse proxy under the same origin. The Dockerfile is provided; its image build still needs Docker-capable validation in this workspace. No cloud resource or paid plan has been activated.

1. Source repository: **private** `miikese/ReachAid`. Push the feature branch and run CI before a production merge. Do not modify the separate unused `ReachAid-s` repository.
2. Provision an approved persistent database with PostGIS and verified backup/restore. Use TLS on remote database connections. Separate migration owner from runtime application role; apply least privilege SQL.
3. Run migrations as a controlled release step after a backup. Do not drop/recreate production schema. Set `APP_ENV=production`, `DEMO_MODE=false`, `PUBLIC_ORIGIN=https://YOUR_HOST`, `DATABASE_URL`, `RATE_LIMIT_SECRET`, `WEB_DIR` and `LISTEN_ADDR` privately.
4. Build the Docker image and deploy with persisted database storage. Terminate TLS with the provided Caddy example or a trusted managed proxy. Do not weaken cookie flags for a separated frontend domain.
5. Bootstrap the operator through an authorized terminal with a unique secret, configure stronger privileged authentication and a real mail adapter before community access. Schedule cleanup. Configure monitoring and incident ownership.
6. Smoke-test health, unpublished listing exclusion, cookies/CSRF, empty production directory, least privilege, restart persistence, a trusted test review and recovery. Remove test data before onboarding real facilities.

Cloudflare Pages can host the export but cannot run this Go/PostGIS backend; it needs a same-origin API proxy and a separately approved backend. Publishing the static frontend alone would not make accounts or the directory operational. No permanent cloud deployment is claimed. Current public release gates are unmet; see prelaunch checklist.

Rollback: keep the previous container artifact, restore it for application-only failures, and prefer a forward database fix. For data-corrupting changes, restore a verified backup to a separate database, validate counts/roles/visibility, and explicitly switch the connection. Never blindly apply destructive down migrations.


## Temporary feedback preview

`python3 scripts/share-preview.py start` starts a dedicated demo instance on loopback port 3201 and a Cloudflare Quick Tunnel. The server uses the returned HTTPS origin for CSRF and Secure session cookies. `python3 scripts/share-preview.py stop` stops only this preview. The ordinary local instance on port 3200 continues separately. The startup helper uses the existing ignored local PostgreSQL configuration. An official checksum-verified cloudflared binary must be installed at `.runtime/tools/cloudflared` first.

The preview shares fictional demo listings and the local account database; private evidence and account data retain API authorization. Non-production responses use `X-Robots-Tag: noindex, nofollow`. Anyone with the URL can view the demo directory, and it is not a real assistance directory. No API keys or database port are exposed by the tunnel. Avoid real personal or clinical information. The owner sign-in was independently verified over HTTPS; the password is stored only as a database hash.

This is temporary development access, with no uptime promise or stable hostname. The computer, PostgreSQL, preview server and tunnel must remain running. See [Cloudflare Quick Tunnels](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/) (reviewed 19 October 2026). No paid plan, charge or domain purchase was activated. This does not satisfy permanent production hosting or the public-release gates above.
