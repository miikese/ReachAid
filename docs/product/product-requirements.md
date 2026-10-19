# Product requirements and release boundaries

**Outcome:** a visitor can find relevant essential-service information, understand its source and freshness, and identify a safe next step without mandatory registration or precise geolocation.

Initial locality: Otukpo, Benue. Initial category: general healthcare, with a maternal/child subcategory. Twelve extensible categories are configured. NG is the enabled submission country; the geography schema supports further ISO country configurations. The 36 states and FCT are reference labels, not a complete LGA dataset or a claim of coverage.

Trust Passport separates identity review, freshness, publication, service status and availability. Organization ownership does not verify a service. HelpPath is deterministic and requests no diagnosis, clinical history or identity documents. Community Signal accepts private factual corrections; counts do not determine truth. ReachLite provides list-first discovery and opt-in public detail caching. Needs Radar reports actual directory aggregates; groups below five records are suppressed and findings remain preliminary.

Acceptance evidence lives in the Go tests and Playwright suite. A working local demo must never be promoted to a pilot merely because checks pass. Public launch additionally requires sourced and field-confirmed records, qualified privacy/legal review, independent verification staffing, reliable mail, secured operator access, monitoring and tested off-machine recovery.

The supplied full engineering brief is retained in `original-brief.md`. It specifies the long-term product; this requirements summary does not claim all phases have shipped.
