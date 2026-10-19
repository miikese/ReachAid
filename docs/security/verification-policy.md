# Verification and freshness policy

Organization drafts never establish verification. Evidence is a public HTTPS reference plus a restricted note, without uploading personal IDs or clinical documents. An authorized independent reviewer documents what was checked and why. Membership in the reviewed organization or being the submitter disqualifies the reviewer. Approved reviews publish the service and organization; rejected or more-information decisions leave trust unverified.

The initial review period is `FRESHNESS_DAYS`, default 90. Overdue verified information is serialized as needs-reconfirmation without relying on a delayed job. Contact details, hours and organization identity eventually need separate risk-sensitive periods. Availability remains unconfirmed unless it has a distinct documented confirmation; the current review endpoint does not fabricate an availability timestamp.

Reports are private signals. Deduplicated counts cannot establish truth or automatically suspend a service. Staff record report resolutions separately from source-backed service changes. Audit events retain prior/new state and documented reason. A complete appeal, assignment and existing-organization claim policy is still a pre-pilot dependency.
