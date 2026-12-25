# cloudstream-host

ComicAtlas 的独立 CloudStream 扩展宿主（GPL-3.0 隔离组件）。一个 JVM 进程只懒加载一个扩展包，只监听
`127.0.0.1` 的随机端口，所有 `/v1/*` 接口都通过 bearer token 保护。它不接触 ComicAtlas 业务数据库、媒体目录与共享配置，
只使用 `--data-dir` 指定的目录；不包含 Stream Goat 的界面、下载、播放或备份代码。

## 目录

- `host/`：宿主自身（Kotlin/JVM 21）。`PluginRuntime` 加载单个插件并生成稳定 Provider id；`PlatformBoot` 固定数据目录；
  `DexTranslatorSupport` 将 `.cs3` 的 `classes*.dex` 翻译为 JVM 字节码并按 SHA-256 缓存；`ProviderBridge` 把插件对象显式投影为
  `home/search/media/streams` DTO；`ProtocolServer` 提供回环 HTTP 协议面。
- `cs-library/`、`android-shim/`：复制自 Stream Goat `d90b091c9d9143c9ebc6a96c787881391cf28a3c` 的 GPL-3.0 源码模块，保持 JVM 1.8。
- `third_party/`：固定版本的 CloudStream `library` 与 NiceHttp 源码及许可证，来源、版本与校验见 [third_party/UPSTREAM.md](third_party/UPSTREAM.md)。
- `LICENSE`、`THIRD_PARTY_NOTICES.md`、`TRADEMARK.md`：Stream Goat 原始许可、第三方声明与商标说明。本宿主不是 Stream Goat 官方构建，也不使用其名称与图标。

## 构建与测试

需要 JDK 21 与 Gradle 8.14.3。仓库不提交 Gradle Wrapper JAR 或任何构建产物/JAR；本机安装 Gradle 8.14.3，或使用与
`mihon-check` 相同的官方镜像 `gradle:8.14.3-jdk21`。本机验证使用的命令（代理仅本机需要，来自环境）：

```powershell
$env:JAVA_HOME = 'C:\path\to\jdk-21'
cd services/cloudstream-host
gradle --no-daemon --console=plain :host:test --tests 'comicatlas.cloudstream.PluginRuntimeTest'
gradle --no-daemon --console=plain :host:shadowJar
```

也可以在仓库根执行 `go run ./cmd/dev cloudstream-check`（一次性 `gradle:8.14.3-jdk21` 容器，复用 `gradle-cache` 卷，不启动正式服务）。
CI 的 `cloudstream-host` 作业执行 `:host:test :host:shadowJar` 并缓存 Gradle 依赖。产物为 `host/build/libs/cloudstream-host-all.jar`。

依赖版本固定在 `host/build.gradle.kts`：Kotlin 2.4.0、dex-translator 2.4.38、ASM 9.10.1（asm + asm-tree）、Gson 2.11.0、
kotlinx-coroutines-core 1.11.0；仓库只用 Maven Central、JitPack 与 Google Maven。

## 分发、打包与配置

- **JAR 不提交**：`host/build/`、`.gradle/`、Gradle Wrapper 与任何 `.jar`/`.cs3` 构建产物均被忽略，不进仓库索引。
  构建产物只有确定名称的 `host/build/libs/cloudstream-host-all.jar`；Docker 构建只接收 `.dockerignore`
  白名单内的文本、源码与许可，并复用 Gradle 依赖缓存（首次构建仍需访问依赖仓库）。
