#!/usr/bin/env bash
# Checks line.sh, unpublished.sh and the deploy poll in ../deploy/railway.sh against fixed inputs and stubbed gh and Railway.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
failed=0

expect() {
  if [[ "$2" != "$3" ]]; then
    echo "FAIL $1: got '$2', want '$3'" >&2
    failed=1
  fi
}

tags=$'v0.1.0\nv0.1.1\nv0.1.10\nv0.1.9\nv0.2.0\nv0.2.1\nv0.10.0\nv1.0.0-rc.1'
line() { printf '%s\n' "$tags" | "$here/line.sh" "$1" | tr '\n' ' '; }

expect "newest release" "$(line v0.10.0)" "newest=true line_newest=true "
expect "newest patch of an older line" "$(line v0.1.10)" "newest=false line_newest=true "
expect "older patch of an older line" "$(line v0.1.9)" "newest=false line_newest=false "
expect "older patch of a newer line" "$(line v0.2.0)" "newest=false line_newest=false "
expect "prerelease" "$(line v1.0.0-rc.1)" "newest=false line_newest=false "
expect "not a tag" "$("$here/line.sh" latest </dev/null 2>/dev/null || echo refused)" "refused"

stub="$(mktemp -d)"
trap 'rm -rf "$stub"' EXIT
cat > "$stub/gh" <<'STUB'
#!/usr/bin/env bash
echo "$STUB_GH_OUT"
exit "$STUB_GH_RC"
STUB
chmod +x "$stub/gh"

build() {
  if PATH="$stub:$PATH" STUB_GH_OUT="$1" STUB_GH_RC="$2" "$here/unpublished.sh" v0.1.0 >/dev/null 2>&1; then
    echo ok
  else
    echo refused
  fi
}

expect "a draft release can be built" "$(build true 0)" ok
expect "a tag without a release can be built" "$(build 'release not found' 1)" ok
expect "a published release is not rebuilt" "$(build false 0)" refused
expect "an unreadable release is not rebuilt" "$(build 'HTTP 502' 1)" refused

cat > "$stub/curl" <<'STUB'
#!/usr/bin/env bash
body="${*: -1}"
case "$body" in
  *projectToken*) echo '{"data":{"projectToken":{"projectId":"p","environmentId":"e"}}}' ;;
  *'project(id'*) echo '{"data":{"project":{"services":{"edges":[{"node":{"id":"s","name":"othra"}}]}}}}' ;;
  *serviceInstanceUpdate*) echo '{"data":{"serviceInstanceUpdate":true}}' ;;
  *serviceInstanceDeployV2*) echo '{"data":{"serviceInstanceDeployV2":"d"}}' ;;
  *'deployment(id'*)
    n=$(($(cat "$STUB_DIR/n" 2>/dev/null || echo 0) + 1))
    echo "$n" > "$STUB_DIR/n"
    status=$(cut -d' ' -f"$n" <<<"$STUB_STATUSES")
    [[ "$status" == error ]] && exit 22
    echo "{\"data\":{\"deployment\":{\"status\":\"${status:-DEPLOYING}\"}}}"
    ;;
esac
STUB
chmod +x "$stub/curl"

deploy() {
  rm -f "$stub/n"
  if PATH="$stub:$PATH" STUB_DIR="$stub" STUB_STATUSES="$1" RAILWAY_TOKEN=t RAILWAY_POLL_SECONDS=0 RAILWAY_POLLS=5 \
    bash "$here/../deploy/railway.sh" othra ghcr.io/x/othra:0.1.0 >/dev/null 2>&1; then
    echo ok
  else
    echo failed
  fi
}

expect "deploy succeeds after building" "$(deploy 'BUILDING DEPLOYING SUCCESS')" ok
expect "deploy survives one failed poll" "$(deploy 'error SUCCESS')" ok
expect "deploy fails" "$(deploy 'BUILDING FAILED')" failed
expect "deploy crashes" "$(deploy 'DEPLOYING CRASHED')" failed
expect "deploy never finishes" "$(deploy 'BUILDING')" failed

[[ "$failed" == 0 ]] && echo "release scripts OK"
exit "$failed"
