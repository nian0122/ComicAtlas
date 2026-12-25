# CloudStream 扩展宿主

- 本组件是独立的 GPL-3.0 隔离宿主，只由 Go 以子进程方式启动并回收；不改动 `mihon-host` 或既有漫画语义。
- 只监听 `127.0.0.1` 的随机端口并校验 bearer token（`COMICATLAS_CLOUDSTREAM_TOKEN`）；不对外发布，不单独作为 Compose 服务运行。
- 只读写 `--data-dir` 下的数据与缓存目录，不接触 ComicAtlas 数据库、媒体目录与共享配置；不写用户真实 APPDATA/XDG 目录。
- 不记录令牌、Cookie、请求头与扩展异常堆栈；对外错误只给类别。插件路径按真实路径校验，必须位于 `<data-dir>/plugins` 内，解析后的插件目录必须就是该真实子目录。
- 日志必须经过 `OutputSanitizer`/`LogSanitizer` 脱敏边界（URL 去 userinfo/查询串/片段、敏感字段与凭据打码、异常头与栈帧整行丢弃）；不得绕过边界直接写标准输出/错误，默认日志级别 INFO。
- `CLOUDSTREAM_HOME` 与 `--data-dir` 不一致必须拒绝启动；DEX 文件级翻译失败必须抛错并清理临时文件，不得缓存半成品。
- 保留 GPL-3.0 许可、来源头、`LICENSE`、`THIRD_PARTY_NOTICES.md`、`TRADEMARK.md` 与 `third_party/UPSTREAM.md`；不提交 JAR、APK、`.cs3`、Gradle Wrapper 二进制与构建输出。
- 依赖版本固定在 `host/build.gradle.kts`；构建入口为 `go run ./cmd/dev cloudstream-check` 或独立 Gradle 8.14.3 + JDK 21，不启动正式服务。
- 一个 JVM 进程只加载一个插件；加载失败必须注销该插件已注册的 Provider/提取器/动作并关闭类加载器。
- 真实插件 smoke 只在本机临时目录运行并记录，不进入 CI；测试只使用临时目录与测试期合成插件，禁止真实数据。
- 修改复制自 Stream Goat 的文件时同步更新文件头来源与差异说明；新增 Kotlin/Java/许可文件需同步 `cmd/dev/repository.go` 的放行规则与测试。
