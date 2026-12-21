import { useEffect } from "react"
import { Link, Navigate, Outlet, Route, Routes, useLocation, useParams } from "react-router"
import { AppSidebar } from "@/components/app-sidebar"
import { Callout } from "@/components/callout"
import { CodeBlock } from "@/components/code-block"
import { ContributorCredits } from "@/components/contributor-credits"
import { ExperimentSearch } from "@/components/experiment-search"
import { LabAbout } from "@/components/lab-about"
import { LabHome } from "@/components/lab-home"
import { LabMaterials } from "@/components/lab-materials"
import { ReportPage } from "@/components/report-page"
import { StatsPage } from "@/components/stats-page"
import { Button } from "@/components/ui/button"
import { SidebarInset, SidebarProvider, SidebarTrigger } from "@/components/ui/sidebar"
import { usePageviews } from "@/lib/use-pageviews"
import { StructuredExperimentPage } from "@/StructuredExperimentPage"
import { structuredExperimentById } from "@/structured-experiments"

function AppLayout() {
  const location = useLocation()
  usePageviews(location.key)
  const isHome = location.pathname === "/"
  return (
    <SidebarProvider className="app-layout pt-16">
      <header className="fixed inset-x-0 top-0 z-50 flex h-16 items-center gap-3 border-b bg-background px-4 text-foreground">
        <SidebarTrigger aria-label="切换侧边栏" />
        <span className="shrink-0 text-sm font-bold sm:text-base">全自动大雾实验</span>
        <ExperimentSearch key={location.key} />
      </header>
      <AppSidebar />
      <SidebarInset className={isHome ? "cosmic-shell min-w-0" : "min-w-0"}>
        <div
          className={isHome ? "cosmic-surface w-full flex-1" : "workspace-surface w-full flex-1 p-4 md:p-8"}
        >
          <div className={isHome ? "w-full" : "mx-auto max-w-6xl"}>
            <Outlet />
          </div>
        </div>
      </SidebarInset>
    </SidebarProvider>
  )
}

