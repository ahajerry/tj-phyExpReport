#!/usr/bin/env bash
# Exercise Git history and GitHub REST responses offline in a temporary repo.
set -euo pipefail
scripts=$(cd "$(dirname "$0")" && pwd)
objects=$(git -C "$scripts" rev-parse --path-format=absolute --git-path objects)
baseline=7f0e440dc6048090d27396cb7ec1b7ffce358c10
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
mkdir "$tmp/bin"
git init -q "$tmp/repo"
cd "$tmp/repo"
export GIT_ALTERNATE_OBJECT_DIRECTORIES=$objects GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=Fixture GIT_COMMITTER_NAME=Fixture GIT_AUTHOR_EMAIL=fixture@example.com GIT_COMMITTER_EMAIL=fixture@example.com
export FIXTURE_DIR=$tmp PATH="$tmp/bin:$PATH"
cat > "$tmp/bin/gh" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
[[ $1 == api ]]
case "$2" in
  repos/example/project/commits\?*) cat "$FIXTURE_DIR/page-${2##*&page=}.json" ;;
  repos/example/project/git/ref/tags/v261203.1) cat "$FIXTURE_DIR/ref.json" ;;
  repos/example/project/git/tags/abc) cat "$FIXTURE_DIR/tag.json" ;;
  *) exit 1 ;;
esac
SH
chmod +x "$tmp/bin/gh"
tree=$(git mktree < /dev/null)
commit() { git commit-tree "$tree" -m "$1" "${@:2}"; }
check() { bash "$scripts/check-commits.sh" "$1" example/project; }
tag_check() { bash "$scripts/check-release-tag.sh" v261203.1 example/project; }
reject() {
  if "$@" > "$tmp/error" 2>&1; then
    echo "Expected rejection from $*." >&2
    exit 1
  fi
}

main=$(commit $'feat(report)!: change PDF output\n\n任意语言的正文。' -p "$baseline")
side=$(commit 'ci: update CI checks' -p "$baseline")
merge=$(commit 'chore(merge): merge report changes (#1)' -p "$main" -p "$side")
git rev-list "$baseline..$merge" | jq -Rs 'split("\n") | map(select(length>0) | {sha:.,commit:{verification:{verified:true}}})' > "$tmp/verified.json"
cp "$tmp/verified.json" "$tmp/page-1.json"
check "$baseline"
check "$merge"
for title in '修复问题' 'feat: 更新报告' 'Merge pull request #1 from team/branch' 'other: add report' 'ci:  extra space' 'fix: trailing ' 'fix: 123'; do
  reject check "$(commit "$title" -p "$baseline")"
  grep -Eq 'title|description' "$tmp/error"
done
reject check "$(commit 'feat: unrelated history')"
grep -q 'must descend' "$tmp/error"

# The side-branch commit is reachable through the second parent of the merge.
jq --arg side "$side" 'map(if .sha == $side then .commit.verification.verified = false else . end)' "$tmp/verified.json" > "$tmp/page-1.json"
reject check "$merge"
grep -q "has not verified the signature on $side" "$tmp/error"
echo '[]' > "$tmp/page-1.json"
reject check "$merge"
grep -q 'did not return the expected commit' "$tmp/error"
jq -n --arg sha "$baseline" '[range(100) | {sha:$sha,commit:{verification:{verified:false}}}]' > "$tmp/page-1.json"
cp "$tmp/verified.json" "$tmp/page-2.json"
check "$merge"

git update-ref HEAD "$merge"
echo '{"object":{"type":"tag","sha":"abc"}}' > "$tmp/ref.json"
jq -n --arg sha "$merge" '{tag:"v261203.1",object:{type:"commit",sha:$sha},verification:{verified:true}}' > "$tmp/tag.json"
tag_check
sed -i 's/"verified": true/"verified": false/' "$tmp/tag.json"
reject tag_check
sed -i 's/"verified": false/"verified": true/' "$tmp/tag.json"
git update-ref HEAD "$side"
reject tag_check
echo '{"object":{"type":"commit","sha":"abc"}}' > "$tmp/ref.json"
reject tag_check
echo "Commit and release-tag policy fixtures passed."
