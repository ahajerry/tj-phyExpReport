# API 与存储

同源 `/api`，错误 JSON 为 `{"error":"说明"}`。API 响应设置 `Cache-Control: no-store` 与 `X-Content-Type-Options: nosniff`；未知路由、未支持方法返回 404。

部署排空期间，`POST /api/reports/jobs` 和 `POST /mcp` 返回 503 和 `Retry-After: 15`，查询与下载继续可用。`GET /api/health` 的 `X-Report-Drain` 响应头为 `open`（正常）、`waiting`（仍有提交请求）或 `ready`（入口已关闭且在途提交已结束）。`ready` 后仍需确认全局队列为空。容器内 `/tmp/reportd-drain` 的修改时间在两分钟内时生效，停止刷新后自动恢复。没有远程切换接口。

| 方法与路径 | 成功 | 失败 |
| --- | --- | --- |
| `GET /api/health` | 200，service/revision/backend | 不创建身份，不验证渲染 |
| `GET /api/stats?days=30` | 200，公开聚合统计 | 非 7、30、90 天返回 400 |
| `POST /api/stats/pageviews` | 204，记录页面导航 | 事件无效 400 |
| `GET /api/reports/session` | 200，Session，可选正整数游标 before | 无效游标 400、存储错误 500 |
| `POST /api/reports/import-table` | 200，data/parameters/reportInfo | 无效输入 400 |
| `POST /api/reports/jobs` | 202，Job | 校验 400、额度 429、存储 500 |
| `GET /api/reports/jobs/{id}` | 200，Job | 不存在或归属不符 404 |
| `GET /api/reports/jobs/{id}/download` | 200，PDF 附件 | 未完成、文件缺失、归属不符 404 |
| `GET /api/reports/jobs/{id}/source` | 200，ZIP 附件 | 未完成、文件缺失、归属不符 404 |

PDF 类型为 `application/pdf`，文件名 `{experimentId}-report.pdf`；源码类型为 `application/zip`，文件名 `{experimentId}-report-source.zip`。两者均通过 attachment 下载，读取已归档文件，不重编译、不增加额度。源码内容见 [报告契约](reports.md)。

## 请求边界

```ts
type Payload = {
  experimentId: string;
  data: Record<string, (string | number | null)[]>;
  parameters: Record<string, string | number>;
  ultrasoundRecords?: { settings?: Record<string, object>; echoes?: object[] };
  reportInfo?: { student?: string; student_id?: string; group?: string; date?: string };
};
```

读数推荐字符串；JSON 数字保留原始十进制文本，不先转 float64。拒绝布尔值、非法数字和未支持的实验 data/parameters 字段；空读数是否有效按实验校验。实验字段、单位见 [字段目录](fields.md)，跨字段约束与旧输入边界见 [实验规则](experiments.md)。封面值可留空，每项最多 120 字、不得包含控制字符；声速兼容旧 partner 输入但不展示。

| 请求/附件 | 限制 |
| --- | --- |
| JSON | 64 KiB，一个对象，正数 Content-Length |
| multipart 总体 | 30 MiB，正数 Content-Length，`X-Report-Request: 1` |
| payload | 唯一 JSON 字段，64 KiB |
| images | 最多 5 张，每张 JPEG 最大 8 MiB、3000×3600；示波器最多 2 张 |
| table | 至多 1 个，2 MiB，仅支持相应仪器 CSV/XLSX |
| XLSX 解压 | 32 MiB、2000 个 ZIP 条目、10000 行 × 256 列 |
| 原始记录表 | 最多 3 张，2–8 列，每表最多 60 行；标题 200 字、单元格 80 字 |

允许重复 `images`，未知字段以及重复的 `payload` 或 `table` 会被拒绝。网页可选择 PNG、JPEG、WebP，上传时已归一为 JPEG。服务端验证 JPEG 并保存为生成的名称，细节见 [报告契约](reports.md)。

表格流程：向 import-table 上传 payload `{experimentId,reportInfo}` 与 table，得到可编辑读数，再向 jobs 提交编辑后的 JSON。也接受直接向 jobs 上传表格：导入数据替换手填读数，非空用户封面覆盖文件封面。原 CSV/XLSX 不归档，持久化最终提交数据。JSON 的 `sourceTables` 属于兼容输入，经行列和文本限制验证；标准前端流程由后端从读数生成记录表。

## 响应、身份与额度

```ts
type Job = {
  id: string; experimentId: string;
  status: 'queued' | 'running' | 'done' | 'failed';
  progress: number; stage: string; error: string | null;
  queueAhead: number; createdAt: string; imageCount: number;
  startedAt: string | null; finishedAt: string | null; expiresAt: string | null;
};
type Session = {
  userId: string; dailyLimit: 50; usedToday: number;
  queueAheadIfSubmitted: number; jobs: Job[]; nextBefore?: number;
};
```

