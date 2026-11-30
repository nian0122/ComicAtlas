package eu.kanade.tachiyomi.network

import okhttp3.Cookie
import okhttp3.CookieJar
import okhttp3.HttpUrl
import java.net.CookieHandler
import java.net.CookieManager
import java.net.CookiePolicy
import java.net.HttpCookie
import java.net.URI

/**
 * 宿主共用的 Cookie 存储。
 *
 * OkHttp 客户端与 android.webkit.CookieManager 共用同一个 java.net.CookieStore：
 * [jar] 读写 [manager] 的存储，默认 CookieHandler 也指向 [manager]，WebView 桩因此
 * 复用同一实例。与 Suwayomi 的 NetworkHelper 一致；有效期止于宿主进程。
 */
object HostCookies {

    val manager: CookieManager = (CookieHandler.getDefault() as? CookieManager)
        ?: CookieManager(null, CookiePolicy.ACCEPT_ALL).also { CookieHandler.setDefault(it) }

    val jar: CookieJar = HostCookieJar(manager)
}

/** 把 OkHttp 的 Cookie 读写桥接到共享的 java.net.CookieStore。 */
class HostCookieJar(private val manager: CookieManager) : CookieJar {

    @Synchronized
    override fun loadForRequest(url: HttpUrl): List<Cookie> =
        manager.cookieStore.get(uriOf(url)).mapNotNull { it.toOkHttpCookie(url) }

    @Synchronized
    override fun saveFromResponse(url: HttpUrl, cookies: List<Cookie>) {
        val uri = uriOf(url)
        for (cookie in cookies) {
            manager.cookieStore.add(uri, cookie.toHttpCookie())
        }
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
        // hostOnly 的 Cookie 不写 domain，java.net 存储按请求 URI 的主机绑定。
        if (!hostOnly) domain = "." + this@toHttpCookie.domain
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
