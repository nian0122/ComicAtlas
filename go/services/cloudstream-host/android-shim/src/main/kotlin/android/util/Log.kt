/*
 * 改编自 Stream Goat（GPL-3.0，提交 d90b091c9d9143c9ebc6a96c787881391cf28a3c）的 android-shim Log.kt。
 * 修改说明：输出前经 LogSanitizer 脱敏；忽略 Throwable 参数、不再输出堆栈；getStackTraceString 返回空串。
 */
package android.util

import com.lagradost.api.LogSanitizer

object Log {
    const val VERBOSE = 2
    const val DEBUG = 3
    const val INFO = 4
    const val WARN = 5
    const val ERROR = 6

    @JvmStatic var minLevel = System.getenv("CS_LOG_LEVEL")?.toIntOrNull() ?: INFO

    private fun log(level: Int, tag: String?, msg: String?, tr: Throwable? = null): Int {
        if (level < minLevel) return 0
        val letter = "??VDIWE".getOrElse(level) { '?' }
        val cleanTag = LogSanitizer.sanitize(tag).replace('\n', ' ')
        val text = msg ?: ""
        val cleanMsg = LogSanitizer.sanitize(text)
        // 异常对象一律不落日志；仅含异常头/堆栈的消息整条丢弃。
        if (cleanMsg.isEmpty() && text.isNotBlank()) return 0
        System.err.println("$letter/$cleanTag: $cleanMsg")
        return 0
    }

    @JvmStatic fun v(tag: String?, msg: String?) = log(VERBOSE, tag, msg)
    @JvmStatic fun v(tag: String?, msg: String?, tr: Throwable?) = log(VERBOSE, tag, msg, tr)
    @JvmStatic fun d(tag: String?, msg: String?) = log(DEBUG, tag, msg)
    @JvmStatic fun d(tag: String?, msg: String?, tr: Throwable?) = log(DEBUG, tag, msg, tr)
    @JvmStatic fun i(tag: String?, msg: String?) = log(INFO, tag, msg)
    @JvmStatic fun i(tag: String?, msg: String?, tr: Throwable?) = log(INFO, tag, msg, tr)
    @JvmStatic fun w(tag: String?, msg: String?) = log(WARN, tag, msg)
    @JvmStatic fun w(tag: String?, msg: String?, tr: Throwable?) = log(WARN, tag, msg, tr)
    @JvmStatic fun w(tag: String?, tr: Throwable?) = log(WARN, tag, null, tr)
    @JvmStatic fun e(tag: String?, msg: String?) = log(ERROR, tag, msg)
    @JvmStatic fun e(tag: String?, msg: String?, tr: Throwable?) = log(ERROR, tag, msg, tr)
    @JvmStatic fun isLoggable(tag: String?, level: Int) = level >= minLevel

    /** 宿主禁止输出堆栈；保留签名但不返回 Throwable 文本（其中可能带 URL 或凭据）。 */
    @JvmStatic fun getStackTraceString(tr: Throwable?): String = ""
}
