#!/usr/bin/env bash
# Writes the release files for <tag> into bin/release: the starter env pinned to its line, and the database scripts.
set -euo pipefail

v=${1:?usage: assets.sh <tag>}
v=${v#v}
case "$v" in
  *-*) pin="$v" ;;
  *) pin="${v%.*}" ;;
esac
mkdir -p bin/release
sed "s/^OTHRA_VERSION=.*/OTHRA_VERSION=${pin}/" compose.env.example > bin/release/compose.env.example
grep -qx "OTHRA_VERSION=${pin}" bin/release/compose.env.example
tar -czf bin/release/othra-db.tar.gz -C scripts db
