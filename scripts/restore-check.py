"""Verify restoration into a new disposable database on the same PostgreSQL host.
DATABASE_URL requires read, create-database and restore privileges. Does not alter source data.
"""
import json
import secrets
import subprocess
import tempfile
from pathlib import Path
from backup import database_env


def main():
    env = database_env()
    name = 'reachaid_restore_test_' + secrets.token_hex(6)
    def run(command, *args, **kwargs):
        return subprocess.run([command, *args], env=env, check=True, capture_output=True, text=True, **kwargs)
    def snapshot(database=None):
        args = ['-At', '-v', 'ON_ERROR_STOP=1'] + (['-d', database] if database else [])
        tables = run('psql', *args, '-c', "SELECT tablename FROM pg_tables WHERE schemaname='public' AND tablename<>'spatial_ref_sys' ORDER BY tablename").stdout.splitlines()
        result = {}
        for table in tables:
            if not table.replace('_', '').isalnum():
                raise ValueError('Unsupported table name')
            query = 'SELECT count(*),md5(coalesce(string_agg(row_to_json(t)::text,\'\' ORDER BY row_to_json(t)::text),\'\')) FROM "' + table + '" t'
            result[table] = run('psql', *args, '-c', query).stdout.strip()
        return result
    with tempfile.TemporaryDirectory(prefix='reachaid-restore-') as folder:
        archive = Path(folder) / 'reachaid.dump'
        run('pg_dump', '-Fc', '--no-owner', '-f', str(archive))
        archive.chmod(0o600)
        original = snapshot()
        run('createdb', name)
        try:
            run('pg_restore', '--exit-on-error', '--no-owner', '--no-privileges', '-d', name, str(archive))
            restored = snapshot(name)
            if original != restored:
                raise ValueError('Restored data differs from source snapshot; rerun with source writes paused')
            print(json.dumps({'status': 'passed', 'tables_verified': len(original), 'method': 'all application table row counts and content digests; fresh PostgreSQL/PostGIS restore'}))
        finally:
            run('dropdb', name)


if __name__ == '__main__':
    try:
        main()
    except (subprocess.CalledProcessError, KeyError, ValueError):
        raise SystemExit('Restore drill failed; inspect private diagnostics. Source database was not modified.')
