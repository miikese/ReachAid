# Backup and recovery

Production target for the controlled pilot: at most 24 hours of data loss and a four-hour restoration target, subject to an actual timed drill. These are proposed targets, not achieved production measurements.

Use PostgreSQL custom-format logical dumps and an owner-approved encrypted restic repository outside the application host. Set `DATABASE_URL` for the backup role, `RESTIC_REPOSITORY`, `RESTIC_PASSWORD_FILE`, and an absolute `REACHAID_OPS` path. The source role needs read access to all application tables; the restore-drill role additionally needs database creation/restore privileges. Keep credentials out of shell history, arguments and Git.

`python3 scripts/backup.py` makes a mode-0600 temporary dump, uploads it through restic, records succeeded/failed status and SHA-256 through the operator binary, and removes the local plaintext artifact. A repository must already be approved and initialized; the script does not purchase storage or initialize an unexpected repository. A successful upload is not a restore test. The operational dashboard warns when no successful report exists within 25 hours.

Schedule daily, for example at 02:00 UTC, with a root/operator-owned environment file readable only by the runner. Set a separate external missed-job alert. Keep at least seven daily/four weekly snapshots if approved; run `restic forget --keep-daily 7 --keep-weekly 4 --prune` only after confirming repository identity and retention authorization. Back up deployment configuration and the MFA encryption key separately in an encrypted password manager. Losing that key prevents decrypting authenticator secrets.

## Restore drill

1. Pause writes or take a controlled snapshot so source and dump comparison is consistent.
2. Run `python3 scripts/restore-check.py` with PostgreSQL 16+ tools on PATH and the intended isolated/safely approved database connection. It creates a randomly named `reachaid_restore_test_*` database, restores without source ownership/ACLs, compares row counts and content digests for every application table, and drops only that disposable database.
3. Verify application behavior against the restored clone: roles/MFA, unpublished exclusion, claims, evidence access and a known confirmed fixture. Recreate/review runtime grants separately; restoring with `--no-privileges` does not prove least privilege.
4. Record actual time, backup timestamp, artifact digest, environment, operator and findings privately. The local `scripts/backup-check.py` remains a convenience test; the broader portable script verifies all application tables.
5. For real disaster recovery, keep the source untouched, restore the selected offsite snapshot to a new protected database, validate it and explicitly switch application configuration. Revoke recovered session/reset/invitation credentials as appropriate and notify affected operators through the incident process.

CI checks image/database restart and restoration in disposable containers. A real off-machine encrypted backup and public-host recovery drill are still external launch gates. Never restore demo or temporary-preview data into a new real production directory.
