# 更新记录

正式发布从 `v261203.1` 起使用 `vYYMMDD.N`，同一天从 1 递增。`package.json` 中的版本为 `YYMMDD.N.0`。

## v261203.1

2026-12-03

- 合并两个固体超声实验，新增铝的独立标定、可缺省的底面回波、采集设置与实测波形记录。网页和 MCP 使用同一份输入契约，提供 51 项实验。
- Go 与 Typst 一起生成 PDF 和可离线复编译的源码包。报告任务在结束后保留 24 小时。网页支持查看报告任务、下载和匿名聚合统计。
- 网页将 PNG、JPEG 和 WebP 转为 JPEG 后上传，Go 验证图片。MCP 访客可查询字段、提交读数和下载产物。
- Linux/WSL 使用原生开发工具链，生产镜像独立构建。PDF 布局和浏览器验收各使用专用容器。升级 pnpm 和项目依赖，由 Biome 统一 JS/TS 检查与格式化。
- 清理停用的实现和文档。当前契约、开发和部署说明见[文档中心](https://github.com/ahajerry/tj-phyExpReport/blob/v261203.1/docs/README.md)。
- GitHub Actions 编译生产镜像并生成 Release 附件，提供镜像归档、DSH 技能包和校验和。
- 自本版本起，新增提交须使用英文 Conventional Commits 并通过 GitHub 签名验证。正式版本使用签名标签。

升级前先暂停提交并让旧任务完成。升级后，已有报告也适用 24 小时保留期限。[部署指南](https://github.com/ahajerry/tj-phyExpReport/blob/v261203.1/docs/guides/deployment.md)

## 历史版本

以下标签沿用当时的提交说明。两个同名版本的标签指向最后一次同名提交，表中列出相关改动。建库前的 v0930、v1001、v1001.1、v1002 只有文字记录，缺少可独立检出的提交。

| 版本 | 提交 | 变更 |
| --- | --- | --- |
| v1130 | [7f0e440](https://github.com/ahajerry/tj-phyExpReport/commit/7f0e440dc6048090d27396cb7ec1b7ffce358c10) | 加入综合性自选实验、站点图标和顶栏导航 |
| v1120 | [54e7a6e](https://github.com/ahajerry/tj-phyExpReport/commit/54e7a6ec344650cfd97ee47bf69eb19665426b5a) | 修订八项基础实验报告模板 |
| v1111.1 | [775d575](https://github.com/ahajerry/tj-phyExpReport/commit/775d575232a7017af980b14763a1020cb0fa7328) | 加入 DSH 技能、MCP 服务并调整字段默认值 |
| v1111 | [074b90f](https://github.com/ahajerry/tj-phyExpReport/commit/074b90ffb8eee86308dd4e38713dc976a95cdaea) | 修复扭摆计算，加入资料与指标导航 |
| v1110.1 | [0aed474](https://github.com/ahajerry/tj-phyExpReport/commit/0aed4745a99d29f8be8f97f1fe48650edef63942) | 合并 Typst 版本 |
| v1110 | [1834d51](https://github.com/ahajerry/tj-phyExpReport/commit/1834d513b0c6d7a743fbbce33ac6f5acc734b0fc) | 更新开发文档 |
| v1030.1 | [6a4ac04](https://github.com/ahajerry/tj-phyExpReport/commit/6a4ac0409e0a44027d52a7117d2f35e2e70181e0) | 重做首页、组件与字体 |
| v1030 | [611f790](https://github.com/ahajerry/tj-phyExpReport/commit/611f7904b32174ec3ce000036c26161ae2462f9a) | 调整波尔相位、声速频率和示波器设置 |
| v1022 | [8cb9da7](https://github.com/ahajerry/tj-phyExpReport/commit/8cb9da73676c97255004575308da78d075d01867) | 修订扭摆、油滴和透镜计算与模板 |
| v1021.1 | [126224a](https://github.com/ahajerry/tj-phyExpReport/commit/126224a1a62e90e38df31b31f244dff42c65b2a1) | 修复扭摆数据计算 |
| v1021 | [a9efda1](https://github.com/ahajerry/tj-phyExpReport/commit/a9efda16e562f9213266bd5e18893b3d0c996efd) | 支持科学计数法及透镜方向切换 |
| v1019 | [3a0fa49](https://github.com/ahajerry/tj-phyExpReport/commit/3a0fa49bd4671b87b72bd65b1387641d609da660) | 调整透镜录入格式 |
| v1016 | [4750356](https://github.com/ahajerry/tj-phyExpReport/commit/4750356e94ad067a84a54afff0fe53d32320355c) | 补充 Go 部署说明，更新透镜测量与比热报告 |
| v1014 | [b868a51](https://github.com/ahajerry/tj-phyExpReport/commit/b868a516c9743ea96d9ab29d751d62e44f4d89b0) | 受迫振动按表头识别，更新致谢 |
| v1013 | [674239c](https://github.com/ahajerry/tj-phyExpReport/commit/674239cfa7a49a4443b7d82cc1a53afe5df0655f)、[250b4ed](https://github.com/ahajerry/tj-phyExpReport/commit/250b4ed0314fd30c10f2ab374370d4637f6f9946) | 更新油滴模板、透镜选测与受迫振动行数 |
| v1012 | [0113a3d](https://github.com/ahajerry/tj-phyExpReport/commit/0113a3d464f84596a34bea0705476628f93161b1) | 受迫振动支持 XLSX 导入后编辑 |
| v1011 | [aa9c882](https://github.com/ahajerry/tj-phyExpReport/commit/aa9c882c51cf741d13d871a3b77f02926e8e331b)、[679bc1d](https://github.com/ahajerry/tj-phyExpReport/commit/679bc1dd4fb136de725db20d5a31e783090957ac) | 李萨如图按实填数据绘制，修正扭摆圆球处理 |
| v1009 | [fb26e41](https://github.com/ahajerry/tj-phyExpReport/commit/fb26e4148991a98cf1ffd37de59ebff5e57b67b8) | 恢复油滴与扭摆手工录入 |
| v1005 | [ac978df](https://github.com/ahajerry/tj-phyExpReport/commit/ac978df274ec876fd65c08721635fc5119cff518) | 更新油滴组数和示波器录入 |
| v1004.1 | [912a7f5](https://github.com/ahajerry/tj-phyExpReport/commit/912a7f5d2f96d5cef1fb80623fe57ded5cedd82a) | 新增示波器实验 |
| v1004 | [7b693d3](https://github.com/ahajerry/tj-phyExpReport/commit/7b693d3a60383d7ed95eae8cf91088cfe1364c2f) | 扭摆与油滴支持数据文件上传 |
| v1003.1 | [17c53a2](https://github.com/ahajerry/tj-phyExpReport/commit/17c53a29134a00a74034bce203d2669a5a0530e9) | 修复原始图片额外空白页 |
| v1003 | [1f175e8](https://github.com/ahajerry/tj-phyExpReport/commit/1f175e80ab8c2a155a0e02d0ad4bfeeaf18634bd) | 统一声速后端并整理目录 |
