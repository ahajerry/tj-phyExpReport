# 物理实验报告生成

录入测量数据或导入原始记录后，Go 计算实验结果，Typst 生成中文 PDF 和可离线编辑的源码包。网站支持八项基础实验和四十三项综合性自选实验。报告在生成后 24 小时内可下载。

## 快速启动

```sh
docker compose up -d --build
```

访问 <http://localhost:8080>。镜像构建会编译前后端，部署主机只需 Docker Engine 和 Compose。

在 Linux 或 WSL 开发时，准备 Node 26、pnpm 12.25.1、Go 1.27.4 和 Typst 0.15.1，然后执行：

```sh
pnpm install --frozen-lockfile
pnpm dev
```

开发地址为 <http://127.0.0.1:15173>。部署、测试、字段说明与报告使用见[文档中心](docs/README.md)。
