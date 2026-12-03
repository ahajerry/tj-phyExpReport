#!/usr/bin/env bash
# Runs on the tag checkout. The release workflow serializes runs per tag.
set -euo pipefail
tag=${1:?expected vYYMMDD.N}
repo=${GITHUB_REPOSITORY:?missing repository}
commit=$(git rev-parse HEAD)
image="ghcr.io/${repo,,}"
ref="$image:$tag"
archive="phyexp-report-$tag-linux-amd64.tar.gz"
out=$(mktemp -d)
trap 'rm -rf -- "$out"' EXIT
bash scripts/release-metadata.sh "$tag" "$out/notes.md"
if bash scripts/release-complete.sh "$tag"; then exit 0; else test "$?" = 1; fi
git archive --format=zip --mtime="$(git show -s --format=%cI HEAD)" \
  --prefix=phyexp-report/ --output="$out/phyexp-report.zip" HEAD:.dsh/skills/phyexp-report

export DOCKER_CONFIG="$out/.docker"
mkdir -m 700 "$DOCKER_CONFIG"
printf '%s' "${GH_TOKEN:?missing GitHub token}" | docker login ghcr.io -u "$GITHUB_ACTOR" --password-stdin
if docker manifest inspect "$ref" > /dev/null 2>"$out/registry-error"; then
  docker pull --platform linux/amd64 "$ref"
  test "$(docker image inspect --format '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$ref")" = "$commit"
else
  # GHCR may deny the initial manifest read before this package exists.
  if ! grep -Eiq 'manifest unknown|no such manifest|name unknown|not found' "$out/registry-error"; then
    owner_type=$(gh api "repos/$repo" --jq .owner.type)
    owner_route=users
    if [[ $owner_type == Organization ]]; then owner_route=orgs; fi
    package="${repo##*/}"
    if gh api "$owner_route/${repo%/*}/packages/container/${package,,}" > /dev/null 2>"$out/package-error" ||
       ! grep -Eq 'HTTP 404' "$out/package-error"; then
      cat "$out/registry-error" >&2
      exit 1
    fi
  fi
  docker build --platform linux/amd64 -t "$ref" \
    --label "org.opencontainers.image.source=https://github.com/$repo" \
    --label "org.opencontainers.image.revision=$commit" \
    --label "org.opencontainers.image.version=$tag" .
  docker push "$ref"
  docker pull --platform linux/amd64 "$ref"
fi
digest_ref=$(docker image inspect --format '{{range .RepoDigests}}{{println .}}{{end}}' "$ref" | awk -F@ -v name="$image" '$1==name {print;exit}')
test "${digest_ref%@*}" = "$image"
[[ ${digest_ref#*@} =~ ^sha256:[0-9a-f]{64}$ ]]

docker image save "$ref" | gzip -n -1 > "$out/$archive"
(cd "$out" && sha256sum "$archive" phyexp-report.zip > SHA256SUMS && sha256sum --check SHA256SUMS)
mkdir "$out/anonymous"
if DOCKER_CONFIG="$out/anonymous" docker manifest inspect "$digest_ref" > /dev/null 2>&1; then
  visibility="已验证匿名访问 GHCR 镜像。"
else
  visibility="GHCR 匿名访问未验证。可以从下方附件加载相同的生产镜像。"
fi
cat >> "$out/notes.md" <<NOTES

## 发布产物

提交 \`$commit\`。生产镜像为 Linux amd64。$visibility

\`\`\`sh
docker pull $digest_ref
\`\`\`

下载 \`$archive\`、\`phyexp-report.zip\` 和 \`SHA256SUMS\` 到同一目录，可校验并导入镜像。

\`\`\`sh
sha256sum --check SHA256SUMS
docker load --input $archive
\`\`\`
NOTES
if ! gh release view "$tag" --repo "$repo" --json isDraft --jq .isDraft > "$out/draft"; then
  gh release create "$tag" --repo "$repo" --verify-tag --draft --title "$tag" --notes-file "$out/notes.md"
elif ! grep -qx true "$out/draft"; then
  echo "版本 $tag 已公开，不能覆盖已发布的文件" >&2
  exit 1
fi
gh release upload "$tag" "$out/$archive" "$out/phyexp-report.zip" "$out/SHA256SUMS" --clobber --repo "$repo"
gh release edit "$tag" --repo "$repo" --title "$tag" --notes-file "$out/notes.md" --draft=false
