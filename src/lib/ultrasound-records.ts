import { type ultrasoundGroups, ultrasoundMaterials } from "../chapter9-ultrasound.ts"

export type EchoGroup = keyof typeof ultrasoundGroups
export type UltrasoundMaterial = (typeof ultrasoundMaterials)[number]
export const settingLabels = {
  software: "采集软件（EXE、MATLAB 或其他）",
  comparisonLevelV: "比较电平 / V",
  pickMethod: "取点方法（F、B 或其他）",
  timeGateUs: "声时读取起点 / μs",
  amplitudeGateUs: "幅度读取起点 / μs",
  note: "设置备注",
}
export const echoLabels: Record<EchoGroup, Record<string, string>> = {
  steel: { firstBottom: "首次底面回波", secondBottom: "相邻第二次底面回波" },
  aluminum: { firstBottom: "首次底面回波", secondBottom: "相邻第二次底面回波" },
  organic: { bottomD1: "厚度 d₁ 的首次底面回波", bottomD2: "厚度 d₂ 的首次底面回波" },
  defect: { defect: "缺陷回波", bottom: "底面回波" },
}
export const rowKey: Record<EchoGroup, string> = {
  steel: "steel_thickness_mm",
  aluminum: "aluminum_thickness_mm",
  organic: "organic_thickness_1_mm",
  defect: "defect_echo_us",
}
export type UltrasoundEcho = {
  group: EchoGroup
  row: number
  kind: string
  amplitudeV?: string
  attachment?: number
  note?: string
}
type Setting = Partial<Record<keyof typeof settingLabels, string>>
export type UltrasoundRecords = {
  settings: Partial<Record<UltrasoundMaterial, Setting>>
  echoes: UltrasoundEcho[]
}
export function emptyRecords(): UltrasoundRecords {
  return { settings: {}, echoes: [] }
}

function object(value: unknown): Record<string, unknown> {
  if (!value || typeof value !== "object" || Array.isArray(value)) throw new Error("超声采集记录须为对象")
  return value as Record<string, unknown>
}
function onlyKeys(values: Record<string, unknown>, allowed: string[]) {
  const unknown = Object.keys(values).find((key) => !allowed.includes(key))
  if (unknown) throw new Error(`采集记录含未知字段 ${unknown}`)
}
function optionalText(value: unknown, numeric = false): string | undefined {
  if (value === undefined) return undefined
  if (numeric && typeof value === "number" && Number.isFinite(value)) return String(value)
  if (typeof value !== "string") throw new Error("采集记录字段须填写文本")
  if (numeric && value !== "" && !/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$/.test(value))
    throw new Error("采集设置或幅度不是有效数字")
  return value
}
export function parseRecords(value: unknown, draft = false): UltrasoundRecords {
  const input = object(value)
  onlyKeys(input, ["settings", "echoes"])
  const records = emptyRecords()
  if (input.settings !== undefined) {
    const settings = object(input.settings)
    onlyKeys(settings, [...ultrasoundMaterials])
    for (const material of ultrasoundMaterials) {
      if (!Object.hasOwn(settings, material)) continue
      const current = object(settings[material])
      onlyKeys(current, Object.keys(settingLabels))
      records.settings[material] = Object.fromEntries(
        Object.entries(current).map(([key, v]) => [
          key,
          optionalText(v, !draft && ["comparisonLevelV", "timeGateUs", "amplitudeGateUs"].includes(key)),
        ]),
      )
    }
  }
  if (input.echoes !== undefined && !Array.isArray(input.echoes)) throw new Error("回波记录须为数组")
  for (const raw of input.echoes ?? []) {
    const e = object(raw)
    onlyKeys(e, ["group", "row", "kind", "amplitudeV", "attachment", "note"])
    const group = e.group as EchoGroup
    if (
      !Object.hasOwn(echoLabels, group) ||
      typeof e.kind !== "string" ||
      !Object.hasOwn(echoLabels[group], e.kind)
    )
      throw new Error("回波组别与类型不匹配")
    if (typeof e.row !== "number" || !Number.isInteger(e.row) || (!draft && (e.row < 1 || e.row > 60)))
      throw new Error("回波记录的测点行号无效")
    const attachment = e.attachment
    if (
      attachment !== undefined &&
      (typeof attachment !== "number" || !Number.isInteger(attachment) || attachment < 1 || attachment > 5)
    )
      throw new Error("波形附件编号须为 1 至 5")
    records.echoes.push({
      group,
      row: e.row,
      kind: e.kind,
      attachment,
      amplitudeV: optionalText(e.amplitudeV, !draft),
      note: optionalText(e.note),
    })
  }
  return records
}
export function validateRecords(
  records: UltrasoundRecords,
  data: Record<string, string[]>,
  imageCount: number,
) {
  for (const echo of records.echoes) {
    if (echo.row > data[rowKey[echo.group]].length) throw new Error("回波记录引用了不存在的测量行")
    if (!echo.amplitudeV?.trim() && echo.attachment === undefined)
      throw new Error("回波记录须填写实测幅度或选择波形附件")
    if (echo.attachment !== undefined && echo.attachment > imageCount)
      throw new Error("请重新选择波形附件并确认关联")
    if (
      echo.group === "defect" &&
      echo.kind === "bottom" &&
      !data.defect_bottom_echo_us[echo.row - 1]?.trim()
    )
      throw new Error("底面回波未辨认，不能记录其幅度或波形")
  }
}
export function clearAttachments(records: UltrasoundRecords): UltrasoundRecords {
  return { ...records, echoes: records.echoes.map((e) => ({ ...e, attachment: undefined })) }
}
