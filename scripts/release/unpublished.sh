#!/usr/bin/env bash
# Fails unless <tag> has no release or a draft one: a published release cannot be rebuilt.
set -euo pipefail

tag=${1:?usage: unpublished.sh <tag>}
if out=$(gh release view "$tag" --json isDraft --jq .isDraft 2>&1); then
  [[ "$out" == true ]] && exit 0
  echo "$tag is already published; release a new version instead" >&2
  exit 1
fi
[[ "$out" == *"release not found"* ]] && exit 0
echo "cannot read the release of $tag: $out" >&2
exit 1
