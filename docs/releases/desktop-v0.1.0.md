# ComicAtlas 桌面版 v0.1.0 验收记录（草案）

> **状态：草案 / 未发布。**
> 本文件记录 2026-11-30 在一次性 Docker 容器内对当前发布仓库 HEAD 的 Linux 安装包重建与 Ubuntu 22.04 干净容器冒烟结果。它不表示 v0.1.0 已发布、已完成全量平台验收或已完成真实 CI/CD。Windows、其他 Linux 发行版、真实 GitHub Actions/Release、GUI/托盘和完整业务功能仍未验证。

## 1. 结论

- 已在发布仓库 HEAD `ade0d5be2f908809091cea7efa2b768ca49094d9` 重建 Linux 安装包，并在干净 `ubuntu:22.04.5` 容器中以非 root 用户 `tester` 完成安装、首次启动（无桌面托盘回退）、健康检查、状态/备份/停止、卸载保留数据、重装与卸载删除数据。
- 最终容器运行 48 项检查全部 PASS，0 FAIL。证据见第 4 节。
- 覆盖范围仅限 Linux x64 headless 容器冒烟；Windows、Ubuntu 24.04、Debian 12、Fedora 40+、真实 GitHub Actions/Release、真实桌面托盘、导入/LQ/视频/在线源、管理端交互、端口冲突、中文/空格/长路径、安装器升级快照、SmartScreen/签名均未执行或待验证。
- 本次没有 push、tag、创建 GitHub Release 或启动生产服务；Docker 仅作为一次性构建/测试工具，生产 Docker/Compose/Nginx/FRP 未修改。

## 2. 源提交与版本

| 项目 | 值 |
| --- | --- |
| Go 源提交 | `b6d91373c9499569efde18188f1c380dc69c1ce2` |
| Web 源提交 | `e35fd853cabd20a8640556a91300f58d12182563` |
| 本次构建的发布仓库 HEAD | `ade0d5be2f908809091cea7efa2b768ca49094d9` |
| 桌面版本 | `0.1.0` |
| 构建时间 | `2026-11-30T06:17:12Z`（`build-info.json`） |

**重要：本次本地构建使用的 `web/` 是预演快照，不是从 Web 提交 `e35fd85` 重新提取的源码。** 构建时 `web/dist/index.html` 的 SHA-256 为 `4a4089e49d7823aa4c4a1544024a6b7474467e19e55e6830406897f7c2b78b07`（607 字节）。正式发布前必须从 `ComicAtlas-web` 仓库 `e35fd853...` 重新提取 `web/` 源码、执行前端构建，并重新生成安装包；不得把本草案中的安装包或哈希当作正式发布资产。

### 工具与运行时

| 组件 | 版本/说明 |
| --- | --- |
| FFmpeg | 5.1.9（GPL 构建，含 x264；本次 `ffmpeg -version` 实测） |
| x264 | 0.164.3095+gitbaee400（发布清单） |
| libwebp / cwebp | 1.6.0（本次 `cwebp -version` 实测：1.6.0，libsharpyuv 0.4.2） |
| libjpeg-turbo / djpeg | 3.2.0（本次 `djpeg -version` 实测） |
| Eclipse Temurin JRE | 17.0.21.1+2（缓存 SHA-256 校验通过，`java -version` 实测） |
| Mihon 宿主 | JDK 21 构建（`gradle:8.14.3-jdk21`），JRE 17 运行；从 `go/services/mihon-host` 源码构建真实 `mihon-host-all.jar`（53,294,085 字节，SHA-256 `5a6a24a41cba1f1904caf888c3c43e35e1d6401f204cd2aadeb2094dfcab956f`） |

## 3. 构建环境与产物

- Docker `29.7.2`。
- Mihon 宿主：`gradle:8.14.3-jdk21`，`gradle --no-daemon --console=plain shadowJar`，`BUILD SUCCESSFUL in 3m 31s`；唯一 `build/libs/mihon-host-all.jar` 复制为 `dist/desktop/mihon/mihon-host-all.jar`。构建输出包含“Kotlin 2.5 将不再支持 Gradle 8.14.3”的弃用警告，但本次 `shadowJar` 成功。
- JRE：`golang:1.27.3-bookworm` 容器内执行 `bash scripts/release/desktop/fetch-tools.sh --skip-tools --jre-dir /src/dist/desktop/jre-linux`，复用缓存 `dist/desktop/.cache/jre-linux-17.0.21.1+2.tar.gz`，SHA-256 校验通过并解压；未触碰 Windows JRE。
- 安装包：`golang:1.27.3-bookworm` 容器，安装 `libgtk-3-dev libayatana-appindicator3-dev build-essential pkg-config makeself file ca-certificates xz-utils curl python3 git` 后执行
  `bash scripts/release/desktop/linux/build.sh 0.1.0 /src/dist/desktop/tools /src/dist/desktop/jre-linux /src/dist/desktop/mihon/mihon-host-all.jar`。
