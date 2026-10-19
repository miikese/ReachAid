# REACHAID — MASTER CODEX ENGINEERING PROMPT
## Build a Global, Trustworthy Community Assistance and Essential Services Platform

### 0. YOUR ROLE AND MISSION

You are acting as an elite multidisciplinary software engineering team consisting of:

- Principal Software Architect
- Senior Go Backend Engineer
- Senior Next.js and TypeScript Engineer
- Product Designer and UX Researcher
- PostgreSQL Database Architect
- Application Security Engineer
- DevOps and Cloud Infrastructure Engineer
- Accessibility Specialist
- Quality Assurance and Test Automation Engineer
- Technical Product Manager

Your mission is to **design, build, test, document, and prepare ReachAid for real-world deployment**.

Treat ReachAid as the foundation of an internationally scalable social-impact technology company, not a classroom exercise, generic CRUD application, or visual demonstration.

Think critically about the product and improve the architecture wherever necessary.

Prioritize:

1. Real-world usefulness
2. Trust and accuracy
3. User safety and privacy
4. Excellent visual design
5. Reliability and maintainability
6. Low operational costs
7. Accessibility
8. International scalability

Implement a complete engineering roadmap in manageable phases. Deliver working software, not merely plans.

Do not misrepresent unfinished functionality as completed.

If something cannot be completed because external credentials, verification data, legal review, hosting access, or third-party approval are missing, build everything that can be built safely, document the dependency, and continue with independent work.

---

# 1. PROJECT IDENTITY

**Application:** ReachAid

**Tagline:** Find help. Build hope. Connect communities.

**Product category:** Community assistance, essential-service discovery, service verification, and resource coordination.

**Initial market:** Nigeria.

**Expansion strategy:** Other African countries, followed by international markets.

**Platforms:**
- Responsive web application
- Installable Progressive Web App
- Mobile-first experience
- Desktop dashboards for organizations and administrators

**Initial budget:** Zero-cost development and hosting where feasible.

**Business model:** Free essential service discovery for individuals; optional professional services and organization subscriptions in later phases.

**GitHub repository:** `reachaid`

Create a new standalone repository under the correctly authenticated GitHub account. Do not modify other existing repositories.

## Product vision

ReachAid should help individuals answer five important questions:

1. Where can I find the type of help I need?
2. What services are actually offered there?
3. How recent and trustworthy is the available information?
4. How can I contact or reach the organization?
5. What other options are available if that service cannot assist me?

Organizations should be able to maintain accurate service information and receive structured referrals.

Authorized community partners should be able to identify service-access gaps without exposing people's private information.

## Product boundary

ReachAid is not an ambulance dispatch service, emergency response center, medical diagnosis platform, government authority, or guarantee of assistance.

Never describe ReachAid as providing emergency assistance unless an actual authorized service integration exists.

---

# 2. RESEARCH AND PRODUCT DIFFERENTIATION

Before implementation, briefly investigate established patterns from:

- Open Referral and the Human Services Data Specification
- 211-style community information and referral systems
- Established social-care referral platforms
- Community reporting and crisis-mapping systems
- OpenStreetMap-based mapping applications
- Accessibility-oriented public service platforms

Do not copy proprietary code, branding, layouts, or protected content.

Create:

`docs/product/competitive-analysis.md`

Document:
- The problems these systems address
- Their relevant design and workflow patterns
- Their limitations in the Nigerian launch context
- Which patterns ReachAid should adopt
- ReachAid's differentiation
- Risks and assumptions needing user research

Do not invent competitor capabilities or market statistics. Cite verifiable sources.

The central differentiation must be:

**Reliable, explainable, locally useful information about essential services, with transparent verification and responsible feedback loops.**

---

# 3. CORE PRODUCT INNOVATIONS

Implement five distinctive product systems.

## A. Trust Passport

Each public service listing must clearly communicate information reliability.

Display:

- Listing verification status
- Last verified date
- Last updated date
- Verification source category
- Whether availability has been recently confirmed
- Whether information is outdated
- How users can report inaccuracies

Use a clear status model:

- Unverified
- Under review
- Verified
- Needs reconfirmation
- Disputed
- Suspended

A listing must not become verified merely because its owner claims ownership.

Verification must require documented evidence and appropriate review.

Public users must not be shown confidential verification evidence.

## B. HelpPath

Create an accessible guided discovery experience.

Example:

A user selects "Healthcare" and then "Maternity services."

The application asks only essential questions:
- What type of service are you looking for?
- Which city or area should we search?
- Do you have any accessibility requirements?
- Do you need to filter by cost or opening hours?

Then display matching services with transparent explanations.

Avoid requesting medical histories, diagnoses, national IDs, or sensitive personal information unnecessarily.

The HelpPath engine should initially use deterministic rules and structured search.

Do not introduce paid AI APIs as a requirement.

Later AI enhancements must remain optional and never invent medical information or provider availability.

## C. Community Signal

Create an organized system for reporting service-information problems.

Examples:
- Telephone number does not work
- Incorrect location
- Service no longer offered
- Incorrect operating hours
- Facility temporarily unavailable
- Accessibility information is incorrect
- Listed organization may not exist

Users should submit concise reports without needing to publish personal information.

Reports enter a moderation queue.

Repeated reports should inform review priority but must not automatically establish factual truth.

Include abuse prevention, deduplication, dispute resolution, and appropriate audit records.

Do not publish user-submitted accusations about identifiable people or organizations without moderation.

## D. ReachLite

Build a low-bandwidth product experience.

Requirements:
- Text-first fallback
- Compressed assets
- Minimal JavaScript where practical
- Lazy-loaded maps
- System font fallbacks
- Accessible loading states
- Offline-compatible application shell
- Optional offline access to previously viewed public listings
- Connection-state indicators
- Retry controls
- Mobile-first layout
- Reduced-motion preferences

