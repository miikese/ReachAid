# Login and security recovery

## Evidence recorded on 22 October 2026

PR [#4](https://github.com/miikese/ReachAid/pull/4), `fix/auth-security-recovery`, was open and unmerged on inspection. Its original head `5bba1711637583d97a9cd7482d5bc521346e1273` passed [ReachAid checks](https://github.com/miikese/ReachAid/actions/runs/39795445174). This increment extends that PR; verify its latest head and checks before merging.

**Latest result:** PR #4 has since merged into `main` as `f728cbe243a1733ef53cd545fc79c4704eee5934` after all checks passed. The merged revision also passed all three CI jobs and all 17 browser scenarios. Its [production run](https://github.com/miikese/ReachAid/actions/runs/39806688134) stopped before upload because GitHub's production environment has no Railway project/environment/service IDs or scoped token. The existing Railway app connection still rejects authorization after the reported reconnection. Configure the four fields in the [deployment runbook](../operations/railway.md), then rerun for that SHA. The repair is merged; it is not verified live.

Read-only checks against https://reachaid-production.up.railway.app returned:

| Request without a session | Observed result |
| --- | --- |
| `/health/live` | 200, `status: ok` |
| `/health/ready` | 200, `status: ready` |
| `/api/v1/version` | 200, `version: 0.2.0`, `release: production`; no commit identity |
| `/api/v1/auth/security` | 401, sign-in required |
| `/api/v1/auth/me` | 200, `user: null` |
| `/api/v1/config` | Production closed pilot; demo off, registration closed, capture mail |

These establish availability and anonymous authorization, not owner access. The exact current deployed revision is **unverified**: the old endpoint cannot identify it, and Railway's connection requires reauthentication. The historical first release was pinned to `ab73fbf64966d6da24790db7917075db18372061`; this does not prove it is still running. No owner credentials were used and no production account or record was changed.

## Behavior after deploying the tested fix

- Successful login followed by a security-status connection/5xx failure opens the ordinary account dashboard. A 401 remains an authentication failure. Go still enforces authorization, MFA and recent reauthentication for privileged operations.
- An account-details outage after login offers **Retry opening your account** without submitting credentials again.
- Security-status failures hide forms with unknown state and offer **Retry loading security settings**, **Return to account dashboard**, and sign-in again for expired sessions. Requests time out after 15 seconds, with no automatic retry/redirect loop.
- Network, timeout, invalid-response and server failures have useful messages. Internal server details stay private. Database errors reading an existing session return temporary unavailability instead of an expired-session or anonymous-user response.
- MFA setup/verification appears before optional password changes. A confirmed, recently authenticated operator can continue to operations. New privileged sessions still require MFA and recent password confirmation.
- Existing passwords and the super-admin account are preserved. Changing a password is optional and never a connection-repair procedure.

## Deploy and verify

Use the [GitHub-hosted Railway workflow](../operations/railway.md). Configure its token and existing target IDs privately in GitHub. Reconnect Railway to inspect source/deployment/logs; GitHub authorization alone does not supply Railway authorization. No local Railway installation, sudo, global npm package or Docker is required.

After Actions verifies matching live `/api/v1/version` and `/release.json` SHAs, sign in using the **existing** owner account. Do not reset its password. Inspect browser Network responses for `GET /api/v1/auth/security`:

1. **200:** confirm MFA, reauthentication and operator fields match the session. `password_change_required` must be false. Keep or dismiss the optional password recommendation as preferred.
2. **401:** check that login sets `reachaid_session` and subsequent same-origin requests send it. On HTTPS the cookie must be Secure, HttpOnly and SameSite=Lax. Never copy its value into tickets/chat.
3. **403 on writes:** refresh the session/CSRF token and confirm the request origin matches `PUBLIC_ORIGIN`. Preserve cross-origin and CSRF protections.
4. **5xx/timeout:** correlate timestamps with existing application/database logs; inspect connectivity/pool health and resource pressure. A network exception does not establish a bad password.
5. **No HTTP response:** inspect browser blocking, offline state, proxy/TLS errors and whether requests reach Railway. Security APIs are same-origin and excluded from service-worker caching. Compare deployed identity before attributing failures to new source.

Enroll/confirm MFA, save recovery codes privately, confirm identity when prompted, then open operations. Ordinary account navigation must stay available during a security-status outage. Never paste passwords, tokens, cookies or recovery codes into diagnostics.
