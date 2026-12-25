# Mihon 扩展宿主

ComicAtlas 的可选 Kotlin/JVM 宿主，用于在 Go 后端之外运行 Mihon（Tachiyomi）扩展。源码位于本目录，随 Go 镜像交付，不单独发布镜像或交付用 Compose 服务。

## 当前状态

已实现扩展 APK 的签名校验、dex→JAR 转换、扩展 API 1.6 兼容面、入口类加载与来源枚举、回环 HTTP 协议 v5、搜索/详情/章节/单张图片调用面、筛选与来源偏好、登录 Cookie 导入，以及 `--verify <apk>` 诊断模式。来源偏好由宿主按来源 ID 持久化，Go 只代理读写。登录 Cookie 由用户在浏览器登录后粘贴，宿主按来源主机写入共享 Cookie 存储并落盘，Go 只代理导入与清除。`/v1/image` 按扩展的取图请求头取回封面等单张图片，供 Go 在线封面代理使用；配置 JVM 代理时目标域名由代理解析，不再按本机 DNS 结果拒绝。本目录不提供伪成功或占位接口。

## 运行兼容面

- 扩展按 Keiyoushi `extensions-lib` 1.6（`extVersion = 1.6`）编译；宿主提供与之一致的 `eu.kanade.tachiyomi.source.*`、来源模型、`NetworkHelper`、`HttpException` 与 `RequestsKt`（GET/POST/PUT/DELETE），只实现当前需要的行为，未实现的成员显式抛错。
- `android.*` 与 `androidx.preference.*` 提供扩展在 JVM 上加载、枚举与声明来源设置所需的最小实现；缓存、文件与外部缓存目录都落在宿主自己的数据目录，不写漫画资料。来源偏好按来源 ID 保存在宿主数据目录，Go 只代理展示与写入。扩展通过 Injekt 取依赖，宿主用 `injekt-koin` 桥接到 Koin，按 Suwayomi `AppModule` 注册 `Application`、`NetworkHelper`、`JavaScriptEngine`、`Json`、`XML` 与 `ProtoBuf`；`Json` 配置为忽略未知键且不输出显式 null。取图拦截器使用的 `android.graphics.Bitmap`、`BitmapFactory`、`Canvas`、`Rect`、`Paint` 由 BufferedImage 承载像素，支持扩展做横幅检测与打乱图还原所需的流字节解码（含 WebP）、取样、裁剪、按矩形搬移与 JPEG/PNG 压缩。
- `JavaScriptEngine.evaluate` 与扩展直接调用的 `app.cash.quickjs.QuickJs` 共用 GraalJS；上下文按实例隔离并显式关闭，支持脚本求值、状态保持与基础类型结果。不提供 WebView 登录或人机验证页面。
- 入口类优先读取 APK 的 `AndroidManifest.xml` 元数据 `tachiyomi.extension.class`（当前 Keiyoushi APK 约定），旧 JAR 回退到 `META-INF/extensions`。
- dex2jar 会把 R8 产物的空类构造器、丢失的分配类型与缺失的 StackMapTable 翻译成 HotSpot 无法校验的字节码；`JarSanitizer` 在转换后统一修补并重算栈帧。R8 删除只转发参数的空构造器后，调用方会直接调用祖先构造器；宿主按原始 DEX 的构造器调用顺序与接收者分配类型回填 `new` 与 `invokespecial`，构造器内部对 `this` 的初始化调用也按 DEX 改回直接父类；构造器链被整条删除时沿扩展类链逐级补转发构造器。值类的 `box-impl`/`equals-impl0` 等名称按 DEX 下划线规则还原。dex2jar 只输出字节码，转换同时把 APK 的 `assets/` 资源复制进 JAR，供扩展通过类加载器读取（如生成式扩展的 `assets/i18n/messages_*.properties`）；转换结果按 APK SHA-256 缓存。
- 同一作品的 `getMangaUpdate` 按扩展契约不可并发；detail 与 chapters 共用按来源+作品划分的互斥锁串行调用，与 Suwayomi 的 `mangaInfoMutex` 一致。
- 章节列表、详情与页清单在宿主内按作品缓存：`/v1/chapters` 与 `/v1/pages` 共用带 `memo` 的完整 `SChapter` 对象，页清单未命中时不再重新拉章节列表；页清单缓存 30 分钟，按章合并并发刷新，取图返回 401/403/404/410 时失效该章页清单并刷新重试一次；取图返回 429 时宿主以 429 `SOURCE_RATE_LIMITED` 返回，由 Go 归类为限流，不触发页清单刷新。取图沿用扩展的请求头与客户端拦截器，但为慢速大文件放宽总超时（扩展常把 API 总超时设为 30s），并把上游 `Content-Length` 传给 Go；被截断的响应体会按短读失败，Go 的页图缓存与在线下载也会拒绝结构不完整的图片。Go 的取图失败响应与普通 JSON 响应共用错误解析，保留宿主错误类别和原因用于日志诊断，公开接口仍按统一业务错误返回。
- 宿主的 `java.io.tmpdir` 指向数据目录下的 `tmp`，扩展本地库（如 zstd）不会因容器 `/tmp` 为 noexec 而加载失败。
- 诊断模式（只读，不启动服务）：

  ```bash
  go run ./cmd/dev mihon-check
  docker compose --profile mihon-dev run --rm mihon-check \
    gradle --no-daemon -q run --args="--verify build/smoke/<扩展>.apk"
  ```

  输出扩展包名、版本码、签名证书 SHA-256、入口类与来源列表（id/name/language）。真实 APK 放在 `build/smoke/`（已忽略），不进入仓库。

## 工程与检查

- Kotlin/JVM 17，构建工具为 Gradle；依赖 Dex2Jar、apksig、ASM、apk-parser、OkHttp、RxJava、Jsoup、Kotlin 协程/序列化、Koin、injekt-koin、XMLUtil 与 TwelveMonkeys ImageIO WebP（补 OpenJDK 缺的 WebP 解码），版本直接写在 `build.gradle.kts`。
- apksig 只发布在 Google Maven，因此仓库除 Maven Central 外还声明 JitPack 与 Google Maven。
- 构建固定使用 JVM 17 工具链；`gradle:8.14.3-jdk21` 只带 JDK 21，因此 `settings.gradle.kts` 声明官方 foojay 解析器按需下载 JDK 17。下载的 JDK 与依赖缓存在 `gradle-cache` 卷中，挂载点是镜像真实使用的 `/home/gradle/.gradle`（镜像里的 `/root/.gradle` 只是它的符号链接，且该路径被镜像声明为匿名卷）；容器以 root 运行。
- 从 Go 仓库根运行 `go run ./cmd/dev mihon-check`，通过 `mihon-dev` profile 在 `gradle:8.14.3-jdk21` 容器内执行 `gradle --no-daemon build shadowJar`；只使用一次性容器，不启动正式服务。
- 构建产物写入 `build/` 与 Gradle 缓存卷，已被忽略且不进入仓库索引；仓库只放行 `services/mihon-host` 下的文本、Kotlin 与兼容桩 Java 源码，规则见 `cmd/dev/repository.go`。
- 兼容代码来源、Apache-2.0 全文、dex2jar 许可与 TwelveMonkeys 的 BSD-3-Clause 许可见 `licenses/`。

## 运行边界

宿主只监听回环地址的随机端口并校验令牌，由 Go 以子进程启动和回收，不接触 ComicAtlas 数据库与媒体。扩展错误如实返回，日志不记录请求头、Cookie 与令牌。运行限制见 [AGENTS.md](AGENTS.md)。
