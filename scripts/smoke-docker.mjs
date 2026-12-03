// Uses a disposable container and volume. Never mounts the user's .report-data.

import assert from "node:assert/strict"
import { execFileSync, spawnSync } from "node:child_process"
import { createHash } from "node:crypto"
import { mkdir, readFile, writeFile } from "node:fs/promises"
import { setTimeout as delay } from "node:timers/promises"
import { fileURLToPath } from "node:url"
import { extractSource } from "./source-bundle.mjs"

const useCompose = process.argv.includes("--compose")
const chapter9Only = process.argv.includes("--chapter9")
const image = process.env.REPORT_TEST_IMAGE || "phyexp-report:local"
if (useCompose && process.env.REPORT_TEST_IMAGE)
  throw new Error("Compose mode uses the image configured in compose.yaml")
const name = `phyexp-smoke-${process.pid}-${Date.now()}`
const volume = `${name}-data`
const docker = (...args) => execFileSync("docker", args, { encoding: "utf8", timeout: 120000 }).trim()
const compose = (...args) =>
  execFileSync("docker", ["compose", "--env-file", "/dev/null", "-f", "compose.yaml", "-p", name, ...args], {
    cwd: fileURLToPath(new URL("../", import.meta.url)),
    env: { ...process.env, REPORT_BIND: "127.0.0.1", REPORT_PUBLIC_PORT: "0", REPORT_COOKIE_SECURE: "0" },
    encoding: "utf8",
    timeout: 120000,
  }).trim()
