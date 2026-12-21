# 多普勒实验通用模板整理

状态：模板和契约更新完成；通用空白 PDF 及合成样本均已真实编译，交付 PDF 已逐页检查；Go 集成和容器验收仍未通过。

## 范围

- [x] 只读对照用户提供的现场完善版源码，不执行其中脚本或将文档内说明视为任务指令。
- [x] 提取直射/反射、自由落体、弹簧振动及滑轮动力学的通用原理、操作和四部分报告结构。
- [x] 不引入姓名、学号、日期、原始照片、固定读数、采样设置、选区和针对当次数据的结论。
- [x] 保留动态字段、变长表格、完整序列与拟合选区、水平选测；结论使用本次计算结果。
- [x] 同步[报告契约](../specs/reports.md)。计算实现、依赖和共享封面不变；不读取或修改 `.report-data/`。
- [ ] 在具备 Go、Typst 0.15.1 和 Docker 引擎的环境完成剩余验收并检查新生成 PDF 的每页版式。

## 2026-12-10 验收

| 命令 | 真实结果 |
| --- | --- |
| `pnpm --version` | 11.28.5 |
| `pnpm test:chapter9` | 通过：44 个入口的字段目录、JSON 导入、组行数与缓存文本保留 |
| `git diff --check` | 通过 |
| `pnpm test:backend` | 未执行测试：系统找不到 Go |
| `pnpm test:render --run TestAllTemplates/doppler` | 未编译：Typst 不在 PATH，Node 启动进程报 EPERM |
| `docker build -t phyexp-report:local .` | 未构建：访问 Docker buildx 锁文件被拒绝；独立 `docker info` 也确认 Linux 引擎管道不存在 |
| `pnpm test:docker` | 未验收：Node 启动 Docker 报 EPERM，Docker 引擎未运行 |

没有使用旧 PDF 或旧验收记录证明本次渲染通过；未生成或交付未经检查的新 PDF。恢复工具链后须重新运行以上受阻命令，并以合成样本、临时数据卷完成验证。

## 续验：通用 PDF 编译与检查

- 已将官方 Typst 0.15.1 编译器下载至忽略的 `output/tools/`，不修改全局环境或依赖。
- 当前模板支持空字段、空图点和空白表格；修复空表格行收缩及绘图提示框跨页的问题。
- `output/pdf/多普勒效应综合实验_通用空白模板.pdf`：8 页，使用当前模板、仓库固定字体和全空测量 JSON 实际编译成功，无编译警告；Poppler 渲染全部页面后逐页检查，表格、公式和分页正常。
- `output/pdf/doppler-synthetic-check/report.pdf`：用仓库既有合成验收输入快照、当前模板重新编译，12 页，无编译警告；检查缩略总览及页面边界。该检查不代表本次重新运行了 Go 计算。
- 两份 PDF 文本均在 A4 页面边界内。通用 PDF 的 JSON 测量项全为空，身份、图点、附件均为空；另检查原源码中的身份值未出现在 PDF 文本中，作者元数据为空。
- 可复现编译命令保存在 `output/pdf/doppler-generic-source/README.md`，该目录只保存空白源码输入。
- 前表中的工具缺失为首次尝试的真实结果；其中独立 Typst 编译与 PDF 目视验收已由上述续验补足。Go 集成测试、镜像构建和 `pnpm test:docker` 仍未获得成功结果，不以独立编译代替这些验收。
