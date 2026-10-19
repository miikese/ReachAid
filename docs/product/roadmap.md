# Implementation roadmap and honest scope

## Development increment delivered

Phase 0 foundation and the Phase 1 public-discovery core are implemented locally. The database, versioned API, original frontend, deterministic HelpPath, listing passport, reporting, schema, CI definition and tests form a usable increment. Real records are absent; fictional fixtures require explicit demo mode.

## Accounts and verification increment

Implemented: Argon2id accounts, sessions, CSRF, operator-only email token capture, bookmarks, settings, export/deletion, organization-scoped drafts, service submissions, independent evidence review, moderation and audit. This is **partial Phase 2/3**, not a claim that every dashboard capability has shipped.

Next: controlled existing-organization ownership claims and duplicate matching; secure team invitations/role transfer; reviewed changes and appeal decisions; organization profile/hours editing; reviewer assignment; session management UI; real email adapter; privileged MFA/reauthentication. Existing owner deletion requires operator-assisted transfer.

## Production engineering gates

Done locally: strict checks, real PostGIS integration, responsive and accessibility QA, PWA shell, optional public-detail cache, backup restoration test. Still required: deploy/runtime validation, off-machine encrypted backup/restore, monitoring/alerting, low-end device/user testing, legal/privacy review, evidence retention policy, incident contact and staffed verification.

## Future scope, disabled

Referrals, SMS/WhatsApp, translations, AI suggestions, public partner API keys, paid subscriptions, HSDS import/export and advanced geographic gap analysis. Do not expose empty navigation for these as working capabilities.
