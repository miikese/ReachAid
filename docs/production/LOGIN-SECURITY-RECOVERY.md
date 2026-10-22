# Recover login and security access without changing hosting providers

## Confirmed source/deployment mismatch
The hosted Railway deployment was originally pinned to commit `ab73fbf64966d6da24790db7917075db18372061`. At that revision the security screen calls the password form "Change password" and uses `password_change_required`. In the newer `main` revision, password changes are explicitly optional, with a "Keep my current password" action when the recommendation applies. The host's source pin must be checked: pushing or merging a change does not necessarily deploy it.

## Fix in this branch
- A successful login no longer remains stuck on the login page if only the `auth/security` status request fails. It routes to the ordinary account dashboard.
- A failed security-status fetch shows a retry button and account-dashboard navigation instead of unexplained, context-free password forms.
- **MFA and recent password verification are still required by the Go server** before privileged operations. This change does not bypass administrative security.
- No user passwords, sessions, database records, or operator roles are reset.

## Release checklist
1. Merge the validated fix into `main`.
2. Confirm which commit the **existing** Railway ReachAid service is running. Do not create another project, replace the database, or reset the operator account.
3. If GitHub-triggered updates are disconnected or pinned, use the Railway CLI from an **already authorized local session**, targeting the existing project and service:

   ```sh
   git fetch origin
   git switch main
   git pull --ff-only
   railway status
   railway up --service reachaid --environment production
   ```

   `railway status` must show the correct existing project. If it does not, link the already-owned project before running `up`. Do not run `railway up --new`, and do not generate a second database. A CLI session still needs valid Railway authorization; these commands do not bypass provider access.
4. Review the deployed commit and build logs. Ensure health endpoints and same-origin API routes respond on the public URL:
   - `/health/live`
   - `/health/ready`
   - `/api/v1/config`
   - `/api/v1/auth/me`
5. In a fresh/incognito browser session, sign in and inspect the Network tab's `GET /api/v1/auth/security` status. No password changes should be required to test the fix.
6. Confirm that the security page says **Change password (optional)**, offers retry on connection failure, and permits returning to account dashboard.
7. Enroll/confirm MFA and reauthenticate before testing privileged operations; retain backend permission gates.
8. If `GET /api/v1/auth/security` still fails after a confirmed new deployment, inspect the browser's Network error and application service/database logs. Check whether the request is blocked, timing out, redirecting, returning 5xx, or never reaching Go. Fix the observed root cause rather than changing the password.

## Operator caution
A "Failed to fetch" browser exception is not proof of an incorrect password. Do not rotate database secrets, force-reset the owner account, switch programming languages, or migrate hosts on that evidence alone. Preserve the existing production database and perform a backup before server/database changes.