- **Docker**：`Dockerfile` 的 `cloudstream-build` 阶段以固定摘要的 `gradle:8.14.3-jdk21` 运行
  `gradle --no-daemon --console=plain :host:shadowJar`，运行阶段把 JAR 复制到 `/opt/cloudstream-host.jar`，
  许可与声明复制到 `/opt/cloudstream-host-licenses`。宿主字节码为 Java 21（class 文件主版本 65）；
  运行阶段从同一 Gradle 镜像复制 Java 21 到 `/opt/cloudstream-jre`，Mihon 漫画宿主继续使用系统 JRE 17，
  两者互不提升版本要求。`compose.yaml` 的 backend 设置 `COMICATLAS_CLOUDSTREAM_HOST_JAR=/opt/cloudstream-host.jar`、
  `COMICATLAS_CLOUDSTREAM_JAVA=/opt/cloudstream-jre/bin/java`、`COMICATLAS_CLOUDSTREAM_DATA_DIR=/data/cloudstream`；
  数据目录位于既有 `database` 卷（`/data`）下，不新增服务端口，宿主仍只由 Go 以子进程按需启动。
- **桌面**：桌面托盘 `Config.Env` 只在安装目录存在普通文件 `cloudstream-host.jar` 时传递
  `COMICATLAS_CLOUDSTREAM_HOST_JAR`、`COMICATLAS_CLOUDSTREAM_JAVA=<安装目录>/jre/bin/java(.exe)` 与
  `COMICATLAS_CLOUDSTREAM_DATA_DIR=<dataRoot>/data/cloudstream`。桌面发行包必须同时包含该 JAR 与
  **Java 21 运行时**（或把随包 `jre/` 升级到 21）；旧的 0.1.0 安装包自带 JRE 17，无法运行本宿主。
  安装目录没有 JAR 时动漫面板保持“未配置”，不影响 Go/Web 与其他功能启动。工作区 `ops/desktop`
  的生产 Build/Start 与测试环境 Rebuild 会重建并部署宿主 JAR、记录发布摘要，并在执行前校验安装目录
  `jre/release` 的 Java 主版本不低于 21；脚本不自动升级旧运行时，需先备份旧 `jre/` 并把 Java 21
  运行时放到同位置。
- **开发默认**：本机直接运行 Go 时不设置 `COMICATLAS_CLOUDSTREAM_HOST_JAR`，服务正常启动，动漫面板显示
  未配置，安装任务以 `CLOUDSTREAM_HOST_NOT_CONFIGURED` 失败；需要联调时用绝对路径指向已构建 JAR 与 Java 21。
  `.env.example` 列出三个 `COMICATLAS_CLOUDSTREAM_*` 样例。
- **GPL-3.0 与对应源码**：Docker 运行镜像随附 `LICENSE`、`THIRD_PARTY_NOTICES.md`、`TRADEMARK.md`、
  `third_party/UPSTREAM.md` 与 `third_party/cloudstream/LICENSE`、`third_party/nicehttp/LICENSE`
  （位于 `/opt/cloudstream-host-licenses`）。对外分发 JAR、镜像或桌面安装包时，必须同时提供
  `services/cloudstream-host/` 的对应源码（含 `third_party/` 固定上游源码）、上述许可与声明，并保留文件来源头；
  仅交付 JAR 不满足 GPL-3.0 义务。本宿主不是 Stream Goat 官方构建。

## 运行契约

```text
java -XX:+UnlockDiagnosticVMOptions -XX:-BytecodeVerificationRemote \
  -jar host/build/libs/cloudstream-host-all.jar \
  --data-dir <绝对路径> --package <data-dir>/plugins/<扩展>.cs3 \
  --ready-file <绝对路径> --plugin-id <Go 侧插件 id>
```

- 环境变量 `COMICATLAS_CLOUDSTREAM_TOKEN`：必填 bearer token；空/首尾带空白、缺少必需参数、参数非绝对路径均非零退出。
- 出站代理：动漫链路复用 `COMICATLAS_SOURCE_PROXY`（无新增配置项）。Go 侧仓库目录抓取、插件包下载、媒体播放代理与图片代理均经该 HTTP(S) 代理出站；插件 JVM 以
  `-Dhttp.proxyHost`/`-Dhttp.proxyPort`/`-Dhttps.proxyHost`/`-Dhttps.proxyPort` 系统属性继承同一代理。Go 访问本机回环 `127.0.0.1` 宿主控制面的 HTTP 请求保持直连；
  代理地址按既有配置校验（只接受无凭据、无路径/查询/片段的 HTTP(S) 地址与合法端口），代理凭据不会写入 JVM 参数、环境变量或日志。
  配置代理时，Go outbound 仍会对字面私网/环回/保留 IP 目标（含 IPv4-mapped/6to4/NAT64 等）在发出前拒绝；域名目标由用户信任的本机代理解析并连接，Go 无法校验代理侧解析结果。
