"""Back up local ReachAid and verify restoration into a fresh temporary database."""
import os,json,secrets,subprocess
from pathlib import Path
root=Path(__file__).resolve().parent.parent
c=json.loads((root/'.runtime/config.json').read_text());tools=root/'.runtime/tools/root'
env=os.environ.copy();env.update({'PGHOST':'127.0.0.1','PGPORT':'55436','PGUSER':'reachaid','PGPASSWORD':c['db_password'],'LD_LIBRARY_PATH':str(tools/'usr/lib/x86_64-linux-gnu')})
bin=tools/'usr/lib/postgresql/16/bin';backup=root/'.runtime/reachaid-backup.dump'
def run(command,*args,**kwargs):return subprocess.run([str(bin/command),*args],env=env,check=True,**kwargs)
run('pg_dump','-d','reachaid','-Fc','--no-owner','-f',str(backup));backup.chmod(0o600)
name='reachaid_restore_'+secrets.token_hex(4)
run('createdb',name)
try:
 run('pg_restore','--exit-on-error','--no-owner','-d',name,str(backup))
 query="SELECT (SELECT count(*) FROM users),(SELECT count(*) FROM services),(SELECT count(*) FROM organizations),(SELECT count(*) FROM audit_logs)"
 original=run('psql','-d','reachaid','-tAc',query,capture_output=True,text=True).stdout.strip();restored=run('psql','-d',name,'-tAc',query,capture_output=True,text=True).stdout.strip();assert original==restored,(original,restored)
 print('PASS: PostgreSQL/PostGIS backup restored into a fresh database; account, service, organization and audit counts match.')
finally:run('dropdb',name)
