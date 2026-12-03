import { readFileSync, writeFileSync } from "node:fs"
import { chapter9Experiments } from "../src/chapter9-experiments.ts"
import { buildImportPrompt } from "../src/lib/experiment-data.ts"
import { structuredExperiments } from "../src/structured-experiments.ts"

const target = new URL("../server/internal/httpapi/mcp-catalog.json", import.meta.url)
const catalog = structuredExperiments.map((experiment) => ({
  ...experiment,
  ocrPrompt: buildImportPrompt(experiment),
}))
const content = JSON.stringify(catalog, null, 2) + "\n"
if (process.argv.includes("--check")) {
  if (readFileSync(target, "utf8").replaceAll("\r\n", "\n") !== content) {
    throw new Error("MCP 实验目录已过期，请运行 node scripts/mcp-catalog.mjs")
  }
} else {
  writeFileSync(target, content)
}
const chapterTarget = new URL("../server/internal/experiments/chapter9-specs.json", import.meta.url)
const chapterContent = JSON.stringify(chapter9Experiments, null, 2) + "\n"
if (process.argv.includes("--check")) {
  if (readFileSync(chapterTarget, "utf8").replaceAll("\r\n", "\n") !== chapterContent)
    throw new Error("第九章字段目录已过期，请运行 node scripts/mcp-catalog.mjs")
} else writeFileSync(chapterTarget, chapterContent)
