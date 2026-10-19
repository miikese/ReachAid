# Threat model

| Threat | Implemented boundary | Residual gate |
| --- | --- | --- |
| Fake providers / ownership theft | Verified email before organization draft; no automatic verified badge; membership checks and independent review | Existing-organization ownership claims and stronger identity operations |
| Account takeover | Argon2id, random hashed session IDs, HttpOnly cookies, expiry, reset invalidates sessions, rate limits | Real mail transport, MFA and privileged step-up |
| Cross-organization access | Every provider operation checks database membership; private evidence lists scoped | Team invitations/transfer and reviewer assignment workflow |
| CSRF / injection / XSS | Exact Origin, request header, session CSRF, parameterized SQL, strict JSON, React text rendering and safe HTTPS references | CSP still permits inline Next boot scripts; migrate to hashes/nonces where feasible |
| False availability | Unknown availability stays unknown; review freshness distinct from live availability | Field checks, staffing and source maintenance |
| Coordinated reporting abuse | Limits, honeypot, dedup transaction, private moderation and terminal decisions | Adaptive anti-abuse and operational response |
| Scraped data / vulnerable sites | No private report endpoint for guests; no evidence in public service serialization | Field safety assessment before real location publication |
| Sensitive uploads / referrals | No upload or live referral endpoints exist | Approved storage/retention/consent architecture before enabling either |
| Misleading analytics | Actual counts, minimum group size 5, preliminary labeling, no individual histories | Coverage quality validation and change-over-time snapshots |

Local demo database ownership is appropriate only for development. Apply least privilege to a separate runtime role before any deployment. Secrets and captured messages stay in ignored mode-0600 local files or server storage, never frontend bundles.