- `--package` 必须是 `--data-dir/plugins/` 内的真实文件（按 `toRealPath()` 校验，拒绝 `..`、符号链接逃逸和目录外路径）；
  解析后的插件目录必须就是数据目录下真实的 `plugins` 子目录，`plugins` 为指向数据根目录或别处的符号链接/目录联接时拒绝启动。
  同时支持 `.cs3`（Dalvik，翻译后缓存）与 `.jar`（跨平台 JVM 字节码，便于测试）。
- 启动顺序：先校验参数与 token，删除可能存在的旧 ready 文件 → 加载插件 → 启动 `HttpServer(InetSocketAddress("127.0.0.1", 0))`
  → 用同目录临时文件 + 原子移动写入 ready 文件。插件加载失败、token 缺失或绑定失败都不会写出 ready 文件，并回收已创建的资源。
- ready 文件 JSON（字段顺序）：`{"port":12345,"pid":123,"providerCount":N}`。
- 关闭：SIGTERM/SIGINT 的 shutdown hook 关闭 HTTP、注销扩展注册项、关闭 `PluginClassLoader` 并删除 ready 文件。
- 数据布局：`<data-dir>/plugins/` 放插件包；`<data-dir>/cache/translated/<sha256>.jar` 为翻译缓存；
  `files/`、`prefs/` 供扩展的 `Context` 使用。`cloudstream.home` 每次初始化都固定为 `--data-dir`，不读取或迁移用户真实 APPDATA/XDG 目录；
  进程环境变量 `CLOUDSTREAM_HOME` 若存在且解析后与 `--data-dir` 不一致，宿主直接拒绝启动（环境变量无法在 JVM 内可靠删除）。
- DEX 缓存：只有全部 `classes*.dex` 成功翻译且无文件级失败时才把临时 JAR 原子移入缓存；文件级失败或异常会抛错并由 `finally` 删除临时文件。
- 日志脱敏边界：`main` 最开头把整个 JVM 的 `System.out`/`System.err` 替换为行缓冲脱敏流 `SanitizingOutputStream`，
  上游 `com.lagradost.api.Log`、`android.util.Log`、NiceHttp 的 `println`/`printStackTrace` 与插件直接输出都必须经过它：
  URL 去掉 userinfo、查询串与片段（保留 `scheme://host/path`），裸查询串替换为 `?[REDACTED]`，
  `Cookie`/`Set-Cookie`/`Authorization`/`Proxy-Authorization` 头、`token`/`cookie`/`password`/`secret`/`session`/`api_key` 等字段及 `Bearer`/`Basic` 凭据一律脱敏；
  异常头（完整类名的 Throwable）、栈帧（含类加载器前缀）、`Caused by`/`Suppressed`、`... n more`、`Exception in thread` 整行丢弃。
  上游 `Log` 默认级别为 INFO（`DEBUG`/`VERBOSE` 需显式设置 `CS_LOG_LEVEL=3/2`，且同样脱敏）；不打印 bearer token、Cookie、请求头或扩展异常堆栈。
  HTTP 请求不写访问日志，错误响应不回显请求内容。

### 宿主协议 v3

所有接口都必须带 `Authorization: Bearer <token>`（scheme 区分大小写，常量时间比较）。缺少或格式错误返回 `401`
（`WWW-Authenticate: Bearer`），错误 token 返回 `403`；未知路径 404；方法不符 405（带 `Allow`）；错误体统一为
`{"error":{"code":"...","message":"..."}}`，不回显 token、请求头、插件异常消息或堆栈。

