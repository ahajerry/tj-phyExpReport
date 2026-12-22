# 部署与切换

配置默认值只在 [架构 spec](../specs/architecture.md) 定义；数据内容见 [API spec](../specs/api.md)。生产使用 Dockerfile 最终目标与 compose.yaml，日常开发见 [开发指南](development.md)。

## 主分支自动部署

[CD 工作流](../../.github/workflows/cd.yml) 在 main 更新时执行[验证与发布](releases.md)。成功后，[Deploy production](../../.github/workflows/deploy.yml) 通过 SSH 通知生产机，等待[部署程序](../../deploy/pull.py)返回结果。设计依据见 [ADR 0014](../adrs/0014-deployment-notification.md)。

生产机需有 Linux、OpenSSH、Git、Python 3.10+、Docker Compose、可访问的 GitHub 公共 API 和 GHCR。以运行现有 Compose 项目的账号执行，项目目录中应有 `compose.yaml`、可写的 `.env`，且端口仅绑定 IPv4 回环地址。运行中的 app 必须有可追溯的 OCI revision 和可用的本地镜像引用。安装时从已审核的提交单独复制脚本，后续修改也需要单独更新。

```bash
install -m 700 deploy/pull.py /opt/phyexp-report/pull.py
```

仅在首次配置或轮换时，在仓库外的安全临时目录执行 `ssh-keygen -t ed25519 -f ./phyexp-notify -N '' -C phyexp-actions-notify` 生成独立密钥。将下面的选项和公钥写在部署账号的 `~/.ssh/authorized_keys` 同一行，保留其他条目。替换公钥占位符，禁止将普通登录密钥用于通知。

```text
restrict,command="cd /opt/phyexp-report && exec /usr/bin/python3 -I -u pull.py --notify" ssh-ed25519 <公钥> phyexp-actions-notify
```

在仓库 Actions Secrets 配置下表各项。先通过已信任的管理连接核对主机公钥指纹，再保存主机公钥。使用临时目录传输完密钥后清理本地临时副本。轮换时测试新密钥后再移除旧的通知公钥。

| Secret | 内容 |
| --- | --- |
| `PHYEXP_DEPLOY_HOST`、`PHYEXP_DEPLOY_PORT`、`PHYEXP_DEPLOY_USER` | SSH 主机、端口、用户名 |
| `PHYEXP_DEPLOY_HOST_KEY` | 服务器 Ed25519 主机公钥的前两列，格式为 `ssh-ed25519 AAAA…` |
| `PHYEXP_DEPLOY_KEY` | 通知专用 OpenSSH 私钥全文 |

通知命令只接受 `deploy <40 位提交号> <发布运行编号>`。SSH 登录不执行传入的命令文本。切换到通知方式时，在首次部署成功后用 `crontab -e` 移除旧的 `phyexp-cd` 任务，不需要设置定时任务。

脚本用文件锁串行执行，检查 main 最新签名、对应 push 工作流、成功任务名中的摘要和提交祖先关系。拉取指定摘要并核对 revision 后，用独立的 tmpfs 测试健康接口、关于页和 JS 文件。再按[排空契约](../specs/api.md)等待在途请求和队列清零，最长十分钟，切换前复查 main。仅首次从 `v261203.1` 升级时因旧服务没有排空开关，要求队列连续空闲 30 秒，宜选低峰期。后续使用容器内的临时标记。

Deploy production 的运行摘要会区分已部署、已是当前版本和因 main 更新而跳过，并链接到对应提交和发布记录。确认线上版本时，对照摘要中的提交号和以下输出，再检查公开页面。通知失败时查看任务日志，修复后可单独重跑该工作流。主机上手动执行 `python3 pull.py` 可对当前 main 执行同一检查和部署。

```bash
cd /opt/phyexp-report
docker compose ps
docker inspect -f '{{index .Config.Labels "org.opencontainers.image.revision"}}' "$(docker compose ps -q app)"
```

切换成功后脚本在 `.env` 保存镜像摘要，`cd.previous` 记录旧镜像。切换中断留下 `cd.pending` 时，远程通知会报错，在主机项目目录执行 `python3 pull.py` 恢复旧镜像并暂停。切换后本机检查失败会尝试回滚并创建 `cd.pause`。如有恢复失败，保留现场和旧镜像，先检查 Docker 状态及日志。人工维护前执行 `touch cd.pause` 并等待正在执行的部署退出。确认故障已修复、没有待恢复操作后执行 `rm -f cd.pause` 重新启用。不要清理运行中或回滚所需的镜像。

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