function AboutPage() {
  const { hash } = useLocation()
  useEffect(() => {
    if (hash === "#experiment-catalog") document.getElementById("experiment-catalog")?.scrollIntoView()
    else window.scrollTo(0, 0)
  }, [hash])
  return (
    <LabAbout>
      <section>
        <h2>关于项目</h2>
        <p>本项目致力于解决26级同济大学物理实验报告制作麻烦的问题。</p>
        <p>
          项目支持大学物理实验 B2 的 8 项自主实验，并已分批加入综合性自选实验；当前可用项目以侧栏目录为准。
        </p>
      </section>
      <section>
        <Callout color="emerald" title="简便数据导入方法：">
          如果不想手动输入，可以复制实验页面提供的提示词，将提示词与原始实验数据图片一起交给支持文字识别的
          AI，再将返回的JSON数据导入页面。也可以手动编写 JSON。 请将数据粘贴到实验页面下方的专属 JSON
          输入框，而不是普通读数输入框。
        </Callout>
      </section>
      <section>
        <h2>技术架构</h2>
        <p>
          前端使用 React、Vite、Tailwind CSS 与 shadcn/ui。生成报告时，测量数据会提交给 Go
          后端保存为任务，再由 Typst 读取数据并排版生成 PDF 和可编辑源码包。
        </p>
        <Callout title="为什么不输出.docx文档？">
          生成.docx文档时，排版可能会乱掉，并且生成效率较低，占用服务器资源多；当前采用的是Typst生成pdf的方案，编译快。如果需要.docx格式，可以自行转换。
        </Callout>
        <p>
          网站通过匿名 Cookie
          确认身份，无需注册账户。使用同一设备的同一浏览器，可以查看原有数据与报告排队进度。
        </p>
        <p>报告任务、提交数据和附件在任务结束 24 小时后自动清理。浏览器中的表单数据由用户自行管理。</p>
        <p>项目已开源，欢迎查看源码、反馈问题或参与改进。</p>
        <p>更多开发文档，请参考Github仓库\docs</p>
        <CodeBlock
          label="本地开发命令"
          defaultValue="start"
          items={[
            {
              value: "download",
              label: "克隆源码",
              language: "bash",
              code: "git clone https://github.com/ahajerry/tj-phyExpReport",
            },
            {
              value: "build",
              label: "本地开发",
              language: "bash",
              code: "pnpm install --frozen-lockfile\npnpm dev",
            },
          ]}
        />
        <Button
          nativeButton={false}
          render={<a href="https://github.com/ahajerry/tj-phyExpReport" />}
          variant="outline"
        >
          <img
            src="/github.svg"
            alt=""
            aria-hidden="true"
            width="16"
            height="16"
            className="size-4 shrink-0 dark:invert"
          />
          访问 GitHub 仓库
        </Button>
      </section>
      <section>
        <h2>DSH Skill</h2>
        <p>
          Deepseek harness
          skill版本正在测试中。skill将会调用网站接口生成实验报告，并本地微调。可以节省ai本地从0生成的时间，保证规范性，同时灵活可调、便于修改。
        </p>
        <p>使用指南：</p>
        <p>
          1. 从项目仓库复制 <code>.dsh/skills/phyexp-report</code> 文件夹到工作目录的{" "}
          <code>.dsh/skills/</code> 下。
        </p>
        <p>2.在DSH中选择上一步中的工作文件夹，否则本skill不会起效</p>
        <p>
          3.提示ai生成实验报告，并附上原始数据和个人信息（学生姓名、学号、组号、实验日期）。首次启动时，会自查并配置MCP服务。
        </p>
      </section>
      <section>
        <h2>茶话会</h2>
        <p>
          欢迎加入 QQ 群，一起探讨大雾实验的奥秘：<code>1127752706</code>。
        </p>
        <img
          src="/qq_group.jpg"
          alt="大雾实验交流群二维码"
          loading="lazy"
          width="256"
          height="320"
          className="h-auto w-48 rounded-lg"
        />
        <p>
          欢迎大雾实验Developer QQ群：<code>622788378</code>。
        </p>
      </section>
      <section>
        <h2>友情链接</h2>
        <p>
          在{" "}
          <a href="https://f.yourtj.de/" target="_blank" rel="noopener noreferrer">
            YourTJ 社区
          </a>{" "}
          和同济同学交流选课经验、分享校园生活。
        </p>
      </section>
      <section>
        <h2>致谢</h2>
        <p>感谢对本项目的开发、运维做出贡献的所有人，尤其是ChatGPT老师，他贡献了一半以上的代码。</p>
        <p>感谢支持本项目的所有人。如果你觉得本项目帮到了你，欢迎打赏，详见QQ群。</p>
        <ContributorCredits />
      </section>
    </LabAbout>
  )
}

function ExperimentPage() {
  const { experimentId } = useParams()
  const experiment = structuredExperimentById.get(experimentId ?? "")
  if (experimentId === "solid-ultrasound" || experimentId === "solid-ultrasound-advanced")
    return (
      <section>
        <h1 className="text-2xl font-semibold">实验入口已失效</h1>
        <Link to="/" className="underline">
          返回实验目录
        </Link>
      </section>
    )
  if (!experiment) return <Navigate to="/" replace />
  return <StructuredExperimentPage key={experiment.id} experiment={experiment} />
}

export default function App() {
  return (
    <Routes>
      <Route element={<AppLayout />}>
        <Route index element={<LabHome />} />
        <Route path="about" element={<AboutPage />} />
        <Route path="stats" element={<StatsPage />} />
        <Route path="materials" element={<LabMaterials />} />
        <Route path="experiments/:experimentId" element={<ExperimentPage />} />
        <Route path="reports" element={<ReportPage />} />
        <Route path="reports/:jobId" element={<ReportPage />} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  )
}
