// Real browser, MCP and offline PDF checks against a fresh, isolated instance.
import assert from "node:assert/strict"
import { execFileSync } from "node:child_process"
import { randomBytes, randomUUID } from "node:crypto"
import { mkdir, mkdtemp, readFile, rm, writeFile } from "node:fs/promises"
import { tmpdir } from "node:os"
import path from "node:path"
import { setTimeout as delay } from "node:timers/promises"
import { extractSource } from "./source-bundle.mjs"
import { checkImagePreviews } from "./test-image-previews.mjs"

const experimentId = "solid-ultrasound-defects"
const appImage = process.env.REPORT_TEST_IMAGE || "phyexp-report:local"
const qaImage = "phyexp-report:browser-qa"
const docker = (...args) => execFileSync("docker", args, { stdio: "inherit" })
const base = "http://127.0.0.1:8000"

async function harness() {
  const name = `phyexp-browser-${randomUUID()}`
  const evidence = await mkdtemp(path.join(tmpdir(), "phyexp-browser-"))
  let started = false
  try {
    docker("build", "--target", "browser-qa", "-t", qaImage, ".")
    docker(
      "run",
      "-d",
      "--network",
      "none",
      "--name",
      name,
      "--init",
      "-e",
      "REPORT_MCP_GUESTS=1",
      "-e",
      "REPORT_COOKIE_SECURE=0",
      appImage,
    )
    started = true
    docker(
      "run",
      "--rm",
      "--init",
      "--shm-size=512m",
      "--network",
      `container:${name}`,
      "--user",
      `${process.getuid()}:${process.getgid()}`,
      "-e",
      "HOME=/tmp",
      "-v",
      `${evidence}:/evidence`,
      qaImage,
      "scripts/test-browser-docker.mjs",
      "--inside",
    )
    for (const channel of ["web", "mcp"]) {
      const dir = path.join(evidence, channel)
      docker(
        "run",
        "--rm",
        "--network",
        "none",
        "--user",
        `${process.getuid()}:${process.getgid()}`,
        "--entrypoint",
        "typst",
        "-v",
        `${dir}:/source`,
        "-w",
        "/source",
        appImage,
        "compile",
        "--root",
        ".",
        "--creation-timestamp",
        "0",
        "--jobs",
        "1",
        "--ignore-system-fonts",
        "--font-path",
        "/usr/share/fonts/phyexp",
        "report.typ",
        "offline.pdf",
      )
      assert.deepEqual(
        await readFile(path.join(dir, "offline.pdf")),
        await readFile(path.join(dir, "download.pdf")),
      )
    }
    console.log("网页与 MCP 生成的报告均可从下载的源码离线复现。")
  } finally {
    try {
      if (started) docker("rm", "-fv", name)
    } finally {
      await rm(evidence, { recursive: true, force: true })
    }
  }
}

async function saveArtifacts(channel, pdf, zip) {
  const dir = path.join("/evidence", channel)
  assert.equal(pdf.subarray(0, 5).toString(), "%PDF-")
  await mkdir(dir, { recursive: true })
  const entries = await extractSource(zip, dir)
  assert.ok(entries.includes("original_01.jpg"), "normalized attachment must be in source")
  const data = JSON.parse(await readFile(path.join(dir, "data.json"), "utf8"))
  assert.equal(data.data.steel_thickness_mm[0], "29.50")
  await writeFile(path.join(dir, "download.pdf"), pdf)
}

