#!/usr/bin/env bash
set -euo pipefail
tag=${1:?expected a formal release tag}
repository=${2:-${GITHUB_REPOSITORY:?pass the GitHub owner/repository}}
[[ $tag =~ ^v[0-9]{6}\.[1-9][0-9]*$ ]]
head=$(git rev-parse HEAD)
tag_object=$(gh api "repos/$repository/git/ref/tags/$tag" | jq -er '.object | select(.type == "tag") | .sha') || {
  echo "$tag must be an annotated tag on GitHub." >&2
  exit 1
}
if ! gh api "repos/$repository/git/tags/$tag_object" | jq -e --arg tag "$tag" --arg head "$head" \
    '.tag == $tag and .object.type == "commit" and .object.sha == $head and .verification.verified == true' > /dev/null; then
  echo "GitHub must verify the signature on $tag and its target must be $head." >&2
  exit 1
fi