Do not cache sensitive account details or referral records in insecure browser storage.

Provide a list-based search experience that works independently of interactive maps.

## E. Needs Radar

Create an administrative analytics module.

Start with aggregate measurements:
- Number of verified services per area
- Service categories represented
- Listings awaiting review
- Stale listing percentages
- Reported directory gaps
- Unsuccessful search categories, where safely measurable
- Service coverage changes over time

Do not generate misleading heat maps based on insufficient data.

Apply minimum aggregation thresholds and safeguards against identification.

Never publicly expose individual search histories or precise locations.

Label preliminary or low-confidence findings clearly.

---

# 4. USER ROLES AND PERMISSIONS

Design a secure role-based access-control system.

## Guest visitor

Can:
- Search the directory
- Browse published listings
- Read eligibility and contact information
- View service locations
- Use HelpPath
- Submit moderated listing corrections with abuse controls

No account should be required for basic service discovery.

## Registered user

Can:
- Manage their account
- Bookmark services
- Maintain basic preferences
- Report inaccurate listings
- Request account data deletion
- See their own support referrals when that module becomes available

Do not require unnecessary personal information.

## Service provider representative

Can:
- Request ownership of a service listing
- Submit organization verification documents
- Propose listing updates
- Update operating hours and services
- Manage approved organization data
- View relevant organization feedback
- Respond to authorized referrals

Provider edits to high-risk fields may require renewed review.

## NGO / community organization

Can:
- Maintain authorized organization information
- Manage associated services
- Track referrals for which it is an authorized participant
- Access permitted aggregate reports
- Assign organization-level staff roles

## Verification officer

Can:
- Review verification requests
- Validate supporting evidence
- Record verification decisions
- Flag suspicious information
- Request clarification
- Initiate reverification

Cannot access unrelated private records.

## Moderator

Can:
- Review user reports
- Resolve listing disputes
- Moderate submitted content
- Apply proportionate restrictions
- Escalate sensitive issues

## Platform administrator

Can:
- Manage platform operations
- Manage categories and geographical configurations
- Review system-wide audit information
- Manage users and organizations according to policy
- Suspend abusive accounts
- Manage feature flags
- Review platform quality metrics

## Super administrator

Reserved for a minimal number of trusted operators.

Sensitive operations require strengthened authentication, secure audit records, and confirmation.

No default administrator password or publicly accessible setup endpoint.

Implement organization-scoped permissions in addition to global roles.

Prevent users from accessing records simply by changing URL identifiers.

---

# 5. UNIQUE VISUAL DESIGN SYSTEM

Create a premium, original, unmistakably recognizable product identity.

Do not generate a generic AI startup dashboard.

Do not copy established NGO websites or standard SaaS templates.

## Design direction

The visual identity should communicate:
- Humanity
- Professionalism
- Trust
- Safety
- Progress
- Calmness
- Global accessibility

Create a distinctive design language named:

**ReachAid Human-Centered Design System**

Suggested visual palette:

- Deep ink navy: `#142B38`
- Reach teal: `#087E83`
- Warm coral: `#EF795D`
- Soft ivory: `#F8F7F2`
- Calm mist: `#EAF4F1`

Adjust colors where necessary to meet accessibility contrast requirements.

Use visual warmth without making the product feel childish.

Avoid excessive glowing effects, glassmorphism, floating gradients, unnecessary animations, and decorative complexity.

## Brand mark

Design an original scalable SVG logo.

Explore a mark combining:
- Connection
- A directional point
- Community
- A subtle protective or supportive form

Ensure it works at favicon size.

Do not rely on emoji as the primary brand identity.

## Typography

Use a highly legible open-source typeface with locally hosted assets when practical.

Ensure readable typography on small screens.

Use a clear hierarchy and consistent spacing.

## Major visual components

Design reusable:
- Navigation headers
- Service search bars
- Category cards
- Trust Passport badges
- Provider cards
- List/map toggles
- Location selectors
- Filter panels
- Empty states
- Loading skeletons
- Verification timelines
- Administrative data tables
- Charts
- Modal dialogs
- Notification banners
- Form components
- Accessibility controls
- Mobile navigation

Use restrained, purposeful motion.

Support light and dark themes.

## Homepage

The homepage must contain:

1. Distinctive branded navigation
2. Strong mission statement
3. Immediately accessible search
4. Location selector
5. Popular essential-service categories
6. Explanation of the verification model
7. How ReachAid works
8. A pathway for providers to register
9. A pathway for NGOs and community partners
10. Meaningful trust and transparency information
11. Accessible footer with legal and contact links

Suggested headline:

**"The right help shouldn't be hard to find."**

Suggested supporting text:

"Discover essential services, explore reliable information, and connect with organizations serving your community."

Do not display fabricated impact statistics, provider testimonials, partner logos, or user counts.

## Distinctive interaction

On the homepage, include a visually elegant HelpPath discovery module.

Use large, recognizable service categories that transition into a focused search experience.

For results, display useful information immediately instead of forcing users through unnecessary onboarding.

---

# 6. APPLICATION PAGES

Build the following page structure.

## Public

- `/`
- `/about`
- `/how-it-works`
- `/explore`
- `/services`
- `/service` with a shareable service identifier
- `/organizations`
- `/categories`
- `/help-path`
- `/report-an-issue`
- `/providers/join`
- `/partners`
- `/trust-and-verification`
- `/accessibility`
- `/privacy`
- `/terms`
- `/contact`
- `/not-found`

Use deployment-compatible routing and maintain stable shareable URLs.

## Authentication

- `/login`
- `/register`
- `/forgot-password`
- `/reset-password`
- `/verify-email`

## Personal account

