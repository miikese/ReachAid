# API contract and authorization

`POST /auth/password/change` accepts the current `password` and a different `new_password`; operators require at least 16 characters, other accounts 12. It checks CSRF and any enrolled MFA, then revokes all sessions and password-reset tokens. Temporary bootstrap accounts can only inspect security, change their password, verify an existing factor or sign out until replacement succeeds. `/auth/security` exposes `password_change_required` and `is_operator`; login uses them to route operators to account setup or `/admin/`. Optional saved sign-in email is a device preference and does not extend the 12-hour session boundary.

The implemented OpenAPI document is `packages/api-contract/openapi.json`. Routes use `/api/v1`, JSON bodies up to 16 KiB, no-store private responses, and RFC 9457-style problem objects (`type`, `title`, `status`, `detail`). Unknown fields and unbounded pagination are rejected.

Public: config, categories/countries/areas, published organizations, service list/detail/search, and factual listing reports. Basic discovery has no account requirement. Synthetic records are selected by server mode only; a visitor query flag cannot enable them.

Accounts: registration/login and single-use email/reset tokens; authenticated me, export, profile, deletion, bookmarks and own reports. Cookies are HttpOnly, SameSite=Lax and Secure under HTTPS. All writes require the exact configured Origin and a custom request header; authenticated writes additionally require the session CSRF value returned by me. Tokens are never in browser storage.

Providers: verified email and owner/editor membership for service mutations and evidence. Organization/verification lists are scoped to memberships. Provider updates create review proposals and do not overwrite public fields.

Staff: explicit global roles per queue. Verification reviewers cannot be the submitter or any member of the organization. Evidence stays in provider/staff-scoped endpoints. Decisions lock rows transactionally and append audit events. Account/global audit views require admin or super-admin.

Rate limits are backed by expiring database buckets, not a single process cache. Default limits: 300 API requests/minute, 8 login attempts/15 minutes, 4 registrations/hour, 3 recovery requests/hour and 5 reports/hour per directly observed client address. A deployment behind proxies must configure trusted address handling without trusting arbitrary forwarded headers.
