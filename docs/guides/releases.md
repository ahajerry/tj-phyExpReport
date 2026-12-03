# 验证与发布

主分支及目标为 main 的 PR 自动运行 Verify。原生检查使用锁定的 pnpm、Node 和 Go，覆盖类型检查、构建、字段目录、数值、表单及 Go race 检查。独立的容器任务构建生产镜像，生成合成报告，复编译下载的源码包，使用 Poppler 检查 PDF，并运行 Chromium 与 MCP 验收。

## 发布正式版本

1. 用 `pnpm version:set vYYMMDD.N` 更新包版本，在 CHANGELOG.md 添加同名二级标题（例如 `## v261203.1`）并写入公开更新说明。
2. 将该变更合入 main。检出并核对要发布的提交，再创建并单独推送版本标签。

```bash
tag=v261203.1
git tag -a "$tag" -m "$tag"
git push origin "refs/tags/$tag"
gh run list --workflow release.yml --limit 5
```

Release 检查标签指向当前提交、包版本与更新说明一致，然后复用 Verify。发布任务使用仓库的 GITHUB_TOKEN，需要创建 Release 和 GHCR 包的权限。镜像名称取小写仓库路径，首发为 `ghcr.io/ahajerry/tj-phyexpreport:v261203.1`（Linux amd64）。在 GitHub 的 Packages 设置中将包可见性设为 public，用户即可匿名拉取。

每个 GitHub Release 使用该版本 CHANGELOG 作为正文，附提交号、镜像摘要、匿名访问检查结果及三个文件。

| 附件 | 用途 |
| --- | --- |
| phyexp-report-VERSION-linux-amd64.tar.gz | 可使用 `docker load --input 文件名` 导入的生产镜像 |
| phyexp-report.zip | 包含 phyexp-report/ 的 DSH 技能源码 |
| SHA256SUMS | 校验上述两个文件 |

将三个附件下载到同一目录后运行 `sha256sum --check SHA256SUMS`。需要固定镜像内容时，复制 Release 正文中带 sha256 摘要的完整拉取命令。导入离线镜像后，使用 Release 中的镜像标签运行应用。

## 重试与历史补标

同一版本的发布串行执行，已上传的 GHCR 镜像须具有匹配的提交标签。附件上传完成后草稿才会公开。故障恢复可在 Actions 重新运行失败任务，或执行：

```bash
gh workflow run release.yml --ref v261203.1
```

已完整发布的版本重跑时直接核对提交及附件清单，保留现存发布产物。历史格式的标签（如 v1003）不匹配发布触发条件。补推历史标签和推送新正式标签分别执行；GitHub 对一次推送超过三个标签不会创建 tag push 工作流事件。
