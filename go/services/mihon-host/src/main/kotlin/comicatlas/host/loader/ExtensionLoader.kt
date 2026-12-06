package comicatlas.host.loader

import comicatlas.host.ext.LoadedSource
import comicatlas.host.ext.toLoadedSource
import eu.kanade.tachiyomi.source.Source
import eu.kanade.tachiyomi.source.SourceFactory
import java.io.File
import java.net.URLClassLoader

/**
 * 加载扩展 JAR 并枚举其中的来源。
 *
 * 入口类优先取调用方给出的类名（新版 APK 写在 AndroidManifest 的
 * `tachiyomi.extension.class` 元数据里），否则回退到旧约定的 `META-INF/extensions`。
 */
object ExtensionLoader {

    fun load(jar: File): List<LoadedSource> = load(jar, entryClassName = null)

    fun load(jar: File, entryClassName: String?, packageName: String? = null): List<LoadedSource> {
        require(jar.isFile && jar.length() > 0) { "扩展 JAR 不存在或为空" }
        val loader = URLClassLoader(arrayOf(jar.toURI().toURL()), ExtensionLoader::class.java.classLoader)
        val raw = entryClassName?.trim()?.takeIf { it.isNotEmpty() }
            ?: loader.getResource("META-INF/extensions")
                ?.readText()
                ?.trim()
                ?.takeIf { it.isNotEmpty() }
            ?: throw IllegalArgumentException("扩展包缺少 META-INF/extensions 且未提供入口类")
        val entry = resolveEntryClass(raw, packageName)

        val instance = loader.loadClass(entry).getDeclaredConstructor().newInstance()
        val sources = when (instance) {
            is SourceFactory -> instance.createSources()
            is Source -> listOf(instance)
            else -> throw IllegalArgumentException("扩展入口既不是 Source 也不是 SourceFactory：$entry")
        }
        return sources.map { it.toLoadedSource() }
    }
}

/**
 * Android 清单的元数据允许以点开头的相对类名；按包名前缀解析，
 * 与 Suwayomi `Extension.installExtension` 的 className 规则一致。
 */
internal fun resolveEntryClass(raw: String, packageName: String?): String =
    if (raw.startsWith(".") && !packageName.isNullOrEmpty()) packageName + raw else raw
