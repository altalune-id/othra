#!/usr/bin/env bash
# Runs the README quick start against a local image tag: Othra turns healthy and its one-time install link creates the owner.
set -euo pipefail

tag="${1:?usage: verify-compose-quickstart.sh <tag already built as ghcr.io/altalune-id/othra:<tag>>}"
port="${QUICKSTART_PORT:-5150}"
base="http://localhost:${port}"
root="$(cd "$(dirname -- "$0")/.." && pwd)"
dir="$(mktemp -d -t othra-quickstart.XXXXXX)"
cd "$dir"

compose() { docker compose -p othra-quickstart "$@"; }
cleanup() {
  if (($? != 0)); then
    compose ps -a || true
    compose logs --tail=80 | sed -E 's/token=[^" ]+/token=REDACTED/g' || true
  fi
  compose down -v --remove-orphans >/dev/null 2>&1 || true
  rm -rf "$dir"
}
trap cleanup EXIT

cp "$root/compose.yaml" compose.yaml
tar -czf - -C "$root/scripts" db | tar -xzf -
cp "$root/compose.env.example" .env
{
  echo "OTHRA_HTTP_STATE_SECRET=$(openssl rand -hex 32)"
  echo "OTHRA_SECRETS_ENCRYPTION_KEY=$(openssl rand -hex 32)"
  echo "POSTGRES_PASSWORD=$(openssl rand -hex 32)"
  echo "DB_MIGRATOR_PASSWORD=$(openssl rand -hex 32)"
  echo "DB_SERVICE_PASSWORD=$(openssl rand -hex 32)"
  echo "OTHRA_HTTP_BASE_URL=${base}"
} >>.env
sed -i.bak -e "s/^OTHRA_VERSION=.*/OTHRA_VERSION=${tag}/" -e "s/^OTHRA_PORT=.*/OTHRA_PORT=127.0.0.1:${port}/" .env

compose up -d --pull missing --wait --wait-timeout 300
curl -fsS "${base}/healthz"
echo
url="$(compose logs othra | grep -o "${base}/install?token=[^\" ]*" | head -n 1)"
# the one-time link trades its token for a cookie and redirects to the form
[[ "$(curl -fsSL -c jar -b jar -o page.html -w '%{http_code}' "$url")" == 200 ]]
grep -q 'name="org_name"' page.html
status="$(curl -sS -c jar -b jar -o page.html -w '%{http_code}' \
  --data-urlencode name=Ada --data-urlencode email=owner@example.com \
  --data-urlencode password=quartz-meadow-lantern-482 --data-urlencode org_name=Acme \
  "${base}/install")"
[[ "$status" == 303 ]]
curl -fsS -o /dev/null "${base}/p/system/.well-known/openid-configuration"

# the app's role must not get past row-level security, directly or through a role it belongs to
bypass="$(compose exec -T postgres psql -U postgres -d othra -qAtc "SELECT bool_or(rolsuper OR rolbypassrls) \
  FROM pg_roles WHERE pg_has_role('othra_service', oid, 'member')")"
[[ "$bypass" == f ]] || {
  echo "othra_service can bypass row-level security: ${bypass}"
  exit 1
}
echo "quick start OK"
