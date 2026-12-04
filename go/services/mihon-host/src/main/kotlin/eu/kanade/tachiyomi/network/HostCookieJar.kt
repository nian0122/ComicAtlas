package eu.kanade.tachiyomi.network

import okhttp3.Cookie
import okhttp3.CookieJar
import okhttp3.HttpUrl
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import java.io.File
import java.net.CookieHandler
import java.net.CookieManager
import java.net.CookiePolicy
import java.net.HttpCookie
import java.net.URI
import java.util.concurrent.ConcurrentHashMap

/**
 * 宿主共用的 Cookie 存储。
 *
 * OkHttp 客户端与 android.webkit.CookieManager 共用同一个 java.net.CookieStore：
 * [jar] 读写 [manager] 的存储，默认 CookieHandler 也指向 [manager]，WebView 桩因此
 * 复用同一实例。与 Suwayomi 的 NetworkHelper 一致；[attach] 挂接后由 [CookiePersistence]
 * 落盘，重启宿主仍可复用。求解后的 host → UA 与 Cookie 一起持久化，只恢复 Cookie 时
 * cf_clearance 会因 UA 不一致而失效。
 */
object HostCookies {

    val manager: CookieManager = (CookieHandler.getDefault() as? CookieManager)
        ?: CookieManager(null, CookiePolicy.ACCEPT_ALL).also { CookieHandler.setDefault(it) }

    val jar = HostCookieJar(manager)

    private var userAgentPersistence: ChallengeUaPersistence? = null

    /** host → 求解器返回的 UA；拦截器据此覆盖请求头。 */
    internal val userAgents = ConcurrentHashMap<String, String>()

    fun attach(file: File) {
        val persistence = CookiePersistence(file)
        // 先恢复再挂句柄：读取异常时不会让后续写入覆盖磁盘上的原文件。
        persistence.load(manager.cookieStore)
        jar.persistence = persistence
        // 求解 UA 与 Cookie 同目录保存，重启后一起恢复。
        val userAgentFile = ChallengeUaPersistence(File(file.parentFile, "challenge-ua.tsv"))
        userAgents.clear()
        userAgents.putAll(userAgentFile.load())
        userAgentPersistence = userAgentFile
    }

    /** 写入求解器返回的 Cookie；返回其中 cf_clearance 的数量。 */
    fun store(cookies: List<HttpCookie>): Int {
        var clearance = 0
        for (cookie in cookies) {
            val domain = cookie.domain?.takeIf { it.isNotBlank() } ?: continue
            if (cookie.name == "cf_clearance") clearance++
            manager.cookieStore.add(
                URI(if (cookie.secure) "https" else "http", null, domain.removePrefix("."), -1, cookie.path ?: "/", null, null),
                cookie,
            )
        }
        if (cookies.isNotEmpty()) jar.persistence?.save(manager.cookieStore)
        return clearance
    }

    /**
     * 导入浏览器登录 Cookie 头（`name=value; name=value`，不含 `Cookie:` 前缀）。
     * 站点登录无法由纯 HTTP 完成时，由用户在浏览器登录后粘贴；按来源主机写成 hostOnly、
     * 路径 `/`，写入后立即落盘。返回写入的 Cookie 数量；整表校验通过才写入。
     */
    fun importHeader(baseUrl: String, header: String): Int {
        val url = baseUrl.toHttpUrlOrNull() ?: throw IllegalArgumentException("来源地址无效")
        val pairs = parseCookieHeader(header)
        val uri = URI(url.scheme, null, url.host, -1, "/", null, null)
        for ((name, value) in pairs) {
            val cookie = HttpCookie(name, value).apply {
                domain = url.host
                path = "/"
                secure = url.isHttps
                isHttpOnly = false
                maxAge = -1
            }
            manager.cookieStore.add(uri, cookie)
        }
        jar.persistence?.save(manager.cookieStore)
        return pairs.size
    }

    /** 清除来源主机现有的 Cookie；返回删除数量，并同步落盘。 */
    fun clearHost(baseUrl: String): Int {
        val url = baseUrl.toHttpUrlOrNull() ?: throw IllegalArgumentException("来源地址无效")
        val uri = URI(url.scheme, null, url.host, -1, "/", null, null)
        val store = manager.cookieStore
        val cookies = store.get(uri)
        cookies.forEach { store.remove(uri, it) }
        if (cookies.isNotEmpty()) jar.persistence?.save(store)
        return cookies.size
    }

