# Data source and import policy

Research date: 20 October 2026. The [official National Health Facility Registry](https://hfr.fmohconnect.gov.ng/) describes public facility discovery. Its [developer page](https://hfr.fmohconnect.gov.ng/developers) documents read-only REST v1 and FHIR R4 APIs, approved API-key access through `X-API-Key`, and a key-request process. The reviewed public page did not establish a blanket open-data reuse licence or an agreed ReachAid rate limit. The footer reserves rights. No key was requested, no message sent, and no automated facility copying was performed.

The owner must obtain written terms covering fields, permitted use/redistribution, rate limits, attribution, refreshes, corrections, storage, deletion and security. Review ownership/category/location/identifier field definitions against the authorized export before mapping them. Do not infer API approval or licensing from the ability to view a page. Use the registry's published contact through a human-authorized outreach process.

## Controlled CSV pipeline

`internal/importer.Adapter` isolates source decoding. The implemented CSV adapter is intentionally offline. A future authorized registry adapter must implement the same validation/provenance boundary and must not assign verified status.

Header, in order:

```csv
source_record_id,facility_name,facility_identifier,facility_category,ownership,state,lga,city,public_address,phone,website,service_description
```

No fabricated facility example is supplied for real import. Allowed ownership: `public`, `private`, `nonprofit`, `unknown`. International phone or empty; HTTPS website or empty. Include only safe public addresses. Normalize whitespace, use a recognized Nigerian state, and independently review LGA/city spelling. Maximum 200 rows and 1 MiB per file. Validation errors identify row numbers without dumping private contents.

Set `IMPORT_SOURCE`, `IMPORT_AUTHORIZATION` (a reference to actual permission), and `IMPORT_OPERATOR` privately. With the intended environment and migration-owner database connection:

```sh
ops import-csv --file /private/authorized-facilities.csv
# Review new/existing counts, duplicates, permission and all input rows before applying:
ops import-csv --file /private/authorized-facilities.csv --apply
ops reverse-import ACTUAL_BATCH_UUID
```

Dry-run does not write. Apply is transactional, records a content digest and permission reference, detects source-record/name/identifier duplicates, validates state names and is idempotent for existing source IDs. A repeat source ID is skipped, not treated as permission to overwrite reviewed data. All new organization/service rows are unpublished, unverified drafts. Row errors abort the batch; resolve duplicate rows before applying.

Reversal suspends an untouched draft batch and retains provenance/audit. It refuses a batch that has entered claims, membership or verification. Later corrections require an ordinary independent review. A registry entry can support recorded existence; it does not verify today's opening hours, availability, quality or offered services.
