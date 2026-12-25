package comicatlas.cloudstream

import com.google.gson.Gson
import java.io.File
import java.nio.charset.StandardCharsets
import java.nio.file.AtomicMoveNotSupportedException
import java.nio.file.Files
import java.nio.file.StandardCopyOption
import java.util.concurrent.CountDownLatch
import kotlin.system.exitProcess

/** bearer token 只从该环境变量读取，绝不写入日志、ready 文件或 HTTP 响应。 */
const val TOKEN_ENV = "COMICATLAS_CLOUDSTREAM_TOKEN"

data class HostArgs(
    val dataDir: File,
    val packageFile: File,
    val readyFile: File,
    val pluginId: String,
)

/** ready 文件的 JSON 契约：Go 读取 port/pid/providerCount。 */
data class ReadyInfo(val port: Int, val pid: Long, val providerCount: Int)

private val KNOWN_FLAGS = setOf("--data-dir", "--package", "--ready-file", "--plugin-id")

/**
 * 解析命令行：`--data-dir <abs> --package <abs> --ready-file <abs> --plugin-id <id>`，
 * 同时接受 `--flag=value` 形式。缺参、重复、未知参数、空值或相对路径都抛出带中文说明的 IllegalArgumentException。
 */
fun parseArgs(args: Array<String>): HostArgs {
    val values = LinkedHashMap<String, String>()
    var index = 0
    while (index < args.size) {
        val raw = args[index]
        val flag: String
        val inline: String?
        if (raw.startsWith("--") && raw.contains('=')) {
            flag = raw.substringBefore('=')
            inline = raw.substringAfter('=')
        } else {
            flag = raw
            inline = null
        }
        if (flag !in KNOWN_FLAGS) throw IllegalArgumentException("不支持的参数：$flag")
        val value = inline ?: run {
            if (index + 1 >= args.size) throw IllegalArgumentException("参数缺少取值：$flag")
            index += 1
            args[index]
        }
        if (value.isBlank()) throw IllegalArgumentException("参数不能为空：$flag")
        if (values.put(flag, value) != null) throw IllegalArgumentException("参数重复：$flag")
        index += 1
    }
    fun required(flag: String): String = values[flag] ?: throw IllegalArgumentException("缺少必需参数：$flag")
    fun absolute(flag: String, value: String): File {
        val file = File(value)
        if (!file.isAbsolute) throw IllegalArgumentException("参数必须为绝对路径：$flag")
        return file.toPath().normalize().toFile()
    }
    val dataDir = absolute("--data-dir", required("--data-dir"))
    if (!dataDir.isDirectory) throw IllegalArgumentException("数据目录不存在：--data-dir")
    val packageFile = absolute("--package", required("--package"))
    val readyFile = absolute("--ready-file", required("--ready-file"))
    val pluginId = required("--plugin-id")
    return HostArgs(dataDir, packageFile, readyFile, pluginId)
}

private fun writeReadyFile(readyFile: File, info: ReadyInfo) {
    val parent = readyFile.parentFile ?: throw IllegalStateException("ready 文件缺少父目录")
    if (!parent.isDirectory && !parent.mkdirs()) throw IllegalStateException("ready 文件目录不可用")
    val body = Gson().toJson(info).toByteArray(StandardCharsets.UTF_8)
    // 同目录临时文件写完再原子移动：Go 永远不会读到半个 JSON。
    val tmp = Files.createTempFile(parent.toPath(), ".ready-", ".tmp")
    try {
        Files.write(tmp, body)
        try {
            Files.move(
                tmp,
                readyFile.toPath(),
                StandardCopyOption.ATOMIC_MOVE,
                StandardCopyOption.REPLACE_EXISTING,
            )
        } catch (_: AtomicMoveNotSupportedException) {
            Files.move(tmp, readyFile.toPath(), StandardCopyOption.REPLACE_EXISTING)
        }
    } finally {
        Files.deleteIfExists(tmp)
    }
}

/**
 * 宿主生命周期：先校验 token、清理旧 ready 文件并加载插件；只有插件加载成功才启动回环 HTTP 服务，
 * 最后原子写入 ready 文件。任何一步失败都会回收已建立的 HTTP 服务与插件类加载器，不留下 ready 文件。
 */
class CloudstreamHostApp(private val args: HostArgs, private val token: String) : AutoCloseable {
    private var runtime: PluginRuntime? = null
    private var server: ProtocolServer? = null

    @Synchronized
    fun start() {
        if (runtime != null || server != null) throw IllegalStateException("宿主应用已启动")
        deleteReadyFile()
        require(token.isNotBlank() && token == token.trim()) {
            "环境变量 $TOKEN_ENV 不能为空或包含首尾空白"
        }
        val rt = PluginRuntime(args.dataDir, args.pluginId)
        try {
            rt.load(args.packageFile)
            val srv = ProtocolServer(token, { rt.health() }, rt.bridge())
            val port = srv.start()
            runtime = rt
            server = srv
            writeReadyFile(
                args.readyFile,
                ReadyInfo(port = port, pid = ProcessHandle.current().pid(), providerCount = rt.providers().size),
            )
        } catch (t: Throwable) {
            runCatching { server?.close() }
            server = null
            runCatching { rt.close() }
            runtime = null
            deleteReadyFile()
            throw t
        }
    }

    @Synchronized
    override fun close() {
        runCatching { server?.close() }
        server = null
        runCatching { runtime?.close() }
        runtime = null
        deleteReadyFile()
    }

    private fun deleteReadyFile() {
        runCatching { Files.deleteIfExists(args.readyFile.toPath()) }
    }
}

fun main(args: Array<String>) {
    // 最先把整个 JVM 的 stdout/stderr 换成脱敏边界（UTF-8 行缓冲）：
    // 上游 cs-library、android-shim、NiceHttp 与插件里的 println/printStackTrace 都只能经过这里输出。
    OutputSanitizer.install()
    val parsed = try {
        parseArgs(args)
    } catch (t: IllegalArgumentException) {
        System.err.println("cloudstream-host 启动失败：${t.message}")
        exitProcess(2)
    }
    val token = System.getenv(TOKEN_ENV).orEmpty()
    if (token.isBlank() || token != token.trim()) {
        System.err.println("cloudstream-host 启动失败：缺少或无效的 $TOKEN_ENV")
        exitProcess(2)
    }
    val app = CloudstreamHostApp(parsed, token)
    try {
        app.start()
    } catch (t: Throwable) {
        runCatching { app.close() }
        // 只输出错误类别/说明，不输出令牌、请求头、Cookie 或扩展堆栈。
        System.err.println("cloudstream-host 启动失败：${t.message ?: t::class.simpleName}")
        exitProcess(1)
    }
    Runtime.getRuntime().addShutdownHook(Thread({ runCatching { app.close() } }, "cloudstream-shutdown"))
    try {
        CountDownLatch(1).await()
    } catch (_: InterruptedException) {
        Thread.currentThread().interrupt()
        runCatching { app.close() }
    }
}
