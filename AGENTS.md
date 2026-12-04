# ComicAtlas 公开发布仓库

- 本仓库的 main 提供可通过 Docker Compose 安装的发布版本。
- Go 和 Web 在各自的独立仓库开发。发布时从经过验证的提交提取运行源码至 go/ 和 web/。
- 发布说明记录源提交和版本。提交前运行 scripts/release/verify-release-tree.ps1，并验证 Compose 配置和隔离部署。
- 发布校验由 CI 执行：推送 `main` 或 `release/**` 会校验发布树、构建 Go/Web 与发布镜像；推送 `v*` tag 自动创建源码 Release，推送 `desktop-v*` tag 自动构建安装包并发布。
- 测试责任分层：单元测试、e2e 与全量检查由开发仓库 CI 在源提交上完成；发布仓库 CI 只验证提取后的发布树可编译、可打包，以及版本、发布说明和发布清单一致，不重复运行开发测试。
- 发布镜像推送到 GitHub Packages（`ghcr.io/nian0122/comicatlas-{go,web,ai}`）；compose 引用同一镜像名，启动脚本 `--pull`/`-Pull` 拉取预构建镜像，默认仍从源码构建。
- 仅提交发布所需源码、构建配置和公开文档。凭据、真实配置、媒体、数据库、构建产物及共享运维资料留在本地。
- 对话、注释和提交信息使用中文。