| 接口 | 请求 | 响应 |
|---|---|---|
| `GET /v1/health` | 无 | `{status, protocol: 3, runtime: "cloudstream", pluginId, version, providers}` |
| `GET /v1/providers` | 无 | `{providers:[ProviderInfo]}`，与 health 中 `providers` 完全相同的 DTO |
| `POST /v1/home` | `{providerId, section, page?}`（`section` 必填且为声明分区下标，`page` 1..1000，默认 1） | `{tabs:[{index,name}], items:[{name,url,posterUrl?,type?}], hasNext}` |
| `POST /v1/search` | `{providerId, query, page?}`（`page` 1..1000，默认 1） | `{items:[{name,url,posterUrl?,type?}], hasNext}` |
| `POST /v1/media` | `{providerId, url}` | `{name,url,posterUrl?,plot?,year?,tags:[],type?,episodes:[{name,data,season?,episode?}]}` |
| `POST /v1/streams` | `{providerId, data, isMovie?}` | `{links:[{source,url,quality?,type,headers,referer?,subtitles:[{url,lang?,format?,headers}]}],timedOut}` |

`ProviderInfo` 字段：`id`、`name`、`lang`、`supportedTypes`（`TvType` 名称排序后数组）、`mainPage`（`[{name,data,horizontalImages}]`）、
`timeouts`（`{getMainPage,search,load,loadLinks}`，插件对应属性 `> 0` 时取其值，否则回退 `45000` 毫秒）与 `usesWebView`。
`version` 为 manifest 版本的十进制字符串；`providers` 按扩展注册顺序排列。协议 3 的稳定 Provider 身份规则：

- 稳定 Provider 键先按 Provider 类名分组；类名在插件内唯一时键就是类名。
- 多个 Provider 使用同一全限定类名时，键追加 `\u0000<api.name>\u0000<api.mainUrl>`；若仍与其他 Provider 相同，才在每个重复项后追加 `\u0000<同组出现序号>`（从 0 开始）。序号只用于同类同名同主域名的最终兜底，正常 Provider 的键不受注册顺序影响。
- `id = sha256("<Go 传入的 --plugin-id>\u0000<稳定 Provider 键>")` 的小写十六进制；`pluginId` 仍取 CloudStream 目录条目的稳定插件 ID，插件更新不改变插件 ID。Provider 改名或换类会得到新 ID。
- Go 宿主客户端只接受 `protocol: 3`；旧 JAR 返回 `protocol: 2` 或其他不匹配版本时会以安全文案「动漫宿主协议不兼容」拒绝启动并清理进程，不自动降级或猜测。加载失败时不会启动 HTTP，因此不会出现半加载列表。

请求体限制 64KiB，`Content-Type` 必须为 `application/json`（可带 charset），必须是 JSON 对象且拒绝未知字段、重复 JSON 字段
（同一对象内同名键出现多次时严格拒绝，所有请求对象共用该解析校验）、尾随内容与字段类型不符（字符串、数字、布尔不互相隐式转换）。
`section` 必填且必须为非负整数（不接受 `null`、字符串、小数、布尔或容器），
缺省或负值返回 `400 INVALID_REQUEST`（固定文案 `缺少或无效的字段：section`）；`section` 超出插件声明的 `mainPage` 下标时返回
`400 INVALID_REQUEST`（固定文案 `section 超出分区范围`），不调用 `getMainPage`。`page` 可选，缺省为 1，允许范围 1..1000；
`<1`、`>1000`、非整数或 JSON 类型错误返回 `400 INVALID_REQUEST`（固定文案 `page 必须在 1 到 1000 之间`，不回显请求值）；其余请求错误返回
`400/413/415` 与 `INVALID_REQUEST`。

