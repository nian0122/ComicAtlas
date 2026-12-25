/*
 * 来源说明：本文件改编自 Stream Goat（GPL-3.0，提交 d90b091c9d9143c9ebc6a96c787881391cf28a3c）的
 * app/src/main/kotlin/com/lagradost/cloudstream3/linux/DexTranslator.kt，
 * 许可与版权声明见 services/cloudstream-host/LICENSE、THIRD_PARTY_NOTICES.md 与 TRADEMARK.md。
 * 修改说明：
 *   1. 改为 DexTranslatorSupport.translate(cs3, cacheDir)，缓存目录由宿主显式传入，不依赖 Stream Goat 的 Platform/RepositoryManager。
 *   2. 缓存文件命名为 <sha256>.jar；先写同目录临时文件，再原子替换到最终位置，任何失败都清理临时文件。
 *   3. 其余 dex2jar 转换参数、classes*.dex 排序与首个同名类优先的规则与参考实现一致。
 */
package comicatlas.cloudstream

import com.googlecode.d2j.Method
import com.googlecode.d2j.dex.Dex2jar
import com.googlecode.d2j.dex.DexExceptionHandler
import com.googlecode.d2j.node.DexMethodNode
import org.objectweb.asm.MethodVisitor
import java.io.File
import java.io.IOException
import java.nio.ByteBuffer
import java.nio.file.AtomicMoveNotSupportedException
import java.nio.file.Files
import java.nio.file.StandardCopyOption
import java.security.MessageDigest
import java.util.concurrent.ConcurrentHashMap
import java.util.zip.ZipEntry
import java.util.zip.ZipFile
import java.util.zip.ZipOutputStream

/**
 * .cs3 是包含 manifest.json 与 classes*.dex 的 ZIP。JVM 不能直接执行 Dalvik 字节码，
 * 这里把每个 classes*.dex 一次性翻译成 JVM .class 并缓存为 JAR，缓存键是 .cs3 的 SHA-256。
 */
object DexTranslatorSupport {
    /** 同一文件的翻译串行化：启动与后续调用可能同时请求同一个包。 */
    private val locks = ConcurrentHashMap<String, Any>()

    fun translate(cs3: File, cacheDir: File): File {
        require(cs3.isFile) { "插件包不存在或不是普通文件" }
        val hash = sha256Hex(cs3)
        val out = File(cacheDir, "$hash.jar")
        if (out.isFile && out.length() > 0L) return out
        synchronized(locks.computeIfAbsent(hash) { Any() }) {
            // 等锁期间可能已由另一调用方生成。
            if (out.isFile && out.length() > 0L) return out
            return translate(cs3, hash, out, cacheDir)
        }
    }

    private fun translate(cs3: File, hash: String, out: File, cacheDir: File): File {
        if (!cacheDir.isDirectory && !cacheDir.mkdirs()) error("翻译缓存目录不可用")
        val tmp = File.createTempFile("$hash-", ".jar.tmp", cacheDir)
        try {
            ZipOutputStream(tmp.outputStream().buffered()).use { jar ->
                val written = HashSet<String>()
                ZipFile(cs3).use { zip ->
                    // classes.dex、classes2.dex……按 Android 的加载顺序排列。
                    val dexEntries = zip.entries().asSequence()
                        .filter { it.name.matches(Regex("classes\\d*\\.dex")) }
                        .sortedBy { it.name.removePrefix("classes").removeSuffix(".dex").toIntOrNull() ?: 1 }
                        .toList()
                    require(dexEntries.isNotEmpty()) { "${cs3.name} 不包含 classes.dex" }
                    for (entry in dexEntries) {
                        val bytes = zip.getInputStream(entry).use { it.readBytes() }
                        // 在内存中接收 dex2jar 输出，不落盘成独立 .class 文件：
                        // Windows/macOS 的大小写不敏感文件系统无法同时保存 a.class 与 A.class，
                        // 也无法创建 aux.class、con.class 这类保留名。
                        val classes = java.io.ByteArrayOutputStream()
                        val handler = FailureRecordingHandler(cs3.name)
                        Dex2jar.from(bytes)
                            .reUseReg(false)
                            .topoLogicalSort()
                            .skipDebug(false)
                            .optimizeSynchronized()
                            // Kotlin 内联类会生成 JVM 合法但 dex2jar 默认会改写的名字（如 constructor-impl）。
                            .dontSanitizeNames(true)
                            .withExceptionHandler(handler)
                            .doTranslate(classes)
                        // dex2jar 遇到文件级异常只回调 handleFileException 就继续返回（可能只剩部分类甚至为空）。
                        // 必须在此升级为失败，后面的 JAR 写入与原子移动才不会把半成品缓存成成功结果。
                        handler.failure?.let { cause ->
                            throw IllegalStateException(
                                "${cs3.name} 的 DEX 文件级翻译失败（${cause::class.simpleName ?: "未知异常"}）",
                                cause,
                            )
                        }
                        // dex2jar 写入的记录格式：[名称长度][名称][类字节长度][类字节]。
                        val data = ByteBuffer.wrap(classes.toByteArray())
                        while (data.remaining() >= 8) {
                            val name = ByteArray(data.int).also { data.get(it) }.toString(Charsets.UTF_8)
                            val code = ByteArray(data.int).also { data.get(it) }
                            // 与 Android 一致：多个 dex 声明同名类时，先出现的生效。
                            if (!written.add(name)) continue
                            jar.putNextEntry(ZipEntry("$name.class"))
                            jar.write(code)
                            jar.closeEntry()
                        }
                    }
                }
            }
            try {
                Files.move(
                    tmp.toPath(),
                    out.toPath(),
                    StandardCopyOption.ATOMIC_MOVE,
                    StandardCopyOption.REPLACE_EXISTING,
                )
            } catch (_: AtomicMoveNotSupportedException) {
                Files.move(tmp.toPath(), out.toPath(), StandardCopyOption.REPLACE_EXISTING)
            } catch (e: IOException) {
                // 其他进程已经生成了同一 SHA-256 的完整缓存时，直接复用。
                if (!out.isFile || out.length() == 0L) throw e
            }
        } finally {
            // 成功时 tmp 已被移走；失败时删除临时文件，绝不留下半成品缓存。
            Files.deleteIfExists(tmp.toPath())
        }
        return out
    }

    private fun sha256Hex(file: File): String {
        val digest = MessageDigest.getInstance("SHA-256")
        file.inputStream().buffered().use { input ->
            val buffer = ByteArray(1 shl 16)
            while (true) {
                val read = input.read(buffer)
                if (read < 0) break
                digest.update(buffer, 0, read)
            }
        }
        return digest.digest().joinToString("") { "%02x".format(it) }
    }

    /**
     * 方法级失败沿用 Stream Goat 行为：dex2jar 默认会因单个无法翻译的方法中止整个插件，
     * 这里只记录类别并继续。文件级失败（handleFileException）必须记录，由调用方在 doTranslate 返回后抛出。
     */
    private class FailureRecordingHandler(private val name: String) : DexExceptionHandler {
        var failure: Exception? = null
            private set

        override fun handleFileException(e: Exception) {
            if (failure == null) failure = e
        }

        override fun handleMethodTranslateException(
            method: Method,
            methodNode: DexMethodNode,
            mv: MethodVisitor,
            e: Exception,
        ) {
            System.err.println("dex2jar: $name: 部分方法翻译失败（${e::class.simpleName ?: "未知异常"}）")
        }
    }
}
