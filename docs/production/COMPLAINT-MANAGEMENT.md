# Private complaints

Verified registered users submit at `/dashboard/complaints/new/` and track at `/dashboard/complaints/?case=<uuid>`. Administrators use `/admin/complaints/`; super administrators use `/super-admin/complaints/`. Static exported shells use query parameters for individual UUIDs, preserving the same-origin Go/Next.js architecture.

Submission collects title, category, description, optional affected area and consent for private case handling. The API also supports an optional published service reference. Each case gets a random reference independent of its UUID. A user-scoped UUID idempotency key prevents duplicate submissions, including concurrent retries; reusing it for different content returns a conflict. Public searches never include complaints.

Categories are configurable at `/super-admin/categories/`. Deactivating a category prevents new use without removing historical cases. Assignments require an active independent administrator within current category/location scope. Lists support bounded pages, title/reference search, status, priority, category, location and assignee filters. Messages/history use separately bounded activity pages. Version checks reject contradictory concurrent edits.

The main sequence is `SUBMITTED → PENDING_REVIEW → UNDER_REVIEW → ASSIGNED → IN_PROGRESS → AWAITING_USER → RESOLVED → CLOSED`. Assignment can occur during any open phase and records `ASSIGNED`. Authorized exceptions include justified rejection, escalation and reassignment. A complainant's reply from `AWAITING_USER` returns the case to `IN_PROGRESS`. Only super administrators can return an escalated case to review or reopen a resolved/closed/rejected case. Invalid state jumps are rejected.

Public-facing staff responses and status reasons appear to the complainant. Internal notes are stored separately and excluded from personal detail, history and export. An in-app notification and generic email update are queued for assignment, responses and status changes; email never includes complaint text. Delivery remains dependent on configured real mail. Closure is an administrative handling decision, never independent proof of real-world resolution.

Attachments, provider disclosures and alternative response channels are deliberately unavailable pending approved private storage, content validation/scanning, retention and disclosure procedures. No placeholder upload endpoint or public file storage is provided. A private complaint platform still requires qualified privacy/security review and staffed operations before collecting real sensitive information.
