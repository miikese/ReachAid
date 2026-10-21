# Staff and complaint migration

Candidate: additive `004_staff_and_complaints.sql`, after existing checksummed migrations 001–003. It creates staff requests/decisions/scopes, three physical super-admin seat slots, private complaints/messages/history/categories and notifications. It extends the existing mail outbox for invitation recipients who do not yet have accounts. It does not change user IDs, password hashes, existing session rows, old migration checksums or existing audit history. Later role/status changes revoke sessions intentionally.

Before applying to production:

1. Review the code and CI result. Keep the current password-only fix deployable independently at `c50155f133c4fcbfbf11783bfe188a72d759204a` on the existing production-readiness branch.
2. Take an encrypted database backup with the migration-owner credential and verify a restore in a separate isolated database. Record the deployed image/commit and counts/IDs of existing owners. Count active super administrators; migration intentionally refuses more than three.
3. Apply with the controlled migration-owner job using `ops migrate`. Never run destructive integration fixtures against production. Their database name must contain `reachaid_test`.
4. Reapply the least-privilege grants in `infra/least-privilege.sql` or the existing runtime provisioning command. New tables must be usable by the runtime role; revoke protected history mutations. Do not give the web service the migration-owner credential.
5. Validate schema checksums, seat/owner identity, account login/MFA, complaint authorization, independent staff approval and the mail queue in staging before a reviewed application rollout. Configure real staff email before invitations. Do not open registration or private case collection merely because the migration succeeded.

Applied migrations remain immutable. For an application-only rollback, restore the previous application artifact while retaining the added tables and data. Earlier code's schema checker accepts additional applied migrations. For a corrupting change, restore the verified backup to a separate database, validate ownership and counts, and explicitly switch connections. Do not drop the new tables or remove audit history as an automatic down migration.

The current work was tested against a disposable local PostGIS database. No production migration, owner change or database replacement was performed. The new feature branch is separate from Railway's pinned password-fix candidate and requires review before rollout.