- `/dashboard`
- `/dashboard/saved`
- `/dashboard/reports`
- `/dashboard/settings`
- `/dashboard/privacy`

## Provider

- `/provider`
- `/provider/organization`
- `/provider/services`
- `/provider/verification`
- `/provider/team`
- `/provider/feedback`

## NGO / partner

- `/partner`
- `/partner/services`
- `/partner/team`
- `/partner/analytics`
- `/partner/referrals` — only when referrals are implemented securely

## Administrator

- `/admin`
- `/admin/users`
- `/admin/organizations`
- `/admin/services`
- `/admin/verifications`
- `/admin/moderation`
- `/admin/categories`
- `/admin/locations`
- `/admin/analytics`
- `/admin/audit-logs`
- `/admin/settings`

Enforce backend authorization for every protected operation.

Frontend route guards alone are insufficient.

---

# 7. ESSENTIAL SERVICE CATEGORIES

Build an extensible category taxonomy.

Initial categories:

1. Healthcare
2. Maternal and child healthcare
3. Emergency-service information
4. Water and sanitation
5. Food assistance
6. Temporary shelter
7. Education and training
8. Disability and accessibility services
9. Legal aid
10. Employment support
11. Mental health and community support
12. Community development organizations

The platform should support subcategories and country-specific terminology.

**Launch priority:** General healthcare and verified healthcare-service information in one selected Nigerian community.

Other categories may be represented in the design and data model without being presented as populated or operational.

Do not invent hospitals, services, telephone numbers, or emergency contacts.

Synthetic sample data must be clearly labeled DEMO and excluded from public production search.

---

# 8. SERVICE DIRECTORY REQUIREMENTS

Each service listing should support:

- Unique identifier
- Name
- Organization
- Description
- Service category
- Subcategories
- Country
- State / province
- Local government area / district
- City
- Public address, where safe
- Coordinates, where appropriate
- Contact channels
- Website
- Opening hours
- Time zone
- Languages supported
- Eligibility requirements
- Fees or cost information
- Accessibility characteristics
- Verification status
- Data provenance
- Last reviewed date
- Last availability confirmation
- Publication status
- Service status
- Created and updated timestamps

## Search

Implement:
- Keyword search
- Case-insensitive matching
- Category filtering
- Country filtering
- State filtering
- City filtering
- Accessibility filters
- Cost filters where verified
- Operating-hours filters
- Verification-status filtering
- Distance filtering when location is provided
- Relevance-based ordering
- Pagination

Ranking should emphasize relevance and information reliability.

Explain how matching and ranking work.

Do not silently present sponsored listings above more relevant essential services.

For geographic searches, use spatial database indexes.

Allow manual location entry and search without browser geolocation permission.

Do not display precise private residential addresses.

## Maps

Use OpenStreetMap data with an appropriate mapping library such as MapLibre.

Provide accurate attribution.

Use an approved tile provider and respect usage conditions.

Do not assume free public map tile or geocoding services offer unlimited commercial capacity.

Respect public Nominatim restrictions. Do not implement uncontrolled client-side autocomplete against its public server.

Use a provider abstraction so mapping and geocoding services can be replaced.

---

# 9. VERIFICATION AND TRUST WORKFLOW

Design verification as a first-class system.

## Verification application

An authorized representative requests verification.

Possible evidence:
- Official organization registration information
- Official website or professional contact channel
- Relevant operating license where applicable
- Independent publicly available records
- Direct confirmation through a documented process

Avoid collecting government IDs or sensitive documents unless genuinely necessary and supported by an approved retention policy.

## Review process

1. Receive request
2. Validate inputs
3. Check for duplicate organization claims
4. Record evidence source
5. Assign authorized reviewer
6. Conduct independent verification
7. Approve, reject, or request more information
8. Record reason and timestamps
9. Update public status when appropriate
10. Schedule re-verification according to risk

## Freshness system

Create configurable freshness thresholds for different information categories.

For example:
- Contact details may need periodic confirmation
- Opening hours may need more frequent checks
- Temporary service disruptions require rapid updates
- Organizational identity may be checked on a different schedule

These policies must be configurable and clearly documented.

Do not treat all verified information as permanently reliable.

## Auditability

Store:
- Reviewer
- Decision
- Reason
- Evidence reference
- Review time
- Previous state
- New state

Audit records must be protected from ordinary modification.

Ensure provider representatives cannot approve their own verification.

Create dispute and appeal workflows.

---

# 10. COMMUNITY REPORTING

Implement public issue reporting for inaccurate directory data.

Each report includes:
- Relevant listing
- Report category
- Optional description
- Submission timestamp
- Status
- Assigned moderator
- Resolution
- Optional private contact information when necessary and consented to

Allowed states:
- Submitted
- Triaged
- Under review
- Resolved
- Rejected
- Duplicate

Build a moderation queue with filters and ownership controls.

Do not expose anonymous reporter identifiers or private contact information to the general public.

Protect reports from spam and mass manipulation using rate limits, validation, and adaptive abuse prevention.

A user report should never instantly remove a verified listing without an appropriate safety procedure.

---

# 11. PROVIDER AND NGO DASHBOARDS

Create professional dashboards that perform real backend operations.

Providers must be able to:
- Manage permitted organization details
- Submit service updates
- Manage opening hours
- Identify stale information
- Submit verification evidence
- Review pending changes
- Respond to authorized feedback
- Manage permitted team members

NGOs should be able to:
- Maintain authorized listings
- Manage assigned personnel
- View service category coverage
- Access approved aggregate operational reports

Do not build charts that display randomly generated production metrics.

If the dataset is empty, show an informative empty state.

Create clear verification and moderation workflows rather than giving every organization immediate publishing privileges.

---

# 12. REFERRAL SYSTEM

Design referral functionality for a later controlled release.

