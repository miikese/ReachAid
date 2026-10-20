# Deployment runbook

The owner selected **Railway Free only**. Provisioning is currently blocked by the connected account's free resource limit; see [the Railway pilot runbook](railway.md) for the exact blocker and deployment steps. No paid upgrade was enabled.

The production-readiness branch preserves Go serving Next.js assets and `/api/v1` under a single HTTPS origin. Start with the current [production deployment plan](../production/DEPLOYMENT-PLAN.md), [hosting comparison](../production/HOSTING-COMPARISON.md), [owner actions](../production/OWNER-ACTIONS.md), and [release gates](../production/PRELAUNCH-CHECKLIST.md).

No permanent host, domain, real email account or public deployment is asserted. Live startup requires complete checksummed migrations, explicit staging/production database binding, no demo records, HTTPS, a non-owner runtime database role and separate MFA secrets. Registration stays closed until actual delivery/recovery tests are approved. Migration/backup credentials stay outside the web container.

`docker build .` produces the non-root Go/static-web image. `scripts/container-check.sh` validates the production image, private-test-CA HTTPS, cookies, fixture refusal, restart persistence and restoration on a Docker-capable runner. Public-host certificate issuance, off-machine encrypted recovery and previous-release rollback still require real staging drills. The local Docker socket is denied; inspect the final CI job rather than claiming a local container run.

Development remains supported by Docker Compose or the ignored rootless local toolchain. `scripts/share-preview.py` is only a temporary feedback tunnel: it depends on a running computer, has no permanent URL/uptime guarantee, and does not satisfy production release gates. Old preview URLs in historical reports should not be treated as live. Never use the temporary preview database as production.

To view the fictional local demo, start the local database with `python3 scripts/local.py init`, explicitly seed fixtures with `DEMO_MODE=true python3 scripts/local.py ops seed-demo` only in a disposable development database, and run `DEMO_MODE=true python3 scripts/local.py run`. Open `http://127.0.0.1:3200/`. Build the web export first with `npm run build` if it is missing or outdated.

For a temporary HTTPS preview, install a checksum-verified official `cloudflared` binary at `.runtime/tools/cloudflared`, then run `python3 scripts/share-preview.py start`. The helper uses port 3201, retains the development database binding, displays fictional demo records, and captures mail locally. It never uses staging/production credentials or sends real email. Stop it with `python3 scripts/share-preview.py stop`. The local browser and HTTPS preview share development accounts; use test information only.
