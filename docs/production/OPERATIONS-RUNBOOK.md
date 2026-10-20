# Operations runbook

Before pilot access, appoint a primary operator and backup contact privately. Staff verification/correction queues. Check Operational health after authentication; it reads actual database/mail/review counts and recent API errors. No names, evidence payloads or addresses appear in health metrics. Browser-visible counts are snapshots; refresh them. External alerts must reach a real accountable human.

| Event / threshold | Immediate action | Recovery / evidence |
| --- | --- | --- |
| HTTPS or `/health/live` unavailable for two consecutive one-minute checks | External monitor alerts operator. Check host/network/container status and recent release. | Restart approved process or revert to previous image digest; preserve private logs. |
| `/health/ready` unavailable | Check database connectivity, network/TLS, volume and migration completeness; do not reseed. | Restore connectivity or a validated clone; verify directory/role behavior. |
| Certificate expires in under 14 days | Check DNS, Caddy ACME logs and persisted certificate volume. | Correct DNS/ACME reachability; confirm TLS externally; never disable production HTTPS. |
| Email failed count >0 or oldest pending >5 minutes | Check real provider credentials, domain verification, quota and provider dashboard. Keep raw token URLs out of logs. | Fix cause; bounded retries resume. Expired tokens require a new request. Close registration during a sustained delivery/recovery incident. |
| API server errors >5% with at least five errors in the current five-minute window | Correlate release/DB/job health using safe aggregate logs. | Revert app if indicated; reproduce privately; avoid leaking personal request content. |
| No successful backup report in 25 hours | Check scheduler, repository availability, key access and actual snapshot. | Rerun backup and verify a restore; a manually written report is not evidence of a real snapshot. |
| >20 pending verification/claim/change decisions or >10 open reports | Allocate a second independent reviewer, prioritize safety-related corrections. | Record real turnaround; do not auto-approve to clear the queue. |
| Incorrect verified listing | Triage source/contact evidence promptly; restrict unsafe information through a controlled operator decision. | Independently review corrected fields; record reason, dates and next review; do not silently edit audit history. |
| Suspected account compromise | Restrict affected account/organization, revoke sessions, preserve evidence, contact legitimate owner through independently confirmed channels. | Secure password recovery and MFA recovery; reviewed ownership transfer if necessary. Do not ask for patient records or publish private contact details. |
| Provider ownership dispute | Freeze transfer/claim decisions and suppress disputed unsafe service information. | Independent officer checks both parties; separate original decision-maker for appeal; audit final decision and communicate privately. |
| Data/security incident | Activate incident lead, contain access, preserve access-controlled evidence and discovery timestamps. | Assess affected data and current legal notice duties with counsel; document recovery, communications and corrective actions. |

Scheduled jobs: mail worker every ten seconds in the server, ephemeral cleanup hourly, deduplicated reverification reminders daily, encrypted backup daily. Polling can keep a managed database awake; include this in quota planning. Runtime metrics reset on restart and do not replace durable incident records or an external monitor.

Operator commands are privileged administrative operations using separately authorized credentials. Never share the migration-owner connection with the public application. Review and rotate secrets after a compromise, preserving the ability to decrypt MFA and backups. See `BACKUP-AND-RECOVERY.md` and `SECURITY-REVIEW.md`.
