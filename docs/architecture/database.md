# Database and spatial model

```mermaid
erDiagram
 users ||--o{ sessions : authenticates
 users ||--o{ organization_memberships : participates
 organizations ||--o{ organization_memberships : authorizes
 organizations ||--o{ services : provides
 categories ||--o{ services : classifies
 services ||--o{ listing_reports : receives
 users ||--o{ saved_services : saves
 services ||--o{ saved_services : referenced
 services ||--o{ verification_requests : reviewed
 verification_requests }o--|| users : submitted
 users ||--o{ verification_tokens : confirms
 services ||--o{ service_change_requests : proposes
```

UUID identities, foreign keys, constrained statuses and unique memberships/bookmarks are enforced by PostgreSQL. Public services have a GiST index on geography(Point,4326), a GIN text-search index and a visibility/filter index. Radius queries use indexed `ST_DWithin` in metres. [PostGIS guidance](https://postgis.net/documentation/tips/st-dwithin/).

Separate publication, verification, service operation and availability. Unknown coordinates, contact details and dates remain nullable or explicitly unknown. The initial compact service record stores bounded hours, language and accessibility collections; normalize those into child tables when operational editing and interchange justify it. Formal HSDS conformance is not claimed.

Audit rows are append-only through a database trigger plus runtime privilege revocation. Actors remain pseudonymous UUID references after account deletion; contact information is not copied into audit. Reports detach deleted users, private credentials/bookmarks/sessions/tokens/mail are deleted by cascade. Provider owners must transfer ownership before account deletion. Expired ephemeral records are cleaned by CLI; long-term audit/evidence retention awaits privacy review.