    private fun parseCookieHeader(header: String): Map<String, String> {
        val text = header.trim()
        require(text.isNotEmpty()) { "登录 Cookie 不能为空" }
        require(text.length <= MAX_LOGIN_COOKIE_BYTES) { "登录 Cookie 过长" }
        val pairs = LinkedHashMap<String, String>()
        for (segment in text.split(';')) {
            val item = segment.trim()
            if (item.isEmpty()) continue
            val index = item.indexOf('=')
            require(index > 0) { "登录 Cookie 格式无效" }
            val name = item.substring(0, index).trim()
            val value = item.substring(index + 1).trim()
            require(isCookieName(name) && isCookieValue(value)) { "登录 Cookie 格式无效" }
            pairs[name] = value
        }
        require(pairs.isNotEmpty()) { "登录 Cookie 格式无效" }
        require(pairs.size <= MAX_LOGIN_COOKIES) { "登录 Cookie 数量过多" }
        return pairs
    }

    private fun isCookieName(value: String): Boolean =
        value.isNotEmpty() && value.all {
            (it in 'a'..'z') || (it in 'A'..'Z') || (it in '0'..'9') || it in COOKIE_NAME_EXTRA
        }

    private fun isCookieValue(value: String): Boolean = value.all { it in ' '..'~' }

    private const val MAX_LOGIN_COOKIE_BYTES = 8192
    private const val MAX_LOGIN_COOKIES = 100
    private const val COOKIE_NAME_EXTRA = "!#$%&'*+-.^_`|~"

    /** 记录并持久化求解后的 host UA：与 Cookie 一起恢复，clearance 重启后才继续有效。 */
    fun saveUserAgent(host: String, userAgent: String) {
        if (host.isBlank() || userAgent.isBlank()) return
        userAgents[host] = userAgent
        userAgentPersistence?.save(userAgents)
    }

    fun userAgent(host: String): String? = userAgents[host]

    fun clear() {
        manager.cookieStore.removeAll()
        // 同步落盘空存储，避免宿主重启后从旧文件恢复已清除的 Cookie 与 UA。
        jar.persistence?.save(manager.cookieStore)
        userAgents.clear()
        userAgentPersistence?.save(userAgents)
    }
}

/** 把 OkHttp 的 Cookie 读写桥接到共享的 java.net.CookieStore。 */
class HostCookieJar(private val manager: CookieManager) : CookieJar {

    @Volatile
    internal var persistence: CookiePersistence? = null

    @Synchronized
    override fun loadForRequest(url: HttpUrl): List<Cookie> =
        manager.cookieStore.get(uriOf(url)).mapNotNull { it.toOkHttpCookie(url) }

    @Synchronized
    override fun saveFromResponse(url: HttpUrl, cookies: List<Cookie>) {
        val uri = uriOf(url)
        for (cookie in cookies) {
            manager.cookieStore.add(uri, cookie.toHttpCookie())
        }
        // 大多数响应没有 Set-Cookie，热路径上不产生无意义的整表落盘。
        if (cookies.isNotEmpty()) persistence?.save(manager.cookieStore)
    }

    private fun uriOf(url: HttpUrl): URI = URI(url.toString())

    private fun HttpCookie.toOkHttpCookie(url: HttpUrl): Cookie? {
        if (name.isNullOrEmpty()) return null
        val builder = Cookie.Builder().name(name).value(value.orEmpty())
        // 存储对 hostOnly 的标记通过 domain 是否带前导点保留；无前导点按请求主机绑定。
        val cookieDomain = domain?.removePrefix(".")
        if (cookieDomain.isNullOrEmpty() || !domain.startsWith(".")) {
            builder.hostOnlyDomain(cookieDomain ?: url.host)
        } else {
            builder.domain(cookieDomain)
        }
        builder.path(path?.takeIf { it.startsWith("/") } ?: "/")
        if (secure) builder.secure()
        if (isHttpOnly) builder.httpOnly()
        builder.expiresAt(
            if (maxAge < 0) Long.MAX_VALUE else System.currentTimeMillis() + maxAge * 1000,
        )
        return builder.build()
    }

    private fun Cookie.toHttpCookie(): HttpCookie = HttpCookie(name, value).apply {
        // 存储不保留 hostOnly 标志：不带前导点的 domain 只精确匹配该主机，读取时据此还原。
        domain = if (hostOnly) this@toHttpCookie.domain else "." + this@toHttpCookie.domain
        path = this@toHttpCookie.path
        secure = this@toHttpCookie.secure
        isHttpOnly = this@toHttpCookie.httpOnly
        maxAge = if (expiresAt == Long.MAX_VALUE) {
            -1
        } else {
            ((expiresAt - System.currentTimeMillis()) / 1000).coerceAtLeast(0)
        }
    }
}