`/v1/home` 的 `tabs` 只由 `api.mainPage` 元数据生成（元素为 `{index, name}`，每个响应的 `tabs` 都是该插件声明的全部分区），不调用
插件即可返回；只对所选 `MainPageRequest` 调用一次 `getMainPage(page, MainPageRequest(...))`，不再遍历其他首页入口。该次返回的所有
`HomePageList` 按原顺序展开到 `items`，插件返回空响应或空列表时 `items` 为 `[]`；`hasNext` 只取当前所选 `MainPageResponse` 的
`hasNext == true`，不跨分区做逻辑或，也不在宿主侧因空条目改写（由 Go 侧归一化为 `false`）。`/v1/search` 把 `page` 原样传给
`api.search(query, page)`；`items` 为空时 `hasNext` 强制为 `false`（即使上游返回 `true`），否则取上游 `hasNext == true`。
插件可能忽略 `page` 而始终返回首页或相同结果，宿主只转发页码并如实传播上游 `hasNext`，不伪造分页数据。

`isMovie` 仅做类型校验，`loadLinks` 固定以 `isCasting=false` 调用。插件未实现（`NotImplementedError` /
`UnsupportedOperationException`）返回 `501 PLUGIN_UNSUPPORTED`，超时返回 `504 PLUGIN_TIMEOUT`，其他调用异常返回
`502 PLUGIN_CALL_FAILED`，未知 providerId 返回 `404 PROVIDER_NOT_FOUND`。

- 归一化：Home/Search/Load（Movie、TvSeries、Anime、Live、Torrent 子类）只输出显式 DTO 字段，不序列化插件对象；Home/Search 始终输出布尔 `hasNext`；Anime 按
  `episodes` 各 `DubStatus` 顺序展平、TvSeries 直接展平为可播放 `data`；Movie/Live 用 `dataUrl`，Torrent 用 `magnet ?: torrent ?: url`。
- 线路：`M3U8` 为 `hls`；`VIDEO` 按 URL 路径后缀 `.m3u8`/`.mp4`/`.webm` 映射，其余 `other`；`DASH`/`TORRENT`/`MAGNET`
  及空 URL 跳过。`source` 取 `ExtractorLink.source`（为空时回退 `name`），`headers` 取 `getAllHeaders()`，`referer` 非空时单独输出；
  `quality` 为插件返回的整数清晰度。同一响应的字幕附加到每条线路；`format` 由字幕 URL 后缀（vtt/srt/ass/ssa）推断，
  插件 `SubtitleFile` 没有 format 字段。最多保留前 64 条线路与前 32 条字幕，过滤/截断计数只记录数量，不记录 URL。
- 超时与并发：HTTP 使用 4 线程有界守护池，`runBlocking` 调用 `ProviderBridge`；每个 Provider 一把 `Mutex`，同一 Provider 串行、
  不同 Provider 可并发。`loadLinks` 回调加锁收集，超时保留已收集的部分线路/字幕并返回 `timedOut=true`。
- 日志：只记录协议错误码或过滤计数（stderr），不记录 token、Cookie、请求头、请求体、插件异常或上游 URL。

## 兼容性说明（实测记录）

- 无界面 `Dispatchers.Main`：宿主自带 `HeadlessMainDispatcherFactory`（`META-INF/services/kotlinx.coroutines.internal.MainDispatcherFactory`），
  把协程主调度器固定到单线程守护执行器，不引入 JavaFX。定向测试 `mainDispatcherRunsHeadlessWithoutJavaFx` 通过。
- 如果扩展直接依赖 JavaFX 或 Android UI 控件（例如 `javafx.*` 窗口/控件、`Activity` 界面行为），本宿主不保证可用；
  `android-shim` 对未实现的 Android 类型只提供占位类，调用时按预期失败。当前不引入 `kotlinx-coroutines-javafx`。
