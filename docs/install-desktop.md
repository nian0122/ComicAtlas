# ComicAtlas 桌面安装指南（Windows / Linux）

本指南说明 Windows 和 Linux 桌面安装包的使用方法。桌面安装包通过 [GitHub Releases](https://github.com/nian0122/ComicAtlas/releases) 分发（tag `desktop-v<version>`），资产包括 Windows `.exe`、Linux `.run`/`.tar.gz`、`SHA256SUMS` 与 `build-info.json`。安装包的 `build-info.json` 记录发布仓库提交、工具/JRE/Mihon 宿主/CloudStream 宿主来源和构建时间；对应的 Go/Web 源提交见发布说明与仓库内 `scripts/release/desktop/release-manifest.json`。

## 定位与边界

- 桌面版是 Docker Compose 之外的第二安装方式：下载安装包，按向导或一条命令安装，本机直接运行。
- 默认仅本机单人使用：阅读端和管理端都只监听回环地址 `127.0.0.1`。如需在同一局域网访问，可在 `config.json` 把 `readingBind` / `managementBind` 改为 `0.0.0.0` 或具体局域网 IPv4，并自行用防火墙限制来源；管理端没有登录认证。
- 安装包内置在线书源、Mihon 扩展宿主与 CloudStream 动漫宿主；使用在线来源需要能访问来源站点，Cloudflare 求解器需另行常驻，见 [在线书源](online-sources.md)。
- 面向**全新安装**；不读取、不迁移 Docker 命名卷或任何旧 Docker 数据。
- 安装和运行都不需要管理员权限或 root，也不需要 Docker、Node 或 Java。
- 桌面版不包含 AI 分析配置。
- 桌面版不是 Docker 部署的替代运维入口；生产环境的 Docker、Nginx 和公网入口不受影响。

## 系统要求

- Windows 10 22H2 或 Windows 11（x64）。
- Linux x64（glibc）：Ubuntu 22.04/24.04、Debian 12、Fedora 40 及以上。GNOME 桌面需要启用 AppIndicator 扩展才能显示托盘图标。
- 安装包自带 Java 21 运行时与媒体工具，无需另装 Docker、Node、Java、ffmpeg。
- 使用在线书源需要能访问来源站点；Cloudflare 挑战求解器（FlareSolverr/Byparr）可选，不随安装包提供。
- 安装包体积较大（含完整媒体工具与 JRE）；漫画库占用的磁盘空间取决于导入内容。

## Windows 安装

### 安装

1. 从 Releases 下载 `ComicAtlas-Setup-<version>-windows-x64.exe`。
2. 双击运行安装向导。安装为当前用户安装，默认目录是 `%LOCALAPPDATA%\Programs\ComicAtlas`，可在向导中选择其他当前用户可写目录；不会弹出 UAC 提权。
3. 安装向导的附加任务：
   - “登录 Windows 时启动 ComicAtlas”（默认勾选）。
   - “创建桌面快捷方式”（默认不勾选）。
4. 安装完成后默认启动托盘。

### SmartScreen 提示

如果安装包未签名（首版默认未签名），Windows 可能显示“已保护你的电脑”；如果发布包已签名，通常不会出现该提示。遇到提示时，确认文件来自上面的 Releases 页面后，点击“更多信息” → “仍要运行”。请勿为此关闭系统安全功能。

### 首次启动与入口

- 托盘启动后台服务并等待健康检查；`openBrowserOnStart` 为 `true`（默认）时打开阅读端 `http://127.0.0.1:18078/`。
- 管理端为 `http://127.0.0.1:18079/manage`。
- 托盘菜单：打开 ComicAtlas、打开管理、打开数据目录、查看日志、重启、退出。

### 目录

配置、日志和数据都在安装目录（`<安装目录>`，默认 `%LOCALAPPDATA%\Programs\ComicAtlas`）下：

```text
<安装目录>\
  comicatlas.exe
  comicatlas-tray.exe
  tools\  jre\  licenses\  mihon-host.jar  cloudstream-host.jar
  config.json       # 托盘配置，包含 dataRoot
  install.json      # 安装版本/程序目录记录
  logs\             # 后端与托盘日志
  runtime\          # 托盘锁与运行状态
  library\          # 默认数据根
    data\           # SQLite、WAL/SHM、mihon 与 cloudstream 数据（插件包与 DEX 缓存）
    media\          # 媒体、封面、元数据与导出
    import\         # 导入暂存
    backups\        # SQLite 备份与升级前快照
    scratch\        # 图片/转码临时文件
```

`install.json` 记录安装版本、程序目录和安装时的默认数据根；如果之后修改了数据根，以 `config.json` 为准。默认数据根为 `<安装目录>\library`。

### 配置

`<安装目录>/config.json` 是托盘配置，`dataRoot` 是数据根的唯一权威来源。默认值：

| 字段 | 默认 | 说明 |
| --- | --- | --- |
| `schema` | `1` | 配置结构版本，保持 1 |
| `readingPort` | `18078` | 阅读端端口 |
| `managementPort` | `18079` | 管理端端口 |
| `readingBind` | `127.0.0.1` | 阅读端监听 IPv4；`0.0.0.0` 表示所有接口 |
| `managementBind` | `127.0.0.1` | 管理端监听 IPv4；`0.0.0.0` 表示所有接口 |
| `strictPorts` | `false` | `true` 时端口被占用直接失败；`false` 时按端口对递延 |
| `dataRoot` | `<安装目录>/library` | 数据根绝对路径 |
| `logLevel` | `INFO` | 后端日志级别 |
| `autostart` | `true` | 登录时启动托盘 |
| `openBrowserOnStart` | `true` | 启动后打开阅读端 |
| `challengeSolver` | 空 | Cloudflare 求解器地址，空表示禁用 |
| `challengeTimeout` | `60s` | 单次求解超时，`5s`..`180s` |
| `challengeFallback` | `true` | 求解器已取到正文时直接返回 |

修改后通过托盘菜单「重启」生效。`config.json` 损坏或字段非法时托盘会报告错误，不会静默覆盖；数据根变更不会自动搬移已有数据。

### 修改数据根

编辑 `<安装目录>\config.json` 中的 `dataRoot`，保存后通过托盘菜单“重启”生效。数据根必须位于本地文件系统、由当前用户可写，不要使用网络盘、FAT32 或需要管理员权限的目录；数据根变更不会自动搬移已有数据。

### 端口

默认阅读端 `18078`、管理端 `18079`，分别读取 `readingPort` 和 `managementPort`，都默认绑定 `127.0.0.1`。

- `strictPorts` 为 `false`（默认）：从配置的端口对开始，阅读/管理端口同时加 2 递延，找到可用端口后写回 `config.json`。
- `strictPorts` 为 `true`：只使用配置端口，任一被占用直接失败，不自动改写配置。
- 绑定地址只接受 IPv4 字面量；`0.0.0.0` 表示所有接口。改为局域网绑定后，管理端没有登录认证，必须用防火墙限制来源。
- 若占用端口的是已运行的 ComicAtlas，托盘会直接打开已有实例，不再启动第二个后台。

### 在线书源

安装包内置 E-Hentai、Mihon 扩展宿主与 CloudStream 动漫宿主。首次使用需在管理端「来源」→「扩展仓库」添加扩展仓库（默认不预置；仅 HTTPS，需确认签名指纹）；移除仓库不会卸载已安装扩展。之后可安装扩展、启停/分组来源、按内容分级筛选、导入需要登录的站点 Cookie；阅读端 `/online` 浏览和搜索，`/favorites` 查看在线收藏与更新。动漫插件仓库、插件安装与来源设置在管理端 `/manage/anime`，阅读端「动漫馆」浏览、搜索、播放并追番，完整说明见 [在线书源](online-sources.md)。

使用 Cloudflare 托管挑战的来源时，在 `config.json` 设置：

```json
{
  "challengeSolver": "http://127.0.0.1:8191",
  "challengeTimeout": "60s",
  "challengeFallback": true
}
```

保存后通过托盘菜单「重启」生效。求解器进程（FlareSolverr/Byparr）不随安装包提供，需要手动常驻；`challengeSolver` 留空表示禁用。详细说明见 [在线书源](online-sources.md)。

### 备份

- 托盘菜单可打开数据目录；SQLite 快照也可通过命令生成：
  `<安装目录>\comicatlas-tray.exe --backup-sqlite`
- 默认写入 `<数据根>\backups\upgrade-<version>-<时间戳>.db`；也可以传入一个绝对路径参数指定目标。
- 升级时安装器会用旧托盘先做一次 SQLite 快照，快照失败会中止安装。

### 升级

直接运行新版本的 `ComicAtlas-Setup-<version>-windows-x64.exe`：安装器会先停止旧托盘、生成升级前 SQLite 快照，再覆盖程序文件。安装目录内的配置与数据保留，升级后由新版本执行数据库迁移。保留数据重装不会丢失数据。

### 卸载

在“设置 → 应用”或开始菜单卸载 ComicAtlas。卸载默认保留安装目录内的 `config.json`、`install.json`、`logs\`、`runtime\` 与 `library\`，重新安装后可继续使用；只有在卸载向导中明确选择删除数据并二次确认后才会删除 `library\`、`config.json`、`install.json`、`logs\` 与 `runtime\`，删除后无法恢复。如果曾把数据根改到安装目录之外的自定义目录，卸载器不会删除该目录；选择删除数据后仍需自行手动删除这个自定义数据根。

### 日志

日志位于 `<安装目录>\logs\`：后端为 `backend-*.log`，托盘为 `tray.log`。日志只保存在本机，不会自动上传。

## Linux 安装

### 下载与安装

推荐下载并运行自解压安装包 `ComicAtlas-<version>-linux-x64.run`：

```sh
chmod +x ComicAtlas-<version>-linux-x64.run
./ComicAtlas-<version>-linux-x64.run          # 交互式
./ComicAtlas-<version>-linux-x64.run --yes    # 自动确认默认值
```

`--yes` 外还可附加 `--no-autostart`（不创建登录自启项）、`--no-launch`（安装后不立即启动）和 `--install-dir <绝对路径>`（自定义安装目录，默认 `~/.local/opt/comicatlas`）。

安装器禁止以 root 或 sudo 运行，默认安装到 `~/.local/opt/comicatlas`（可用 `--install-dir` 改），并创建命令软链 `~/.local/bin/comicatlas`。

也可以下载 `.tar.gz`：解压后进入 `ComicAtlas/` 目录执行 `./install.sh`（同样支持 `--install-dir`）完成桌面集成，或直接运行其中的托盘程序。

### 目录与桌面集成

- 程序目录：`<安装目录>`（默认 `~/.local/opt/comicatlas`）
- 配置根：`<安装目录>`，保存 `config.json`、`install.json`、`logs/` 和 `runtime/`
- 数据根：`<安装目录>/library`（子目录与 Windows 相同：`data/`、`media/`、`import/`、`backups/`、`scratch/`）
- 桌面项：`~/.local/share/applications/comicatlas.desktop`
- 登录自启：`~/.config/autostart/comicatlas.desktop`（安装时可选）

`install.json` 记录安装版本、程序目录和安装时的默认数据根，修改数据根后以 `config.json` 为准；默认数据根为 `<安装目录>/library`。修改数据根或端口的方式与 Windows 相同。

### 托盘与回退

- 托盘依赖 GTK3 与 AppIndicator。GNOME 桌面请启用 AppIndicator 扩展以显示托盘图标。
- 若桌面没有托盘支持（例如无图形会话），程序退化为“后台启动 + 桌面图标”模式：阅读端仍为 `http://127.0.0.1:18078/`，管理端仍为 `http://127.0.0.1:18079/manage`，可用 `comicatlas --stop` 停止、`comicatlas --status` 查看状态。

### 升级、卸载与日志

- 升级：再次运行新版本 `.run`（安装目录不变，或再次传 `--install-dir`）。安装器检测到旧托盘后先 `--stop`，有配置时先 `--backup-sqlite`，快照失败会中止安装；安装目录内的配置与数据保留。
- 卸载：执行 `<安装目录>/uninstall.sh`。默认保留安装目录内的配置和数据；加 `--delete-data` 删除整个安装目录（程序文件已先移除），交互模式下仍会二次确认。若曾把数据根改到安装目录之外的自定义目录，卸载器不会删除该目录；选择删除数据后仍需自行手动删除这个自定义数据根。
- 日志位于 `<安装目录>/logs/`，备份默认写入 `<安装目录>/library/backups/`，端口与 Windows 相同。

## 通用操作

- 首次启动后浏览器入口为 `http://127.0.0.1:18078/`，管理端为 `http://127.0.0.1:18079/manage`。
- 托盘为单实例；重复启动会打开已有实例，不会再起第二个后台。
- 退出托盘会优雅停止后台，不遗留 `comicatlas` 或 `java` 进程。
- 命令行（Windows 用 `comicatlas-tray.exe`，Linux 用软链 `comicatlas`）：
  - `--status` 查看运行状态
  - `--open` 打开阅读端
  - `--stop` 停止托盘与后台
  - `--backup-sqlite [绝对路径]` 生成 SQLite 快照
  - `--version` 显示版本
- 端口冲突、托盘不显示或启动失败时，查看 `<配置根>/logs/` 下最新日志；用 `comicatlas --status` 查看状态。

## 第三方许可

- 本项目采用 MIT 许可证。
- 安装包随附第三方组件：FFmpeg（GPL 构建，含 x264）、libwebp、libjpeg-turbo、Eclipse Temurin 21 JRE、Mihon 宿主，以及独立的 CloudStream 动漫宿主。
- 许可文本随安装目录/安装包内的 `licenses/` 提供；Mihon 宿主许可见 `licenses/mihon-host/`，CloudStream 宿主及其第三方上游的许可、声明与来源说明见 `licenses/cloudstream-host/`。CloudStream 宿主为 GPL-3.0 隔离组件，对应源码位于发布仓库同一标签的 `go/services/cloudstream-host/`（含 `third_party/`），不是 MIT 许可的一部分。GPL 组件的源码获取方式参见发布仓库及各组件上游。分发安装包时需同时遵守对应组件的许可条件。

## 本机使用边界

桌面版默认只用于本机个人使用。如需在同一局域网访问，可在 `config.json` 把 `readingBind` / `managementBind` 设为 `0.0.0.0` 或具体局域网 IPv4，并用防火墙限制来源；管理端没有登录和权限体系，不要通过反向代理、FRP 或其他方式暴露到公网。