Session 仅包含当前浏览器的任务。每页按提交顺序从新到旧返回至多 20 项，有 `nextBefore` 时将它作为下一次请求的 `before` 参数。依据提交顺序翻页，在相邻两次请求之间新建或清理任务不会使已读任务重复出现。单个任务可直接按 ID 查询。

| 状态 | 时间与行为 |
| --- | --- |
| queued | `queueAhead` 为全站在该任务之前排队或运行的任务数。`queueAheadIfSubmitted` 是此刻提交新任务前全站待处理总数。 |
| running | 首次领取时写入 `startedAt`。服务重启会将中断的任务放回队列，保留首次领取时间。 |
| done | PDF 和源码包均已写入后发布。响应包含 `finishedAt` 和 `expiresAt`，均以绝对时间表示。 |
| failed | 保存错误说明并设置与成功任务相同的保留期限。 |

新任务的时间字段采用带时区的 RFC3339，尚未发生的时间为 null。网页匿名用户和已配置凭据的 MCP 用户每日最多提交 50 份，日期以 Asia/Shanghai 为界。任务受理即占用配额，生成失败仍然计数。查询、导入、下载、校验失败和成功的幂等回放均不额外占用配额。MCP 访客限额另见 [MCP 契约](mcp.md)。

Cookie `report_user` 为 64 位小写十六进制随机值，HttpOnly、SameSite=Lax、Path=/、有效一年。查询与下载按完整 Cookie 隔离，仅向当前用户展示身份前 8 位。清除 Cookie 后无法恢复旧身份。

## 持久化

SQLite 表 `jobs` 存储提交内容、状态、来源和时间。每人每日配额存入独立的 `quota_usage`，在同一事务中扣除，按上海日期清理。MCP 幂等记录、访客摘要与开通计数分别存入 `mcp_requests`、`mcp_guests` 和 `mcp_guest_issuance`，见 [MCP 契约](mcp.md)。数据目录包含：

- `reports.sqlite3` 及 WAL/SHM、`server.lock`；
- `reports/{id}.pdf` 与 `reports/{id}.typ.zip`；
- `original-images/{id}/` 原图；
- `work/` 临时编译目录，任务结束清理。

保留期只从成功或失败的 `finishedAt` 开始。当前时刻达到 `expiresAt = finishedAt + 24h` 时，任务从列表消失，网页状态及下载端点返回 404，MCP 返回相同含义的错误。到期前已打开的文件可继续传输。服务在启动时和运行期间每分钟清理到期任务的双产物、图片、提交数据、错误、工作残留和关联的幂等记录，删除失败会在下次清理重试。工作目录通常随编译结束清理，启动时也清理崩溃遗留的工作目录。删除任务后同日配额和累计统计仍有效。浏览器的表单缓存独立于服务端保留期。见[前端契约](frontend.md)。

升级时，旧成功任务用现存 PDF、源码包中较晚的修改时间推定完成时间；失败任务或缺失产物的旧成功任务使用创建时间。推定值持久化，重启保持原截止时间。迁移只为当天配额继承已有受理量，公开统计从新版本初次启动开始。旧实例排空队列的操作见[部署指南](../guides/deployment.md)。

## 公开统计

前端在首次进入页面和路由导航时向 `POST /api/stats/pageviews` 提交一次事件。Content-Type 为 application/json，请求体最多 256 字节，仅包含 `eventId`，其值为小写十六进制 UUID 字符串。重复发送同一事件在去重期内仍返回 204。

`GET /api/stats` 默认返回 30 天，可选 7、30、90 天。返回统计开始时刻 `startedAt`、自该时刻起的累计值 `total`、所选期间从早到晚的 `daily` 数组。每日项比累计值多一个上海日期 `day`，没有流量的日期仍返回零计数。范围的起点不早于统计启用日。

| 指标 | 口径 |
| --- | --- |
| `pv`、`uv` | PV 计页面访问事件。每日 UV 通过独立的 HttpOnly Cookie `stats_visitor` 与上海日期取摘要去重；累计 UV 为每日 UV 之和。任务轮询和统计查询不产生 PV。 |
| `submitted`、`done`、`failed` | 分别在受理和进入终态时写入该日计数，并与对应状态变更一同提交。跨日任务的受理和完成可以属于两天。 |
| `experiments`、`sources` | 按实验 ID 和受理来源（web 或 mcp）分别列出提交次数。 |
| `averageWaitMs`、`averageCompileMs` | 前者是创建后到首次领取的等待时间，后者是实际 Typst 编译调用耗时。分别以样本总时长除以样本数，无样本返回 null。 |
| `pdfDownloads`、`sourceDownloads` | 网页和 MCP 的成功下载响应（GET 200 或 206）按次累加。失败请求和条件命中不计。 |

长期保存每日聚合值。事件 ID 和每日访客摘要在 48 小时后由清理任务删除，公开结果不含 Cookie、IP、访问路径、任务编号、封面信息、实验读数或图片。采用 `/api/stats` 路径的独立访客 Cookie 避免首次页面统计请求与报告会话争用同一身份 Cookie。
