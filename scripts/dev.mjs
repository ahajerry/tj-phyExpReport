import { spawn } from "node:child_process"
import path from "node:path"
import { root } from "./backend.mjs"

if (process.platform !== "linux") throw new Error("请在 Linux 或 WSL 中运行 pnpm dev")
const children = new Set()
let closing = false

function stop(code) {
  if (closing) return
  closing = true
  process.exitCode = code
  for (const child of children) child.kill("SIGTERM")
}
for (const signal of ["SIGINT", "SIGTERM"]) process.once(signal, () => stop(0))

const port = process.env.REPORT_PORT || "8000"
const connected = await fetch(`http://127.0.0.1:${port}/api/health`, {
  signal: AbortSignal.timeout(1000),
}).then(
  () => true,
  () => false,
)
if (connected) throw new Error(`${port} 端口已有服务。请先停止该服务，或运行 pnpm dev:frontend`)

for (const entry of ["scripts/backend-watch.mjs", "node_modules/vite/bin/vite.js"]) {
  const child = spawn(process.execPath, [path.join(root, entry)], { cwd: root, stdio: "inherit" })
  children.add(child)
  child.once("error", (error) => {
    console.error(error.message)
    stop(1)
  })
  child.once("close", (code) => {
    children.delete(child)
    stop(code ?? 1)
  })
}
