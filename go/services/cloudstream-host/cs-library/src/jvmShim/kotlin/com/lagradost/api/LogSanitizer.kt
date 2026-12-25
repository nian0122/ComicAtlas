/*
 * ComicAtlas cloudstream-host 新增的日志脱敏器（GPL-3.0，随宿主一起分发）。
 * 放在 cs-library 的 JVM shim 中，供上游 Log 实现、android-shim 与宿主输出边界共用：
 *   - URL：去掉 userinfo、查询串与片段，只保留 scheme://host/path；
 *   - 裸查询串、Cookie/Set-Cookie/Authorization 头、token/cookie/password/secret/session 等字段、Bearer/Basic 凭据一律替换为 [REDACTED]；
 *   - 异常头（完整类名的 Throwable）、栈帧、Caused by/Suppressed、"... n more" 与 Exception in thread 行整行丢弃，禁止打印堆栈。
 */
package com.lagradost.api

object LogSanitizer {
    private val URL = Regex("""(?i)\b(https?|ftp)://([^/\s?#@]+@)?([^\s?#"'<>]+)(\?[^\s#"'<>]*)?(#[^\s"'<>]*)?""")
    private val QUERY = Regex("""\?[A-Za-z0-9_%.,;:/@!$&'()*+=\-\[\]~]+""")
    private val USERINFO = Regex("""(?<![\w.+-])[^\s:@/"'<>]+:[^\s@/"'<>]+@""")
    private val SENSITIVE_HEADER = Regex("""(?i)\b(set-cookie|cookie|authorization|proxy-authorization)\b\s*[:=]\s*[^\r\n]*""")
    private val SENSITIVE_FIELD = Regex(
        """(?i)("?)(access[_-]?token|refresh[_-]?token|id[_-]?token|token|cookie|authorization|auth|password|passwd|pwd|secret|client[_-]?secret|api[_-]?key|session(?:[_-]?id)?|credentials?)\1(\s*[:=]\s*)(?!\[REDACTED\])(?:"[^"]*"|'[^']*'|[^\s,&;'"}\])]+)""",
    )
    private val AUTH_SCHEME = Regex("""(?i)\b(Bearer|Basic)\s+[A-Za-z0-9._~+/=-]+""")
    // 栈帧可能带类加载器前缀（如 `at plugin:foo.jar//pkg.Class.method(File.java:1)`），因此方法/类标记不限字符集。
    private val STACK_FRAME = Regex("""^\s*at\s+\S+\(.*\)\s*$""")
    private val MORE_FRAMES = Regex("""^\s*\.\.\.\s+\d+\s+more\s*$""")
    private val CAUSED_BY = Regex("""^\s*(?:Caused by|Suppressed):.*$""")
    private val EXCEPTION_IN_THREAD = Regex("""^Exception in thread\b.*$""")
    private val THROWABLE_HEADER = Regex("""^(?:[A-Za-z_$][\w$]*\.)+[A-Z][\w$]*(?:Exception|Error|Throwable)\b(?::.*)?$""")

    /** 处理单行：命中堆栈/异常头返回 null（整行丢弃），否则返回脱敏后的文本（幂等）。 */
    fun sanitizeLine(line: String): String? {
        if (STACK_FRAME.matches(line) || MORE_FRAMES.matches(line) || CAUSED_BY.matches(line) ||
            EXCEPTION_IN_THREAD.matches(line) || THROWABLE_HEADER.matches(line)
        ) {
            return null
        }
        var result = URL.replace(line) { m -> "${m.groupValues[1]}://${m.groupValues[3]}" }
        result = QUERY.replace(result, "?[REDACTED]")
        result = USERINFO.replace(result, "[REDACTED]@")
        result = SENSITIVE_HEADER.replace(result) { m -> "${m.groupValues[1]}: [REDACTED]" }
        result = SENSITIVE_FIELD.replace(result) { m ->
            val quote = m.groupValues[1]
            "$quote${m.groupValues[2]}$quote${m.groupValues[3]}[REDACTED]"
        }
        result = AUTH_SCHEME.replace(result) { m -> "${m.groupValues[1]} [REDACTED]" }
        return result
    }

    /** 处理任意多行文本；被丢弃的行不会留下空行，安全文本保持原有换行。 */
    fun sanitize(message: String?): String {
        if (message.isNullOrEmpty()) return message ?: ""
        val out = StringBuilder()
        var start = 0
        while (start <= message.length) {
            val next = message.indexOf('\n', start)
            val end = if (next < 0) message.length else next
            val clean = sanitizeLine(message.substring(start, end).trimEnd('\r'))
            if (clean != null) {
                if (out.isNotEmpty()) out.append('\n')
                out.append(clean)
            }
            if (next < 0) break
            start = next + 1
        }
        return out.toString()
    }
}
