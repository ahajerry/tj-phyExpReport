import { useEffect, useState } from "react"
import { Link, useParams, useSearchParams } from "react-router"
import { experimentItems } from "../experiments"
import { apiFetch, readApi } from "../lib/report-api"
import { Button, buttonVariants } from "./ui/button"

type ReportJob = {
  id: string
  experimentId: string | null
  status: "queued" | "running" | "done" | "failed"
  progress: number
  stage: string
  error: string | null
  queueAhead: number
  createdAt: string
  expiresAt: string | null
  imageCount: number
}
type ReportSession = {
  userId: string
  dailyLimit: number
  usedToday: number
  queueAheadIfSubmitted: number
  nextBefore?: number
  jobs: ReportJob[]
}

export function ReportPage() {
  const { jobId } = useParams()
  const [query] = useSearchParams()
  const before = query.get("before")
  const [session, setSession] = useState<ReportSession | null>(null)
  const [selectedJob, setSelectedJob] = useState<ReportJob | null>(null)
  const [error, setError] = useState("")

  useEffect(() => {
    let live = true
    setSession(null)
    setSelectedJob(null)
    async function refresh() {
      try {
        const next = await readApi<ReportSession>(
          await apiFetch(
            before ? `/api/reports/session?before=${encodeURIComponent(before)}` : "/api/reports/session",
          ),
        )
        let selected = next.jobs.find((job) => job.id === jobId) ?? null
        if (jobId && !selected) {
          const response = await apiFetch(`/api/reports/jobs/${encodeURIComponent(jobId)}`)
          if (response.status !== 404) selected = await readApi<ReportJob>(response)
        }
        if (live) {
          setSession(next)
          setSelectedJob(selected)
          setError("")
        }
      } catch (reason) {
        if (live) setError(reason instanceof Error ? reason.message : "无法获取报告状态")
      }
    }
    let timer: number
    async function poll() {
      await refresh()
      if (live) timer = window.setTimeout(poll, 2000)
    }
    void poll()
    return () => {
      live = false
      window.clearTimeout(timer)
    }
  }, [jobId, before])

  const current = jobId ? (selectedJob?.id === jobId ? selectedJob : undefined) : session?.jobs[0]
  const experimentTitle = current
    ? (experimentItems.find((item) => item.id === current.experimentId)?.title ??
      current.experimentId ??
      "实验")
    : "实验"
  return (
    <div className="space-y-5">
      <section>
        <h1 className="text-2xl font-semibold">{jobId ? "生成报告" : "报告任务"}</h1>
        <p className="text-muted-foreground">
          报告生成后可在这里下载 PDF 和 Typst 源码，下载期限为 24 小时。
        </p>
      </section>
      {error && (
        <p role="alert" className="rounded-lg border border-red-200 bg-red-50 p-4 text-red-700">
          {error}
        </p>
      )}
      {!session && !error && <p className="text-sm text-muted-foreground">正在读取报告状态…</p>}
      {session && (
        <>
          <section className="rounded-xl border bg-white p-5 text-sm text-muted-foreground">
            当前访客：{session.userId} · 今日已提交 {session.usedToday}/{session.dailyLimit} 份报告
          </section>
          <section className="rounded-xl border border-blue-200 bg-blue-50 p-5" aria-live="polite">
            <h2 className="font-semibold">前方排队数</h2>
            <p className="mt-1 text-lg font-semibold text-blue-900">
              现在提交报告，前方有 {session.queueAheadIfSubmitted} 个任务
            </p>
            <p className="mt-1 text-sm text-muted-foreground">
              每 2 秒更新。已提交任务的实际排队数见下方任务状态。
            </p>
          </section>
          {current ? (
            <section className="space-y-4 rounded-xl border bg-white p-5" aria-live="polite">
              <div>
                <h2 className="text-lg font-semibold">{experimentTitle}实验报告</h2>
                <p className="text-sm text-muted-foreground">
                  提交于 {new Date(current.createdAt).toLocaleString("zh-CN")}
                </p>
                {current.expiresAt && (
                  <p className="text-sm text-muted-foreground">
                    {current.status === "done" ? "下载截止" : "记录保留至"}{" "}
                    {new Date(current.expiresAt).toLocaleString("zh-CN")}
                  </p>
                )}
                {current.imageCount > 0 && (
                  <p className="text-sm text-muted-foreground">已上传 {current.imageCount} 张原始数据图片</p>
                )}
              </div>
              {current.status === "queued" && (
                <div>
                  <p className="font-medium">正在排队</p>
                  <p className="text-sm text-muted-foreground">前方还有 {current.queueAhead} 个任务</p>
                </div>
              )}
              {current.status === "running" && (
                <div className="space-y-2">
                  <div className="flex justify-between gap-3 text-sm">
                    <span>{current.stage}</span>
                    <span>{current.progress}%</span>
                  </div>
                  <progress
                    value={current.progress}
                    max={100}
                    className="h-3 w-full accent-blue-600"
                    aria-label="报告生成进度"
                  />
                  <p className="text-xs text-muted-foreground">进度随数据整理、Typst 排版和源码归档更新。</p>
                </div>
              )}
              {current.status === "done" && (
                <div className="space-y-3">
                  <p className="font-medium text-green-700">报告已生成</p>
                  <div className="flex flex-wrap gap-2">
                    <a
                      className={buttonVariants()}
                      href={`/api/reports/jobs/${current.id}/download`}
                      download={`${experimentTitle}实验报告.pdf`}
                    >
                      下载 PDF
                    </a>
                    <a
                      className={buttonVariants({ variant: "secondary" })}
                      href={`/api/reports/jobs/${current.id}/source`}
                      download={`${experimentTitle}实验报告-source.zip`}
                    >
                      下载 Typst 源码
                    </a>
                  </div>
                  <p className="text-xs text-muted-foreground">
                    源码以 ZIP 下载，包含 .typ 文件和图片。编译需要安装 Typst 与中文字体，步骤见包内说明。
                  </p>
                </div>
              )}
              {current.status === "failed" && (
                <div role="alert" className="space-y-2 text-red-700">
                  <p className="font-medium">生成失败</p>
                  <p className="whitespace-pre-wrap break-words text-sm">
                    {current.error || "请检查后端日志并重试"}
                  </p>
                </div>
              )}
            </section>
          ) : (
            <section className="rounded-xl border bg-white p-5">
              <p>{jobId ? "任务不存在或已过期。" : "当前没有可查看的报告任务。"}</p>
              <Button className="mt-3" variant="outline" render={<Link to="/experiments/speed-of-sound" />}>
                前往声速测定
              </Button>
            </section>
          )}
          {(session.jobs.length > 0 || before) && (
            <section className="rounded-xl border bg-white p-5">
              <h2 className="mb-3 font-semibold">近期任务</h2>
              <nav aria-label="任务分页" className="mb-3 flex gap-4 text-sm underline">
                {before && <Link to="/reports">最新任务</Link>}
                {session.nextBefore && <Link to={`/reports?before=${session.nextBefore}`}>较早的任务</Link>}
              </nav>
              <div className="space-y-2">
                {session.jobs.map((job) => (
                  <Link
                    key={job.id}
                    to={`/reports/${job.id}`}
                    className="flex justify-between gap-3 rounded-lg border p-3 text-sm hover:bg-slate-50"
                  >
                    <span>
                      {experimentItems.find((item) => item.id === job.experimentId)?.title ??
                        job.experimentId ??
                        "实验"}{" "}
                      · {new Date(job.createdAt).toLocaleString("zh-CN")}
                    </span>
                    <span>
                      {job.status === "done"
                        ? "可下载"
                        : job.status === "failed"
                          ? "生成失败"
                          : job.status === "running"
                            ? "生成中"
                            : `前方还有 ${job.queueAhead} 个任务`}
                    </span>
                  </Link>
                ))}
              </div>
            </section>
          )}
        </>
      )}
    </div>
  )
}