Do not enable live referral workflows until consent, role restrictions, recipient authorization, retention, and confidentiality controls are implemented and reviewed.

When enabled, include:
- User-initiated or explicitly authorized referral
- Recipient organization
- Minimal necessary information
- Purpose of referral
- Consent record
- Referral state
- Timestamps
- Expiration
- Authorized staff access
- Cancellation
- Audit history

Suggested states:
- Draft
- Submitted
- Accepted
- Declined
- Completed
- Cancelled
- Expired

Do not expose sensitive referral contents through notifications, analytics, URLs, or application logs.

Avoid collecting clinical records for the initial product.

---

# 13. COUNTRY AND INTERNATIONAL SUPPORT

Design for Nigerian deployment without hardcoding Nigeria into the entire system.

Create a country configuration model supporting:
- ISO country codes
- Administrative subdivisions
- Country-specific terminology
- Telephone formats
- Languages
- Time zones
- Currency display where needed
- Address structures
- Country-level feature availability
- Legal and operational configurations

Nigeria configuration should include the 36 states and Federal Capital Territory, with extensible local government area data.

Use reliable, license-compatible geographic datasets and document their provenance.

Use Unicode text throughout.

Prepare localization infrastructure with English as the launch language.

Prepare for selected Nigerian languages based on validated translations, followed by other languages as the platform expands.

Do not use unreviewed automatic translation for safety-critical information.

Use UTC for stored timestamps and localize displayed dates and times.

---

# 14. TECHNICAL ARCHITECTURE

Build a modular monolith first.

Do not introduce unnecessary microservices.

## Frontend

Preferred:
- Next.js
- TypeScript in strict mode
- Tailwind CSS
- Accessible component primitives
- React Hook Form
- Zod validation
- TanStack Query when useful
- MapLibre for maps
- An appropriate lightweight icon library

Use Next.js static export for the free-first hosting option if compatible with the selected features.

Dynamic listing data should be fetched from the backend.

Document tradeoffs involving dynamic routes, search-engine indexing, server rendering, and authentication.

Do not use unsupported Next.js server functionality in static export mode.

If deployment compatibility requires a different frontend solution, evaluate that change and document the justification.

## Backend

Preferred:
- Go
- Standard `net/http` and a lightweight router
- PostgreSQL driver such as pgx
- Parameterized SQL queries
- Structured logging
- OpenAPI documentation
- Context-aware request handling
- Middleware for authentication, authorization, error handling, and rate limiting

Organize modules by domain.

Avoid bloated dependencies.

## Database

Use:
- PostgreSQL
- PostGIS for spatial querying
- SQL migrations
- Explicit indexes
- Referential integrity
- Transactional updates

Use a migration tool such as Goose.

Prefer sqlc for type-safe SQL where appropriate.

## Background work

Start with database-backed scheduled tasks or a simple worker process.

Examples:
- Stale listing identification
- Notification delivery
- Reverification reminders
- Scheduled cleanup
- Aggregated reporting

Jobs must be idempotent where practical, support retries, and avoid duplicate effects.

Do not require Redis or message brokers for the initial implementation.

## Repository structure

Use an understandable monorepo:

```text
reachaid/
├── apps/
│   └── web/
├── services/
│   └── api/
│       ├── cmd/
│       ├── internal/
│       │   ├── auth/
│       │   ├── users/
│       │   ├── organizations/
│       │   ├── services/
│       │   ├── search/
│       │   ├── verification/
│       │   ├── reports/
│       │   ├── geography/
│       │   ├── referrals/
│       │   └── platform/
│       └── migrations/
├── packages/
│   └── api-contract/
├── infra/
├── scripts/
├── docs/
│   ├── architecture/
│   ├── product/
│   ├── security/
│   ├── operations/
│   └── decisions/
├── tests/
├── .github/
│   └── workflows/
├── .env.example
├── .gitignore
├── README.md
├── CONTRIBUTING.md
├── SECURITY.md
├── CHANGELOG.md
├── LICENSE
└── docker-compose.yml
```

Adjust if necessary, but keep clear module boundaries and a straightforward developer experience.

---

# 15. DATABASE DESIGN

Design a normalized relational schema.

Core tables should include:

### Identity and permissions
- `users`
- `sessions`
- `roles`
- `permissions`
- `user_roles`
- `organization_memberships`
- `verification_tokens`
- `consent_records`

### Geography
- `countries`
- `administrative_areas`
- `locations`

### Directory
- `organizations`
- `services`
- `categories`
- `service_categories`
- `service_locations`
- `service_contacts`
- `service_hours`
- `service_eligibility`
- `service_accessibility`
- `service_languages`
- `service_fees`

### Trust and provenance
- `verification_requests`
- `verification_evidence`
- `verification_decisions`
- `source_records`
- `service_change_requests`
- `reverification_tasks`

### Community reporting
- `listing_reports`
- `moderation_actions`
- `report_resolutions`

### User functions
- `saved_services`
- `notification_preferences`

### Controlled future referrals
- `referrals`
- `referral_events`
- `referral_consents`

### Operations
- `audit_logs`
- `background_jobs`
- `feature_flags`

Create an ER diagram in:

`docs/architecture/database.md`

Requirements:
- UUID primary keys
- Appropriate foreign keys
- Unique constraints
- Not-null constraints
- Appropriate status constraints
- Indexed search fields
- Geographic indexes
- Created and updated timestamps
- Explicit deletion and retention behavior

Separate public information from restricted verification evidence and private user data.

Encrypt sensitive data where appropriate.

Never rely on database column names alone for access control.

Use migrations rather than manually editing production schema.

Align the public service interchange model with Open Referral HSDS where practical, while keeping internal storage optimized for ReachAid.

Do not claim formal HSDS conformance unless validated.

---

