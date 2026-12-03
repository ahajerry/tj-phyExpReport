import { useEffect, useState } from "react"
import { experimentItems } from "../experiments"
import { apiFetch, readApi } from "../lib/report-api"

type Summary = {
  pv: number
  uv: number
  submitted: number
  done: number
  failed: number
  pdfDownloads: number
  sourceDownloads: number
  averageWaitMs: number | null
  averageCompileMs: number | null
  experiments: Record<string, number>
  sources: Record<string, number>
}
type Statistics = { startedAt: string; total: Summary; daily: (Summary & { day: string })[] }
const seconds = (ms: number | null) =>
  ms === null ? "—" : (ms / 1000).toLocaleString("zh-CN", { maximumFractionDigits: 2 })
function values(row: Summary) {
  return [
    row.pv,
    row.uv,
    row.submitted,
    row.done,
    row.failed,
    row.pdfDownloads,
    row.sourceDownloads,
    seconds(row.averageWaitMs),
    seconds(row.averageCompileMs),
  ]
}
const columns = [
  "浏览量",
  "日访客数",
  "提交",
  "成功",
  "失败",
  "PDF 下载",
  "源码下载",
  "平均等待（秒）",
  "平均编译（秒）",
]

export function StatsPage() {
  const [days, setDays] = useState(30)
  const [stats, setStats] = useState<Statistics | null>(null)
  const [error, setError] = useState("")
  useEffect(() => {
    const ctrl = new AbortController()
    async function load() {
      try {
        const data = await readApi<Statistics>(
          await apiFetch(`/api/stats?days=${days}`, { signal: ctrl.signal }),
        )
        if (!ctrl.signal.aborted) {
          setStats(data)
          setError("")
        }
      } catch (e) {
        if (!ctrl.signal.aborted) setError(e instanceof Error ? e.message : "统计暂不可用")
      }
    }
    void load()
    return () => ctrl.abort()
  }, [days])
  return (
    <div className="space-y-6">
      <h1 className="text-2xl font-semibold">站点统计</h1>
      {error && <p role="alert">{error}</p>}
      {!stats && !error && <p>正在读取统计…</p>}
      {stats && (
        <>
          <p className="text-sm text-muted-foreground">
            自 {new Date(stats.startedAt).toLocaleString("zh-CN", { timeZone: "Asia/Shanghai" })}{" "}
            起按上海时间统计。日访客按浏览器匿名 Cookie 去重，累计栏为各日访客数之和。
          </p>
          <div className="space-y-3 rounded-xl border bg-white p-4">
            <label>
              每日统计范围{" "}
              <select
                value={days}
                onChange={(e) => setDays(Number(e.target.value))}
                className="rounded border p-1"
              >
                {[7, 30, 90].map((n) => (
                  <option key={n} value={n}>
                    近 {n} 天
                  </option>
                ))}
              </select>
            </label>
            <div className="overflow-x-auto">
              <table className="w-full whitespace-nowrap text-right text-sm">
                <thead>
                  <tr>
                    <th>日期</th>
                    {columns.map((c) => (
                      <th key={c} className="px-2 py-2">
                        {c}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {[{ day: "累计", ...stats.total }, ...stats.daily.slice().reverse()].map((row) => (
                    <tr key={row.day} className="border-t">
                      <th className="py-2">{row.day}</th>
                      {values(row).map((v, i) => (
                        <td key={columns[i]} className="px-2">
                          {v}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
          <section className="space-y-2 rounded-xl border bg-white p-4">
            <h2 className="text-lg font-semibold">累计提交分布</h2>
            <p>
              网页 {stats.total.sources.web ?? 0} 份 · MCP {stats.total.sources.mcp ?? 0} 份
            </p>
            <ul>
              {Object.entries(stats.total.experiments)
                .sort((a, b) => b[1] - a[1])
                .map(([id, n]) => (
                  <li key={id}>
                    {experimentItems.find((e) => e.id === id)?.title ?? id} · {n} 份
                  </li>
                ))}
            </ul>
          </section>
        </>
      )}
    </div>
  )
}
