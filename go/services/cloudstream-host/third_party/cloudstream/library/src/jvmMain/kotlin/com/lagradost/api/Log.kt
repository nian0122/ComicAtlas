/*
 * 上游固定源码修改说明（ComicAtlas cloudstream-host，GPL-3.0，来源见 third_party/UPSTREAM.md）：
 * 原实现直接 println 原始消息，不经过宿主脱敏边界。现改为：
 *   1. 所有 tag/message 先经 cs-library jvmShim 的 LogSanitizer 脱敏并丢弃异常/堆栈行；
 *   2. 默认输出级别为 INFO，DEBUG/VERBOSE 需显式设置 CS_LOG_LEVEL（3/2）；
 *   3. 其余 actual 签名与上游保持一致。
 */
package com.lagradost.api

actual object Log {
    private const val VERBOSE = 2
    private const val DEBUG = 3
    private const val INFO = 4
    private const val WARN = 5
    private const val ERROR = 6

    private val minLevel: Int = System.getenv("CS_LOG_LEVEL")?.toIntOrNull() ?: INFO

    private fun emit(level: Int, label: String, tag: String, message: String) {
        if (level < minLevel) return
        val cleanTag = LogSanitizer.sanitize(tag).replace('\n', ' ')
        val cleanMessage = LogSanitizer.sanitize(message)
        // 整条消息都是异常头/堆栈时直接不输出，避免只留下空的日志前缀。
        if (cleanMessage.isEmpty() && message.isNotBlank()) return
        println("$label $cleanTag: $cleanMessage")
    }

    actual fun d(tag: String, message: String) = emit(DEBUG, "DEBUG", tag, message)

    actual fun i(tag: String, message: String) = emit(INFO, "INFO", tag, message)

    actual fun w(tag: String, message: String) = emit(WARN, "WARNING", tag, message)

    actual fun e(tag: String, message: String) = emit(ERROR, "ERROR", tag, message)
}