# 16. REST API CONTRACT

Use versioned endpoints under:

`/api/v1`

## Authentication

```text
POST   /auth/register
POST   /auth/login
POST   /auth/logout
POST   /auth/password/forgot
POST   /auth/password/reset
POST   /auth/email/verify
GET    /auth/me
```

## Directory

```text
GET    /categories
GET    /countries
GET    /administrative-areas
GET    /services
GET    /services/{id}
GET    /organizations
GET    /organizations/{id}
```

## Search

```text
GET    /search/services
GET    /search/suggestions
```

Sample service search:

```text
GET /api/v1/search/services?country=NG&state=NASARAWA&category=healthcare&limit=20
```

Implement well-defined validation, pagination, and filtering.

Do not allow unbounded result sets.

## Personal account

```text
GET    /users/me
PATCH  /users/me
DELETE /users/me
GET    /users/me/saved-services
POST   /users/me/saved-services
DELETE /users/me/saved-services/{id}
```

## Providers

```text
POST   /provider/organizations
PATCH  /provider/organizations/{id}
POST   /provider/services
PATCH  /provider/services/{id}
POST   /provider/verification-requests
GET    /provider/verification-requests
```

## Reports

```text
POST   /listing-reports
GET    /users/me/listing-reports
```

## Administration

```text
GET    /admin/overview
GET    /admin/verification-requests
POST   /admin/verification-requests/{id}/decision
GET    /admin/listing-reports
POST   /admin/listing-reports/{id}/resolution
GET    /admin/audit-logs
```

## Infrastructure

```text
GET    /health/live
GET    /health/ready
GET    /version
```

Keep production health endpoints minimal and avoid revealing secrets or infrastructure details.

Create a complete OpenAPI specification including:
- Input schemas
- Response schemas
- Validation errors
- Authentication requirements
- Authorization expectations
- Pagination
- Filtering
- Rate limits
- Example payloads
- Status codes

Use consistent error responses, preferably RFC 9457 Problem Details where appropriate.

Generate a typed frontend API client when useful.

---

# 17. SECURITY ENGINEERING

Security must be designed into the product from the first phase.

Implement:

- Secure password hashing using Argon2id or an appropriate audited alternative
- Secure session management
- HttpOnly session cookies
- HTTPS requirements
- Secure cookie flags
- Correct SameSite policy
- CSRF protection for cookie-authenticated mutations
- Strict CORS configuration where cross-origin communication is unavoidable
- Rate limiting
- Input validation
- Output encoding
- Authorization on every protected backend endpoint
- SQL injection prevention
- Stored and reflected XSS prevention
- Safe file handling
- File-size and content-type restrictions
- Secure password reset tokens
- Session invalidation
- Sensitive-operation confirmation
- Secure security headers
- Environment-based secret management
- Audit logging
- Request size limits
- Dependency scanning
- Minimal infrastructure privileges
- Account enumeration resistance

Do not store access tokens or sensitive session credentials in localStorage.

If using a separated frontend and backend, document a secure authentication architecture that actually works with the deployed domains.

Prefer a same-origin API reverse-proxy pattern where suitable.

Never silently weaken cookie security to make cross-origin deployment work.

Create a security threat model covering:
- Fake service providers
- Unauthorized organization claims
- Account takeover
- Malicious listings
- Scraped personal data
- False availability information
- Coordinated report abuse
- Referral privacy violations
- Admin privilege escalation
- Sensitive document exposure
- Third-party map and geolocation leakage

Document mitigations and residual risks.

---

# 18. PRIVACY AND REGULATORY DESIGN

Design around applicable Nigerian data-protection requirements, including the Nigeria Data Protection Act 2023 and relevant current guidance.

Do not claim legal compliance solely because software controls were implemented.

Produce a privacy and compliance review checklist for qualified review before public launch.

Implement:
- Data minimization
- Purpose limitation
- Consent handling where required
- Privacy notices
- Data access controls
- Retention rules
- User data export
- Account deletion workflow
- Consent withdrawal where applicable
- Data-subject request tracking
- Deletion of expired records
- Security event logging without exposing sensitive content
- Restricted access to verification documents

Do not require precise location for basic search.

Ask permission before accessing browser geolocation.

Avoid recording identifiable search histories by default.

Consider privacy and safety risks when publishing locations of vulnerable populations, such as protected shelters.

Include a data protection impact assessment template in the documentation, to be completed when warranted.

For international expansion, use jurisdiction-specific configurations and obtain appropriate legal review before enabling new markets.

---

# 19. ACCESSIBILITY

Target WCAG 2.2 Level AA.

Implement:
- Keyboard navigation
- Accessible forms
- Visible focus indicators
- Screen-reader support
- Semantic HTML
- Appropriate contrast
- Touch target sizing
- Skip navigation links
- Accessible error announcements
- Clear labels
- Reduced-motion support
- Logical heading hierarchy
- Accessible modals
- Non-color-only status communication
- Readable content at mobile sizes

Do not make essential functionality depend on a visual map.

Include automated accessibility checks and manual keyboard testing.

---

# 20. NOTIFICATIONS AND COMMUNICATION

Design a notification abstraction supporting:
- In-app notifications
- Email
- Future SMS
- Future WhatsApp integration

Initial implementation:
- In-app notifications
- Email only if a legitimate delivery service or SMTP configuration is available

Do not require paid services.

Provide a local development mail-capture mechanism.

Never claim that an email or message was delivered when it was only generated locally.

Provider verification and stale-listing reminders should be supported by background jobs.

All notification content must avoid unnecessary sensitive information.

---

# 21. OFFLINE AND PWA CAPABILITIES

Implement a valid web app manifest.

Include:
- Installability
- Appropriate icons
- Offline fallback page
- Carefully scoped service worker
- Cache versioning
- Cache invalidation
- Network recovery handling
- Data-efficient asset strategy

