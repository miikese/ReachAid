# Security review

The branch extends the existing Go/PostgreSQL authorization boundary. No existing account password was reset. The original operator email and machine-specific account details have been removed from active continuation/local-bootstrap documentation; actual credentials remain ignored and untracked.

## Delivered controls

- Migration 003 adds temporary operator onboarding. Initial credentials are hashed and cannot access protected operations before replacement with a 16-character operator password. Authenticated password changes revoke all sessions and reset links; repeated bootstrap preserves existing passwords. Sign-in supports optional saved email and browser password managers; the application never stores passwords in browser storage or source.

- Argon2id passwords and random hashed session/token identifiers; generic login errors and separate client/account throttles.
- Same-origin mutation checks, custom request header, per-session CSRF token, HttpOnly/Secure/SameSite cookies; session rotation after login and authentication elevation; all-device logout and password-reset invalidation.
- TOTP with authenticated encryption of secrets, independent live environment keys, bounded attempts, replay protection and hashed single-use recovery codes. Staging/production privileged operations require MFA and recent password authentication; a password-only session cannot read evidence/admin queues.
- Organization scopes, owner-only staff/role changes, email-bound invitations, independent claims and recipient-approved reviewed ownership transfers. Providers never promote their global role. Historical founding/team acceptance remains a reviewer conflict after removal.
- Private evidence restricted to scoped submissions and privileged queues. Notification emails omit evidence and decisions' free text. No server-side evidence URL fetching or public file upload route was introduced.
- Versioned proposed updates with transactional approval; arbitrary or stale proposals cannot overwrite public data. Disputed/suspended listings are excluded from public discovery.
- Explicit live database binding, demo refusal, migration checksums, least-privilege runtime role, and separate migration/backup credentials.
- Bounded mail jobs, leases, provider idempotency, safe error categories, no API credentials or token URLs in logs; captured links remain operator-only development tooling.
- Existing security headers; trusted proxy CIDRs explicitly configured rather than trusting arbitrary forwarded headers; aggregate operational metrics avoid request payloads and personal labels.

## Verification

See `docs/CONTINUE.md` for the exact final checks, including real PostGIS integration, MFA vectors/replay, reset single-use, cross-organization writes, independent decisions and image CI. Unit test success does not replace independent security review. CI scans production npm dependencies and common secret patterns; Go vulnerability analysis and image checks must pass on the final branch. Secret patterns are a limited safeguard, not proof that no secret can exist.

## Residual work and operating constraints

Have another engineer review authentication/authorization before a real pilot. Exercise concurrent transfer/deletion, hostile evidence, invitation revocation, brute force through the actual reverse proxy, and the chosen environment's TLS/session behavior. Restore the separate MFA key alongside database recovery. Provider-side email bounce/webhook processing, a full evidence disposal lifecycle, richer facility/profile maintenance and independent penetration testing need explicit follow-up. Do not expose a partially configured registration path or publicly advertise readiness while these release gates remain open.

Use `OPERATIONS-RUNBOOK.md` for account compromise and incident response. Never log raw credentials to diagnose a failure. Rotate compromised provider/database/rate-limit secrets deliberately; changing the MFA encryption key without re-encryption locks users out. No public MFA bypass or default admin credential exists.

The Go vulnerability scan on the patched Go 1.26.10 toolchain reports zero reachable or imported-package vulnerabilities. It additionally identifies module advisory GO-2026-5932 in unimported, unmaintained `x/crypto/openpgp`; ReachAid uses the module's Argon2 code and never imports OpenPGP. No fixed module version is listed by that advisory. Keep symbol/package analysis enabled; do not claim the entire dependency module is free of advisories.
