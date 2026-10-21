# Staff requests and invitations

Two entry points share `staff_requests`, the existing user roles, encrypted MFA and the durable email outbox:

1. `/super-admin/admins/create/`: an authorized, recently authenticated super administrator directly provisions a fixed role/profile invitation for another person. This is recorded as explicit authorization and does not activate an account.
2. `/admin/account-requests/new/`: an administrator recommends another person with name, email, role, justification and optional category/location/purpose scope. Status begins `PENDING_SUPER_ADMIN_REVIEW`. The requester's own account cannot be the target. Administrators cannot request or grant super-admin access.

An independent super administrator can approve, reject, request clarification or revoke. Decisions preserve reviewer ID, reason and UTC timestamp in append-only history. Requesters cannot approve their own ordinary staff requests. Clarifications can be resubmitted by the original requester; they increment the review round, so earlier approvals cannot authorize the revised request. Material role/profile changes require a fresh proposal. Rejected/final requests cannot be revived, and pending duplicates for an email are rejected transactionally.

Approved invitations expire seven days after the original request. Only a token digest is stored in `staff_requests`; the private outbox temporarily contains the delivery link. Links use a URL fragment so the token is excluded from ordinary HTTP request URLs. There is no password in an invitation. Live issuance refuses the development capture adapter. Provider acceptance by the mail service does not establish actual inbox delivery.

New invitees choose their own 16–128 character password and initially receive only a basic account. Existing invitees must sign in with the matching account; acceptance never resets their password. The token proves email ownership and can be used once. Both flows require explicit staff privacy/conduct policy acceptance. Accepted invitations appear in account security; MFA and fresh password confirmation are required before activating the exact approved role. Activation checks that the underlying account role has not changed, then invalidates all sessions. The invitee signs in again with existing credentials and confirms MFA.

The request review center combines metadata and links for existing provider reviews, ownership claims/transfers, proposed changes, appeals, reports, staff requests and escalated complaints. Each specialized decision retains its own authorization and independence rules. There is no generic approval that bypasses those rules.