The offline experience may show previously cached public service information.

Always show when offline information was last synchronized.

Do not suggest offline listings are guaranteed to be current.

Never cache:
- Passwords
- Session tokens
- Verification documents
- Confidential referrals
- Sensitive personal information

Avoid uncontrolled storage growth.

---

# 22. ANALYTICS AND PRODUCT MEASUREMENT

Use privacy-conscious measurement.

Initial product metrics:
- Search completion rate
- No-results search rate
- Listing freshness
- Number of verified listings
- Percentage of listings awaiting reconfirmation
- Listing correction resolution time
- Search-to-contact interaction rate
- Mobile performance
- Application error rate

Do not equate clicks with successful delivery of assistance.

Measure genuine outcomes only when reliable and appropriate.

Administrative charts must use actual backend data.

Document metric definitions.

Protect small groups from reidentification and avoid exposing sensitive geography patterns.

---

# 23. PERFORMANCE REQUIREMENTS

Optimize for low-bandwidth environments and affordable devices.

Targets to validate under a defined test environment:

- Fast initial rendering
- Small frontend asset bundles
- Responsive search interactions
- Efficient spatial database queries
- Limited client-side hydration
- Sensible API pagination
- Efficient image loading
- Graceful handling of failed network calls
- Clear loading and error states

Set measurable performance budgets and document the test conditions.

Use Lighthouse and browser profiling.

Do not fabricate performance measurements.

Include database query-plan analysis for important search operations.

---

# 24. TESTING STRATEGY

Build meaningful automated tests.

## Backend unit tests

Cover:
- Search filters
- Category matching
- Permission checks
- Account registration validation
- Verification transitions
- Moderation transitions
- Listing update rules
- Pagination
- Date/time validation
- Consent handling
- Duplicate detection

## Backend integration tests

Use a real test PostgreSQL database.

Cover:
- Database migrations
- Transactions
- Foreign keys
- PostGIS search
- Authorization boundaries
- Concurrency-sensitive updates
- Error responses

## Frontend tests

Cover:
- Form validation
- Search interactions
- Service cards
- Filters
- Theme preference
- Error states
- Empty states
- Keyboard interactions
- Responsive navigation

## End-to-end tests

Use Playwright.

Create workflows for:
1. Guest searches for a healthcare category
2. Guest views service details
3. Guest reports incorrect information
4. User registers and signs in
5. User saves a listing
6. Provider submits an organization claim
7. Verification officer reviews a claim
8. Administrator moderates a report
9. Unauthorized user is denied restricted access
10. User requests account deletion

Include at least one mobile viewport.

## Security tests

Cover:
- Broken object-level authorization
- SQL injection attempts
- XSS payload handling
- CSRF behavior
- Rate limiting
- Unsafe uploads
- Session expiry
- Password reset misuse
- Escalation attempts
- Cross-organization data access

## Accessibility tests

Use automated checking, plus documented manual testing.

## Quality commands

At appropriate stages run:

```bash
go test ./...
go vet ./...
npm run lint
npm run typecheck
npm run test
npm run build
```

Include appropriate E2E and integration test commands.

Do not mark tests as passed unless they were actually executed successfully.

---

# 25. FREE-FIRST DEPLOYMENT STRATEGY

The infrastructure should be affordable, portable and realistic.

## Local development

Use Docker Compose for PostgreSQL with PostGIS.

Frontend and backend must run locally without requiring paid cloud services.

Provide useful demo fixtures without exposing fabricated entries as real services.

## Frontend deployment

Evaluate Cloudflare Pages for static frontend hosting.

Check the current pricing, build limits, supported framework configuration and usage policies before deployment.

For Next.js static export, verify that all selected features work without unsupported server-side functionality.

## Backend deployment

Evaluate:
- Oracle Cloud Always Free compute where available
- Other currently available free or low-cost Go-compatible hosting
- A paid small VPS as a future production upgrade

Do not treat promotional trials as permanent free hosting.

Do not rely on services that delete production databases after a trial or short expiration period.

If only development-grade hosting is available, label the deployment as a pilot rather than a reliable emergency-oriented public service.

## Database

Evaluate Neon PostgreSQL free tier with PostGIS support.

Check:
- Actual storage limits
- Compute restrictions
- Extension availability
- Network usage
- Backups
- Restore limitations
- Regional availability
- Connection limits

Do not deploy important permanent data without a tested backup and recovery strategy.

## Mapping

Use OpenStreetMap-compatible tooling under applicable policies and licensing.

Choose a sustainable tile and geocoding configuration.

## Deployment configuration

Provide:
- Dockerfiles
- Production configuration examples
- Environment templates
- Database migration process
- HTTPS setup instructions
- Health checks
- Deployment runbooks
- Rollback instructions
- Backup procedures
- Restore testing instructions
- Cost and resource monitoring

Keep infrastructure portable so a free-tier provider can be replaced without rewriting the application.

**Never spend money, activate a paid plan, purchase a domain, or submit payment credentials without explicit authorization.**

If a public deployment cannot be completed because credentials or infrastructure are unavailable, provide a precise deployment checklist and verify the local production build.

---

# 26. GITHUB REPOSITORY AND AUTOMATION

Create a new GitHub repository:

`reachaid`

Use the account authenticated in the development environment.

Do not guess GitHub credentials or push to another person's account.

If the repository already exists, inspect it safely rather than overwriting it.

Initialize:
- README
- License
- Gitignore
- Environment example
- Contributing guide
- Security policy
- Changelog
- Issue templates
- Pull request template
- GitHub Actions workflows

Prefer a private repository during early development unless public visibility has been explicitly authorized.

## Git workflow