- 产物：
  - `dist/desktop/linux/ComicAtlas-0.1.0-linux-x64.run`（113,099,504 字节，SHA-256 `98b412e32ae11fdc3152a0e98fe05096b11e59f1452a06a489722e342c57702d`）
  - `dist/desktop/linux/ComicAtlas-0.1.0-linux-x64.tar.gz`（113,545,751 字节，SHA-256 `381751b4df6523fc851714eef17814c8c4dfda72193ab48008e229fac38ca3ae`）
  - 暂存目录 `comicatlas-tray --version` 输出 `0.1.0`，确认 Task 14 的版本注入修复生效。
- 说明：以上 SHA-256 是本次本地预演产物的参考值，不是正式 Release 的 `SHA256SUMS`，不能用于校验正式发布资产。构建使用 `golang:1.27.3-bookworm`（Debian 12），不是设计中的 `ubuntu-22.04` CI 构建基线；实测两个 Linux 二进制的最高 GLIBC 符号需求为 `GLIBC_2.34`，可在 glibc 2.35 的 Ubuntu 22.04 运行。正式 CI 仍应按设计在 `ubuntu-22.04` 上原生构建。

## 4. 干净 Ubuntu 22.04 容器验收

### 环境与方法

- 镜像：`ubuntu:22.04`（实际 `Ubuntu 22.04.5 LTS`，glibc 2.35）。
- 容器以 `--init` 启动，确保 PID 1 回收孤儿子进程，避免把已退出的托盘误判为遗留进程。
- 非 root 用户 `tester`（uid 1000），`HOME=/home/tester`，无 `XDG_CONFIG_HOME`/`XDG_DATA_HOME`，`DISPLAY`/`WAYLAND_DISPLAY` 为空。
- 安装的测试/桌面运行包：`ca-certificates libgtk-3-0 libayatana-appindicator3-1 xdg-utils curl procps`。
- 未安装 Docker、Node、系统 Java 或 Python；`command -v docker node java python3` 均为空。
- `/pkg` 以只读方式挂载 `dist/desktop/linux`。安装包本身已是可执行权限；在只读挂载上执行 `chmod +x` 返回 `Read-only file system`，因此直接运行 `/pkg/ComicAtlas-0.1.0-linux-x64.run`（文件权限为 `-rwxr-xr-x`）。
- 最终运行结果：`PASS=48 FAIL=0`。

> 测试方法说明：首次不带 `--init` 运行时，`--stop` 后 `pgrep` 看到 `comicatlas-tray` 为 `<defunct>` 僵尸；原因是容器 PID 1 为 `sleep infinity`，不回收孤儿子进程，而不是托盘仍在运行。改用带 `--init` 的干净容器重跑后，托盘和后端均在 2 秒内退出，无运行进程或僵尸残留。以下 PASS 结果来自带 `--init` 的最终运行。

### 逐项结果

| 检查项 | 结果 | 证据（命令/输出摘要） |
| --- | --- | --- |
| 安装包可执行、解压校验 | PASS | `MD5 checksums are OK. All good.`；`installer exit=0` |
| 安装目录 | PASS | `/home/tester/.local/opt/comicatlas` 存在 |
| 命令软链 | PASS | `.../.local/bin/comicatlas -> .../comicatlas-tray`，`readlink -f` 指向安装目录 |
| 桌面项 | PASS | `.../.local/share/applications/comicatlas.desktop` 存在；使用 `--no-autostart`，自启项不存在 |
| `install.json` 存在/UTF-8 JSON | PASS | 用 Python `json.loads` 解析成功；内容：`{"version":"0.1.0","installDir":"/home/tester/.local/opt/comicatlas","dataRoot":"/home/tester/.local/share/comicatlas"}` |
| 版本注入 | PASS | `comicatlas-tray --version` → `0.1.0` |
| 无系统 Docker/Node/Java | PASS | `docker`/`node`/`java` 均 absent |
| 自带 JRE | PASS | `java -version`：`Temurin-17.0.21.1+2` |
| 自带媒体工具 | PASS | `ffmpeg version 5.1.9` |
| 首次启动（无托盘回退） | PASS | 空 `DISPLAY`/`WAYLAND_DISPLAY` 下后台启动托盘；`tray.log` 记录“进入无托盘模式” |
| 健康检查 | PASS | 第 2 次探测 `reading=200 management=200`；两个入口均返回 `HTTP/1.1 200 OK` |
| 配置/日志目录 | PASS | `~/.config/comicatlas/config.json`、`logs/tray.log`、`logs/backend-*.log` 存在 |
| 数据根子目录 | PASS | `data/ media/ import/ backups/ scratch/` 均存在；含 `comicatlas.sqlite3`、WAL/SHM，以及 `media/{hq,lq,staging,exports,online-cache}` |
| `--status` | PASS | 输出托盘 PID、控制端口、阅读/管理端口、后端 PID、版本 `0.1.0`；退出码 0 |
| `--backup-sqlite` | PASS | 退出码 0；生成 `<dataRoot>/backups/upgrade-0.1.0-20261130-062340.db`（1,355,776 字节） |
| `--stop` 与进程回收 | PASS | 退出码 0；`processes exited after 2s`；无 `comicatlas`/`comicatlas-tray`/`java` 进程，无僵尸残留 |
| 卸载保留数据 | PASS | `uninstall.sh --yes` 退出码 0；安装目录/软链/桌面项移除；配置根、数据根、`install.json` 保留 |
| 重装 | PASS | 再次运行 `.run --yes --no-autostart --no-launch` 退出码 0，安装目录恢复 |
| 卸载删除数据 | PASS | `uninstall.sh --yes --delete-data` 退出码 0；配置根和数据根均删除 |

