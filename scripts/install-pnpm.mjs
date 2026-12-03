import { createHash } from "node:crypto"
import { readFileSync, writeFileSync } from "node:fs"

// Bootstrap the native tool before pnpm is available to read its own lockfile.
const { packageManager } = JSON.parse(readFileSync("package.json", "utf8"))
const version = /^pnpm@(\d+\.\d+\.\d+)$/.exec(packageManager)?.[1]
if (!version) throw new Error("Expected a pinned pnpm version in packageManager")
const pkg = `exe.linux-${process.arch}`
const key = `  '@pnpm/${pkg}@${version}':\n`
const lock = readFileSync("pnpm-lock.yaml", "utf8")
const block = lock.split(key)[1]
const expected = /^ {4}resolution: \{integrity: sha512-([A-Za-z0-9+/=]+)\}/.exec(block || "")?.[1]
if (!expected) throw new Error(`Missing checksum for @pnpm/${pkg}@${version}`)
const registry = process.env.NPM_REGISTRY || "https://registry.npmjs.org"
const response = await fetch(`${registry.replace(/\/$/, "")}/@pnpm/${pkg}/-/${pkg}-${version}.tgz`)
if (!response.ok) throw new Error(`Download pnpm: HTTP ${response.status}`)
const data = Buffer.from(await response.arrayBuffer())
if (createHash("sha512").update(data).digest("base64") !== expected)
  throw new Error("Invalid pnpm release digest")
writeFileSync("/tmp/pnpm.tgz", data)
