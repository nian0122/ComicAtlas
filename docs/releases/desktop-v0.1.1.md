# ComicAtlas Desktop v0.1.1

基于 ComicAtlas 3.0.0 源码的桌面安装包。相对 v0.1.0：

- Windows 托盘改为 GUI 子系统构建，启动不再出现控制台窗口。
- 安装器统一使用安装目录内的配置与数据；升级保留 `config.json`、`library/`，覆盖程序前生成 SQLite 快照。
- 同步 3.0.0 源码：在线书源与 Mihon 宿主、阅读端视频/移动端、管理端交互，以及桌面绑定地址与 Cloudflare 求解器配置。

## 下载

发布资产由 GitHub Actions 在 tag `desktop-v0.1.1` 构建并上传：

- Windows x64：`ComicAtlas-Setup-0.1.1-windows-x64.exe`
- Linux x64：`ComicAtlas-0.1.1-linux-x64.run`、`ComicAtlas-0.1.1-linux-x64.tar.gz`
- `SHA256SUMS`：安装包与 `build-info.json` 的 SHA-256
- `build-info.json`：发布仓库提交、Go/Web 源提交、工具/JRE/Mihon 宿主来源、构建时间

安装步骤、目录、端口、备份、升级、卸载与许可说明见 [桌面安装指南](../install-desktop.md)。

## 版本与来源

| 项目 | 值 |
| --- | --- |
| 桌面版本 | `0.1.1` |
| Go 源提交 | `ead56ce28316e17d3b1d4f9c417a01103ec7304f` |
| Web 源提交 | `3199364c2365dde816ee5723f39d7d86b1291205` |
| FFmpeg | 5.1.9（GPL 构建，含 x264） |
| x264 | 0.164.3095+gitbaee400 |
| libwebp | 1.6.0 |
| libjpeg-turbo | 3.2.0 |
| JRE | Eclipse Temurin 17.0.21.1+2 |
| Mihon 宿主 | JDK 21 构建，JRE 17 运行 |

## 验证状态

- 安装包由 GitHub Actions 在 tag 上构建并发布，`build-info.json` 记录发布仓库提交、源提交与构建时间。
- v0.1.0 的 Linux 容器安装冒烟覆盖的是旧安装器；本版安装器与源码均有变化，尚未在干净 Linux/Windows 环境重复安装、升级与托盘交互验收。
- Windows 安装包未配置代码签名时，SmartScreen 可能提示“已保护你的电脑”；请确认文件来自本仓库 Release 后选择“更多信息”→“仍要运行”。
- Linux 托盘依赖 GTK3/AppIndicator；无托盘支持时退化为后端启动 + 桌面图标 + `comicatlas --stop`。

## 已知限制

- 桌面版面向全新安装，不读取或迁移 Docker 命名卷/旧 Docker 数据。
- 自定义数据根若不在默认配置根/数据根下，卸载器不会替用户删除，需手动清理；`config.json` 是数据根的唯一权威来源。
- `install.json` 是安装记录；Windows 端非 ASCII 路径在系统 ANSI 代码页下可能不是 UTF-8 JSON，当前没有机器消费者。
- 桌面版不包含 AI 配置入口。

## 许可

项目代码采用 MIT。安装包 `licenses/` 包含 FFmpeg（GPL 构建，含 x264）、libwebp、libjpeg-turbo、Temurin、Mihon 宿主及项目自身许可文本；GPL 组件源码获取方式见发布仓库及各组件上游。
