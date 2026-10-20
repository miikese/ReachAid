# Privacy review and policy drafts

Status: drafts for owner and qualified Nigerian legal/privacy review. ReachAid does not claim NDPA compliance, regulator approval, clinical accreditation or emergency capability.

Research references checked 20 October 2026: [NDPC Act landing page](https://www.ndpc.gov.ng/ndp-act-2023/), [NDPC FAQs](https://ndpc.gov.ng/faqs/), [GAID 2025 reference](https://ndpc.gov.ng/wp-content/uploads/2025/03/NDP-ACT-GAID-2025-MARCH-20TH.pdf), [government-hosted Act copy](https://cert.gov.ng/ngcert/resources/Nigeria_Data_Protection_Act_2023.pdf). Search indexing confirms Act/GAID references, but direct full-text retrieval returned HTTP 403 in this environment. Do not treat this as a completed statutory interpretation; obtain current official texts before approval. Do not rely on an earlier GAID draft as final guidance.

## Privacy notice draft

ReachAid provides information about services and does not itself deliver medical treatment or emergency response. Guests can search without an account. We collect the minimum account name/email, password hash, session credentials, optional saved listings, organization membership, submitted corrections and organizational evidence references needed to operate the directory. We do not ask for patient histories, national IDs or clinical records. Precise search coordinates are optional. Individual search histories are not stored by the application.

Session cookies are HttpOnly and SameSite; live cookies require HTTPS. Optional public-listing offline caching is disabled by default and excludes account, evidence and search-history responses. Public records may be stale; cached pages show sync information. Third-party map tiles are requested only after choosing the map. Hosting, email, DNS and backup suppliers may process necessary technical/account information; the owner must name the actual suppliers, regions and legal controller/contact in the final published notice.

Account holders can export their account and request deletion in account privacy settings. Ownership must be transferred before deleting a provider owner. Password confirmation is required. Account contact details and session/token/saved records are deleted; minimal pseudonymous moderation/audit history can remain for accountability subject to an approved lawful basis and retention schedule. Evidence can still contain personal information in free text: operators must minimize it, redact unnecessary material through an approved process and respond to rights requests. Do not promise that deleting an account erases all legal audit history or already distributed public organizational records.

## Retention draft

| Data | Technical behavior / proposed policy |
| --- | --- |
| Sessions | 12-hour absolute expiry; logout/all-device logout/reset invalidate sessions; hourly cleanup |
| Email/reset tokens | One-hour single-use links; older tokens superseded; expired records cleaned hourly |
| MFA setup | Enrollment expires after 10 minutes; secrets encrypted; recovery codes hashed and single-use |
| Delivery payloads | Cleared after provider acceptance; expired queued payloads scrubbed by worker; terminal jobs removed after seven days |
| Rate-limit keys | Keyed digests rather than raw client addresses; bounded expiry and hourly cleanup |
| Invitations | Seven-day acceptance expiry; retain minimal decision history pending approved schedule |
| Organizational evidence / correction records | Proposed 12 months after final resolution, then minimize or pseudonymize; requires owner/legal approval and implementation of the approved disposal process |
| Audit events | Append-only; proposed 24-month restricted retention with legal holds, approved export/archival process and restricted identifiers |
| Encrypted backups | Proposed seven daily and four weekly snapshots; expiry through explicit restic retention job; deletion requests reflected as snapshots expire |

The long-term evidence/audit policies above are proposals, not implemented automatic deletion or approval. Backups are not a substitute for rights-request handling. Never mutate append-only history ad hoc to make it disappear.

## Legal review checklist

Confirm controller identity/contact, lawful bases for each purpose, fair transparent notice, data minimization, purpose limits, access/correction/deletion/objection rights, response procedures, processor contracts, international transfers and safeguards, security controls, breach assessment/notification duties, children/vulnerable-user issues, DPIA requirements and any applicable NDPC registration obligations under current Act/GAID. Confirm statutory deadlines with counsel; record actual incident discovery times immediately. Establish a private rights-request channel before admitting real personal data.

Final policies must identify the real controller and suppliers. Those facts are external owner actions, not invented fields in the app.

## Terms of use and provider terms drafts

Use ReachAid to discover public service information, verify it with the listed provider and submit factual corrections. ReachAid does not itself deliver medical treatment or emergency response, and a listing or verification decision does not guarantee clinical quality, eligibility, fees, opening hours or current availability. Do not delay appropriate urgent assistance while waiting for a directory response. The owner must approve locally suitable emergency wording; no unverified emergency telephone number is supplied.

Users must not impersonate providers, submit false listings, expose protected locations or patient data, harass reviewers, or exploit another person's account. Authorized moderation can restrict unsafe or disputed information and preserve a minimal audit record, with a documented independent review/appeal route. Availability and information can change; make corrections through the controlled workflow.

Providers must have organizational authority, submit accurate public information, grant only rights they actually hold to publish it, maintain current contact/service/hours/accessibility/fee details, protect account credentials and obtain staff consent before inviting them. ReachAid can request additional evidence or withhold/suspend publication. Ownership approval does not constitute service verification. Fees, licensing language, liability limits, dispute jurisdiction, termination, legal controller and contact details require qualified review and owner approval before publication. No agreement with a real provider is presumed by these drafts.
