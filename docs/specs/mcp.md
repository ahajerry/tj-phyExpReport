# 报告 MCP 契约

配置 `REPORT_MCP_CREDENTIALS` 或启用 `REPORT_MCP_GUESTS=1` 后，Go 服务提供 Streamable HTTP `/mcp` 和文件传输端点。协议实现使用官方 Go SDK v1.9.0，服务采用无状态 JSON 响应。所有请求使用个人 Bearer 令牌，拒绝带 `Origin` 的浏览器请求。主体归属与匿名 Cookie 独立。现有报告 [API 和存储规则](api.md) 适用于队列、归属和渲染。管理员发放凭据沿用现有额度，访客额度见下文。

| 工具 | 参数与结果 |
| --- | --- |
| `get_experiment_input` | 可选 `experimentId`。省略时列出实验，指定时返回字段、单位、`fileFormats` 和与网页相同的 `ocrPrompt` |
| `submit_report` | `experimentId`、`requestId`、`input`，可选 `reportInfo`、`imageUploadIds`。成功返回 Job，首次创建及重试沿用同一响应结构 |
| `get_report_status` | `jobId`。排队或生成中返回 Job 和 `pollAfterMs: 2000`，成功后返回两项 `artifacts`（pdf、source，各含 path、filename），失败原因见 Job.error |

`input` 选择一种来源。

- `{"kind":"flat_json","readings":{…}}` 接受网页 OCR 的扁平 JSON。读数推荐使用字符串以保留末尾零。频率输入按字段目录所示单位提交，由服务处理转换。固体声速实验的采集设置与回波记录随扁平 JSON 中的 `ultrasoundRecords` 提交，图片编号对应 `imageUploadIds` 顺序。选测组未测时，各列显式传 `[]`。见[字段目录](fields.md)。
- `{"kind":"json_file","uploadId":"…"}` 读取相同结构的 JSON 文件。
- `{"kind":"instrument_table","uploadId":"…"}` 读取现有 [仪器表格](experiments.md) 格式。

请求编号 `requestId` 长 1–80 个字符，允许 ASCII 字母、数字、下划线和连字符。幂等范围为同一主体与同一编号。任务仍有效时，相同提交内容及上传编号返回同一任务，即使暂存文件已经过期或服务已经重启。同一编号改变读数、封面或上传编号会返回 `REQUEST_CONFLICT`。并发重试只受理一次，幂等记录、任务、配额和提交统计在同一事务中写入。

有效期与网页一致，依据 Job 的 `expiresAt` 判断。到期后可以用原编号提交一份新任务；若输入引用已经失效的上传编号，需要先重新上传文件。新提交独立扣除配额。过期、缺失或其他主体的任务在状态工具中均返回 `NOT_FOUND`，下载端点均返回 404。客户端应在截止前保存所需文件。[任务状态和保留规则](api.md#持久化)

工具错误包含 `code` 与 `message`，包括 `INVALID_INPUT`、`NOT_FOUND`、`UPLOAD_NOT_FOUND`、`REQUEST_CONFLICT`、`QUOTA` 和 `SERVER_ERROR`。HTTP 认证失败为 401，禁止的 Origin 为 403，限速或并发容量不足为 429。

| 文件接口 | 行为 |
| --- | --- |
| `POST /api/mcp/uploads` | 单个 multipart 文件字段 `json`、`table` 或 `image`。成功为 201，返回 `uploadId` 与 `expiresAt` |
| `GET /api/mcp/jobs/{jobId}/artifacts/{kind}` | `kind` 为 `pdf` 或 `source`。成功为附件下载，任务未完成、已过期、不存在或归属不符均返回 404 |

图片须为已校正方向且尺寸不超过 3000×3600 的 JPEG，每份最大 8 MiB。文件接口是主体隔离的内存暂存，JSON 至多 64 KiB，仪器表至多 2 MiB。上传响应里的 `expiresAt` 是该文件的 15 分钟期限，重启失效。报告 Job 里的同名字段表示报告保留期限。已入队报告可在重启后查询。暂存每主体最多 24 文件和 32 MiB，全局最多 256 文件和 64 MiB。每主体每分钟最多 120 个 MCP 或文件请求，服务并发最多 16 个。MCP 调用体最大 384 KiB，实际报告输入、文件和组合大小受 [报告请求边界](api.md) 约束。

## 匿名开通

启用后，客户端本地生成 32 字节随机令牌，以 64 字符小写十六进制字符串作为 `Authorization: Bearer <令牌>` 发送空请求 `POST /api/mcp/guest`。成功返回 204。同一令牌重放成功，不重复计数。SQLite 保存摘要，重启后仍可访问原主体在保留期限内的报告。令牌遗失时无法恢复访客身份。

每小时最多开通 120 个访客，同一连接来源最多 30 个，超限返回 429。来源按连接的对端地址计算。反代部署时，对端可能是同一个代理，配额由该代理后的客户端共享。服务端不信任转发 IP 请求头。每个访客每天最多提交 10 份报告，全部访客每天合计最多 100 份，最多同时有 12 个访客任务在排队或生成。开通计数、队列额度与幂等检查均使用 SQLite 事务。
