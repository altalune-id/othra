#!/usr/bin/env bash
# Reads the repository's tags on stdin and says whether <tag> is the newest release, overall and in its X.Y line.
set -euo pipefail

tag=${1:?usage: line.sh <tag> < tags}
if [[ ! "$tag" =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-.+)?$ ]]; then
  echo "not a release tag: $tag" >&2
  exit 1
fi

stable=$(grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | sort -V || true)
line=${tag%.*}
newest=$(tail -n 1 <<<"$stable")
line_newest=$(grep -E "^${line//./\\.}\.[0-9]+$" <<<"$stable" | tail -n 1 || true)

echo "newest=$([[ "$newest" == "$tag" ]] && echo true || echo false)"
echo "line_newest=$([[ "$line_newest" == "$tag" ]] && echo true || echo false)"
