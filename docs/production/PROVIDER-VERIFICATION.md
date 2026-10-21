# Verification and correction policy — pilot draft

Verification is a review of specified information. It is not clinical accreditation or a guarantee that treatment is available. Reviewer accounts require verified email, MFA in staging/production, recent password confirmation and appropriate role.

## Independent decision

A reviewer cannot adjudicate their own submission, current organization membership, pending/approved claim, organization they created, or recorded accepted team affiliation. Removing membership does not make the organization's founder independent. Competing claims are serialized on the organization. Existing ownership is never overwritten through a claim. Staff ownership transfers need recipient consent and separate review. Review reasons are bounded and appended to an immutable audit trail.

Assign a pending service review to an eligible independent officer before a decision; officers may assign themselves if unassigned. An assigned review can only be decided by that reviewer. Administrators can reassign; assignment itself grants no global role or organization access.

For the Otukpo pilot, the reviewer independently records evidence source/type, reviewer, date contacted, exact fields confirmed, decision/reason and next review dates. Live publication enforces identity, public contact and specific offered services as the minimum confirmed scopes, a recent contact date and an available public phone/website. Development tests may use narrower evidence scopes. Do not approve your own staff's organization. Private evidence references never enter the public API or notification email.

| Field | Current freshness window |
| --- | --- |
| Organization identity | 365 days |
| Contact details | 90 days |
| Opening hours | 30 days |
| Specific services | 90 days |
| Accessibility | 180 days |
| Current availability | 1 day |

Contact/availability confirmations require a recorded contact timestamp within the previous 24 hours. Expired availability becomes unknown. Trust Passport lists each field as confirmed, expired or not independently confirmed; general organization approval never fills all field badges. Service-change decisions refresh only the fields actually included. Missing/expired generic service review dates cannot display current verification.

## Corrections and disputes

Guests submit private factual reports with deduplication and abuse limits. Moderators triage, investigate and resolve with a documented reason; reports never silently rewrite public data. Providers submit corrected information for an independent service-change decision. Use needs-information for missing evidence, rejection for an unsupported submission, and independent escalation for safety disputes. A verification appeal must be decided by someone other than the original reviewer and cannot publish information automatically.

Suspend unsafe or disputed listings promptly through the controlled operator workflow; preserve audit/evidence and require a new independent review before restoration. Verification and moderation must be staffed: target one working day for a safety complaint and three working days for ordinary corrections. These are pilot targets, not measured performance. Owner must approve evidence retention and escalation ownership before launch.

Fees have a separate 90-day confirmation scope. Real unconfirmed/expired fee claims are exposed as unknown and excluded from confirmed-fee filters. Opening-hours filters require current field confirmation; confirmed hours still do not guarantee current service availability.
