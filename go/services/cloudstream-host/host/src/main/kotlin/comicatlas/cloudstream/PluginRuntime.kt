/*
 * 来源说明：本文件改编自 Stream Goat（GPL-3.0，提交 d90b091c9d9143c9ebc6a96c787881391cf28a3c）的
 * app/src/main/kotlin/com/lagradost/cloudstream3/linux/PluginManager.kt 中 loadPlugin / unloadPlugin /
 * LoadedPlugin 的核心流程，许可与版权声明见 services/cloudstream-host/LICENSE、THIRD_PARTY_NOTICES.md 与 TRADEMARK.md。
 * 修改说明：
 *   1. 只保留“一个进程加载一个扩展包”的最小管理器，去掉仓库下载、更新、备份恢复与 UI 状态流。
 *   2. 插件包必须位于 <data-dir>/plugins 内（按真实路径校验，拒绝越界与符号链接逃逸）。
 *   3. 任何加载失败都会注销该扩展已注册的 Provider/提取器/映射并关闭 PluginClassLoader，不保留半加载状态。
 *   4. 协议 3 的稳定 Provider id 为 sha256("<Go 传入的 pluginId>\u0000<稳定 Provider 键>") 的小写十六进制：
 *      类名唯一时键为类名；同类多个 Provider 追加名称与主域名，仍相同才追加同组出现序号（从 0 开始）。
 */
package comicatlas.cloudstream

import android.content.Context
import android.content.res.AssetManager
import android.content.res.Resources
import com.fasterxml.jackson.module.kotlin.readValue
import com.lagradost.cloudstream3.APIHolder
import com.lagradost.cloudstream3.MainAPI
import com.lagradost.cloudstream3.actions.VideoClickActionHolder
import com.lagradost.cloudstream3.mapper
import com.lagradost.cloudstream3.plugins.BasePlugin
import com.lagradost.cloudstream3.plugins.Plugin
import com.lagradost.cloudstream3.utils.extractorApis
import java.io.File
import java.nio.file.Files
import java.security.MessageDigest
import java.util.Locale

/** 对外可报告的加载失败：只带错误类别，不携带令牌、Cookie、请求头或扩展堆栈。 */
class PluginLoadException(message: String, cause: Throwable? = null) : Exception(message, cause)

/** 单个已加载插件：manifest、入口实例、类加载器与原始插件包。 */
class LoadedPlugin(
    val manifest: BasePlugin.Manifest,
    val instance: BasePlugin,
    val loader: PluginClassLoader,
    val file: File,
) {
    val providers: List<MainAPI>
        get() = APIHolder.allProviders.filter { it.sourcePlugin == instance.filename }
}

/**
 * 单插件运行时。构造时不触碰磁盘；[load] 校验插件目录与包路径，
 * 准备数据目录上下文，然后加载唯一一个扩展；[close] 注销全部注册并关闭类加载器。
 */
class PluginRuntime(private val dataDir: File, private val pluginId: String) : AutoCloseable {
    private val registerLock = Any()
    private var loaded: LoadedPlugin? = null
    private var bridge: ProviderBridge? = null
    private var snapshot: List<ProviderInfo> = emptyList()

    @Synchronized
    fun load(packageFile: File): LoadedPlugin {
        if (loaded != null) throw PluginLoadException("当前宿主实例已加载插件")
        val file = validatePackage(packageFile)
        val context = try {
            PlatformBoot.init(dataDir)
        } catch (t: Throwable) {
            throw PluginLoadException("数据目录初始化失败：${t::class.simpleName ?: "未知错误"}", t)
        }
        val cacheDir = File(context.getCacheDir(), "translated")
        val plugin = loadPlugin(file, context, cacheDir)
        // 读取 Provider 元数据失败也按加载失败回滚，绝不留下半注册状态。
        val built = try {
            ProviderBridge(stableProviderEntries(pluginId, plugin.providers))
        } catch (t: Throwable) {
            closePlugin(plugin)
            throw PluginLoadException("插件加载失败：${t::class.simpleName ?: "未知错误"}", t)
        }
        loaded = plugin
        bridge = built
        snapshot = built.providers
        return plugin
    }

