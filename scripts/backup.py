"""Create a private PostgreSQL dump, store it in encrypted restic, and record the real result.

Required: DATABASE_URL (migration/backup role), RESTIC_REPOSITORY,
RESTIC_PASSWORD_FILE, REACHAID_OPS (absolute path to the compiled ops binary).
Initialize the approved restic repository separately. Never prints connection strings.
"""
import hashlib
import os
from pathlib import Path
import subprocess
import tempfile
from urllib.parse import urlparse, unquote, parse_qs


def database_env():
    env = os.environ.copy()
    u = urlparse(env['DATABASE_URL'])
    if u.scheme not in ('postgres', 'postgresql') or not u.hostname:
        raise ValueError('DATABASE_URL must be a PostgreSQL URL')
    env.update({'PGHOST': u.hostname, 'PGPORT': str(u.port or 5432), 'PGUSER': unquote(u.username or ''), 'PGPASSWORD': unquote(u.password or ''), 'PGDATABASE': unquote(u.path.lstrip('/'))})
    for key, value in parse_qs(u.query).items():
        option = {'sslmode': 'PGSSLMODE', 'sslrootcert': 'PGSSLROOTCERT', 'channel_binding': 'PGCHANNELBINDING'}.get(key)
        if option:
            env[option] = value[-1]
    return env


def main():
    env = database_env()
    ops = Path(env['REACHAID_OPS'])
    if not ops.is_absolute() or not ops.is_file():
        raise SystemExit('REACHAID_OPS must identify a compiled operator binary')
    for key in ('RESTIC_REPOSITORY', 'RESTIC_PASSWORD_FILE'):
        if not env.get(key):
            raise SystemExit('Configure the approved encrypted backup repository first')
    status, digest = 'failed', ''
    try:
        with tempfile.TemporaryDirectory(prefix='reachaid-backup-') as folder:
            archive = Path(folder) / 'reachaid.dump'
            subprocess.run(['pg_dump', '-Fc', '--no-owner', '-f', str(archive)], env=env, check=True, capture_output=True)
            archive.chmod(0o600)
            digest = hashlib.sha256(archive.read_bytes()).hexdigest()
            subprocess.run(['restic', 'backup', '--tag', 'reachaid', str(archive)], env=env, check=True, capture_output=True)
            status = 'succeeded'
    finally:
        subprocess.run([str(ops), 'backup-report', '--status', status, '--digest', digest], env=env, check=True, capture_output=True)
    print('Encrypted backup stored. A separate restore drill is still required.')


if __name__ == '__main__':
    try:
        main()
    except (subprocess.CalledProcessError, KeyError, ValueError):
        raise SystemExit('Backup failed; inspect private operator diagnostics. No credentials are printed.')
