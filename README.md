# ComicAtlas

ComicAtlas 是自托管的个人漫画、视频与动漫库：导入 ZIP、CBZ 和本地目录，或接入在线书源与 CloudStream 动漫来源，在浏览器里阅读、播放、追更，管理章节、进度、收藏与评价。3.x 使用 Go + SQLite 后端和 Vue 前端，支持 Docker Compose 和 Windows/Linux 桌面安装。

**当前版本**：v3.2.0（正式版）。变更与升级说明见 [3.2.0 发布说明](docs/releases/v3.2.0.md)，历史版本见 [Releases](https://github.com/nian0122/ComicAtlas/releases)。

本仓库只包含发布所需的运行源码、构建配置、发布工具和公开文档；应用开发与测试在独立仓库维护。

## 桌面安装（Windows/Linux）

除 Docker Compose 外，Windows 和 Linux 桌面安装包通过 GitHub Releases 分发（tag `desktop-v<version>`）：从 [Releases](https://github.com/nian0122/ComicAtlas/releases) 获取后按向导或一条命令安装，默认本机回环运行，无需 Docker、Node 或 Java。`config.json` 可把阅读/管理绑定到局域网地址（管理端没有登录认证，需自行限制来源）。安装、目录、配置、端口、备份、升级与卸载步骤见 [桌面安装指南](docs/install-desktop.md)。桌面安装只是 Docker 之外的替代方式，下面的 Docker 使用方式不变。

## 功能

- 导入：ZIP、CBZ（含 `.z01` 起的分卷）和本地目录。
- 在线书源：内置 E-Hentai 与 Mihon 扩展源（支持自建扩展仓库和内容分级），来源浏览、多源搜索、分组/筛选/偏好、登录 Cookie、Cloudflare 挑战求解、在线收藏/追更/下载。
- 动漫在线：接入 CloudStream 动漫插件仓库，支持插件安装与启停、分区首页与搜索、线路解析与站内播放、动漫封面/图片/播放代理、收藏追番、追更定时器、观看历史与来源设置管理，管理端提供独立动漫管理。
- 阅读：影院式图片阅读与连续滚动跨章、本地/在线视频与动漫放映室统一使用 Video.js 播放器、移动端布局、阅读进度、收藏、评价和阅读标记，支持本地与在线续读。
- 整理：分类、标签、元数据与封面编辑、章节排序、批量编辑和目录移动。
- 在线工作台：管理端来源与扩展管理、独立动漫管理、作品详情、章节预览、下载与追更。
- 媒体：轻量副本生成、高清副本释放、视频转码、存储统计与存储浏览。
- 维护：任务中心、回收站与恢复、永久清理、定时 SQLite 快照、ZIP/CBZ 导出。
- 桌面：Windows/Linux 安装包与托盘，随包提供 Java 21、Mihon 与 CloudStream 宿主，配置与数据在安装目录，支持严格端口、监听地址与 Cloudflare 求解器配置。
- 可选 AI：对接 OpenAI 兼容的视觉模型，按需生成元数据候选，默认关闭。

## 在线书源

管理端「来源」页（`http://127.0.0.1:18079/manage/sources`）用于添加扩展仓库（默认不预置；仅 HTTPS，需确认签名指纹）、安装和启用 Mihon 扩展、管理来源、导入需要登录的站点 Cookie；扩展目录按安全/混合/成人分级筛选。阅读端 `/online` 浏览和搜索漫画来源，`/online?medium=anime` 或「动漫馆」进入动漫来源，收藏与更新在 `/favorites`、`/history` 和在线工作台查看；动漫插件、来源与设置管理在 `/manage/anime`。在线来源需要访问第三方站点，来源改版或限流时可能失效。

使用 Cloudflare 托管挑战的来源时，可另跑 FlareSolverr 或 Byparr 并在 `.env` 设置：

```dotenv
COMICATLAS_MIHON_CHALLENGE_SOLVER=http://host.docker.internal:8191
COMICATLAS_MIHON_CHALLENGE_TIMEOUT=60s
COMICATLAS_MIHON_CHALLENGE_FALLBACK=true
```

求解器进程不随镜像或安装包提供，需要手动常驻；留空表示禁用。详细说明见 [在线书源](docs/online-sources.md)。

## 系统要求

- Docker Desktop（Windows/macOS）或 Docker Engine + Compose 插件。
- Docker Compose v2.17 或更高版本（一键脚本会检查 `--wait` 支持）。
- 首次构建会从源码编译 FFmpeg、x264、libjpeg-turbo 和 libwebp，需要访问 GitHub、Debian 软件源和 Google 存储；构建时间取决于机器和网络，通常需要十几分钟到更久，并占用数 GB 磁盘。也可以使用预构建镜像跳过首次编译。
- 两个入口默认只绑定 `127.0.0.1`。同一个 Docker 主机只运行一个实例。
- 在线书源需要能访问来源站点；使用 Cloudflare 托管挑战的来源时，可另跑 FlareSolverr/Byparr（可选）。

## 快速开始

1. 获取源码：下载 [v3.2.0 源码包](https://github.com/nian0122/ComicAtlas/archive/refs/tags/v3.2.0.zip) 并解压，或克隆后检出标签：

   ```sh
   git clone --branch v3.2.0 https://github.com/nian0122/ComicAtlas.git
   ```

2. 在项目目录执行一键启动：
   - Windows：双击 `start.cmd`，或在终端执行 `.\start.cmd`
   - Linux/macOS：执行 `sh start.sh`（从 ZIP 解压时没有执行权限，用 `sh` 运行即可）

3. 打开[漫画库](http://127.0.0.1:18078/)或[管理后台](http://127.0.0.1:18079/manage)。

首次运行会创建 `.env`、`storage/imports` 和 `storage/media`，然后构建并启动。已有 `.env` 不会被覆盖；升级时保留 `.env`、存储目录和数据库卷。

### 使用预构建镜像

发布镜像由 GitHub Actions 构建并推送到 GitHub Packages：

- `ghcr.io/nian0122/comicatlas-go:<version>`
- `ghcr.io/nian0122/comicatlas-web:<version>`
- `ghcr.io/nian0122/comicatlas-ai:<version>`

不本地编译 FFmpeg 时，直接拉取镜像启动：

```powershell
.\start.cmd -Pull
```

```sh
sh start.sh --pull
```

镜像若尚未公开，先执行 `docker login ghcr.io`；也可以手动执行 `docker compose pull`，再执行 `docker compose up -d --wait --no-build`。

### 自定义存储目录

默认存储目录是项目内的 `storage`。首次启动时可指定其他目录：

```powershell
.\start.cmd -StorageRoot D:\ComicAtlas-storage
```

```sh
sh start.sh --storage-root /srv/comicatlas-storage
```

也可以先把 `.env.example` 复制为 `.env` 并修改 `COMICATLAS_STORAGE_ROOT`，再执行启动命令。路径必须是 Docker 主机上的绝对路径；Linux 下脚本会自动把属主设为 `10001:10001`，也可以手动执行 `sudo chown -R 10001:10001 /srv/comicatlas-storage`。

### 不重新构建启动

```powershell
.\start.cmd -NoBuild
```

```sh
sh start.sh --no-build
```

镜像不存在时会提示先执行一次完整构建。

## 数据与端口

| 项目 | 默认位置 | 说明 |
| --- | --- | --- |
| 漫画库 | `127.0.0.1:18078` | 可通过 `.env` 的 `COMICATLAS_WEB_PORT` 调整 |
| 管理后台 | `127.0.0.1:18079/manage` | 可通过 `COMICATLAS_ADMIN_PORT` 调整；没有登录认证 |
| SQLite 数据 | Docker 卷 `comicatlas_database`，容器内 `/data` | 升级和恢复时备份 |
| 导入目录 | `<存储根>/imports` | 管理后台导入时填写该目录内的完整宿主机路径 |
| 托管媒体 | `<存储根>/media` | 备份时与数据库一起备份 |
| 配置 | 项目内 `.env` | 端口、存储根目录和可选 AI 参数 |

## 备份、恢复与升级

以下命令都在项目目录执行。升级或恢复前先停止实例，避免复制到写入中的数据库：

```sh
docker compose down
```

> 不要使用 `docker compose down -v`，它会删除 `comicatlas_database` 卷。

### 备份

Linux/macOS：

```sh
docker run --rm -v comicatlas_database:/data -v "$PWD":/backup alpine \
  tar czf "/backup/comicatlas-database-$(date +%F).tar.gz" -C /data .
tar czf "comicatlas-media-$(date +%F).tar.gz" -C storage media
cp .env "comicatlas-env-$(date +%F).bak"
```

Windows PowerShell：

```powershell
docker run --rm -v comicatlas_database:/data -v "${PWD}:/backup" alpine `
  tar czf "/backup/comicatlas-database-$(Get-Date -Format yyyyMMdd).tar.gz" -C /data .
tar -czf "comicatlas-media-$(Get-Date -Format yyyyMMdd).tar.gz" -C storage media
Copy-Item .env "comicatlas-env-$(Get-Date -Format yyyyMMdd).bak"
```

### 恢复

停止实例后，把数据库卷和媒体目录恢复回原位置，再启动：

```sh
docker run --rm -v comicatlas_database:/data -v "$PWD":/backup alpine sh -c '
  find /data -mindepth 1 -delete &&
  tar xzf /backup/comicatlas-database-2026-11-26.tar.gz -C /data &&
  chown -R 10001:10001 /data'
tar xzf comicatlas-media-2026-11-26.tar.gz -C storage
```

Windows PowerShell 使用同样的 `docker run` 命令，把 `"$PWD"` 换成 `"${PWD}"`，再用 `tar -xzf` 解压媒体。恢复后执行 `start.cmd` 或 `sh start.sh`。

### 升级与回滚

1. 停止实例，按上面的步骤备份数据库、媒体和 `.env`。
2. 用新版本源码替换当前项目目录，保留 `.env` 和存储目录。
3. 执行 `start.cmd` 或 `sh start.sh`；启动时会应用数据库迁移。
4. 回滚时恢复升级前的数据库和媒体备份，再使用旧版本源码启动。

## 可选 AI 分析

AI 分析默认关闭。启用前准备一个 OpenAI 兼容的视觉模型服务（Base URL 不含 `/chat/completions`、模型名和 API Key），在 `.env` 中设置：

```dotenv
COMICATLAS_AI_ENDPOINT=http://ai:8080
COMICATLAS_AI_PROVIDER_URL=https://your-provider.example/v1
COMICATLAS_AI_MODEL=your-vision-model
COMICATLAS_AI_PROVIDER_KEY=your-api-key
```

然后执行：

```sh
docker compose --profile ai up -d --build --wait
```

AI 只在管理端手动触发时分析采样页面，结果作为整理候选，需要人工确认。

## 安全说明

- 两个入口默认只绑定 `127.0.0.1`。管理接口没有登录和权限系统，请勿通过反向代理、FRP 或其他方式暴露到公网。
- 使用专用导入目录；目录导入可能移动或重命名原始文件。
- 不要用不同源码目录在同一 Docker 主机上启动多个实例，它们会共用 `comicatlas_database` 卷。
- 在线来源内容由第三方站点提供，Mihon 与 CloudStream 扩展属于第三方代码；只安装可信来源的扩展，并遵守来源站点条款。

## 常用命令

```sh
docker compose ps
docker compose logs --tail=100
```

## 卸载

```sh
docker compose down -v
rm -rf storage
```

`down -v` 会删除数据库卷，`storage`（默认存储目录）包含导入和托管媒体；执行前确认已有备份。

## 文档与反馈

- [发布说明](docs/releases/v3.2.0.md) · [历史版本](https://github.com/nian0122/ComicAtlas/releases)
- [在线书源](docs/online-sources.md)
- [OpenAPI 定义](go/docs/openapi.json)
- 问题反馈请提交 [Issues](https://github.com/nian0122/ComicAtlas/issues)。这是个人项目，不承诺响应时间。

## 许可证

本项目采用 [MIT 许可证](LICENSE)。Copyright (c) 2026 nian0122。

构建过程中下载的第三方组件（如 FFmpeg、x264、libjpeg-turbo、libwebp、Temurin）遵循各自许可证；分发构建产物时需要同时遵守对应组件的许可条件。

CloudStream 宿主（`go/services/cloudstream-host` 及其第三方上游源码）是独立的 GPL-3.0 隔离组件，不属于上述 MIT 许可范围；分发包含该宿主的 Docker 镜像或桌面安装包时，必须同时提供对应源码、许可与第三方声明。
