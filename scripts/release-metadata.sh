#!/usr/bin/env bash
# Validate a release checkout and extract exactly its Markdown section.
set -euo pipefail
tag=${1:?expected vYYMMDD.N}
notes=${2:?expected release notes output path}
[[ $tag =~ ^v[0-9]{6}\.[1-9][0-9]*$ ]]
head=$(git rev-parse HEAD)
test "$(git rev-parse --verify "refs/tags/$tag^{commit}")" = "$head"
node --input-type=module - "$tag" "$notes" <<'JS'
import {readFileSync, writeFileSync} from "node:fs"
const [, , tag, output] = process.argv
const {version} = JSON.parse(readFileSync("package.json","utf8"))
if (version !== tag.slice(1) + ".0") throw Error("tag 与 package.json 版本不匹配")
const lines = readFileSync("CHANGELOG.md","utf8").replaceAll("\r\n","\n").split("\n")
const heading = "## " + tag
if (lines.filter(line => line.trimEnd() === heading).length !== 1) throw Error("CHANGELOG 须有唯一的版本二级标题 " + heading)
const section = lines.slice(lines.findIndex(line => line.trimEnd() === heading) + 1)
const end = section.findIndex(line => /^##\s/.test(line))
const text = section.slice(0, end < 0 ? section.length : end).join("\n").trim()
if (!text) throw Error("版本更新说明为空")
writeFileSync(output, text + "\n")
JS