备注：卸载器在托盘已停止时会先打印一条“无法读取托盘运行状态”的警告，然后继续卸载；这是预期的幂等行为，不影响卸载结果。

## 5. 未执行 / 待验证矩阵

| 项目 | 状态 | 说明 |
| --- | --- | --- |
| Windows 10 22H2 x64 / Windows 11 x64 安装、首次启动、卸载 | 未执行 | 本机无干净 Windows VM，未安装 Inno Setup；Windows 安装器未在本地编译 |
| Ubuntu 24.04 x64 | 未执行 | 仅验证 Ubuntu 22.04.5 容器 |
| Debian 12 x64 | 未执行 | 仅用 Debian 12 构建容器，未在其干净桌面环境安装验收 |
| Fedora 40+ x64 | 未执行 | 无干净环境 |
| 真实 GitHub Actions / GitHub Release | 未执行 | 未 push、未打 tag、未创建 Release，未触发 `desktop-release.yml` |
| GUI / 真实桌面托盘（GTK3 + AppIndicator） | 未执行 | 仅 headless 回退；未验证托盘图标、菜单、单实例、登录自启、桌面打开 |
| 导入目录/ZIP、LQ/封面生成、视频播放 | 未执行 | 仅启动空库并确认目录/健康 |
| 在线源安装、搜索、下载、在线封面 | 未执行 | Mihon jar 已真实构建并随包，但未执行在线源业务流 |
| 管理端交互 | 未执行 | 仅确认 `/manage` 返回 200，未操作页面 |
| 端口冲突自动换端口 / 已有实例打开 | 未执行 | 未构造占用端口场景 |
| 中文、空格、长路径 | 未执行 | 默认 ASCII 路径环境 |
| 安装器升级流程与升级前快照 | 未执行 | 仅单独验证 `--backup-sqlite` 命令；未执行“旧版→新版”安装器升级 |
| SmartScreen、代码签名、杀毒提示 | 未执行 | 首版未签名；未在 Windows 验证 |
| Windows `install.json` 非 ASCII 路径 | 未执行 | Windows 端 `SaveStringToFile` 的 ANSI 编码细节仍有 Minor 风险，需实测 |
| 自定义 `dataRoot` 的卸载删除 | 未执行 | 文档已注明自定义数据根需手动删除；本次只测默认数据根 |

## 6. 已知限制

1. **仅 Linux headless 容器冒烟**：没有真实桌面会话、托盘、浏览器或文件管理器；不能证明 GUI 体验和真实托盘可用性。
2. **Windows 安装器未本地编译/验收**：没有 Inno Setup 环境；Windows 安装、UAC、快捷方式、自启、SmartScreen 均待干净 VM 验证。
3. **Linux 构建容器与设计基线不同**：本次按任务使用 `golang:1.27.3-bookworm`，不是 CI 设计的 `ubuntu-22.04`。实测最高 GLIBC 符号需求为 2.34，能在 Ubuntu 22.04 运行；正式构建仍应使用 `ubuntu-22.04`。
4. **Mihon/在线源未验证**：`mihon-host-all.jar` 是真实源码构建（非 dummy），JRE 已随包；但没有执行在线源安装、搜索、下载或封面，不能声称在线源功能通过。
5. **本地 Web 快照需重提取**：`web/` 是预演快照，不对应 Web `e35fd85`；正式发布前必须从 Web 仓库重提取并重建。
6. **升级快照未走安装器流程**：只验证了 `--backup-sqlite` 命令可生成快照；安装器升级时“旧托盘 --stop → 快照 → 覆盖 → 新版本迁移”的完整链路未执行。
7. **`--skip-build` 版本注意事项**：`build.sh --skip-build` 复用已构建二进制，不会重新注入托盘版本；本次使用真实构建，故版本为 `0.1.0`。CI/正式发布必须执行真实构建。
8. **自定义数据根卸载需手动删除**：卸载器只删除默认配置根/数据根；自定义 `dataRoot` 需用户手动清理。
9. **未发布**：本次没有推送、tag、Release 或 `SHA256SUMS` 正式资产；本文中的哈希只对应本地预演产物。

## 7. 安装入口与发布状态（草案）

- 用户安装说明：[docs/install-desktop.md](../install-desktop.md)。
- 计划发布位置：[GitHub Releases](https://github.com/nian0122/ComicAtlas/releases)，tag 形式 `desktop-v<version>`。
- **当前状态：草案，未发布。** 在完成 Windows/其他 Linux 发行版干净 VM 验收、真实 GitHub Actions 构建、完整功能与托盘验证、Web 源重新提取重建之前，不应发布 `desktop-v0.1.0` 或把本文当作正式发布说明。
