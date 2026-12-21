# 文档中心

当前系统使用 React/TypeScript、Go、SQLite 和 Typst。当前行为只在 specs 定义；操作、决策与历史记录分别维护。

| 任务 | 入口 |
| --- | --- |
| 理解模块、运行环境与任务生命周期 | [架构](specs/architecture.md) |
| 对接接口、身份、额度和存储 | [API 与存储](specs/api.md) |
| 对接远程报告 MCP | [MCP 契约](specs/mcp.md) |
| 查阅输入字段、单位与默认值 | [字段目录](specs/fields.md) |
| 理解计算、修约、导入和兼容输入 | [实验规则](specs/experiments.md) |
| 查阅已启用综合性自选实验的计算规则 | [第九章规则](specs/chapter9.md) |
| 维护报告、图表、字体和源码快照 | [报告契约](specs/reports.md) |
| 理解页面、录入与下载行为 | [前端契约](specs/frontend.md) |
| 启动开发环境、测试、发布编号 | [开发指南](guides/development.md) |
| 验证、版本发布与离线镜像 | [发布指南](guides/releases.md) |
| 部署、升级与任务排空 | [部署指南](guides/deployment.md) |
| 修改 UI、组件与 CSS | [前端维护](guides/frontend-ui.md) |
| 编辑下载的源码并重新编译 | [源码使用](guides/typst-source.md) |
| 在 DeepSeek Harness 生成报告 | [DSH 接入指南](guides/dsh-mcp.md) |
| 了解重要取舍 | [ADR 索引](adrs/README.md) |
| 查看多普勒通用模板整理与未验证项 | [多普勒模板](plans/2026-12-10-doppler-template.md) |

本轮的完整计划、后续确认的范围与实际验收结果见[固体声速实验合并与项目整理计划](plans/2026-12-03-report-maintenance.md)。

文档维护约束见 [AGENTS.md](../AGENTS.md)。第三方许可证保存在 `docs/licenses/` 和对应资产目录。`output/` 仅保存本机生成的合成验收资料，不属于文档契约或 Git 交付。
