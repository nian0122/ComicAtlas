package comicatlas.cloudstream

import com.lagradost.api.LogSanitizer
import java.io.ByteArrayOutputStream
import java.io.FileDescriptor
import java.io.FileOutputStream
import java.io.OutputStream
import java.io.PrintStream

/**
 * 进程级 stdout/stderr 脱敏边界。上游 cs-library、android-shim、NiceHttp 与插件里的 println/printStackTrace
 * 最终都写入 System.out/System.err；这里按原始字节行缓冲，遇到 '\n' 才整体解码并交给 LogSanitizer，
 * 保证 URL 查询串/凭据字段即使分多次 write 也能整行脱敏，异常头与堆栈行整行丢弃。
 * 每行最多缓存 64 KiB，超长行分段脱敏输出，避免无换行日志耗尽内存；未换行的残余内容在退出时不会原样输出。
 */
class SanitizingOutputStream(private val sink: OutputStream) : OutputStream() {
    private val pending = ByteArrayOutputStream()
    private val lock = Any()

    override fun write(b: Int) {
        synchronized(lock) {
            if (b == '\n'.code) {
                emitLine()
            } else {
                pending.write(b)
                if (pending.size() > MAX_LINE_BYTES) emitChunk()
            }
        }
    }

    override fun write(b: ByteArray, off: Int, len: Int) {
        synchronized(lock) {
            var start = off
            val end = off + len
            for (i in off until end) {
                if (b[i] == '\n'.code.toByte()) {
                    if (i > start) pending.write(b, start, i - start)
                    emitLine()
                    start = i + 1
                }
            }
            if (start < end) pending.write(b, start, end - start)
            if (pending.size() > MAX_LINE_BYTES) emitChunk()
        }
    }

    private fun emitLine() {
        val raw = String(pending.toByteArray(), Charsets.UTF_8).trimEnd('\r')
        pending.reset()
        val clean = LogSanitizer.sanitizeLine(raw) ?: return
        sink.write((clean + "\n").toByteArray(Charsets.UTF_8))
        sink.flush()
    }

    private fun emitChunk() {
        val raw = String(pending.toByteArray(), Charsets.UTF_8).replace('\r', ' ').replace('\n', ' ')
        pending.reset()
        val clean = LogSanitizer.sanitizeLine(raw) ?: return
        sink.write((clean + "\n").toByteArray(Charsets.UTF_8))
        sink.flush()
    }

    override fun flush() {
        synchronized(lock) { sink.flush() }
    }

    override fun close() {
        synchronized(lock) {
            if (pending.size() > 0) emitLine()
            sink.flush()
        }
    }

    private companion object {
        const val MAX_LINE_BYTES = 64 * 1024
    }
}

/** 包装后的 System.out/err：以 UTF-8 编码写入行缓冲脱敏输出流。 */
class SanitizingPrintStream(sink: OutputStream, autoFlush: Boolean = true) :
    PrintStream(SanitizingOutputStream(sink), autoFlush, Charsets.UTF_8.name())

/** 在 main 最开头调用一次，把整个 JVM 进程的标准输出/错误替换为脱敏边界。 */
object OutputSanitizer {
    @Volatile
    private var installed = false

    @Synchronized
    fun install() {
        if (installed) return
        System.setOut(SanitizingPrintStream(FileOutputStream(FileDescriptor.out)))
        System.setErr(SanitizingPrintStream(FileOutputStream(FileDescriptor.err)))
        installed = true
    }
}
