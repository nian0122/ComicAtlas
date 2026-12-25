# ComicAtlas Desktop v0.3.0

基于 ComicAtlas 3.2.0 源码的桌面安装包。相对 v0.2.0：

- 同步 3.2.0 应用源码：CloudStream 动漫来源、独立动漫管理、动漫收藏追番与观看历史、统一在线图片缓存、全站 Video.js 视频播放、连续滚动跨章阅读器与管理端改进。
- 随包新增独立 `cloudstream-host.jar`，并将内置运行时由 Eclipse Temurin 17 升级为 **Eclipse Temurin 21.0.13.1+2**；Mihon 宿主与 CloudStream 宿主均由 JDK 21 构建并在同一 Java 21 运行时上运行。旧版 v0.2.0 的 JRE 17 无法运行 CloudStream 宿主。
- Windows 媒体工具的 FFmpeg 5.1.9 构建启用 `h264_nvenc`（ffnvcodec 头文件固定为 11.1.5.3），Linux 媒体工具保持同一版本与编码能力；转码仍只用 NVENC 编码、CPU 解码，并在回退 libx264 时记录告警。
- 安装器与托盘行为沿用 v0.2.0：配置与数据在安装目录、升级前生成 SQLite 快照、支持阅读/管理绑定地址与 Cloudflare 求解器配置；安装包同时附带 Mihon 与 CloudStream 宿主许可、第三方声明和上游来源说明。

## 下载

发布资产由 GitHub Actions 在 tag `desktop-v0.3.0` 构建并上传：

- Windows x64：`ComicAtlas-Setup-0.3.0-windows-x64.exe`
- Linux x64：`ComicAtlas-0.3.0-linux-x64.run`、`ComicAtlas-0.3.0-linux-x64.tar.gz`
- `SHA256SUMS`：安装包与 `build-info.json` 的 SHA-256
- `build-info.json`：发布仓库提交、Go/Web 源提交、工具/JRE/Mihon 宿主/CloudStream 宿主来源与构建时间

安装步骤、目录、配置、端口、备份、升级、卸载与许可说明见 [桌面安装指南](../install-desktop.md)。

## 版本与来源

| 项目 | 值 |
| --- | --- |
| 桌面版本 | `0.3.0` |
| Go 源提交 | `d26efdad0f1342b2541946f645c380be5d521196` |
| Web 源提交 | `97d4ff64062c01ef55e132257d0601b32caa143f` |
| FFmpeg | 5.1.9（GPL 构建，含 x264 与 `h264_nvenc`） |
| x264 | 0.164.3095+gitbaee400 |
| libwebp | 1.6.0 |
| libjpeg-turbo | 3.2.0 |
| JRE | Eclipse Temurin 21.0.13.1+2 |
| Mihon 宿主 | JDK 21 构建，Java 21 运行 |
| CloudStream 宿主 | JDK 21 构建（class 主版本 65），Java 21 运行；GPL-3.0 隔离组件 |

## 验证状态

- 安装包由 GitHub Actions 在 tag 上构建并发布，`build-info.json` 记录发布仓库提交、源提交与构建时间。
- CloudStream 宿主在桌面流水线中独立构建并校验入口类与 Java 21 字节码；Windows/Linux 安装包都随附该 JAR、Temurin 21 JRE 与对应许可文件。
- 未在干净 Linux/Windows 环境重复安装、升级与托盘交互验收；旧版 v0.2.0 升级到本版会替换内置 JRE 与两个宿主 JAR，并保留配置与数据。
- Windows 安装包未配置代码签名时，SmartScreen 可能提示“已保护你的电脑”；请确认文件来自本仓库 Release 后选择“更多信息”→“仍要运行”。
- Linux 托盘依赖 GTK3/AppIndicator；无托盘支持时退化为后端启动 + 桌面图标 + `comicatlas --stop`。

## 已知限制

- 桌面版面向全新安装，不读取或迁移 Docker 命名卷/旧 Docker 数据。
- 自定义数据根若不在默认配置根/数据根下，卸载器不会替用户删除，需手动清理；`config.json` 是数据根的唯一权威来源。
- `install.json` 是安装记录；Windows 端非 ASCII 路径在系统 ANSI 代码页下可能不是 UTF-8 JSON，当前没有机器消费者。
- 桌面版不包含 AI 配置入口。
- 动漫来源依赖第三方 CloudStream 插件仓库与上游站点，插件可用性、站点改版或地区限制由第三方决定；只应安装可信来源的插件。

## 许可

项目代码采用 MIT。安装包 `licenses/` 包含 FFmpeg（GPL 构建，含 x264）、libwebp、libjpeg-turbo、Temurin 21、Mihon 宿主、CloudStream 宿主及其第三方上游的许可与声明文本；CloudStream 宿主为独立 GPL-3.0 组件，对应源码（含 `third_party/` 固定上游源码）随发布仓库本标签的 `go/services/cloudstream-host/` 提供。GPL 组件源码获取方式见发布仓库及各组件上游。
