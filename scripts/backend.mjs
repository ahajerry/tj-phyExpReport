import { spawn } from "node:child_process"
import { createHash } from "node:crypto"
import { mkdir, readdir, readFile } from "node:fs/promises"
import path from "node:path"
import { fileURLToPath } from "node:url"

export const root = fileURLToPath(new URL("../", import.meta.url))
export const devEnv = {
  ...process.env,
  REPORT_DATA_DIR: process.env.REPORT_DATA_DIR || path.join(root, "output", "dev-data"),
}
export const binary = process.env.REPORT_DEV_BINARY || path.join(root, "output", "backend-go", "reportd")
export async function expectedRevision(sourceDir = path.join(root, "server")) {
  const digest = createHash("sha256")
  async function walk(dir) {
    for (const entry of (await readdir(dir, { withFileTypes: true })).sort((a, b) =>
      a.name.localeCompare(b.name),
    )) {
      if (entry.name === "testdata" || entry.name === ".git" || entry.name.endsWith("_test.go")) continue
      const filename = path.join(dir, entry.name)
      if (entry.isDirectory()) await walk(filename)
      else {
        digest.update(path.relative(sourceDir, filename).split(path.sep).join("/")).update("\0")
        digest.update(await readFile(filename)).update("\0")
      }
    }
  }
  await walk(sourceDir)
  return digest.digest("hex")
}
export async function buildBackend(revision, { signal } = {}) {
  revision ??= await expectedRevision()
  await mkdir(path.dirname(binary), { recursive: true })
  await new Promise((resolve, reject) => {
    const child = spawn(
      "go",
      ["build", "-trimpath", "-ldflags", `-X main.revision=${revision}`, "-o", binary, "./cmd/reportd"],
      {
        cwd: path.join(root, "server"),
        stdio: "inherit",
        signal,
      },
    )
    child.on("error", reject)
    child.on("exit", (code) => (code === 0 ? resolve() : reject(new Error(`Go 构建失败：${code}`))))
  })
  return binary
}
if (process.argv[1] && path.resolve(process.argv[1]) === fileURLToPath(import.meta.url)) {
  try {
    await buildBackend()
    if (!process.argv.includes("--build-only")) {
      const args = process.argv.slice(2)
      const child = spawn(binary, args, {
        cwd: root,
        stdio: "inherit",
        env: args.includes("development") ? devEnv : process.env,
      })
      for (const signal of ["SIGINT", "SIGTERM"]) process.on(signal, () => child.kill(signal))
      child.on("error", (error) => {
        console.error(error)
        process.exitCode = 1
      })
      child.on("exit", (code) => {
        process.exitCode = code ?? 0
      })
    }
  } catch (error) {
    console.error(error)
    process.exitCode = 1
  }
}
