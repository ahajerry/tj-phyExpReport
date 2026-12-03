// Read only the explicit local course archive; never visits report-data.

import { createHash } from "node:crypto"
import { readFile, stat, writeFile } from "node:fs/promises"
import path from "node:path"

const root = path.resolve("output/chapter9-sources")
const entries = JSON.parse(await readFile(path.join(root, "index.json"), "utf8"))
const results = []
for (const entry of entries) {
  if (!/^9\.\d+(?:-[a-z]+)?$/.test(entry.section)) throw new Error("unexpected course archive directory")
  const dir = path.join(root, entry.section)
  const index = JSON.parse(await readFile(path.join(dir, "index.json"), "utf8"))
  const files = []
  const missing = []
  for (const page of index.pages) {
    if (path.basename(page.file) !== page.file || !/\.(png|jpg)$/.test(page.file))
      throw new Error("unexpected source filename")
    try {
      const full = path.join(dir, page.file)
      if (!(await stat(full)).isFile()) throw new Error("not a file")
      const bytes = await readFile(full)
      if (
        !(
          (bytes[0] === 0xff && bytes[1] === 0xd8) ||
          bytes.subarray(0, 8).equals(Buffer.from([137, 80, 78, 71, 13, 10, 26, 10]))
        )
      )
        throw new Error("invalid image header")
      files.push({
        file: page.file,
        bytes: bytes.length,
        sha256: createHash("sha256").update(bytes).digest("hex"),
      })
    } catch (error) {
      missing.push({ file: page.file, error: error.message })
    }
  }
  const ocr = await readFile(path.join(dir, "ocr.txt"), "utf8").catch(() => "")
  results.push({
    section: entry.section,
    expectedPages: entry.pages,
    indexedPages: index.pages.length,
    sequencePreviouslyVerified: entry.sequence_verified,
    partialArchive: entry.section.endsWith("-partial"),
    availablePages: files.length,
    ocrPageHeadings: (ocr.match(/^## /gm) ?? []).length,
    duplicateImageHashes: files.length - new Set(files.map((f) => f.sha256)).size,
    missing,
    files,
  })
}
await writeFile(path.join(root, "audit.json"), JSON.stringify({ sections: results }, null, 2) + "\n")
const available = results.reduce((n, r) => n + r.availablePages, 0)
const missing = results.reduce((n, r) => n + r.missing.length, 0)
console.log(
  `${results.length} archived document groups; ${available} readable image headers; ${missing} missing/invalid files`,
)
console.log(
  "This checks local integrity only; unverified order and supplementary course documents still require review.",
)
if (
  missing ||
  results.some((r) => r.indexedPages !== r.expectedPages || r.ocrPageHeadings !== r.indexedPages)
)
  process.exitCode = 1
