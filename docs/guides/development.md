# 开发与验证

运行配置见 [架构](../specs/architecture.md)，行为定义见 [文档入口](../README.md)。命令从仓库根目录运行。

## 准备和启动

Linux 或 WSL 需要 Node.js 26.14.0、Go 1.27.4、Typst 0.15.1 和项目固定版本的 pnpm。使用 [pnpm 官方安装方式](https://pnpm.io/installation) 安装 `package.json#packageManager` 指定的版本。报告字体位于 `typst/fonts/`。

```bash
pnpm install --frozen-lockfile
pnpm dev
```

Vite 默认地址为 `http://127.0.0.1:15173`，API 代理到 `127.0.0.1:8000`。保存 Go 源码后自动重编译，编译失败保留正在运行的版本。模板修改从下一份报告生效。按 Ctrl+C 停止服务。

开发任务保存到 `output/dev-data/`。`pnpm dev:frontend` 仅启动 Vite，适用于已有后端服务的情况。`pnpm build:backend` 生成 `output/backend-go/reportd`。测试和手动验证请指定临时数据目录，使用合成样本。

## 依赖与版本

依赖变化使用 `pnpm add/remove/update` 并提交对应锁文件；重复安装使用冻结锁文件，不生成其他包管理器锁文件。依赖脚本允许列表位于 `pnpm-workspace.yaml`。升级 pnpm 时同步 packageManager、engines 和维护约束，再验证冻结安装与镜像构建。

```bash
pnpm version:show
pnpm version:set v261031.1
```

版本格式 `vYYMMDD.N`，根包保存为 `YYMMDD.N.0`；该命令不提交、不打标签。编号应使用实际发布日期，更新 CHANGELOG 后再按发布流程处理。

使用 `pnpm format` 格式化 JS/TS 和维护脚本。Biome 使用两空格缩进、双引号和按需分号。`pnpm lint` 在同一配置下检查格式、Hooks 调用顺序、依赖数组等；组件模块导出规则产生警告，本地 UI 组件目录保留例外。React Compiler 专属 ESLint 诊断不再由该插件运行，类型错误继续由 `pnpm build` 中的 TypeScript 编译器检查。避免手改生成的字段目录，更新时运行 `node scripts/mcp-catalog.mjs`，再以 `--check` 核对。

## 提交格式与签名

新提交用英文描述变更。例如 `fix(queue): preserve quotas after report expiry` 和 `docs: explain report downloads`。仓库接受 `feat`、`fix`、`docs`、`style`、`refactor`、`perf`、`test`、`build`、`ci`、`chore` 和 `revert`。可选 scope 使用小写英文字母、数字和 `._/-`。类型或 scope 后可加 `!` 标识不兼容变更，冒号后用一个空格接具体描述。CI 要求描述由可打印 ASCII 字符组成、至少含一个英文字母、首尾无空格；自然英文含义由评审判断。需要正文时，用英文说明动机和影响，技术名词、路径和标识符沿用原文。[Conventional Commits 规范](https://www.conventionalcommits.org/en/v1.0.0/)

为当前仓库配置提交者姓名及已在 GitHub 验证的邮箱，启用默认签名。以下配置写入本地仓库，示例身份需换成本人信息。

```bash
git config --local user.name "Your Name"
git config --local user.email "you@example.org"
git config --local commit.gpgsign true
git config --local tag.gpgsign true
```

**SSH 方式**需要支持 SSH 签名的 Git 2.34+。将公钥以 **Signing Key** 类型登记到 GitHub，私钥由本机或 SSH agent 提供。为本地验签准备受信任的 `allowed_signers` 文件，每行填写身份和公钥，例如 `you@example.org ssh-ed25519 <base64-public-key>`。在独立可信渠道核对公钥指纹后再加入文件。

```bash
git config --local gpg.format ssh
git config --local user.signingkey "$HOME/.ssh/id_ed25519.pub"
git config --local gpg.ssh.allowedSignersFile "$HOME/.ssh/allowed_signers"
```

**GPG 方式**将相应公钥登记到 GitHub，本机保有可签名的私钥。下列指纹换成自己的完整指纹。核验其他贡献者时，先核对其签名公钥指纹，再导入本机密钥环。[GitHub 签名密钥配置](https://docs.github.com/en/authentication/managing-commit-signature-verification/telling-git-about-your-signing-key)

```bash
git config --local gpg.format openpgp
git config --local user.signingkey "YOUR_FULL_GPG_KEY_FINGERPRINT"
```

提交用大写 `git commit -S` 生成加密签名。小写 `git commit -s` 仅追加 `Signed-off-by` 声明。标签命令的签名参数是小写 `git tag -s`。[git commit](https://git-scm.com/docs/git-commit) · [git tag](https://git-scm.com/docs/git-tag)

```bash
git commit -S -m "fix(queue): preserve quotas after report expiry"
git verify-commit HEAD
```

快进合并可直接保留已有签名。创建合并提交时使用 `git merge --no-ff -S -m "feat(queue): integrate report expiry" feature-branch`，并核查分支引入的每个提交。变基会生成新的提交对象，可使用 `git rebase --gpg-sign` 为重写提交签名；拣选用 `git cherry-pick -S`，本地 squash 后用 `git commit -S` 创建最终提交。签名和标题应在推送前完成。

在 GitHub 网页合并时，填写符合仓库约定的最终标题，并检查合并结果。GitHub 使用官方 `web-flow` 密钥签署的提交可以通过平台核验。网页上的 **Rebase and merge** 会重写提交，不能保留原提交签名。查看目标 SHA 的 **Verified** 详情，或使用下列只读查询查看 GitHub 的验证结果；邮箱、作者名与 `Signed-off-by` 均不能独立证明签名身份。[GitHub 签名验证说明](https://docs.github.com/en/authentication/managing-commit-signature-verification/about-commit-signature-verification)

```bash
gh api "repos/{owner}/{repo}/commits/$(git rev-parse HEAD)" --jq '.commit.verification | {verified, reason}'
```

**CI 的提交检查范围**以历史版本 `v1130` 的固定提交 `7f0e440dc6048090d27396cb7ec1b7ffce358c10` 为起点。目标提交必须继承该基准。对于面向 main 的 PR、main 的推送（包括强推）和正式发布标签，检查从基准之后到目标可达的每个提交，包括机器人提交和实际合并提交。PR 使用分支真实 HEAD，GitHub 临时构造的测试合并提交不在范围内。每个提交的标题均须符合上述格式，GitHub REST 对该 SHA 的验证结果须为 `verified: true`。CI 在收到 push 后运行，失败会使对应检查标红。阻止不合规提交进入 main 还需要仓库管理员在 GitHub 分支保护或 ruleset 中启用相应强制规则。正式标签还需通过标签对象的签名验证，见[发布指南](releases.md#发布正式版本)。

## 按变更范围检查

```bash
pnpm test:backend
pnpm test:backend:race
pnpm lint
pnpm test:experiment-data
pnpm test:chapter9
pnpm test:precision
pnpm test:storage
pnpm test:preview
pnpm test:samples
pnpm test:dev
pnpm build
pnpm build:backend
```

后端修改运行 backend；队列/并发修改另运行 race。前端修改运行 lint、相关测试与 build。测试使用 `server/testdata/` 和临时目录，禁止连接用户数据。数值参考规则见 [实验 spec](../specs/experiments.md)。

真实编译全部参考样本并导出供检查的 PDF/源码：

```bash
pnpm test:render --output output/layout-parity/after
pnpm test:layout
```

`test:render` 要求本机 Typst，默认使用仓库字体；`--run` 可缩小到指定 Go 测试名，编译警告也会导致失败。只运行普通后端测试不会证明真实 PDF 排版通过。`test:layout` 自动构建独立 Poppler 检查镜像，断网检查所有输出样本的 A4、嵌入字体和纸张边界，另核对八种基础报告的页数、标题坐标及封面实验名称不换行；可用 `--pdf-dir DIR` 指定样本目录。基准保存在 `server/testdata/layout-baseline.json`。标题坐标源自原 LaTeX 合成样本。2026-11 增补反思和实验原理后，四项基础实验的页数发生变化；2026-12-03 使用 7f0e440 的独立源码和相同合成输入复编，八份 PDF 均与本次产物逐字节一致。`pages` 记录这八份现行报告的精确页数；有差异时通过 `latexPages` 保留原页数。检查工具不会进入生产镜像。仍须逐页目视检查表格溢出、公式、图注与曲线，人工检查重点见 [报告 spec](../specs/reports.md)。

仅验收新增实验的 PDF 目录时，可运行 `pnpm test:layout --pdf-dir output/chapter9-batch2/pdf --chapter9`。该选项保留字体、A4 和文本边界检查，但跳过八项基础报告的基准存在性与几何比较；不能据此宣称基础报告版式回归通过。

## 容器检查

```bash
docker build -t phyexp-report:local .
pnpm test:docker
pnpm test:docker --compose
pnpm test:browser:docker
```

第九章可先运行 `pnpm test:docker --chapter9`，只验收当前已启用的新增入口；仍验证下载鉴权、离线源码复编译和重启持久性。此选项不替代完整 `pnpm test:docker`。维护本地课程资料时，若已准备 `output/chapter9-sources/index.json` 和对应图片，可用 `node scripts/audit-chapter9-sources.mjs` 检查文件完整性。该资料目录不随仓库分发。

`test:docker` 用唯一临时容器/卷验证实验、仪器导入、图片、鉴权、重启与源码离线重编译，结果写入 `output/docker-smoke/`。可设置 `REPORT_TEST_IMAGE` 指定镜像。Compose 模式使用仓库 compose.yaml、随机端口和唯一项目名，不读取用户 `.env`，结果写入 `output/compose-smoke/`，不支持自定义镜像变量。

源码验收在独立容器 `--network none` 下编译并比较 PDF 摘要；内存指标来自 cgroup v2 的 memory.peak，包含服务、编译与图片处理，不是仅编译器 RSS。Docker 验收命令在 Linux/WSL 环境执行。

`test:browser:docker` 在独立 Playwright 测试镜像中检查浏览器表单、图片预览、任务提交以及下载。生产镜像仅包含应用运行所需的工具。

发布编号、CI 检查、GitHub Release 附件和 GHCR 镜像见 [发布指南](releases.md)。