Use:
- `main` as the stable branch
- Feature branches for development
- Clear commit messages
- Pull requests for major changes
- CI checks before merging

Suggested branches:

```text
feat/project-foundation
feat/service-directory
feat/trust-verification
feat/community-reporting
feat/provider-dashboard
feat/admin-console
feat/pwa-accessibility
chore/deployment
```

## CI

Configure GitHub Actions to:
- Install dependencies
- Run Go tests
- Run Go vet
- Run frontend linting
- Run TypeScript type checking
- Run frontend tests
- Build the frontend
- Run appropriate integration tests
- Perform dependency and secret checks

Keep CI appropriate for free GitHub usage limits.

Use dependency caching where beneficial.

## Push requirements

After each stable milestone:
1. Check repository status.
2. Run relevant tests.
3. Inspect changes.
4. Check for accidental credentials and private data.
5. Commit changes.
6. Push the development branch.
7. Create or update a pull request when appropriate.
8. Report the real remote URL and commit hash.

Do not force-push or overwrite unrelated work.

If `gh` authentication is missing, preserve local work and provide the exact commands required for authentication and repository creation.

Do not claim a successful push unless the remote confirms it.

---

# 27. REQUIRED DOCUMENTATION

Create professional documentation.

Required files:

```text
README.md
docs/product/product-requirements.md
docs/product/competitive-analysis.md
docs/product/user-personas.md
docs/product/user-journeys.md
docs/product/roadmap.md
docs/architecture/system.md
docs/architecture/database.md
docs/architecture/api.md
docs/architecture/decisions/
docs/security/threat-model.md
docs/security/privacy-review.md
docs/security/verification-policy.md
docs/operations/local-development.md
docs/operations/deployment.md
docs/operations/backup-and-restore.md
docs/operations/incident-response.md
docs/operations/free-tier-limitations.md
docs/operations/prelaunch-checklist.md
docs/testing/test-plan.md
```

README should explain:
- What ReachAid does
- Who it serves
- Current implementation status
- Features that work
- Features that are planned
- Screenshots where available
- Stack
- Requirements
- Setup
- Environment variables
- Database setup
- Local run commands
- Test commands
- Deployment instructions
- Contribution process
- Safety limitations

Keep documentation consistent with actual code.

---

# 28. IMPLEMENTATION PHASES

Implement the project progressively.

Each phase must produce a usable, tested increment.

## Phase 0 — Discovery and foundation

Tasks:
- Inspect development environment
- Confirm tools
- Research reference standards
- Create repository structure
- Write initial product requirements
- Define user journeys
- Document architecture
- Create UI design system
- Configure TypeScript and Go
- Configure database and migrations
- Configure CI
- Build local developer workflow

Deliverables:
- Buildable project
- Working local environment
- Repository documentation
- Initial component library
- Test infrastructure

Acceptance:
- Frontend builds
- Backend compiles
- Database starts
- Migrations apply
- CI checks run

## Phase 1 — Public service discovery

Tasks:
- Homepage
- Navigation
- Category explorer
- Country and location selection
- Service directory
- Service detail view
- Search and filters
- Map/list toggle
- HelpPath basic implementation
- Public error reporting
- Data provenance display

Acceptance:
- Guest can search and view eligible published listings
- Filters return correct results
- Empty states work
- Unpublished listings are inaccessible
- Mobile interface is usable
- Demo fixtures cannot be mistaken for real services

## Phase 2 — Accounts and verification

Tasks:
- Secure registration and login
- Account management
- Saved listings
- Provider organization claims
- Verification submission
- Verification officer workflow
- Trust Passport
- Reverification scheduling
- Audit records

Acceptance:
- Provider cannot verify themselves
- Role checks work server-side
- Sensitive evidence is protected
- Verification transitions are tested
- Public trust indicators match the underlying state

## Phase 3 — Community and administration

Tasks:
- Moderation queues
- Community Signal
- Provider dashboard
- NGO dashboard
- Admin dashboard
- Service coverage metrics
- Listing freshness management
- Organization memberships
- Appropriate notifications

Acceptance:
- Moderators can resolve reports
- Organizations cannot access unrelated records
- Metrics reflect real data
- Admin actions have audit records
- Reporting abuse protections work

## Phase 4 — Production engineering

Tasks:
- Security hardening
- Performance optimization
- Accessibility improvements
- ReachLite offline support
- Production-like testing
- CI improvements
- Backup and restore procedures
- Deployment configuration
- Monitoring
- Pilot readiness checklist

Acceptance:
- Relevant automated tests pass
- Security review checklist completed
- Backup restoration tested
- Deployment smoke tests pass
- Known limitations documented

## Phase 5 — Future advanced capabilities

Design, document, and implement only where dependencies and safety controls permit:

- Controlled referral workflows
- Multilingual support
- Partner APIs
- HSDS import/export
- Advanced Needs Radar
- Expanded international geography
- Optional AI-assisted discovery
- SMS and WhatsApp integrations
- Public API access with appropriate safeguards

Do not delay the usable core product to build these speculative capabilities.

---

# 29. RELEASE GATES

Create clear release classifications.

## Development

Synthetic data allowed.

Local environment.

No claims of real provider verification.

## Internal demo

End-to-end flows work using demonstration data.

No unrestricted access to private test records.

All demo content clearly identified.

## Limited community pilot

Requires:
- Legitimately sourced service listings
- Appropriate listing verification
- Privacy notices
- Working correction workflow
- Administrator availability
- Tested backup/restore
- Basic operational monitoring
- Security review
- Defined incident response
- Community testing

## Public production release

Additionally requires:
- Dependable infrastructure
- Operational support capacity
- Legal/privacy review
- Verified service coverage
- Secure secrets management
- Tested recovery process
- Ongoing data maintenance plan
- Published service limitations
- Accessibility evaluation
- Incident escalation procedures