    /** 返回加载时确定的 Provider 元数据快照；未加载或已关闭时为空列表。 */
    @Synchronized
    fun providers(): List<ProviderInfo> = snapshot

    /** 返回已加载插件对应的调用桥；未加载或已关闭时抛出 IllegalStateException。 */
    @Synchronized
    fun bridge(): ProviderBridge = bridge ?: throw IllegalStateException("插件尚未加载")

    @Synchronized
    fun health(): HealthInfo {
        val plugin = loaded ?: throw IllegalStateException("插件尚未加载")
        return HealthInfo(
            status = "ok",
            pluginId = pluginId,
            version = plugin.manifest.version?.toString().orEmpty(),
            providers = snapshot,
        )
    }

    @Synchronized
    override fun close() {
        val plugin = loaded ?: run {
            bridge = null
            snapshot = emptyList()
            return
        }
        loaded = null
        bridge = null
        snapshot = emptyList()
        closePlugin(plugin)
    }

    /** 注销并释放一个已加载插件；每一步独立兜底，前一步异常不阻止后续释放。 */
    private fun closePlugin(plugin: LoadedPlugin) {
        releasePlugin(plugin.instance, plugin.loader, plugin.file, plugin.instance.filename ?: plugin.file.absolutePath)
    }

    /**
     * 加载失败回滚与正常关闭共用的释放流程：已实例化就调用 beforeUnload()，
     * 再注销注册项、关闭类加载器并注销 AssetManager；每一步独立兜底，前一步异常不阻止后续释放。
     */
    private fun releasePlugin(instance: BasePlugin?, loader: PluginClassLoader?, file: File, owner: String) {
        if (instance != null) runCatching { instance.beforeUnload() }
        runCatching { unregister(owner) }
        runCatching { loader?.close() }
        runCatching { AssetManager.unregister(file) }
    }

    /** 校验数据目录、插件目录与插件包的真实路径，拒绝相对路径、越界、缺失和非普通文件。 */
    private fun validatePackage(packageFile: File): File {
        val dataPath = runCatching { dataDir.toPath().toAbsolutePath().normalize().toRealPath() }.getOrElse {
            throw PluginLoadException("数据目录不存在")
        }
        if (!Files.isDirectory(dataPath)) throw PluginLoadException("数据目录不存在")
        val pluginsPath = dataPath.resolve("plugins")
        if (!Files.isDirectory(pluginsPath)) throw PluginLoadException("插件目录不存在")
        val realPlugins = runCatching { pluginsPath.toRealPath() }.getOrElse {
            throw PluginLoadException("插件目录不存在")
        }
        // 解析后的插件目录必须就是数据目录下真实的 plugins 子目录：
        // 拒绝 plugins 为指向数据根目录、其他目录或数据目录外的符号链接/目录联接。
        if (realPlugins != pluginsPath) throw PluginLoadException("插件目录不在允许的数据目录内")
        if (!packageFile.isAbsolute) throw PluginLoadException("插件路径必须为绝对路径")
        val realPackage = runCatching { packageFile.toPath().toRealPath() }.getOrElse {
            throw PluginLoadException("插件文件不存在")
        }
        if (realPackage == realPlugins || !realPackage.startsWith(realPlugins)) {
            throw PluginLoadException("插件文件不在允许的插件目录内")
        }
        val realFile = realPackage.toFile()
        if (!Files.isRegularFile(realPackage)) throw PluginLoadException("插件文件不存在")
        if (realFile.extension.lowercase(Locale.ROOT) !in setOf("cs3", "jar")) {
            throw PluginLoadException("插件文件类型不受支持")
        }
        return realFile
    }

