# 部署与切换

配置默认值只在 [架构 spec](../specs/architecture.md) 定义；数据内容见 [API spec](../specs/api.md)。生产使用 Dockerfile 最终目标与 compose.yaml，日常开发见 [开发指南](development.md)。

## 使用 Release 镜像部署

从 [GitHub Releases](https://github.com/ahajerry/tj-phyExpReport/releases) 下载同一版本的镜像归档、DSH ZIP 和 SHA256SUMS。以 Linux amd64 的 v261203.1 为例，在包含该版本 compose.yaml 的目录执行：

```bash
sha256sum --check SHA256SUMS
docker load --input phyexp-report-v261203.1-linux-amd64.tar.gz
export REPORT_IMAGE=ghcr.io/ahajerry/tj-phyexpreport:v261203.1
docker compose up -d --no-build --pull never
docker compose ps
```

也可用 Release 正文的摘要命令拉取镜像，并将 `REPORT_IMAGE` 设为同一摘要引用。持续使用该版本时可把 `REPORT_IMAGE` 写入 Compose 的 `.env`。升级已有部署前先按下文排空队列。

## 从源码构建

宿主机需要 Docker Engine 和 Compose v2 或更新版本；无需另装 Go、Node、Typst 或字体。

```bash
docker compose up -d --build
docker compose ps
docker compose logs --tail=100 app
curl http://127.0.0.1:8080/api/health
```

访问 `http://localhost:8080`，用合成数据生成报告并下载两种文件。健康响应只代表服务存活。更完整的隔离验收：`pnpm test:docker`，步骤见 [开发指南](development.md)。构建需要联网，生成报告及源码重编译不需要在线包。

为 DSH 用户启用远程报告功能时，按 [DSH 接入指南](dsh-mcp.md) 配置 HTTPS 和凭据。

没有 Compose 时：

```bash
docker build -t phyexp-report:local .
docker volume create phyexp-report-data
docker run -d --name phyexp-report --init --restart unless-stopped \
  -p 127.0.0.1:8080:8000 -e REPORT_COOKIE_SECURE=0 \
  -v phyexp-report-data:/data --security-opt no-new-privileges \
  --cap-drop ALL --pids-limit 128 --memory 2g phyexp-report:local
```

## 从旧实验版本升级

提前构建并在临时卷完成隔离验收。在反向代理暂时关闭新任务提交入口（网页的 POST /api/reports/jobs，以及 MCP 的 POST /mcp），让旧实例继续处理已经受理的任务。轮询 `GET /api/reports/session` 中的 `queueAheadIfSubmitted`，待排队和运行中的总数为零后再替换实例。

```bash
docker compose up -d --no-build
docker compose ps
```

在同一 Compose 项目名下复用数据卷。服务自动迁移期限元数据，每个终态任务在结束 24 小时后到期，历史任务同样按期限清理；下载需在截止前开始。确认健康后恢复入口。只允许一个实例打开同一卷。

## HTTPS

在 Compose 同目录 `.env` 设置：

```dotenv
REPORT_BIND=127.0.0.1
REPORT_PUBLIC_PORT=8080
REPORT_COOKIE_SECURE=1
```

将 HTTPS 反向代理转发到本机 8080，上传上限至少 30 MiB。其他容器中的代理可通过共同网络访问 `app:8000`。本地 HTTP 使用 Secure=0；不要在 HTTP 环境错误启用 Secure 导致身份无法保存。`.env` 由 Compose 替换变量，Go 不直接读取。

## 构建源与缓存

Dockerfile 为 pnpm、Go 和 apt 提供 BuildKit 缓存；冻结安装复用已下载文件，缺失内容仍联网。当前参数在 Dockerfile 定义：

| 参数 | 用途 |
| --- | --- |
| `DOCKER_REGISTRY` | Node、Go、Debian 镜像仓库；可设 `docker.io` |
| `TYPST_IMAGE` | 官方 GHCR Typst 镜像，版本和摘要固定；换镜像源时保持同一产物 |
| `NPM_REGISTRY` | pnpm 原生安装包与 JS 包的下载源 |
| `GOPROXY` | Go 模块代理，保留校验和验证 |
| `DEBIAN_MIRROR` | 仅用于布局检查阶段的 Debian 软件源，需带协议 |

```bash
docker build --build-arg DOCKER_REGISTRY=docker.io -t phyexp-report:local .
```

基础镜像仓库切换不改变 GHCR 地址或其他软件源。生产构建默认使用官方国际源，运行镜像无需 apt 安装软件包。使用 BuildKit 的 plain 进度日志可以区分镜像拉取、模块下载和编译时间。

## 备份和恢复

停服后备份整个数据卷，包含数据库、PDF、源码 ZIP 和原图。命令中的项目名换成实际部署名，并保持一致：

```bash
mkdir -p backups
docker compose -p phyexpreport-typst stop app
docker compose -p phyexpreport-typst run --rm -T --no-deps --user 0 --entrypoint tar app \
  -C /data -czf - . > backups/report-data.tar.gz
docker compose -p phyexpreport-typst start app
```

恢复前备份当前卷，选择已停止的空卷，避免与旧文件混合：

```bash
docker compose -p phyexpreport-typst stop app
docker compose -p phyexpreport-typst run --rm -T --no-deps --user 0 --entrypoint sh app \
  -c 'tar -xzf - -C /data && chown -R 10001:10001 /data' < backups/report-data.tar.gz
docker compose -p phyexpreport-typst start app
```

不要使用 `down -v` 作为常规停止命令，它会删除持久数据。若报权限错误，检查卷是否可供 UID/GID 10001 写入。PDF 失败查看任务 error 与日志，并检查 `typst --version`、`typst fonts --ignore-system-fonts --font-path /usr/share/fonts/phyexp`；不要把健康检查通过当作排版通过。
