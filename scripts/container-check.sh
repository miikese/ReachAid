#!/usr/bin/env bash
# Isolated CI-only production container, HTTPS, restart, fixture and restore checks.
set -euo pipefail
cd "$(dirname "$0")/.."
network="reachaid-check-${RANDOM}"
image="reachaid/check:${RANDOM}"
db="${network}-db"
app="${network}-app"
proxy="${network}-proxy"
scratch="$(mktemp -d)"
cleanup() {
 result=$?
 if [[ "$result" != 0 ]]; then
  docker logs --tail 40 "$db" 2>&1 || true
  docker logs --tail 40 "$app" 2>&1 || true
  docker logs --tail 40 "$proxy" 2>&1 || true
 fi
 docker rm -fv "$proxy" "$app" "$db" >/dev/null 2>&1 || true
 docker network rm "$network" >/dev/null 2>&1 || true
 rm -rf "$scratch"
 exit "$result"
}
trap cleanup EXIT
export POSTGRES_PASSWORD='ci-only-isolated-owner-passphrase'
export DATABASE_URL="postgres://reachaid_owner:${POSTGRES_PASSWORD}@${db}:5432/reachaid_container_test?sslmode=disable"
export RELEASE_STATE=public
export APP_ENV=production DEMO_MODE=false PUBLIC_ORIGIN=https://reachaid.test:8443
export RATE_LIMIT_SECRET='isolated-container-check-rate-secret-32'
export MFA_ENCRYPTION_KEY='bW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW1tbW0='
export MAIL_PROVIDER=capture PUBLIC_REGISTRATION=false DATABASE_PRIVATE_NETWORK=true
export OPERATOR_EMAIL=operator@example.test OPERATOR_PASSWORD='isolated-container-operator-passphrase'
revision="$(git rev-parse HEAD)"
docker build --build-arg SOURCE_REVISION="$revision" -t "$image" .
docker network create "$network" >/dev/null
docker run -d --name "$db" --network "$network" -e POSTGRES_PASSWORD -e POSTGRES_USER=reachaid_owner -e POSTGRES_DB=reachaid_container_test postgis/postgis:16-3.4 >/dev/null
for attempt in $(seq 1 60); do if docker exec "$db" pg_isready -h 127.0.0.1 -U reachaid_owner -d reachaid_container_test >/dev/null; then break; fi; sleep 1; done
ops() { docker run --rm --network "$network" -e DATABASE_URL -e APP_ENV -e DEMO_MODE -e OPERATOR_EMAIL -e OPERATOR_PASSWORD --entrypoint /app/ops "$image" "$@"; }
ops migrate
ops bind-environment
ops bootstrap
if ops seed-demo; then echo 'FAIL: production seeding accepted'; exit 1; fi
docker exec -i "$db" psql -U reachaid_owner -d reachaid_container_test -v ON_ERROR_STOP=1 <<'SQL'
CREATE ROLE reachaid_app LOGIN PASSWORD 'ci-only-runtime-role-passphrase';
GRANT USAGE ON SCHEMA public TO reachaid_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON ALL TABLES IN SCHEMA public TO reachaid_app;
REVOKE ALL ON deployment_environment,schema_migrations,backup_runs FROM reachaid_app;
GRANT SELECT ON deployment_environment,schema_migrations,backup_runs TO reachaid_app;
REVOKE UPDATE,DELETE,TRUNCATE ON audit_logs FROM reachaid_app;
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
SQL
export DATABASE_URL="postgres://reachaid_app:ci-only-runtime-role-passphrase@${db}:5432/reachaid_container_test?sslmode=disable"
docker run -d --name "$app" --network "$network" -e DATABASE_URL -e APP_ENV -e DEMO_MODE -e PUBLIC_ORIGIN -e RATE_LIMIT_SECRET -e MFA_ENCRYPTION_KEY -e MAIL_PROVIDER -e PUBLIC_REGISTRATION -e DATABASE_PRIVATE_NETWORK -e RELEASE_STATE "$image" >/dev/null
cat > "$scratch/Caddyfile" <<EOF_CADDY
reachaid.test {
 tls internal
 reverse_proxy ${app}:8080
}
EOF_CADDY
docker run -d --name "$proxy" --network "$network" -p 127.0.0.1:8443:443 -v "$scratch/Caddyfile:/etc/caddy/Caddyfile:ro" caddy:2-alpine >/dev/null
fetch() { curl --silent --show-error --insecure --noproxy '*' --resolve reachaid.test:8443:127.0.0.1 "$@"; }
for attempt in $(seq 1 60); do if fetch -f "$PUBLIC_ORIGIN/health/ready" > "$scratch/health.json"; then break; fi; sleep 1; done
fetch -f "$PUBLIC_ORIGIN/health/ready"
fetch -f "$PUBLIC_ORIGIN/" > "$scratch/home.html"
fetch -f "$PUBLIC_ORIGIN/api/v1/services" > "$scratch/services.json"
fetch -f "$PUBLIC_ORIGIN/api/v1/version" > "$scratch/version.json"
fetch -f "$PUBLIC_ORIGIN/release.json" > "$scratch/release.json"
python3 - "$scratch/version.json" "$scratch/release.json" "$revision" <<'PY'
import json,sys
for path in sys.argv[1:3]:
    release=json.load(open(path))
    assert release['git_sha']==sys.argv[3], 'Container revision mismatch'
    assert release['release_id']=='reachaid-'+sys.argv[3], 'Container release mismatch'