async function browserTest(sample) {
  const { chromium } = await import("playwright")
  const browser = await chromium.launch()
  try {
    const page = await browser.newPage({ baseURL: base })
    page.setDefaultTimeout(15000)
    await page.goto(`/experiments/${experimentId}`)
    await checkImagePreviews(page)
    await page.getByLabel("实验数据 JSON").fill(JSON.stringify({ ...sample.data, ...sample.parameters }))
    await page.getByRole("button", { name: "导入数据" }).click()
    const steel = page.locator("table input").first()
    assert.equal(await steel.inputValue(), "29.50")
    await steel.fill("29.51")
    await page.reload()
    assert.equal(await steel.inputValue(), "29.51")
    await steel.fill("29.50")
    await page
      .locator('input[type="file"][accept*="image"]')
      .setInputFiles("server/testdata/images/sample.png")
    await page.getByRole("button", { name: "生成实验报告" }).click()
    await page.waitForURL("**/reports/*")
    const files = []
    for (const label of ["下载 PDF", "下载 Typst 源码"]) {
      const link = page.getByRole("link", { name: label, exact: true })
      await link.waitFor({ timeout: 150000 })
      const download = page.waitForEvent("download")
      await link.click()
      files.push(await readFile(await (await download).path()))
    }
    await saveArtifacts("web", ...files)
    await page.goto("/stats")
    await page.getByRole("heading", { name: /统计/ }).first().waitFor()
  } finally {
    await browser.close()
  }
}

async function mcpTest(sample) {
  const authorization = `Bearer ${randomBytes(32).toString("hex")}`
  const enrolled = await fetch(`${base}/api/mcp/guest`, { method: "POST", headers: { authorization } })
  assert.equal(enrolled.status, 204)
  let id = 0
  async function rpc(method, params) {
    const reply = await fetch(`${base}/mcp`, {
      method: "POST",
      headers: {
        authorization,
        "Content-Type": "application/json",
        Accept: "application/json, text/event-stream",
        "MCP-Protocol-Version": "2025-11-25",
      },
      body: JSON.stringify({ jsonrpc: "2.0", id: ++id, method, params }),
    })
    assert.ok(reply.ok, await reply.clone().text())
    const { result, error } = await reply.json()
    assert.ok(result && !result.isError, JSON.stringify(error ?? result))
    return result
  }
  const call = async (name, args) => (await rpc("tools/call", { name, arguments: args })).structuredContent
  await rpc("initialize", {
    protocolVersion: "2025-11-25",
    capabilities: {},
    clientInfo: { name: "phyexp-test", version: "1" },
  })
  assert.equal((await rpc("tools/list", {})).tools.length, 3)
  const form = new FormData()
  form.append(
    "image",
    new Blob([await readFile("server/testdata/images/sample.jpg")], { type: "image/jpeg" }),
    "scan.jpg",
  )
  const upload = await fetch(`${base}/api/mcp/uploads`, {
    method: "POST",
    headers: { authorization },
    body: form,
  })
  assert.equal(upload.status, 201, await upload.clone().text())
  const args = {
    requestId: randomUUID(),
    experimentId,
    input: { kind: "flat_json", readings: { ...sample.data, ...sample.parameters } },
    imageUploadIds: [(await upload.json()).uploadId],
  }
  const [first, replay] = await Promise.all([call("submit_report", args), call("submit_report", args)])
  assert.match(first.id, /^[0-9a-f]{32}$/)
  assert.equal(replay.id, first.id)
  for (let i = 0; i < 150; i++) {
    const state = await call("get_report_status", { jobId: first.id })
    assert.notEqual(state.status, "failed", state.error)
    if (state.status === "done") {
      const files = []
      for (const kind of ["pdf", "source"]) {
        const result = await fetch(base + state.artifacts[kind].path, { headers: { authorization } })
        assert.ok(result.ok)
        files.push(Buffer.from(await result.arrayBuffer()))
      }
      await saveArtifacts("mcp", ...files)
      return
    }
    await delay(1000)
  }
  throw new Error("MCP 报告生成超时")
}

if (process.argv.includes("--inside")) {
  for (let i = 0; i < 60; i++) {
    if (
      await fetch(`${base}/api/health`).then(
        (r) => r.ok,
        () => false,
      )
    )
      break
    await delay(500)
  }
  const fixture = JSON.parse(await readFile("server/testdata/web-samples.json", "utf8"))[experimentId]
  await browserTest(fixture)
  await mcpTest(fixture)
} else {
  await harness()
}
