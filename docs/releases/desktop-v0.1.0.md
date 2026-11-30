# ComicAtlas Desktop v0.1.0

ComicAtlas 的首个桌面安装版本。Windows 与 Linux 安装包在本机运行，不依赖 Docker、Node 或系统 Java；管理端只监听回环地址，面向本机单人使用，不暴露到公网。

## 下载

发布资产由 GitHub Actions 在 tag `desktop-v0.1.0` 构建并上传：

- Windows x64：`ComicAtlas-Setup-0.1.0-windows-x64.exe`
- Linux x64：`ComicAtlas-0.1.0-linux-x64.run`、`ComicAtlas-0.1.0-linux-x64.tar.gz`
- `SHA256SUMS`：安装包与 `build-info.json` 的 SHA-256
- `build-info.json`：发布仓库提交、Go/Web 源提交、工具/JRE/Mihon 宿主来源、构建时间

安装步骤、目录、端口、备份、升级、卸载与许可说明见 [桌面安装指南](../install-desktop.md)。

## 版本与来源

| 项目 | 值 |
| --- | --- |
| 桌面版本 | `0.1.0` |
| Go 源提交 | `b61f33b8d90190e610e083ccdb119ca9668c6aa9` |
| Web 源提交 | `e35fd853cabd20a8640556a91300f58d12182563` |
| FFmpeg | 5.1.9（GPL 构建，含 x264） |
| x264 | 0.164.3095+gitbaee400 |
| libwebp | 1.6.0 |
| libjpeg-turbo | 3.2.0 |
| JRE | Eclipse Temurin 17.0.21.1+2 |
| Mihon 宿主 | JDK 21 构建，JRE 17 运行 |

发布树已从 Web 提交 `e35fd85` 提取运行源码，前端构建通过（FSD 检查、类型检查、Vite 构建）；Go 源与 `b61f33b` 一致。具体构建提交、工具来源与时间以 Release 附带的 `build-info.json` 为准。

## 验证状态

**已验证（Linux 容器冒烟）**：在一次性 `ubuntu:22.04.5` 容器中以非 root 用户安装当前 Linux 包，完成安装、`install.json`、托盘 `--version`、无托盘回退启动、18078/18079 健康检查、`--status`、`--backup-sqlite`、`--stop`、卸载保留数据、重装与卸载删除数据；48 项检查全部通过，无进程/僵尸残留。

**由 CI 构建、尚未做干净环境交互验收**：

- Windows 10 22H2 / Windows 11 x64 安装包由 GitHub Actions 编译；未在干净 Windows VM 做安装、托盘、SmartScreen/签名验收。
- Ubuntu 24.04、Debian 12、Fedora 40+ x64 未执行。
- 真实桌面托盘、导入目录/ZIP、LQ/封面、视频、在线源、管理端交互、端口冲突、中文/空格/长路径、升级前快照等未做完整人工验收。

## 已知限制

- Windows 安装包未配置代码签名时，SmartScreen 可能提示“已保护你的电脑”；请确认文件来自本仓库 Release 后选择“更多信息”→“仍要运行”，不要关闭系统安全功能。
- Linux 托盘依赖桌面环境的 GTK3/AppIndicator；无托盘支持时退化为后端启动 + 桌面图标 + `comicatlas --stop` 控制。
- 桌面版面向全新安装，不读取或迁移 Docker 命名卷/旧 Docker 数据。
- 自定义数据根若不在默认配置根/数据根下，卸载器不会替用户删除，需手动清理；`config.json` 是数据根的唯一权威来源。
- `install.json` 是安装记录；Windows 端非 ASCII 路径在系统 ANSI 代码页下可能不是 UTF-8 JSON，当前没有机器消费者。
- 桌面版不包含 AI 配置入口。

## 许可

项目代码采用 MIT。安装包 `licenses/` 包含 FFmpeg（GPL 构建，含 x264）、libwebp、libjpeg-turbo、Temurin、Mihon 宿主及项目自身许可文本；GPL 组件源码获取方式见发布仓库及各组件上游。
