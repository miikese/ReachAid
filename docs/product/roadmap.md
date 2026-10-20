# Implementation roadmap and honest scope

## Delivered foundation

Next.js static frontend served by Go, PostgreSQL/PostGIS, directory/search, Trust Passport, HelpPath, private reports, accounts/bookmarks/export/deletion, PWA shell and optional public-detail caching. Original design is preserved. All demo fixtures are fictional and explicitly separated from real operations.

## Production-readiness increment

Implemented: environment/database binding and startup guards, migration checksums, real-mail adapter/durable outbox with closed-by-default live registration, independent existing-organization claims, reviewed service updates, scoped staff invitations/roles, recipient-consented reviewed ownership transfer, verification assignment/appeals, field-level freshness, TOTP/session hardening, authorized CSV drafts/import provenance/reversal, listing safety restrictions, operational counters and backup/container validation tooling.

These are code paths, not claims of deployed infrastructure, verified real facilities or approved compliance. Final validation and PR/CI metadata are in `docs/CONTINUE.md`.

## Required follow-up before broad launch

Richer organization identity/location/profile and temporary-notice maintenance, invitation lifecycle usability, provider bounce handling, approved evidence/audit retention enforcement, independent security review, edge-case concurrency, real-device/provider usability testing and accessible review of the new workspaces. Existing core functionality must remain working.

External gates: actual permanent hosting/domain, dedicated staging/production PostGIS, real sender-domain/inbox tests, off-machine encrypted restore/rollback drills, approved data permissions, legal/controller/contact review, real Otukpo outreach/verification and responsible operators. A controlled pilot and general public release need separate explicit approval; see `docs/production/`.

## Disabled future scope

Referrals, payments, unreviewed medical AI advice, SMS/WhatsApp, translations, paid subscriptions and broad international expansion. Do not expose these as working features or replace existing working paths with mockups.
