"""Local development helper. Secrets stay in ignored files and process environments."""
import json
import os
from pathlib import Path
import secrets
import subprocess
import sys

root = Path(__file__).resolve().parent.parent
os.chdir(root)
mode = sys.argv[1] if len(sys.argv) > 1 else 'run'
config_file = root / '.runtime/config.json'
if not config_file.exists():
    if mode != 'init':
        raise SystemExit('Run python3 scripts/local.py init first.')
    config_file.parent.mkdir(mode=0o700, exist_ok=True)
    config_file.write_text(json.dumps({'db_password': secrets.token_urlsafe(32), 'rate_secret': secrets.token_urlsafe(40)}))
    config_file.chmod(0o600)
config = json.loads(config_file.read_text())
env = os.environ.copy()
node = root / '.runtime/tools/node/bin'
if node.exists():
    env['PATH'] = str(node) + ':' + env['PATH']
env.update({'DATABASE_URL': 'postgres://reachaid:' + config['db_password'] + '@127.0.0.1:55436/reachaid?sslmode=disable', 'APP_ENV': 'development', 'DEMO_MODE': os.getenv('DEMO_MODE', 'false'), 'RATE_LIMIT_SECRET': config['rate_secret'], 'PUBLIC_ORIGIN': 'http://127.0.0.1:3200', 'LISTEN_ADDR': '127.0.0.1:3200', 'WEB_DIR': str(root / 'apps/web/out')})

def go(*args, **kwargs):
    return subprocess.run(['go', *args], cwd=root / 'services/api', env=env, check=True, **kwargs)

if mode == 'init':
    subprocess.run(['bash', 'scripts/postgres-local.sh'], env=env, check=True)
    tools = root / '.runtime/tools/root'
    env['LD_LIBRARY_PATH'] = str(tools / 'usr/lib/x86_64-linux-gnu')
    env['PGPASSWORD'] = config['db_password']
    binary = tools / 'usr/lib/postgresql/16/bin'
    for name in ['reachaid', 'reachaid_test']:
        result = subprocess.run([str(binary / 'psql'), '-h', '127.0.0.1', '-p', '55436', '-U', 'reachaid', '-d', 'postgres', '-tAc', "SELECT 1 FROM pg_database WHERE datname='" + name + "'"], env=env, capture_output=True, text=True, check=True)
        if not result.stdout.strip():
            subprocess.run([str(binary / 'createdb'), '-h', '127.0.0.1', '-p', '55436', '-U', 'reachaid', name], env=env, check=True)
    go('run', './cmd/ops', 'migrate')
elif mode == 'bootstrap':
    if not env.get('OPERATOR_EMAIL') or not env.get('OPERATOR_PASSWORD'):
        raise SystemExit('Set OPERATOR_EMAIL and OPERATOR_PASSWORD privately; bootstrap never changes an existing password.')
    result = go('run', './cmd/ops', 'bootstrap', capture_output=True, text=True)
    print(result.stdout.strip())
    if 'Operator created with the provided password.' in result.stdout and env.get('WRITE_LOCAL_OPERATOR_CREDENTIALS') == 'true':
        credentials = root / '.runtime/operator.json'
        credentials.write_text(json.dumps({'email': env['OPERATOR_EMAIL'], 'password': env['OPERATOR_PASSWORD']}))
        credentials.chmod(0o600)
        print('New test operator credentials saved privately for local browser checks.')
elif mode == 'test':
    env['TEST_DATABASE_URL'] = env['DATABASE_URL'].replace('/reachaid?', '/reachaid_test?')
    go('test', '-race', './...')
    go('vet', './...')
elif mode == 'ops':
    go('run', './cmd/ops', *sys.argv[2:])
elif mode == 'run':
    go('build', '-o', str(root / '.runtime/reachaid-api'), './cmd/server')
    os.execve(str(root / '.runtime/reachaid-api'), ['reachaid-api'], env)
else:
    raise SystemExit('Use init|bootstrap|test|ops|run')
