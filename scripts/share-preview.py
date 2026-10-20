"""Share the fictional local demo temporarily. This is not permanent hosting.

Requires the ignored local configuration and an official cloudflared binary at
.runtime/tools/cloudflared. No Cloudflare credentials or paid plan are used.
"""
import json
import os
from pathlib import Path
import re
import signal
import subprocess
import sys
import time
import urllib.request

ROOT = Path(__file__).resolve().parent.parent
STATE = ROOT / ".runtime/preview.json"
os.chdir(ROOT)

def alive(pid):
    try:
        return "share-preview.py" in Path(f"/proc/{pid}/cmdline").read_text()
    except (FileNotFoundError, ProcessLookupError):
        return False

mode = sys.argv[1] if len(sys.argv) > 1 else "start"
if mode in ("start", "stop"):
    old = json.loads(STATE.read_text()) if STATE.exists() else {}
    if old.get("pid") and alive(old["pid"]):
        if mode == "stop":
            os.kill(old["pid"], signal.SIGTERM)
            print("Temporary preview stopped.")
        else:
            print(old["url"])
        raise SystemExit(0)
    if mode == "stop":
        print("No temporary preview is running.")
        raise SystemExit(0)
    STATE.unlink(missing_ok=True)
    log_path = ROOT / ".runtime/preview.log"
    log_path.touch(mode=0o600)
    with log_path.open("a") as log:
        daemon = subprocess.Popen([sys.executable, __file__, "serve"], stdin=subprocess.DEVNULL, stdout=log, stderr=log, start_new_session=True)
    for _ in range(120):
        if daemon.poll() is not None:
            raise SystemExit("Preview did not start. Read .runtime/preview.log.")
        if STATE.exists():
            print(json.loads(STATE.read_text())["url"])
            raise SystemExit(0)
        time.sleep(0.25)
    raise SystemExit("Preview is still starting. Read .runtime/preview.log.")
if mode != "serve":
    raise SystemExit("Use start or stop.")

config = json.loads((ROOT / ".runtime/config.json").read_text())
binary = ROOT / ".runtime/reachaid-api"
tunnel_log = ROOT / ".runtime/tunnel.log"
tunnel_log.touch(mode=0o600)
children = []
def stop(*_):
    raise SystemExit(0)
signal.signal(signal.SIGTERM, stop)
signal.signal(signal.SIGINT, stop)
try:
    with tunnel_log.open("w") as log:
        tunnel = subprocess.Popen([str(ROOT / ".runtime/tools/cloudflared"), "tunnel", "--no-autoupdate", "--protocol", "http2", "--url", "http://127.0.0.1:3201"], stdout=log, stderr=log)
    children.append(tunnel)
    url = ""
    for _ in range(160):
        if tunnel.poll() is not None:
            raise RuntimeError("Cloudflare tunnel stopped before readiness.")
        found = re.search(r"https://[a-z0-9-]+\.trycloudflare\.com", tunnel_log.read_text())
        if found:
            url = found.group()
            break
        time.sleep(0.25)
    if not url:
        raise RuntimeError("No temporary tunnel URL was returned.")
    env = os.environ.copy()
    # A temporary demo shares the development database. Keep its binding intact;
    # staging and production require separate empty databases and forbid fixtures.
    env.update({"DATABASE_URL": "postgres://reachaid:"+config["db_password"]+"@127.0.0.1:55436/reachaid?sslmode=disable", "RATE_LIMIT_SECRET":config["rate_secret"], "APP_ENV":"development", "DEMO_MODE":"true", "MAIL_PROVIDER":"capture", "PUBLIC_ORIGIN":url, "LISTEN_ADDR":"127.0.0.1:3201", "WEB_DIR":str(ROOT / "apps/web/out")})
    server = subprocess.Popen([str(binary)], env=env)
    children.append(server)
    for _ in range(60):
        try:
            with urllib.request.urlopen("http://127.0.0.1:3201/health/ready",timeout=2) as response:
                if response.status == 200:
                    break
        except OSError:
            time.sleep(0.25)
    else:
        raise RuntimeError("The preview backend did not become ready.")
    STATE.write_text(json.dumps({"url":url,"pid":os.getpid(),"started":time.time(),"temporary":True}))
    STATE.chmod(0o600)
    print("Temporary demo preview:", url, flush=True)
    while all(child.poll() is None for child in children):
        time.sleep(1)
finally:
    STATE.unlink(missing_ok=True)
    for child in reversed(children):
        if child.poll() is None:
            child.terminate()
            try:
                child.wait(timeout=8)
            except subprocess.TimeoutExpired:
                child.kill()
