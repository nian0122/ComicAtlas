# 固定上游源码来源与校验

本目录的源码随仓库提交，目的有两个：满足 GPL-3.0 对应源码的再分发要求，并让构建不依赖网络上的可变分支。
`cs-library/build.gradle.kts` 直接编译这里的 `third_party/cloudstream` 与 `third_party/nicehttp` 源码，不再读取 `upstream/` 临时检出。

## 固定版本

| 组件 | 上游仓库 | 固定版本 | 源码子路径 |
| --- | --- | --- | --- |
| CloudStream `library` | https://github.com/recloudstream/cloudstream | 提交 `a7ac454af8fbd64574c96847a936905855911720` | `library/src/commonMain/kotlin`、`library/src/jvmCommonMain/kotlin`、`library/src/jvmMain/kotlin` |
| NiceHttp | https://github.com/Blatzar/NiceHttp | 标签 `0.4.18`（提交 `f1dee9dfc5b86a24c65bf8c6e8403d336341dd3e`） | `library/src/main/java` |
| Stream Goat 的 `cs-library`/`android-shim` 与加载器参考 | https://github.com/sherazi5110/stream-goat | 提交 `d90b091c9d9143c9ebc6a96c787881391cf28a3c` | `cs-library`、`android-shim`、`app/src/main/kotlin/com/lagradost/cloudstream3/linux/{PluginManager,PluginClassLoader,DexTranslator,Platform}.kt` |

CloudStream 与 NiceHttp 的许可证原文分别保存在 `cloudstream/LICENSE`、`nicehttp/LICENSE`（均为 GPL-3.0）。
Stream Goat 的 `LICENSE`、`THIRD_PARTY_NOTICES.md`、`TRADEMARK.md` 保存在宿主根目录（`THIRD_PARTY_NOTICES.md` 仅去掉文件末尾多余空行，内容不变）。
Stream Goat 的 `cs-library/src/jvmShim/.../YoutubeExtractor.jvm.kt` 是替代 NewPipe 的 JVM 实现；CloudStream 上游的 `YoutubeExtractor.jvmCommon.kt` 按 Stream Goat 的做法不参与编译（避免引入仅 JitPack 发布的 NewPipe Extractor）。
为通过仓库的 `git diff --check`，固定上游源码中 8 个文件只清理了行尾空白/文件末尾多余空行（`HubCloud.kt`、`StreamWishExtractor.kt`、`VidHidePro.kt`、`Vidmoly.kt`、`HlsPlaylistParser.kt`、`StringUtils.kt`、`WebViewResolver.jvm.kt`），`THIRD_PARTY_NOTICES.md` 仅去掉末尾多余空行；均未改变代码语义。下表 SHA-256 对应仓库内规范化后的文件，不是上游 Git 对象的逐字节哈希。

## 目录级 SHA-256

计算方式：对目录内全部普通文件按相对路径的 UTF-8 字节序排序，逐行生成
`<文件 sha256 小写十六进制><两个空格><带上游前缀的相对路径>\n`（路径分隔符为 `/`，前缀见下表），
再对整段清单的 UTF-8 字节取 SHA-256。

| 本目录路径 | 清单中的路径前缀 | 文件数 | 字节数 | 清单聚合 SHA-256 |
| --- | --- | ---: | ---: | --- |
| `cloudstream/library/src/commonMain/kotlin` | `library/src/commonMain/kotlin` | 148 | 813055 | `0ddfc74747ddd8f2958800f464d1c09435be4985df2934ed28e7d7a799752c9d` |
| `cloudstream/library/src/jvmCommonMain/kotlin` | `library/src/jvmCommonMain/kotlin` | 3 | 5454 | `9f1894195a0f01a4c265e879c71c8ad70ca3a6d586af93b52c76f570e1f09dab` |
| `cloudstream/library/src/jvmMain/kotlin` | `library/src/jvmMain/kotlin` | 5 | 5315 | `e8ae41e9b9302ea04d99c8716ec13aa0a6a9649450ec3e5240022affee356334` |
| `nicehttp/library/src/main/java` | `library/src/main/java` | 8 | 29699 | `48d61cd542bda1a7053ca05e1199508417f72b662018f54f11bea49acde9c2e4` |

在宿主目录用 PowerShell 复核（示例为 CloudStream `commonMain`）：

```powershell
$root = 'third_party/cloudstream/library/src/commonMain/kotlin'
$base = (Resolve-Path $root).Path
$lines = Get-ChildItem $root -Recurse -File | ForEach-Object {
  $rel = $_.FullName.Substring($base.Length + 1).Replace('\', '/')
  "$((Get-FileHash $_.FullName -Algorithm SHA256).Hash.ToLower())  library/src/commonMain/kotlin/$rel"
} | Sort-Object
$text = ($lines -join "`n") + "`n"
[System.BitConverter]::ToString([System.Security.Cryptography.SHA256]::HashData([Text.Encoding]::UTF8.GetBytes($text))).Replace('-','').ToLower()
```

## 与 Stream Goat 参考提交的差异

- `cs-library/build.gradle.kts` 只把 `upstream/cloudstream/library/src` 与 `upstream/nicehttp/library/src/main/java` 改为 `third_party/...`。
- `android-shim/**`、`cs-library/src/{shim,jvmShim}/**` 除以下安全修复外逐文件原样复制：
  - `android-shim/src/main/kotlin/android/util/Log.kt`：消息先经 `LogSanitizer` 脱敏并丢弃堆栈，忽略 `Throwable` 参数，`getStackTraceString` 返回空串。
  - `cs-library/src/jvmShim/kotlin/com/lagradost/api/LogSanitizer.kt` 是宿主新增的共享脱敏器（不属于上游文件）。
- vendored CloudStream 的 `jvmMain/kotlin/com/lagradost/api/Log.kt` 修改为：输出前经 `LogSanitizer` 脱敏并丢弃异常/堆栈行，默认级别 INFO（DEBUG/VERBOSE 需显式 `CS_LOG_LEVEL`）；其余 upstream 源码未改。
- 宿主额外用 `OutputSanitizer` 在 `main` 最开头替换 `System.out`/`System.err` 为行缓冲脱敏边界，覆盖 NiceHttp 等第三方代码与插件直接调用的 `println`/`printStackTrace`。
- 宿主自己的 `PluginClassLoader.kt` 复制自 Stream Goat 并只改包名与来源头；`DexTranslatorSupport.kt`、`PluginRuntime.kt`、`PlatformBoot.kt` 是保留来源与 GPL-3.0 许可的最小改写版本，差异写在各文件头注释中。
