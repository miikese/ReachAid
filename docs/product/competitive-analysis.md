# Reference patterns and differentiation

Research reviewed 18 October 2026. These are design references, not market-share claims or endorsements.

| Reference | Problem and useful pattern | ReachAid decision / Nigerian launch limitation |
| --- | --- | --- |
| [Open Referral HSDS](https://docs.openreferral.org/en/v3.3.1/hsds/overview.html) | Represents services, organizations, locations and their relationships for interchange. | Separate these concepts and retain provenance. Internal storage is not yet validated for formal HSDS conformance. |
| [United Way 211](https://211.org/about-us) | Local information and referral, including confidential or anonymous contact. | Guest-first discovery and minimal personal data. Do not imply a Nigerian 211 telephone integration or staffed referral line. |
| [Findhelp platform](https://company.findhelp.com/products/platform/) | Structured cross-organization referral workflows and outcome tracking. | Design future controlled referrals; leave them disabled until consent, recipient authorization, retention and operations are reviewed. No proprietary workflow or interface is copied. |
| [HOT ethical data guidance](https://github.com/hotosm/data_protection_project) | Makes data protection part of humanitarian mapping. | Do not publish protected shelter or private residential locations. Coverage maps cannot be treated as complete representations of need. |
| [OpenStreetMap tile policy](https://operations.osmfoundation.org/policies/tiles/) | Public tile access has attribution, caching and operational requirements. | Lazy-load maps; no tile prefetch/offline tile downloads, no uncontrolled geocoding autocomplete. Provide list search independently. Replace public tiles before high-volume use if required. |
| [WCAG 2.2](https://www.w3.org/TR/WCAG22/) | Testable accessibility criteria for web interaction. | Target AA through automated and manual checks, without claiming certification from one scanner. |

ReachAid's differentiation is **reliable, explainable, locally useful information with transparent verification and responsible feedback**. The visible product expresses this through review periods, explicit unknowns, private corrections and independent decisions rather than a permanent trust badge.

Unvalidated assumptions: residents understand the status vocabulary; providers can supply maintainable evidence; operators have capacity to recheck healthcare information; local addresses and contact channels are sufficiently stable. Interview residents, facilities and disabled participants before onboarding real records. Do not infer nationwide readiness or provider availability from a demo.
