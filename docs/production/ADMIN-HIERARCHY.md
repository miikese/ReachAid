# Administration and permissions

The existing `users.role` is the sole platform role system. Organization membership roles remain organization-specific. Staff profiles have fixed backend permissions; arbitrary permission strings cannot grant capabilities.

| Action | Citizen/provider | Administrator | Moderator / verification officer | Super administrator |
|---|---|---|---|---|
| Submit and track own private complaint | Yes, verified email | Personal workspace | Personal workspace | Personal workspace |
| Inspect private casework | Own public-facing timeline only | Assigned cases within current category/location scope | No | Legitimate oversight, recorded purpose |
| Read internal case notes | No | Authorized assigned cases | No | Authorized oversight |
| Assign/reassign or reopen a case | No | No | No | Yes, independent of complainant |
| Request staff accounts | No | Yes, no immediate privileges | No | Yes |
| Issue ordinary staff invitations | No | No | No | Yes, MFA and fresh authentication |
| Approve staff requests | No | No | No | Independent review; no own account approval |
| Appoint a super administrator | No | No | No | Reserved seat, independent approvals, MFA |
| Suspend/reactivate staff | No | No | No | Cannot act on self or remove last recoverable operator |
| View platform accounts / protected audit log | No | No | No | Yes |
| Existing provider moderation/review | Own organization only | Existing operational routes | Existing designated review/report routes | Existing operational routes |

All boundaries are enforced in Go. A staff category/location scope is checked both at complaint assignment and every subsequent case read/write. Unscoped legacy administrators still need explicit individual case assignment. A staff member's own complaint must be handled by another operator. Platform oversight does not create an attachment/document access entitlement; complaint attachments are currently unavailable.

`/super-admin/` provides actual database counts, staff, review center, seats, complaints, categories and audit navigation. Existing provider review pages remain available under `/admin/`.