    /** 精简自 Stream Goat 的 PluginManager.loadPlugin。 */
    private fun loadPlugin(file: File, context: Context, cacheDir: File): LoadedPlugin {
        val owner = file.absolutePath
        var loader: PluginClassLoader? = null
        var instanceRef: BasePlugin? = null
        try {
            // .jar 是跨平台构建的 JVM 字节码；.cs3 是 Dalvik 字节码，需要先翻译。
            val jar = if (file.extension.equals("jar", ignoreCase = true)) {
                file
            } else {
                DexTranslatorSupport.translate(file, cacheDir)
            }
            val pluginLoader = PluginClassLoader(jar, file).also { loader = it }
            val manifest = pluginLoader.getResourceAsStream("manifest.json")?.use {
                mapper.readValue<BasePlugin.Manifest>(it.readBytes())
            } ?: BasePlugin.Manifest().apply {
                name = pluginId
                version = 0
                pluginClassName = pluginLoader.findAnnotatedPluginClass()
            }
            manifest.name = manifest.name ?: pluginId
            manifest.version = manifest.version ?: 0
            val className = manifest.pluginClassName ?: error("扩展未声明插件类")
            val instance = pluginLoader.loadClass(className).getDeclaredConstructor().newInstance() as? BasePlugin
                ?: error("扩展入口不是 BasePlugin")
            instanceRef = instance
            instance.filename = owner
            // 扩展以 assets/ 打包的资源（通过 resources.assets 读取，与 Android 一致）。
            AssetManager.register(file)
            (instance as? Plugin)?.let {
                if (manifest.requiresResources || it.resources == null) it.resources = Resources(AssetManager(file))
            }
            // Plugin.load 会改动 APIHolder 等全局列表；加载期间串行化注册。
            synchronized(registerLock) {
                if (instance is Plugin) instance.load(context) else instance.load()
            }
            return LoadedPlugin(manifest, instance, pluginLoader, file)
        } catch (t: Throwable) {
            // 失败必须回滚：已实例化的插件先执行 beforeUnload()，再注销 Provider/提取器/动作、
            // 关闭类加载器并释放 Windows 文件锁，与正常 close() 共用同一套清理流程。
            releasePlugin(instanceRef, loader, file, owner)
            throw PluginLoadException("插件加载失败：${t::class.simpleName ?: "未知错误"}", t)
        }
    }

    /** 移除某个扩展注册的全部 Provider、映射、提取器与视频点击动作，与上游 unloadPlugin 一致。 */
    private fun unregister(owner: String) {
        APIHolder.apis.filter { it.sourcePlugin == owner }.forEach { APIHolder.removePluginMapping(it) }
        APIHolder.allProviders.withLock { APIHolder.allProviders.removeAll { it.sourcePlugin == owner } }
        extractorApis.withLock { extractorApis.removeAll { it.sourcePlugin == owner } }
        VideoClickActionHolder.removeFrom(owner)
    }

}

/**
 * 为同插件 Provider 生成与注册顺序无关的稳定 id。
 * 先按类名分组；类名重复时追加名称与主域名，仍重复才追加同组出现序号（从 0 开始）。
 */
internal fun stableProviderEntries(pluginId: String, providers: List<MainAPI>): List<ProviderEntry> {
    val classCounts = providers.groupingBy { it.javaClass.name }.eachCount()
    val bases = providers.map { api ->
        val className = api.javaClass.name
        if (classCounts.getValue(className) > 1) {
            "$className\u0000${api.name}\u0000${api.mainUrl}"
        } else {
            className
        }
    }
    val baseCounts = bases.groupingBy { it }.eachCount()
    val occurrences = HashMap<String, Int>()
    return providers.mapIndexed { index, api ->
        val base = bases[index]
        val occurrence = occurrences.getOrDefault(base, 0)
        occurrences[base] = occurrence + 1
        val stableKey = if (baseCounts.getValue(base) > 1) "$base\u0000$occurrence" else base
        ProviderEntry(id = sha256Hex("$pluginId\u0000$stableKey"), api = api)
    }
}

private fun sha256Hex(text: String): String =
    MessageDigest.getInstance("SHA-256")
        .digest(text.toByteArray(Charsets.UTF_8))
        .joinToString("") { "%02x".format(it) }