PY
python3 - "$scratch/services.json" <<'PY'
import json,sys
assert json.load(open(sys.argv[1]))['total']==0,'Production directory contains fixtures'
PY
status="$(fetch -o "$scratch/register.json" -w '%{http_code}' -H "Origin: $PUBLIC_ORIGIN" -H 'Content-Type: application/json' -H 'X-ReachAid-Request: 1' --data '{"email":"blocked@example.test","name":"Blocked test","password":"test registration passphrase","consent":true}' "$PUBLIC_ORIGIN/api/v1/auth/register")"
[[ "$status" == '503' ]]
fetch -f -D "$scratch/headers" -H "Origin: $PUBLIC_ORIGIN" -H 'Content-Type: application/json' -H 'X-ReachAid-Request: 1' --data '{"email":"operator@example.test","password":"isolated-container-operator-passphrase"}' "$PUBLIC_ORIGIN/api/v1/auth/login" >/dev/null
python3 - "$scratch/headers" <<'PY'
import sys
cookies=[line.lower() for line in open(sys.argv[1]) if line.lower().startswith('set-cookie:')]
assert len(cookies)==1 and all(flag in cookies[0] for flag in ['secure','httponly','samesite=lax'])
PY
docker restart "$db" >/dev/null
for attempt in $(seq 1 30); do if docker exec "$db" pg_isready -h 127.0.0.1 -U reachaid_owner -d reachaid_container_test >/dev/null; then break; fi; sleep 1; done
docker restart "$app" >/dev/null
for attempt in $(seq 1 30); do if fetch -f "$PUBLIC_ORIGIN/health/ready" >/dev/null; then break; fi; sleep 1; done
[[ "$(docker exec "$db" psql -U reachaid_owner -d reachaid_container_test -Atc 'SELECT count(*) FROM users')" == '1' ]]
docker exec "$db" pg_dump -U reachaid_owner -d reachaid_container_test -Fc --no-owner > "$scratch/backup.dump"
docker exec "$db" createdb -U reachaid_owner reachaid_restore_test
docker exec -i "$db" pg_restore -U reachaid_owner --exit-on-error --no-owner -d reachaid_restore_test < "$scratch/backup.dump"
[[ "$(docker exec "$db" psql -U reachaid_owner -d reachaid_restore_test -Atc 'SELECT count(*) FROM users')" == '1' ]]
[[ "$(docker exec "$db" psql -U reachaid_owner -d reachaid_restore_test -Atc 'SELECT count(*) FROM services')" == '0' ]]
echo 'PASS: production image, HTTPS, secure cookies, empty directory, seed refusal, restart persistence and PostgreSQL/PostGIS restoration'