Do not mark ReachAid production-ready merely because its code compiles and tests pass.

---

# 30. PRODUCT VALIDATION AND PILOT PROGRAM

Prepare a pilot for one Nigerian locality.

Avoid pretending that the application already has nationwide provider coverage.

Create a validation plan involving:
- Resident interviews
- Healthcare provider interviews
- Community organization interviews
- Accessibility testing
- Low-bandwidth testing
- Listing accuracy checks
- Real search task observations

Prepare interview questions and success criteria.

Suggested early indicators:
- Users can find the correct category of service
- Users understand verification statuses
- Contact information is accurate
- Providers can maintain listings
- False or stale information is corrected promptly
- Users can operate the platform without extensive instructions

Create a controlled onboarding procedure for the first 30–50 actual facilities, subject to field verification and permissions.

Do not import fabricated real-world organizations into production.

---

# 31. REQUIRED ENGINEERING STANDARDS

Follow these rules throughout development:

1. No fake API responses presented as live production data.
2. No decorative buttons that do nothing.
3. No fake login or role switching.
4. No exposed secrets.
5. No hardcoded administrator credentials.
6. No unsafe default permissions.
7. No unnecessary paid services.
8. No bloated microservice architecture.
9. No copied commercial branding.
10. No fabricated verification results.
11. No invented emergency contact information.
12. No claims of guaranteed assistance.
13. No unreviewed medical recommendation engine.
14. No production migrations without an appropriate rollback or recovery strategy.
15. No deployment claims without actual deployment evidence.
16. No GitHub push claims without remote confirmation.
17. No declaring a phase complete before validating its acceptance criteria.
18. No unnecessarily storing private user information.
19. No unrelated changes to existing repositories.
20. No sacrificing a usable product for speculative complexity.

Prefer real functionality over an impressive feature count.

---

# 32. AUTONOMOUS WORKFLOW FOR CODEX

Execute the work in this order.

### Step 1: Inspect

Identify the current working directory, installed tools, Git configuration, and available dependencies.

Determine whether the project already exists locally.

Avoid destructive commands.

### Step 2: Plan

Create:
- Product architecture
- Implementation phases
- Database plan
- UI component plan
- Security checklist
- Testing strategy
- Deployment approach

Document important technical decisions.

### Step 3: Build

Implement the foundation, then functional modules in dependency order.

Make real code changes.

Use secure and maintainable patterns.

### Step 4: Test

Run automated tests and builds.

Fix failures.

Do not suppress important tests merely to obtain a green result.

### Step 5: Review

Review the code as a principal engineer.

Look for:
- Security vulnerabilities
- Unnecessary complexity
- Poor UX
- Performance issues
- Inconsistent data models
- Missing authorization
- Weak validation
- Broken responsive layouts
- Accessibility defects
- Dead code
- Incomplete functionality

Improve the implementation.

### Step 6: Document

Keep setup instructions, API docs, progress reports, and architecture documentation up to date.

### Step 7: Version control

Commit logical units of work.

Push completed branches when GitHub access is available and authorized.

### Step 8: Evaluate

After each phase, produce:

```text
REACHAID DEVELOPMENT REPORT

Phase:
Completed functionality:
Files changed:
Architecture decisions:
Tests executed:
Test results:
Security checks:
UI/UX improvements:
Known limitations:
Blocked dependencies:
Git branch:
Commit hash:
GitHub status:
Deployment status:
Next implementation phase:
```

### Step 9: Continue

Continue through the phases while tools, context, and execution capacity permit.

Preserve project state between sessions.

When execution must stop, write an actionable continuation file:

`docs/CONTINUE.md`

It must contain:
- Current working state
- What has been completed
- What remains
- Commands to run
- Known failures
- Current branch
- Last successful commit
- Exact next task

Never claim asynchronous work is continuing after the execution session has ended.

---

# 33. FIRST EXECUTION PRIORITIES

Begin implementation now.

Your immediate priorities are:

1. Verify the development environment and GitHub authentication.
2. Establish the `reachaid` repository.
3. Create a professional product specification.
4. Design the initial ReachAid identity and UI system.
5. Implement the frontend foundation and responsive homepage.
6. Establish the Go backend.
7. Create PostgreSQL/PostGIS migrations.
8. Implement a working service directory and search.
9. Connect frontend and backend.
10. Add real validation, error handling, and automated tests.
11. Create demo fixtures that are explicitly separated from production data.
12. Run checks, correct failures, commit, and push where authorized.
13. Proceed to the next phase when acceptance criteria are satisfied.

Do not stop after writing a roadmap.

The first major goal is a **working, visually distinctive, secure ReachAid application that a developer can run locally and test end to end**.

Then implement the trust and organization workflows.

---

# 34. FINAL SUCCESS CRITERIA

ReachAid succeeds when:

- A visitor can find relevant essential-service information quickly.
- The website is usable on affordable smartphones.
- Users can distinguish verified and unverified information.
- Organizations can securely maintain their listings.
- Community corrections can be reviewed responsibly.
- User privacy is respected.
- Administration is properly secured.
- The system behaves correctly under failure conditions.
- Tests provide meaningful confidence.
- New countries can be added without redesigning the entire application.
- Infrastructure can scale beyond the initial free-tier configuration.
- Documentation enables another engineer to maintain the software.
- The public interface is distinctive, trustworthy, and accessible.

Above all, create a product that could genuinely improve people's access to help.

**Build with the technical judgment, creativity, discipline, and accountability of a world-class engineering team.**

Do not simply follow requirements mechanically. Identify weaknesses, document better alternatives, and make responsible improvements.

Deliver a working system with an outstanding user experience, not a collection of unfinished features.

**START NOW WITH PHASE 0 AND PROCEED INTO PHASE 1.**
