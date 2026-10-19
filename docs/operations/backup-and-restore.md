# Backup and restoration

Use `pg_dump -Fc --no-owner` with connection secrets supplied by environment or an operator-only credential file, never logged command arguments. Restrict backup files to mode 0600, encrypt copies before off-machine transfer, define retention, and separate backup credentials from the running application.

`python3 scripts/backup-check.py` backs up the current local database, restores to a fresh randomly named database, compares account/service/organization/audit counts, and removes that temporary restore database. The retained local dump is ignored and mode 0600. This test does not establish off-machine durability or a production recovery-time objective.

Production drill: restore on independent infrastructure; confirm PostGIS, schema versions, constraints and audit immutability; sample source/publication/verification separation; verify operator login with private credentials; run read-only smoke tests; record elapsed time and responsible operator. Approve recovery point/time targets before community launch. Retain original database and logs until recovery is validated. Do not test by overwriting the live database.
