#!/usr/bin/env bash
# Check every commit reachable from the target that was not in v1130.
set -euo pipefail
export LC_ALL=C
baseline=7f0e440dc6048090d27396cb7ec1b7ffce358c10
head=$(git rev-parse --verify --end-of-options "${1:-HEAD}^{commit}")
repository=${2:-${GITHUB_REPOSITORY:?pass the GitHub owner/repository}}
if ! git merge-base --is-ancestor "$baseline" "$head"; then
  echo "Commit $head must descend from the historical v1130 commit $baseline." >&2
  exit 1
fi

commits=$(git rev-list --reverse --topo-order "$baseline..$head" --)
if [[ -z $commits ]]; then
  echo "No commits after v1130 to verify."
  exit 0
fi

type='(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)'
scope='(\([a-z0-9][a-z0-9._/-]*\))?'
declare -A pending
while IFS= read -r sha; do
  message=$(git log -1 --format=%B "$sha" --)
  title=${message%%$'\n'*}
  if ! [[ $title =~ ^$type$scope!?:\ ([[:graph:]][[:print:]]*)$ ]]; then
    echo "$sha has an invalid Conventional Commits title." >&2
    exit 1
  fi
  description=${BASH_REMATCH[3]}
  if [[ $description == *' ' || ! $description =~ [A-Za-z] ]]; then
    echo "$sha needs an English description with no trailing space." >&2
    exit 1
  fi
  pending[$sha]=1
done <<< "$commits"

# GitHub's commit list includes the verification verdict for each SHA. Match
# by object ID so merges, clock skew and pagination cannot hide a candidate.
total=${#pending[@]}
for ((page=1; ; page++)); do
  data=$(gh api "repos/$repository/commits?sha=$head&per_page=100&page=$page")
  count=$(jq -er 'if type == "array" then length else error("expected commits") end' <<< "$data")
  rows=$(jq -r '.[] | [.sha, (.commit.verification.verified == true)] | @tsv' <<< "$data")
  while IFS=$'\t' read -r sha verified; do
    if [[ $sha =~ ^[0-9a-f]{40}$ && -n ${pending[$sha]:-} ]]; then
      if [[ $verified != true ]]; then
        echo "GitHub has not verified the signature on $sha." >&2
        exit 1
      fi
      unset 'pending[$sha]'
    fi
  done <<< "$rows"
  if (( ${#pending[@]} == 0 )); then break; fi
  if (( count < 100 )); then
    printf 'GitHub did not return the expected commit %s.\n' "${!pending[@]}" >&2
    exit 1
  fi
done
echo "Verified the titles and GitHub signatures of $total commit(s) after v1130."
