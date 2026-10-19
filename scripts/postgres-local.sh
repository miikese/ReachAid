#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
tool_root="$PWD/.runtime/tools/root"
export PATH="$tool_root/usr/lib/postgresql/16/bin:$PATH"
export LD_LIBRARY_PATH="$tool_root/usr/lib/x86_64-linux-gnu:${LD_LIBRARY_PATH:-}"
export PROJ_DATA="$tool_root/usr/share/proj"
state="$PWD/.runtime/postgres"
share="$tool_root/usr/share/postgresql/16"
if ! command -v postgres >/dev/null; then echo 'Use docker compose up -d db, or install PostgreSQL 16 with PostGIS. See docs/operations/local-development.md.'; exit 1; fi
# Debian packages install versionless extension links through a root postinst.
# The optional extracted, rootless toolchain needs the same link locally.
if [[ -d "$share/extension" ]]; then
 for file in "$share"/extension/*-3.control; do ln -sf "$(basename "$file")" "${file%-3.control}.control"; done
fi
mkdir -p "$state" "$PWD/.runtime/pgsocket"
if [[ ! -f "$state/PG_VERSION" ]]; then initdb -D "$state" -L "$share" --auth-local=trust --auth-host=scram-sha-256 --username=reachaid --encoding=UTF8 --locale=C.UTF-8 --pwfile=<(python3 -c 'import json;print(json.load(open(".runtime/config.json"))["db_password"])') >/dev/null; fi
if ! pg_ctl -D "$state" status >/dev/null; then pg_ctl -D "$state" -l "$PWD/.runtime/postgres.log" -o "-p 55436 -k $PWD/.runtime/pgsocket -c listen_addresses=127.0.0.1 -c shared_preload_libraries='' -c dynamic_library_path=$tool_root/usr/lib/postgresql/16/lib" start; fi
