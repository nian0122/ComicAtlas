package eu.kanade.tachiyomi.network

/** 宿主与扩展共用的浏览器基线 User-Agent；非浏览器 UA 会被站点直接判定为机器人。 */
object HostUserAgent {
    const val DEFAULT: String =
        "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 " +
            "(KHTML, like Gecko) Chrome/149.0.0.0 Mobile Safari/537.36"
}