- HLS 代理由 Go 的播放代理完成，且 MVP 只做播放列表层 URI 重写：`#EXT-X-*` 标签中的 URI 与 URI 属性会重写，
  但 `X-ASSET-LIST`、`SERVER-EXT` 等引用的嵌套 JSON 清单（内容引导/插播素材）及其内部 URL 不会递归重写或代理；
  播放器可能直接请求这些上游地址，或因代理请求头/CORS 限制失败。DRM、DASH、iframe 播放及需要真实 WebView 交互的线路不在支持范围。
  不能宣称“所有 URI 都已代理到最后一跳”。Go 侧详情与线路目前不代理封面图，浏览器会直接请求插件返回的
  `posterUrl`/图标地址（MVP 已知缺口，生产启用前需补图片代理）。
- 2026-12-23 本机定向测试（Task 2 实现后）：`PluginRuntimeTest` 16 个、`ProviderBridgeTest` 11 个、`ProtocolHttpTest` 7 个用例全部通过
  （合成插件 JAR 与合成 DEX、假 MainAPI 与真实回环 `HttpServer`；新增覆盖 home/search/media/streams DTO、超时与部分结果、异常/未实现映射、
  每 Provider 串行、分页 `page` 1..1000 透传与 `hasNext` 传播（含空结果强制 false）、64/32 截断、401/403/404/405/415/413/400/502/504/501 错误信封与 `/v1/providers` 一致性；原有覆盖无插件目录错误、路径越界与 `plugins` 目录联接逃逸拒绝、
  稳定 id/name/lang、失败清理/`beforeUnload`/文件锁释放、缺失与损坏 DEX 的临时文件清理、健康检查鉴权与状态码、ready 文件生命周期、参数校验、`CLOUDSTREAM_HOME` 不一致拒绝、
  日志脱敏与堆栈抑制、输出边界与 headless 主调度器）。
- 2026-12-23 本机真实插件 smoke（不进入 CI）：从官方仓库下载 `DailymotionProvider.cs3`（v4，SHA-256 与索引一致），
  经 dex2jar 翻译缓存后加载成功，ready 为 `{"port":2620,"pid":32784,"providerCount":1}`，健康检查返回
  `status=ok`、`version=4`、Provider `Dailymotion`/`en`；同一二进制也用合成 JAR 验证了 401/200 与中文 Provider 名。
  另用会主动输出 URL 凭据、Cookie、Bearer、原始 `println` 与 `printStackTrace` 的合成插件验证：进程 stdout/stderr 只出现脱敏后的 URL/字段，没有任何秘密值或堆栈行。
  真实动漫类扩展、网络请求与播放链路属于后续任务，未在本任务声明的范围内验证。
- 2026-12-23 Task 10 真实验收（不进入 CI）：从社区仓库下载并校验 SHA-256 的 6 个 `.cs3` 插件中，
  HiAnime、AnimePahe、Anichi、AniKoto、MissAV 可由宿主完成 DEX 翻译并加载提供商；StreamPlay 加载失败
  （`NoSuchMethodError`，宿主兼容层不支持其调用的方法）。HiAnime 与 AniKoto 的首页/搜索/详情/线路调用
  返回真实数据（分别 10 条、3 条 HLS 线路）；AnimePahe 首页失败于插件尝试打开 Cloudflare 校验对话框时依赖的
  Android `FragmentManager` 能力；Anichi 首页/搜索成功但详情因上游 NiceHttp 超时失败；MissAV 可加载提供商，
  但首页/搜索因运行环境网络不可达失败。完整逐项结果、插件版本/摘要与仍然存在的限制见工作区
  `docs/development/2026-12-23-cloudstream-anime-mvp-validation.md`。

## 许可证

本组件整体按 GPL-3.0 分发（见 `LICENSE`）；复制或改编自 Stream Goat 的文件保留来源头。分发宿主 JAR 时必须同时提供本目录的
对应源码（含 `third_party/`）、`LICENSE`、`THIRD_PARTY_NOTICES.md`、`TRADEMARK.md` 及上游许可证文本。
