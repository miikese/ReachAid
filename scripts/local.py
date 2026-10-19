"""Run the local production build without putting credentials into arguments."""
import os,json,subprocess,sys,secrets
from pathlib import Path
root=Path(__file__).resolve().parent.parent
os.chdir(root)
c=json.loads((root/'.runtime/config.json').read_text())
env=os.environ.copy();env.update({'PATH':str(Path.home()/'go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.9.linux-amd64/bin')+':'+str(Path.home()/'.local/lib/nodejs/node-v22.16.0-linux-x64/bin')+':'+env['PATH'],'DATABASE_URL':'postgres://reachaid:'+c['db_password']+'@127.0.0.1:55436/reachaid?sslmode=disable','APP_ENV':'development','DEMO_MODE':'true','RATE_LIMIT_SECRET':c['rate_secret'],'PUBLIC_ORIGIN':'http://127.0.0.1:3200','LISTEN_ADDR':'127.0.0.1:3200','WEB_DIR':str(root/'apps/web/out')})
mode=sys.argv[1] if len(sys.argv)>1 else 'run'
def go(*args,**kwargs):return subprocess.run(['go',*args],cwd=root/'services/api',env=env,check=True,**kwargs)
if mode=='init':
 subprocess.run(['bash','scripts/postgres-local.sh'],env=env,check=True)
 tools=root/'.runtime/tools/root';env['LD_LIBRARY_PATH']=str(tools/'usr/lib/x86_64-linux-gnu');env['PGPASSWORD']=c['db_password'];bin=tools/'usr/lib/postgresql/16/bin'
 for name in ['reachaid','reachaid_test']:
  r=subprocess.run([str(bin/'psql'),'-h','127.0.0.1','-p','55436','-U','reachaid','-d','postgres','-tAc',"SELECT 1 FROM pg_database WHERE datname='"+name+"'"],env=env,capture_output=True,text=True,check=True)
  if not r.stdout.strip():subprocess.run([str(bin/'createdb'),'-h','127.0.0.1','-p','55436','-U','reachaid',name],env=env,check=True)
 go('run','./cmd/ops','migrate');go('run','./cmd/ops','seed-demo')
elif mode=='bootstrap':
 env['OPERATOR_EMAIL']='emmanlemichel2019@gmail.com';env['OPERATOR_PASSWORD']=c['operator_password']
 result=go('run','./cmd/ops','bootstrap',capture_output=True,text=True);print(result.stdout.strip())
 if 'Operator created with the provided password.' in result.stdout:
  p=root/'.runtime/operator.json';p.write_text(json.dumps({'email':env['OPERATOR_EMAIL'],'password':env['OPERATOR_PASSWORD'],'login':'http://127.0.0.1:3200/login/?next=/admin/'}));p.chmod(0o600);print('New local operator credentials saved privately to .runtime/operator.json')
elif mode=='test':env['TEST_DATABASE_URL']=env['DATABASE_URL'].replace('/reachaid?','/reachaid_test?');go('test','-race','./...');go('vet','./...')
elif mode=='ops':go('run','./cmd/ops',*sys.argv[2:])
elif mode=='run':go('build','-o',str(root/'.runtime/reachaid-api'),'./cmd/server');os.execve(str(root/'.runtime/reachaid-api'),['reachaid-api'],env)
else:raise SystemExit('Use init|bootstrap|test|ops|run')
