import { TriangleAlertIcon } from "lucide-react"
import { useEffect, useState } from "react"
import { Link, useNavigate } from "react-router"
import { chapter9Experiments } from "@/chapter9-experiments"
import { Chapter9Readings } from "@/components/chapter9-readings"
import { ForcedVibrationReadings } from "@/components/forced-vibration-readings"
import { MillikanReadings, TorsionReadings } from "@/components/instrument-readings"
import { LensReadings } from "@/components/lens-readings"
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Textarea } from "@/components/ui/textarea"
import { buildImportPrompt, parseExperimentImport } from "@/lib/experiment-data"
import {
  experimentStorageKey,
  REPORT_INFO_FIELDS,
  readSavedExperimentValues,
} from "@/lib/structured-experiment-storage"
import type { StructuredExperiment } from "@/structured-experiments"
import { ultrasoundId } from "./chapter9-ultrasound"
import { OriginalRecordImages } from "./components/original-record-images"
import { UltrasoundRecordsEditor } from "./components/ultrasound-records"
import { soundFrequencyDisplay, soundFrequencyStored } from "./lib/sound-frequency-units.ts"
import { clearAttachments, emptyRecords, parseRecords, validateRecords } from "./lib/ultrasound-records"

export function StructuredExperimentPage({ experiment }: { experiment: StructuredExperiment }) {
  const navigate = useNavigate()
  const [initial] = useState(() => readSavedExperimentValues(experiment))
  const [data, setData] = useState(initial.data)
  const [parameters, setParameters] = useState(initial.parameters)
  const [reportInfo, setReportInfo] = useState(initial.reportInfo)
  const [images, replaceImages] = useState<File[]>([])
  const [records, setRecords] = useState(() => initial.ultrasoundRecords ?? emptyRecords())
  const ultrasound = experiment.id === ultrasoundId
  function setImages(next: File[]) {
    replaceImages(next)
    if (ultrasound) setRecords(clearAttachments)
  }
  const tableType =
    experiment.id === "millikan"
      ? "csv"
      : ["moment-of-inertia", "forced-vibration"].includes(experiment.id)
        ? "xlsx"
        : null
  const isForcedVibration = experiment.id === "forced-vibration"
  const hasGroupedReadings = experiment.measurements.some((item) => item.group)
  const [importingTable, setImportingTable] = useState(false)
  const [tableImportMessage, setTableImportMessage] = useState("")
  const maxImages = experiment.id === "oscilloscope" ? 2 : 5
  const [importText, setImportText] = useState("")
  const [message, setMessage] = useState("")
  const [error, setError] = useState("")
  const [imagesPending, setImagesPending] = useState(false)
  const [generating, setGenerating] = useState(false)

  useEffect(() => {
    try {
      localStorage.setItem(
        experimentStorageKey(experiment.id),
        JSON.stringify({ data, parameters, reportInfo, ...(ultrasound && { ultrasoundRecords: records }) }),
      )
    } catch {
      /* Submitting the current form is still possible. */
    }
  }, [experiment.id, data, parameters, reportInfo, ultrasound, records])

  function changeReading(key: string, index: number, value: string) {
    setData((current) => ({ ...current, [key]: current[key].map((old, i) => (i === index ? value : old)) }))
  }

  function resizeReadings(section: "free" | "damped" | "forced", count: number) {
    const keys =
      section === "free"
        ? ["free_angle", "free_period"]
        : section === "damped"
          ? ["damped_peak", "damped_time_10"]
          : ["drive_time_10", "amplitude", "phase"]
    setData((current) => ({
      ...current,
      ...Object.fromEntries(
        keys.map((key) => [
          key,
          Array.from(
            { length: key === "damped_peak" ? count * 10 : count },
            (_, index) => current[key][index] ?? "",
          ),
        ]),
      ),
    }))
  }

  function validateCounts(readings: Record<string, string[]>) {
    for (const item of experiment.measurements.filter((item) => item.group)) {
      const count = readings[item.id]?.length ?? 0
      const peer = experiment.measurements.find((peer) => peer.group === item.group) ?? item
      if (
        count < (item.minCount ?? item.count) ||
        count > (item.maxCount ?? item.count) ||
        count !== readings[peer.id]?.length
      ) {
        throw new Error(`${item.group}各列须等长，且为 ${item.minCount} 至 ${item.maxCount} 行`)
      }
    }
    if (!isForcedVibration) return
    for (const [keys, min] of [
      [["free_angle", "free_period"], 2],
      [["damped_time_10"], 1],
      [["drive_time_10", "amplitude", "phase"], 3],
    ] as [string[], number][]) {
      const count = readings[keys[0]]?.length ?? 0
      if (count < min || keys.some((key) => readings[key]?.length !== count)) {
        throw new Error(
          `${keys.map((key) => experiment.measurements.find((item) => item.id === key)?.label).join("、")}需填写数量一致的 至少 ${min} 组读数`,
        )
      }
    }
    if (readings.damped_peak?.length !== readings.damped_time_10.length * 10)
      throw new Error("每次阻尼测量需要 10 个峰值和一次计时")
  }

  function importExperimentData() {
    try {
      const parsed = parseExperimentImport(importText, experiment)
      validateCounts(parsed.data)
      if (ultrasound) setRecords(parsed.ultrasoundRecords ?? emptyRecords())
      setData((current) => ({ ...current, ...parsed.data }))
      setParameters((current) => ({ ...current, ...parsed.parameters }))
      setMessage("计算所需的实验数据已导入。")
      setError("")
    } catch (reason) {
      setMessage("")
      setError(reason instanceof Error ? reason.message : "导入失败")
    }
  }

  async function importTable(file: File) {
    setError("")
    setTableImportMessage("")
    if (!file.name.toLowerCase().endsWith(`.${tableType}`) || file.size > 2 * 1024 * 1024 || !file.size) {
      setError(`请选择不超过 2 MiB 的非空 ${tableType?.toUpperCase()} 文件`)
      return
    }
    setImportingTable(true)
    try {
      const form = new FormData()
      form.append("payload", JSON.stringify({ experimentId: experiment.id, reportInfo }))
      form.append("table", file)
      const response = await fetch("/api/reports/import-table", {
        method: "POST",
        headers: { "X-Report-Request": "1" },
        body: form,
      })
      const result = (await response.json()) as {
        data?: Record<string, string[]>
        parameters?: Record<string, string>
        reportInfo?: Record<string, string>
        error?: string
      }
      if (!response.ok || !result.data || !result.parameters)
        throw new Error(result.error ?? "数据表导入失败")
      for (const item of experiment.measurements) {
        if (!isForcedVibration && result.data[item.id]?.length !== item.count)
          throw new Error(`${item.label}的数量与表格不一致`)
      }
      validateCounts(result.data)
      setData(result.data)
      setParameters(result.parameters)
      setReportInfo((current) =>
        Object.fromEntries(
          REPORT_INFO_FIELDS.map(({ id }) => [id, current[id] || result.reportInfo?.[id] || ""]),
        ),
      )
      setTableImportMessage(`已导入 ${file.name}，可在下方修改数据。报告将使用修改后的表格内容。`)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "数据表导入失败")
    } finally {
      setImportingTable(false)
    }
  }

  async function generate() {
    setError("")
    try {
      validateCounts(data)
      if (ultrasound) validateRecords(parseRecords(records), data, images.length)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "读数数量不正确")
      return
    }
    const lastDropRow =
      experiment.id === "millikan"
        ? Math.max(
            -1,
            ...experiment.measurements.flatMap((item) =>
              data[item.id].flatMap((value, index) => (value.trim() ? [index] : [])),
            ),
          )
        : null
    const dropRows = lastDropRow === null ? null : (Math.floor(lastDropRow / 4) + 1) * 4
    if (dropRows !== null && (dropRows < 12 || dropRows > 32)) {
      setError("请连续填写 3 至 8 颗油滴，每颗油滴 4 行记录")
      return
    }
    for (const item of experiment.measurements) {
      const values = data[item.id]
      if (
        (dropRows === null ? values : values.slice(0, dropRows)).some(
          (value) =>
            (!value.trim() && !item.optional && !item.allowBlank) ||
            (value.trim() && !Number.isFinite(Number(value))),
        )
      ) {
        setError(
          experiment.id === "millikan"
            ? `${item.label}的已使用行需填写有效数字`
            : `${item.label}需要 ${values.length} 个有效数字`,
        )
        return
      }
    }
    for (const item of experiment.parameters) {
      if (!parameters[item.id]?.trim() || !Number.isFinite(Number(parameters[item.id]))) {
        setError(`请填写${item.label}`)
        return
      }
      const value = Number(parameters[item.id])
      if (
        (item.min !== undefined && value < item.min) ||
        (item.minExclusive !== undefined && value <= item.minExclusive)
      ) {
        setError(`${item.label}的数值超出允许范围`)
        return
      }
    }
    setGenerating(true)
    try {
      const payload = {
        experimentId: experiment.id,
        data,
        parameters,
        reportInfo,
        ...(ultrasound && { ultrasoundRecords: records }),
      }
      let response: Response
      if (images.length) {
        const form = new FormData()
        form.append("payload", JSON.stringify(payload))
        for (const file of images) form.append("images", file)
        response = await fetch("/api/reports/jobs", {
          method: "POST",
          headers: { "X-Report-Request": "1" },
          body: form,
        })
      } else {
        response = await fetch("/api/reports/jobs", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify(payload),
        })
      }
      const result = (await response.json().catch(() => null)) as { id?: string; error?: string } | null
      if (!response.ok || !result?.id) throw new Error(result?.error ?? `提交失败（HTTP ${response.status}）`)
      navigate(`/reports/${result.id}`)
    } catch (reason) {
      setError(reason instanceof Error ? reason.message : "生成报告失败")
    } finally {
      setGenerating(false)
    }
  }

  const prompt = buildImportPrompt(experiment)

  function readingCell(key: string, index: number) {
    const item = experiment.measurements.find((item) => item.id === key)
    if (!item) throw new Error(`实验缺少字段 ${key}`)
    return (
      <Input
        className="min-w-24"
        type={ultrasound ? "text" : "number"}
        step="any"
        inputMode="decimal"
        aria-label={`${item.label}${item.rowLabels?.[index] ?? `第 ${index + 1} 次`}`}
        value={data[key][index]}
        onChange={(event) => changeReading(key, index, event.target.value)}
      />
    )
  }

  function parameterCell(key: string) {
    const item = experiment.parameters.find((item) => item.id === key)
    if (!item) throw new Error(`实验缺少字段 ${key}`)
    return (
      <Input
        className="min-w-24"
        type="number"
        step="any"
        inputMode="decimal"
        id={`parameter-${key}`}
        aria-label={`${item.label}（${item.unit}）`}
        value={parameters[key]}
        onChange={(event) => setParameters((current) => ({ ...current, [key]: event.target.value }))}
      />
    )
  }

  function calculatedReading(keys: string[], index: number, calculate: (...values: number[]) => number) {
    const raw = keys.map((key) => data[key][index])
    if (raw.some((value) => !value?.trim() || !Number.isFinite(Number(value)) || Number(value) <= 0))
      return "—"
    const value = calculate(...raw.map(Number))
    return Number.isFinite(value) ? Number(value.toPrecision(6)).toString() : "—"
  }

  return (
    <div className="space-y-5">
      <header>
        <div className="mb-2 flex flex-wrap items-center justify-between gap-3">
          <h1 className="text-2xl font-semibold">{experiment.title}</h1>
          <Button
            nativeButton={false}
            variant="outline"
            render={<Link to={`/materials#materials-${experiment.id}`} />}
          >
            查看资料
          </Button>
        </div>
        <p className="text-muted-foreground">{experiment.note}</p>
      </header>
      {chapter9Experiments.some((item) => item.id === experiment.id) && (
        <Alert variant="destructive" className="border-red-300 bg-red-50">
          <TriangleAlertIcon aria-hidden="true" />
          <AlertTitle>AI 生成内容警告</AlertTitle>
          <AlertDescription>本实验仅由 AI 生成，未经人类审查，请谨慎使用。</AlertDescription>
        </Alert>
      )}
      {tableType && (
        <section className="rounded-xl border bg-white p-4">
          <h2 className="mb-2 font-semibold">从 {tableType.toUpperCase()} 填入数据（选填）</h2>
          <p className="mb-3 text-sm text-muted-foreground">
            {isForcedVibration
              ? "按表头识别波尔共振 XLSX 的测量数据和阻尼档位，各表行数可自行增减；表 4 的计算结果不会重复导入。"
              : experiment.id === "millikan"
                ? "选择油滴仪 CSV 原始记录，每颗油滴连续 4 行，共 3 至 8 颗。支持 UTF-8 和 GB18030，逐行保留电压、时间和仪器电荷量。"
                : "选择与提供的扭摆实验 XLSX 相同版式的文件，将自动填入质量、三次尺寸和计时、两个滑块质量及两滑块自身惯量。"}
            导入会替换当前读数；封面信息仅补充空白项。文件上限 2 MiB。
          </p>
          <Input
            type="file"
            accept={
              tableType === "csv"
                ? ".csv,text/csv"
                : ".xlsx,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
            }
            aria-label={`上传${tableType.toUpperCase()}原始数据表`}
            disabled={importingTable || generating}
            onChange={(event) => {
              const file = event.currentTarget.files?.[0]
              event.currentTarget.value = ""
              if (file) void importTable(file)
            }}
          />
          {importingTable && (
            <p role="status" className="mt-2 text-sm">
              正在读取并填入数据…
            </p>
          )}
          {tableImportMessage && (
            <p role="status" className="mt-2 text-sm text-green-700">
              {tableImportMessage}
            </p>
          )}
          {error && (
            <p role="alert" className="mt-2 text-sm text-red-700">
              {error}
            </p>
          )}
        </section>
      )}
      {experiment.id === "oscilloscope" && (
        <section className="space-y-4">
          <div className="overflow-x-auto rounded-xl border bg-white p-4">
            <h2 className="mb-3 font-semibold">波形电压、周期与频率</h2>
            <table className="w-full text-center text-sm">
              <thead>
                <tr>
                  {[
                    "待测波形",
                    "V/div",
                    "纵向跨度 / div",
                    "Upp / V（计算）",
                    "ms/div",
                    "周期跨度 / div",
                    "Ty / ms（计算）",
                    "fv / kHz（计算）",
                  ].map((label) => (
                    <th key={label} className="whitespace-nowrap p-2">
                      {label}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {experiment.measurements[0].rowLabels?.map((name, index) => (
                  <tr key={name} className="border-t">
                    <th className="whitespace-nowrap p-2 font-normal">{name}</th>
                    <td className="p-2">{readingCell("voltage_scale", index)}</td>
                    <td className="p-2">{readingCell("voltage_divisions", index)}</td>
                    <td className="p-2">
                      {calculatedReading(
                        ["voltage_scale", "voltage_divisions"],
                        index,
                        (scale, divisions) => scale * divisions,
                      )}
                    </td>
                    <td className="p-2">{readingCell("time_scale", index)}</td>
                    <td className="p-2">{readingCell("period_divisions", index)}</td>
                    <td className="p-2">
                      {calculatedReading(
                        ["time_scale", "period_divisions"],
                        index,
                        (scale, divisions) => scale * divisions,
                      )}
                    </td>
                    <td className="p-2">
                      {calculatedReading(
                        ["time_scale", "period_divisions"],
                        index,
                        (scale, divisions) => 1 / (scale * divisions),
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
          <div className="overflow-x-auto rounded-xl border bg-white p-4">
            <h2 className="mb-3 font-semibold">李萨如图形测频</h2>
            <table className="w-full text-center text-sm">
              <thead>
                <tr>
                  {["组次", "fx / kHz", "ny", "nx", "fy = nx/ny × fx / kHz（计算）"].map((label) => (
                    <th key={label} className="whitespace-nowrap p-2">
                      {label}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {data.reference_frequency.map((_, index) => (
                  <tr key={index} className="border-t">
                    <th className="p-2 font-normal">{index + 1}</th>
                    <td className="p-2">{readingCell("reference_frequency", index)}</td>
                    <td className="p-2">{readingCell("ny", index)}</td>
                    <td className="p-2">{readingCell("nx", index)}</td>
                    <td className="p-2">
                      {calculatedReading(
                        ["reference_frequency", "ny", "nx"],
                        index,
                        (fx, ny, nx) => (nx / ny) * fx,
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>
      )}
      {isForcedVibration && (
        <ForcedVibrationReadings
          readingCell={readingCell}
          dampingSetting={parameters.damping_setting}
          data={data}
          freeCount={data.free_angle.length}
          trialCount={data.damped_time_10.length}
          forcedCount={data.drive_time_10.length}
          onResize={resizeReadings}
          onDampingSettingChange={(value) =>
            setParameters((current) => ({ ...current, damping_setting: value }))
          }
          disabled={importingTable || generating}
        />
      )}
      {experiment.id === "millikan" && (
        <MillikanReadings readingCell={readingCell} disabled={importingTable || generating} />
      )}
      {experiment.id === "moment-of-inertia" && (
        <TorsionReadings
          readingCell={readingCell}
          parameterCell={parameterCell}
          disabled={importingTable || generating}
        />
      )}
      {experiment.id === "focal-length" && <LensReadings readingCell={readingCell} />}
      {hasGroupedReadings && (
        <Chapter9Readings
          experiment={experiment}
          data={data}
          readingCell={readingCell}
          disabled={importingTable || generating}
          onResize={(keys, count) =>
            setData((current) => ({
              ...current,
              ...Object.fromEntries(
                keys.map((key) => [key, Array.from({ length: count }, (_, i) => current[key][i] ?? "")]),
              ),
            }))
          }
        />
      )}
      {!hasGroupedReadings &&
        !tableType &&
        experiment.id !== "oscilloscope" &&
        experiment.id !== "focal-length" && (
          <section className="grid gap-4 lg:grid-cols-2">
            {experiment.measurements.map((item) => (
              <div key={item.id} className="rounded-xl border bg-white p-4">
                <h2 className="mb-3 font-semibold">
                  {item.label}{" "}
                  <span className="text-sm font-normal text-muted-foreground">({item.unit})</span>
                </h2>
                <div className="grid gap-2 sm:grid-cols-2">
                  {data[item.id].map((value, index) => (
                    <label key={index} className="flex items-center gap-2 text-sm">
                      <span
                        className={`${item.rowLabels ? "w-20 shrink-0" : "w-7"} text-right text-muted-foreground`}
                      >
                        {item.rowLabels?.[index] ?? index + 1}
                      </span>
                      <Input
                        type="number"
                        step="any"
                        inputMode="decimal"
                        aria-label={`${item.label}${item.rowLabels?.[index] ?? `第 ${index + 1} 次`}`}
                        value={value}
                        onChange={(event) => changeReading(item.id, index, event.target.value)}
                      />
                    </label>
                  ))}
                </div>
              </div>
            ))}
          </section>
        )}
      {ultrasound && (
        <UltrasoundRecordsEditor records={records} onChange={setRecords} data={data} images={images} />
      )}
      {!tableType && experiment.id !== "focal-length" && experiment.parameters.length > 0 && (
        <section className="rounded-xl border bg-white p-4">
          <h2 className="mb-3 font-semibold">{ultrasound ? "纵波参考声速" : "仪器及计算参数"}</h2>
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
            {experiment.parameters.map((item) => (
              <label key={item.id} className="space-y-1 text-sm">
                <span>
                  {item.label}（{item.unit}）
                </span>
                <Input
                  type={ultrasound ? "text" : "number"}
                  step="any"
                  inputMode="decimal"
                  value={soundFrequencyDisplay(experiment.id, item.id, parameters[item.id])}
                  onChange={(event) =>
                    setParameters((current) => ({
                      ...current,
                      [item.id]: soundFrequencyStored(experiment.id, item.id, event.target.value),
                    }))
                  }
                />
              </label>
            ))}
          </div>
        </section>
      )}
      <section className="rounded-xl border bg-white p-4">
        <h2 className="mb-3 font-semibold">封面信息（选填）</h2>
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
          {REPORT_INFO_FIELDS.map((item) => (
            <label key={item.id} className="space-y-1 text-sm">
              <span>{item.label}</span>
              <Input
                type={item.id === "date" ? "date" : "text"}
                maxLength={120}
                value={reportInfo[item.id]}
                onChange={(event) =>
                  setReportInfo((current) => ({ ...current, [item.id]: event.target.value }))
                }
              />
            </label>
          ))}
        </div>
      </section>
      <section className="rounded-xl border bg-white p-4">
        <h2 className="mb-2 font-semibold">原始数据记录图片（选填）</h2>
        <p className="mb-2 text-sm text-muted-foreground">
          最多 {maxImages} 张 PNG、JPEG 或 WebP，每张不超过 8 MiB。图片转为 JPEG
          后预览并上传。首张图片填入原始数据记录页，多张图片依次分页。
          {experiment.id === "oscilloscope" && "示波器完整报告保持在 6–7 页。"}
        </p>
        <OriginalRecordImages
          files={images}
          onChange={setImages}
          maxFiles={maxImages}
          disabled={generating}
          onPendingChange={setImagesPending}
        />
      </section>
      <section className="rounded-xl border bg-white p-4">
        <h2 className="mb-2 font-semibold">从 JSON 导入实验数据</h2>
        <details className="mb-2 text-sm">
          <summary className="cursor-pointer text-blue-700">查看识别提示词</summary>
          <pre className="mt-2 overflow-x-auto whitespace-pre-wrap rounded bg-slate-50 p-3">{prompt}</pre>
        </details>
        <Textarea
          aria-label="实验数据 JSON"
          rows={5}
          value={importText}
          onChange={(event) => setImportText(event.target.value)}
        />
        <Button
          className="mt-2"
          variant="outline"
          onClick={importExperimentData}
          disabled={!importText.trim()}
        >
          导入数据
        </Button>
        {message && (
          <p role="status" className="mt-2 text-sm text-green-700">
            {message}
          </p>
        )}
      </section>
      <section className="rounded-xl border bg-white p-4">
        <Button onClick={generate} disabled={generating || importingTable || imagesPending}>
          {generating ? "正在提交任务…" : "生成实验报告"}
        </Button>
        {error && (
          <p role="alert" className="mt-3 text-sm text-red-700">
            {error}
          </p>
        )}
      </section>
    </div>
  )
}
