import { ultrasoundGroups, ultrasoundMaterials } from "../chapter9-ultrasound"
import {
  type EchoGroup,
  echoLabels,
  rowKey,
  settingLabels,
  type UltrasoundEcho,
  type UltrasoundRecords,
} from "../lib/ultrasound-records"
import { Button } from "./ui/button"
import { Input } from "./ui/input"

type Props = {
  records: UltrasoundRecords
  onChange: (records: UltrasoundRecords) => void
  data: Record<string, string[]>
  images: File[]
}

export function UltrasoundRecordsEditor({ records, onChange, data, images }: Props) {
  function edit(index: number, changes: Partial<UltrasoundEcho>) {
    onChange({
      ...records,
      echoes: records.echoes.map((echo, i) => (i === index ? { ...echo, ...changes } : echo)),
    })
  }
  return (
    <section className="space-y-3 rounded-xl border bg-white p-4">
      <h2 className="font-semibold">采集设置与回波记录（选填）</h2>
      <p className="text-sm">钢标定与缺陷定位共用一套设置。时间门起点是采集参数，系统延时由测量数据计算。</p>
      {ultrasoundMaterials.map((material) => (
        <details key={material}>
          <summary>{ultrasoundGroups[material]}采集设置</summary>
          <div className="mt-2 grid gap-3 sm:grid-cols-2">
            {Object.entries(settingLabels).map(([key, label]) => (
              <label key={key} className="text-sm">
                {label}
                <Input
                  value={records.settings[material]?.[key as keyof typeof settingLabels] ?? ""}
                  onChange={(e) =>
                    onChange({
                      ...records,
                      settings: {
                        ...records.settings,
                        [material]: { ...records.settings[material], [key]: e.target.value },
                      },
                    })
                  }
                />
              </label>
            ))}
          </div>
        </details>
      ))}
      {records.echoes.map((echo, index) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: Rows are only appended or removed from the end.
        <fieldset key={index} className="grid gap-2 rounded border p-2 sm:grid-cols-3">
          <legend>回波记录 {index + 1}</legend>
          <label>
            测量组{" "}
            <select
              value={echo.group}
              onChange={(e) => {
                const group = e.target.value as EchoGroup
                edit(index, { group, row: 1, kind: Object.keys(echoLabels[group])[0] })
              }}
            >
              {Object.entries(ultrasoundGroups).map(([key, label]) => (
                <option key={key} value={key}>
                  {label}
                </option>
              ))}
            </select>
          </label>
          <label>
            测点行号{" "}
            <Input
              type="number"
              min={1}
              max={data[rowKey[echo.group]].length}
              value={echo.row}
              onChange={(e) => edit(index, { row: Number(e.target.value) })}
            />
          </label>
          <label>
            回波类型{" "}
            <select value={echo.kind} onChange={(e) => edit(index, { kind: e.target.value })}>
              {Object.entries(echoLabels[echo.group]).map(([key, label]) => (
                <option key={key} value={key}>
                  {label}
                </option>
              ))}
            </select>
          </label>
          <label>
            实测幅度 / V{" "}
            <Input
              inputMode="decimal"
              value={echo.amplitudeV ?? ""}
              onChange={(e) => edit(index, { amplitudeV: e.target.value })}
            />
          </label>
          <label>
            波形附件{" "}
            <select
              value={echo.attachment ?? ""}
              onChange={(e) =>
                edit(index, { attachment: e.target.value ? Number(e.target.value) : undefined })
              }
            >
              <option value="">选择已上传图片</option>
              {images.map((image, i) => (
                <option key={image.name} value={i + 1}>
                  {i + 1}. {image.name}
                </option>
              ))}
            </select>
          </label>
          <label>
            备注 <Input value={echo.note ?? ""} onChange={(e) => edit(index, { note: e.target.value })} />
          </label>
        </fieldset>
      ))}
      <Button
        type="button"
        variant="outline"
        onClick={() =>
          onChange({
            ...records,
            echoes: [...records.echoes, { group: "steel", row: 1, kind: "firstBottom" }],
          })
        }
      >
        添加回波记录
      </Button>
      {records.echoes.length > 0 && (
        <Button
          type="button"
          variant="outline"
          onClick={() => onChange({ ...records, echoes: records.echoes.slice(0, -1) })}
        >
          移除末条回波记录
        </Button>
      )}
    </section>
  )
}
