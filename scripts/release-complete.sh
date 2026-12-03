#!/usr/bin/env bash
# Exit 0 for a complete public release, 1 for a missing/draft release, 2 for a conflicting public release.
set -euo pipefail
tag=${1:?missing tag}
if ! release=$(gh release view "$tag" --repo "$GITHUB_REPOSITORY" --json isDraft,assets,body); then
  exit 1
fi
if jq -e .isDraft <<< "$release" > /dev/null; then exit 1; fi
if ! jq -e --arg name "phyexp-report-$tag-linux-amd64.tar.gz" --arg head "$(git rev-parse HEAD)" \
    '(.body | contains($head)) and ([.assets[] | select(.state == "uploaded") | .name] | contains(["SHA256SUMS","phyexp-report.zip",$name]))' \
    <<< "$release" > /dev/null; then
  echo "已公开版本的提交或附件不完整，请检查 $tag" >&2
  exit 2
fi
