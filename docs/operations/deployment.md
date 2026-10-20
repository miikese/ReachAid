# Deployment runbook

The production-readiness branch preserves Go serving Next.js assets and `/api/v1` under a single HTTPS origin. Start with the current [production deployment plan](../production/DEPLOYMENT-PLAN.md), [hosting comparison](../production/HOSTING-COMPARISON.md), [owner actions](../production/OWNER-ACTIONS.md), and [release gates](../production/PRELAUNCH-CHECKLIST.md).

No permanent host, domain, real email account or public deployment is asserted. Live startup requires complete checksummed migrations, explicit staging/production database binding, no demo records, HTTPS, a non-owner runtime database role and separate MFA secrets. Registration stays closed until actual delivery/recovery tests are approved. Migration/backup credentials stay outside the web container.

`docker build .` produces the non-root Go/static-web image. `scripts/container-check.sh` validates the production image, private-test-CA HTTPS, cookies, fixture refusal, restart persistence and restoration on a Docker-capable runner. Public-host certificate issuance, off-machine encrypted recovery and previous-release rollback still require real staging drills. The local Docker socket is denied; inspect the final CI job rather than claiming a local container run.

Development remains supported by Docker Compose or the ignored rootless local toolchain. `scripts/share-preview.py` is only a temporary feedback tunnel: it depends on a running computer, has no permanent URL/uptime guarantee, and does not satisfy production release gates. Old preview URLs in historical reports should not be treated as live. Never use the temporary preview database as production.
