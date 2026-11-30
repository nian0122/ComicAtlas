package comicatlas.host.loader

import com.googlecode.d2j.dex.Dex2jar
import com.googlecode.d2j.reader.DexFileReader
import com.googlecode.d2j.reader.MultiDexFileReader
import java.io.File
import java.nio.file.Files
import java.nio.file.StandardCopyOption
import java.security.MessageDigest
import java.util.jar.JarEntry
import java.util.jar.JarOutputStream
import java.util.zip.ZipFile

/**
 * 把 APK 内的全部 classes*.dex 转换成可加载的 JAR。
 *
 * 结果以 APK 的 SHA-256 命名缓存，避免同一扩展被重复转换。
 */
object DexConverter {

    private val dexEntry = Regex("""classes\d*\.dex""")

    // 转换与字节码修补逻辑变化时递增，避免继续使用旧缓存。
    private const val CACHE_FORMAT = "v18"

    fun convert(apk: File, outputDirectory: File): File {
        require(apk.isFile && apk.length() > 0) { "APK 不存在或为空" }
        outputDirectory.mkdirs()
        val target = File(outputDirectory, "$CACHE_FORMAT-${sha256(apk)}-${apk.nameWithoutExtension}.jar")
        if (target.isFile && target.length() > 0) return target

        val work = Files.createTempDirectory("mihon-dex").toFile()
        // 同目录临时文件保证后续 move 可以在同一文件系统内原子完成。
        val converted = File(outputDirectory, ".convert-${System.nanoTime()}.jar")
        try {
            val dexFiles = mutableListOf<File>()
            ZipFile(apk).use { zip ->
                for (entry in zip.entries()) {
                    if (entry.isDirectory || !dexEntry.matches(entry.name)) continue
                    val output = File(work, entry.name).apply { parentFile.mkdirs() }
                    zip.getInputStream(entry).use { input ->
                        output.outputStream().use(input::copyTo)
                    }
                    dexFiles += output
                }
            }
            require(dexFiles.isNotEmpty()) { "APK 不包含 dex" }

            val allocations = DexConstructorCalls.read(dexFiles)
            val readers = dexFiles.map { DexFileReader(it.toPath()) }
            Dex2jar.from(MultiDexFileReader(readers)).to(converted.toPath())
            require(converted.isFile && converted.length() > 0) { "APK 转换结果为空" }
            // dex2jar 只输出字节码；扩展通过类加载器读取的 assets 资源必须随转换结果一并提供。
            copyAssets(apk, converted)
            JarSanitizer.sanitize(converted, allocations)
            // 先写临时文件再原子替换，避免中断后把未修补的产物当成有效缓存。
            Files.move(
                converted.toPath(),
                target.toPath(),
                StandardCopyOption.ATOMIC_MOVE,
                StandardCopyOption.REPLACE_EXISTING,
            )
            return target
        } finally {
            converted.delete()
            work.deleteRecursively()
        }
    }

    internal fun sha256(file: File): String {
        val digest = MessageDigest.getInstance("SHA-256")
        file.inputStream().use { input ->
            val buffer = ByteArray(DEFAULT_BUFFER_SIZE)
            while (true) {
                val read = input.read(buffer)
                if (read < 0) break
                digest.update(buffer, 0, read)
            }
        }
        return digest.digest().joinToString("") { "%02x".format(it) }
    }
}

/**
 * 把 APK 的 `assets/` 条目复制进转换后的 JAR。
 *
 * 生成式扩展（如 `keiyoushi.source.Generated`）在构造时通过类加载器读取
 * `assets/i18n/messages_<lang>.properties`；dex2jar 只输出字节码，缺少这些
 * 资源会让扩展初始化直接失败。已存在的同名条目保留字节码版本。
 */
internal fun copyAssets(apk: File, jar: File) {
    val assets = LinkedHashMap<String, ByteArray>()
    ZipFile(apk).use { zip ->
        for (entry in zip.entries()) {
            if (entry.isDirectory || !entry.name.startsWith("assets/")) continue
            assets[entry.name] = zip.getInputStream(entry).use { it.readBytes() }
        }
    }
    if (assets.isEmpty()) return
    val temporary = File(jar.parentFile, "${jar.name}.assets")
    JarOutputStream(temporary.outputStream()).use { output ->
        ZipFile(jar).use { zip ->
            for (entry in zip.entries()) {
                if (entry.isDirectory || assets.containsKey(entry.name)) continue
                output.putNextEntry(JarEntry(entry.name))
                zip.getInputStream(entry).use { it.copyTo(output) }
                output.closeEntry()
            }
        }
        for ((name, bytes) in assets) {
            output.putNextEntry(JarEntry(name))
            output.write(bytes)
            output.closeEntry()
        }
    }
    if (!jar.delete() || !temporary.renameTo(jar)) {
        temporary.delete()
        error("无法写入扩展资源: ${jar.name}")
    }
}