const fixtures = new URL("../server/testdata/", import.meta.url)
const output = new URL(useCompose ? "../output/compose-smoke/" : "../output/docker-smoke/", import.meta.url)
await mkdir(output, { recursive: true })
let cookie
let base
let started = false
let container = name
const results = []
// All identities belong to this disposable synthetic run. Keep production's
// per-user quota intact while the complete experiment/variant suite grows.
const reportOwners = new Map()
let identityReports = 0
const hash = (data) => createHash("sha256").update(data).digest("hex")
async function request(path, options = {}, identity = true) {
  const response = await fetch(`${base}${path}`, {
    ...options,
    headers: { ...(identity && cookie ? { Cookie: cookie } : {}), ...options.headers },
    signal: AbortSignal.timeout(90000),
  })
  if (identity && response.headers.get("set-cookie"))
    cookie = response.headers.get("set-cookie").split(";")[0]
  return response
}
async function waitReady() {
  for (let i = 0; i < 120; i++) {
    try {
      if ((await request("/api/health")).ok) return
    } catch {
      /* startup */
    }
    await delay(250)
  }
  throw new Error("Container did not become ready")
}
async function complete(payload, label, images = []) {
  if (identityReports >= 40) {
    cookie = undefined
    assert.equal((await request("/api/reports/session")).status, 200)
    identityReports = 0
  }
  const start = performance.now()
  let options
  if (images.length) {
    const form = new FormData()
    form.append("payload", JSON.stringify(payload))
    for (const filename of images)
      form.append("images", new Blob([await readFile(new URL(`images/${filename}`, fixtures))]), filename)
    options = { method: "POST", headers: { "X-Report-Request": "1" }, body: form }
  } else
    options = {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    }
  const submitted = await request("/api/reports/jobs", options)
  assert.equal(submitted.status, 202, await submitted.clone().text())
  let job = await submitted.json()
  const deadline = Date.now() + 300000
  while (!["done", "failed"].includes(job.status) && Date.now() < deadline) {
    await delay(500)
    const response = await request(`/api/reports/jobs/${job.id}`)
    assert.equal(response.status, 200)
    job = await response.json()
  }
  assert.equal(job.status, "done", JSON.stringify(job))
  identityReports++
  reportOwners.set(job.id, cookie)
  const otherOwner = [...reportOwners.values()].find((owner) => owner !== cookie)
  if (otherOwner) {
    for (const suffix of ["download", "source"]) {
      assert.equal(
        (await request(`/api/reports/jobs/${job.id}/${suffix}`, { headers: { Cookie: otherOwner } }, false))
          .status,
        404,
      )
    }
  }
  const elapsedMs = Math.round(performance.now() - start)
  const response = await request(`/api/reports/jobs/${job.id}/download`)
  assert.equal(response.status, 200)
  const pdf = Buffer.from(await response.arrayBuffer())
  assert.equal(pdf.subarray(0, 5).toString(), "%PDF-")
  assert.equal((await request(`/api/reports/jobs/${job.id}/download`, {}, false)).status, 404)
  await writeFile(new URL(`${label}.pdf`, output), pdf)
  const source = await request(`/api/reports/jobs/${job.id}/source`)
  assert.equal(source.status, 200)
  assert.match(source.headers.get("content-type"), /^application\/zip/)
  assert.match(source.headers.get("content-disposition"), /-report-source\.zip/)
  assert.match(source.headers.get("cache-control"), /no-store/)
  assert.equal((await request(`/api/reports/jobs/${job.id}/source`, {}, false)).status, 404)
  const zip = Buffer.from(await source.arrayBuffer())
  await writeFile(new URL(`${label}.zip`, output), zip)
  const directory = fileURLToPath(new URL(`sources/${label}/`, output))
  const entries = await extractSource(zip, directory)
  assert.equal(entries.filter((name) => /^original_\d+\.jpg$/.test(name)).length, images.length)
  // No application, data volume or network is available to this compilation.
  const compilation = spawnSync(
    "docker",
    [
      "run",
      "--rm",
      "--network",
      "none",
      "--user",
      `${process.getuid?.() ?? 10001}:${process.getgid?.() ?? 10001}`,
      "--mount",
      `type=bind,src=${directory},dst=/source`,
      "--workdir",
      "/source",
      "--entrypoint",
      "typst",
      image,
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
      "recompiled.pdf",
    ],
    { encoding: "utf8", timeout: 120000 },
  )
  if (compilation.error) throw compilation.error
  assert.equal(compilation.status, 0, compilation.stderr)
  assert.doesNotMatch(
    compilation.stderr,
    /warning:/,
    "offline compilation must have no layout or font warnings",
  )
  assert.equal(
    hash(await readFile(`${directory}/recompiled.pdf`)),
    hash(pdf),
    "offline source must reproduce the PDF",
  )
  results.push({
    label,
    id: job.id,
    bytes: pdf.length,
    sourceBytes: zip.length,
    imageCount: job.imageCount,
    elapsedMs,
    pdfSHA256: hash(pdf),
    sourceSHA256: hash(zip),
    offlineRecompile: "identical",
  })
  console.log(
    `${label}: PDF ${pdf.length} bytes; source ${zip.length} bytes; ${elapsedMs} ms; offline recompile identical`,
  )
  return job
}
try {
  if (useCompose) {
    started = true // Also clean up resources if up fails partway through.
    compose("up", "-d", "--no-build", "--wait", "--wait-timeout", "90")
    container = compose("ps", "-q", "app")
    assert.ok(container)
    assert.equal(docker("inspect", "--format", "{{.State.Health.Status}}", container), "healthy")
  } else {
    docker("volume", "create", volume)
    docker(
      "run",
      "-d",
      "--name",
      name,
      "--init",
      "--security-opt",
      "no-new-privileges",
      "--cap-drop",
      "ALL",
      "--pids-limit",
      "128",
      "--memory",
      "2g",
      "-p",
      "127.0.0.1::8000",
      "-e",
      "REPORT_COOKIE_SECURE=0",
      "-v",
      `${volume}:/data`,
      image,
    )
    started = true
  }
  const port = docker("port", container, "8000/tcp").split(":").at(-1)
  base = `http://127.0.0.1:${port}`
  await waitReady()
  const runtime = docker(
    "exec",
    container,
    "sh",
    "-c",
    'id -u; for tool in python python3 xelatex go node convert identify pdftotext chromium; do command -v "$tool"; done; typst --version; typst fonts --ignore-system-fonts --font-path /usr/share/fonts/phyexp',
  )
  assert.match(runtime, /^10001\n/)
  assert.doesNotMatch(runtime, /\/(python|xelatex|go|node|convert|identify|pdftotext|chromium)/)
  assert.match(runtime, /typst 0\.15\.1 /)
  assert.match(runtime, /FandolSong/)
  assert.match(runtime, /FandolHei/)
  assert.match(runtime, /Latin Modern Roman/)
  assert.match(runtime, /Latin Modern Math/)
  console.log("Runtime: UID 10001, Typst 0.15.1, Fandol + Latin Modern, no Python/LaTeX")
  assert.match(await (await request("/")).text(), /<div id="root">/)
  assert.equal((await request("/api/unknown")).status, 404)
  const chapter9 = JSON.parse(await readFile(new URL("chapter9-reference.json", fixtures), "utf8"))
  for (const item of chapter9) await complete(item.payload, item.name)
  let imports = []
  if (!chapter9Only) {
    const cases = JSON.parse(await readFile(new URL("calculations.json", fixtures), "utf8"))
    const unique = new Map()
    // Keep the first standard baseline; later cases exercise compatibility variants.
    for (const c of cases)
      if (!unique.has(c.payload.experimentId)) unique.set(c.payload.experimentId, c.payload)
    for (const [id, payload] of unique) await complete(payload, id)
    await complete(
      cases.find((c) => c.name === "heat-capacity-pdf-100-periods").payload,
      "heat-capacity-pdf-100-periods",
    )
    for (const label of ["focal-length-translated"]) {
      await complete(cases.find((c) => c.name === label).payload, label)
    }
    await complete(
      JSON.parse(await readFile(new URL("lens-reversed.json", fixtures), "utf8")),
      "focal-length-reversed",
    )
    imports = JSON.parse(await readFile(new URL("imports.json", fixtures), "utf8"))
    const renderImports = new Set(["vibration-variable-2.xlsx", "millikan.csv", "torsion.xlsx"])
    for (const c of imports) {
      const form = new FormData()
      form.append(
        "payload",
        JSON.stringify({ experimentId: c.experimentId, reportInfo: { student: "合成验收" } }),
      )
      form.append("table", new Blob([await readFile(new URL(c.file, fixtures))]), c.file)
      const response = await request("/api/reports/import-table", {
        method: "POST",
        headers: { "X-Report-Request": "1" },
        body: form,
      })
      assert.equal(response.status, 200, await response.clone().text())
      const editable = await response.json()
      assert.equal(editable.reportInfo.student, "合成验收")
      for (const [key, values] of Object.entries(c.editable.data))
        assert.equal(editable.data[key].length, values.length)
      if (renderImports.has(c.file))
        await complete({ experimentId: c.experimentId, ...editable }, `import-${c.file}`)
      console.log(`import ${c.file}: OK`)
    }
    const sound = unique.get("speed-of-sound")
    await complete(sound, "images-jpeg", Array(5).fill("sample.jpg"))
  }
  const sessionFor = async (owner) => {
    const response = await request("/api/reports/session", { headers: { Cookie: owner } }, false)
    assert.equal(response.status, 200)
    return response.json()
  }
  const before = new Map()
  for (const owner of new Set(reportOwners.values())) before.set(owner, await sessionFor(owner))
  const peakMemoryBytes = Number(docker("exec", container, "cat", "/sys/fs/cgroup/memory.peak"))
  if (useCompose) compose("restart", "app")
  else docker("restart", container)
  // Docker may allocate a different host port when restarting an ephemeral mapping.
  base = `http://127.0.0.1:${docker("port", container, "8000/tcp").split(":").at(-1)}`
  await waitReady()
  for (const [owner, snapshot] of before) {
    const after = await sessionFor(owner)
    assert.equal(after.usedToday, snapshot.usedToday)
    assert.deepEqual(
      after.jobs.map((j) => [j.id, j.status]),
      snapshot.jobs.map((j) => [j.id, j.status]),
    )
  }
  for (const item of results) {
    for (const [suffix, digest] of [
      ["download", item.pdfSHA256],
      ["source", item.sourceSHA256],
    ]) {
      const response = await request(
        `/api/reports/jobs/${item.id}/${suffix}`,
        { headers: { Cookie: reportOwners.get(item.id) } },
        false,
      )
      assert.equal(response.status, 200)
      assert.equal(
        hash(Buffer.from(await response.arrayBuffer())),
        digest,
        "snapshot persists across restart",
      )
    }
  }
  for (const [owner, snapshot] of before)
    assert.equal((await sessionFor(owner)).usedToday, snapshot.usedToday)
  const imageBytes = Number(docker("image", "inspect", "--format", "{{.Size}}", image))
  await writeFile(
    new URL("results.json", output),
    JSON.stringify(
      {
        mode: useCompose ? "compose" : "docker",
        image,
        runtime,
        imageBytes,
        peakMemoryBytes,
        imports: imports.length,
        reports: results,
        restart: "passed",
      },
      null,
      2,
    ),
  )
  console.log(
    `PASS: ${results.length} PDFs and offline source rebuilds, ${imports.length} imports, ${chapter9Only ? "chapter 9" : "normalized JPEG"}, ownership and restart persistence`,
  )
} finally {
  if (useCompose) {
    if (started) compose("down", "--volumes", "--remove-orphans")
  } else {
    if (started) docker("rm", "-f", name)
    docker("volume", "rm", volume)
  }
}
