import { type ReactNode, useState } from "react"
import type { StructuredExperiment } from "../structured-experiments"
import { Button } from "./ui/button"

export function Chapter9Readings({
  experiment,
  data,
  readingCell,
  onResize,
  disabled,
}: {
  experiment: StructuredExperiment
  data: Record<string, string[]>
  readingCell: (key: string, index: number) => ReactNode
  onResize: (keys: string[], count: number) => void
  disabled: boolean
}) {
  const [pages, setPages] = useState<Record<string, number>>({})
  const groups = [...new Set(experiment.measurements.map((item) => item.group))]
  return (
    <fieldset disabled={disabled} className="min-w-0 space-y-4">
      {groups.map((group) => {
        const columns = experiment.measurements.filter((item) => item.group === group)
        const first = columns[0]
        const count = data[first.id].length
        const pageKey = `${experiment.id}:${group ?? ""}`
        const pageSize = 100
        const pageCount = Math.max(1, Math.ceil(count / pageSize))
        const page = Math.min(pages[pageKey] ?? 0, pageCount - 1)
        const start = page * pageSize
        return (
          <section key={group} className="overflow-x-auto rounded-xl border bg-white p-4">
            <h2 className="mb-3 font-semibold">{group}</h2>
            {first.id.endsWith("_thickness_mm") && (group === "钢" || group === "铝") && (
              <p className="mb-3 text-sm">
                若仪器显示两个相对发射的底面回波时刻，先用第二次减第一次，再填写相邻底面回波间隔。
              </p>
            )}
            {first.minCount === 0 && (
              <p className="mb-3 text-sm text-muted-foreground">
                未测时保持 0 行；选做后按实际测量点数增加，填写同组全部读数。
              </p>
            )}
            <div className="mb-3 flex items-center gap-3">
              <span className="text-sm">{count} 个测量点</span>
              <Button
                type="button"
                variant="outline"
                disabled={count <= (first.minCount ?? first.count)}
                onClick={() =>
                  onResize(
                    columns.map((item) => item.id),
                    count - 1,
                  )
                }
              >
                减少末行
              </Button>
              <Button
                type="button"
                variant="outline"
                disabled={count >= (first.maxCount ?? first.count)}
                onClick={() =>
                  onResize(
                    columns.map((item) => item.id),
                    count + 1,
                  )
                }
              >
                增加一行
              </Button>
            </div>
            {pageCount > 1 && (
              <div className="mb-3 flex flex-wrap items-center gap-3">
                <span className="text-sm">
                  显示第 {start + 1}–{Math.min(start + pageSize, count)} 行，共 {count}{" "}
                  行；计算和保存包含全部读数。
                </span>
                <Button
                  type="button"
                  variant="outline"
                  disabled={page === 0}
                  onClick={() => setPages((previous) => ({ ...previous, [pageKey]: page - 1 }))}
                >
                  上一页
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  disabled={page + 1 === pageCount}
                  onClick={() => setPages((previous) => ({ ...previous, [pageKey]: page + 1 }))}
                >
                  下一页
                </Button>
              </div>
            )}
            <table className="w-full text-center text-sm">
              <thead>
                <tr>
                  <th className="p-2">序号</th>
                  {columns.map((item) => (
                    <th key={item.id} className="min-w-28 p-2">
                      {item.label} / {item.unit}
                    </th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {Array.from({ length: Math.min(pageSize, count - start) }, (_, offset) => {
                  const i = start + offset
                  return (
                    <tr key={i} className="border-t">
                      <th className="p-2 font-normal">{i + 1}</th>
                      {columns.map((item) => (
                        <td key={item.id} className="p-2">
                          {readingCell(item.id, i)}
                        </td>
                      ))}
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </section>
        )
      })}
    </fieldset>
  )
}
