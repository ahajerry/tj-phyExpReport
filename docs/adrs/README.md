# 架构决策

ADR 解释背景与取舍；当前契约见 [specs](../README.md)，实施进度见 plans。

| 编号 | 决策 | 状态 |
| --- | --- | --- |
| [0001](0001-go-sqlite-runtime.md) | Go、SQLite 与单 worker | 已接受，追认 |
| [0002](0002-typst-rendering.md) | Typst 原生模板与 Go 计算边界 | 已接受，版式经 0006 修订，归档经 0010 修订 |
| [0003](0003-report-source-snapshot.md) | PDF 与源码输入快照同时发布 | 已接受 |
| [0004](0004-documentation-layout.md) | 当前事实、操作、决策和计划分离 | 已接受，归档经 0010 修订 |
| [0005](0005-pinned-pnpm.md) | 固定 pnpm 与唯一锁文件 | 已接受，追认 |
| [0006](0006-latex-layout-parity.md) | 固定原字体并对齐 LaTeX 版式 | 已接受 |
| [0007](0007-remote-report-mcp.md) | 远程 MCP 复用报告队列并隔离调用者 | 已接受 |
| [0008](0008-anonymous-mcp-enrollment.md) | MCP 访客自助开通与独立队列额度 | 已接受 |
| [0009](0009-chapter9-extension.md) | 独立第九章字段目录、课程核对与分批启用 | 已接受，超声入口经 0010 修订 |
| [0010](0010-report-lifecycle-and-tooling.md) | 超声实验、报告期限、原生开发与容器职责 | 已接受 |
| [0011](0011-solid-ultrasound-defects.md) | 合并超声实验、钢标定与旧任务处理 | 已接受，追认 |
| [0012](0012-github-releases.md) | 版本标签、镜像构建和 Release 发布 | 已接受 |
| [0013](0013-main-deployment.md) | 生产机按主分支验证结果拉取镜像 | 已接受，触发方式由 0014 替代 |
| [0014](0014-deployment-notification.md) | Actions 通过受限 SSH 命令通知生产机 | 已接受 |

编号递增；后续替代使用新 ADR 并互链，不改写历史决定。
