package android.webkit

/** android.webkit.ValueCallback */
fun interface ValueCallback<T> {
    fun onReceiveValue(value: T)
}

/**
 * Android's WebView cookie store, for extensions that read or set cookies through it (often next to
 * CloudflareKiller). There is no WebView on the desktop, so it is backed by the app's own cookie store
 * ([backend], set by the app at start-up): cookies set here are sent with the app's requests and vice versa.
 */
abstract class CookieManager {
    /** What the app plugs in: its HTTP cookie store. */
    interface Backend {
        fun getCookie(url: String): String?
        fun setCookie(url: String, value: String)
        fun removeAll()
    }

    abstract fun getCookie(url: String?): String?
    abstract fun setCookie(url: String?, value: String?)
    abstract fun setCookie(url: String?, value: String?, callback: ValueCallback<Boolean>?)
    abstract fun removeAllCookies(callback: ValueCallback<Boolean>?)
    abstract fun removeSessionCookies(callback: ValueCallback<Boolean>?)
    abstract fun hasCookies(): Boolean
    abstract fun flush()
    abstract fun setAcceptCookie(accept: Boolean)
    abstract fun acceptCookie(): Boolean
    open fun setAcceptThirdPartyCookies(webview: WebView?, accept: Boolean) = Unit
    open fun acceptThirdPartyCookies(webview: WebView?): Boolean = true
    @Deprecated("Android API") open fun removeAllCookie() = removeAllCookies(null)
    @Deprecated("Android API") open fun removeSessionCookie() = removeSessionCookies(null)
    @Deprecated("Android API") open fun removeExpiredCookie() = Unit

    companion object {
        @JvmStatic @Volatile var backend: Backend? = null
        private val instance = object : CookieManager() {
            private val fallback = java.util.concurrent.ConcurrentHashMap<String, MutableMap<String, String>>()
            private var accept = true
            private fun host(url: String) = runCatching { java.net.URI(url).host }.getOrNull() ?: url

            override fun getCookie(url: String?): String? {
                url ?: return null
                backend?.let { return it.getCookie(url)?.takeIf { c -> c.isNotBlank() } }
                return fallback[host(url)]?.entries?.joinToString("; ") { "${it.key}=${it.value}" }?.takeIf { it.isNotBlank() }
            }
            override fun setCookie(url: String?, value: String?) {
                if (url == null || value == null || !accept) return
                backend?.let { it.setCookie(url, value); return }
                val pair = value.substringBefore(';').split("=", limit = 2)
                if (pair.size == 2) fallback.getOrPut(host(url)) { java.util.concurrent.ConcurrentHashMap() }[pair[0].trim()] = pair[1].trim()
            }
            override fun setCookie(url: String?, value: String?, callback: ValueCallback<Boolean>?) {
                setCookie(url, value); callback?.onReceiveValue(true)
            }
            override fun removeAllCookies(callback: ValueCallback<Boolean>?) {
                backend?.removeAll(); fallback.clear(); callback?.onReceiveValue(true)
            }
            override fun removeSessionCookies(callback: ValueCallback<Boolean>?) { callback?.onReceiveValue(true) }
            override fun hasCookies(): Boolean = fallback.isNotEmpty() || backend != null
            override fun flush() = Unit
            override fun setAcceptCookie(accept: Boolean) { this.accept = accept }
            override fun acceptCookie(): Boolean = accept
        }

        @JvmStatic fun getInstance(): CookieManager = instance
    }
}

/**
 * android.webkit.WebView for extensions that run JavaScript in a hidden page (StreamPlay's decryptors: a page from
 * loadDataWithBaseURL, a JavaScript bridge, evaluateJavascript). The app plugs in a real engine ([backend]: JavaFX's
 * WebEngine on the desktop); without one, pages don't load and scripts answer null.
 */
open class WebView(@Suppress("UNUSED_PARAMETER") context: android.content.Context?) {
    /** A page in the app's web engine. */
    interface Page {
        fun loadUrl(url: String, headers: Map<String, String>)
        fun loadData(html: String, baseUrl: String?)
        /** Runs [script]; [done] gets the result as JSON text ("null" when there's none), as on Android. */
        fun evaluate(script: String, done: (String) -> Unit)
        fun addJavascriptInterface(obj: Any, name: String)
        fun userAgent(ua: String?)
        fun destroy()
    }

    /** What the app plugs in: a new page per WebView. */
    fun interface Backend { fun newPage(view: WebView): Page }

    private val page: Page? = runCatching { backend?.newPage(this) }.getOrNull()
    private val settings = WebSettings { page?.userAgent(it) }
    @Volatile private var client: WebViewClient? = null
    @Volatile private var url: String? = null

    open fun getSettings(): WebSettings = settings
    open fun setWebViewClient(c: WebViewClient?) { client = c }
    open fun getWebViewClient(): WebViewClient? = client
    open fun setWebChromeClient(@Suppress("UNUSED_PARAMETER") c: Any?) = Unit
    open fun getUrl(): String? = url
    open fun loadUrl(u: String) = loadUrl(u, emptyMap())
    open fun loadUrl(u: String, headers: Map<String, String>) { url = u; page?.loadUrl(u, headers) }
    open fun loadDataWithBaseURL(baseUrl: String?, data: String, mimeType: String?, encoding: String?, historyUrl: String?) {
        url = baseUrl; page?.loadData(data, baseUrl)
    }
    open fun loadData(data: String, mimeType: String?, encoding: String?) = loadDataWithBaseURL(null, data, mimeType, encoding, null)
    open fun evaluateJavascript(script: String, callback: ValueCallback<String>?) {
        val p = page
        if (p == null) callback?.onReceiveValue("null") else p.evaluate(script) { callback?.onReceiveValue(it) }
    }
    open fun addJavascriptInterface(obj: Any, name: String) { page?.addJavascriptInterface(obj, name) }
    open fun removeJavascriptInterface(@Suppress("UNUSED_PARAMETER") name: String) = Unit
    open fun stopLoading() = Unit
    open fun clearCache(@Suppress("UNUSED_PARAMETER") includeDiskFiles: Boolean) = Unit
    open fun clearHistory() = Unit
    open fun onPause() = Unit
    open fun onResume() = Unit
    open fun destroy() { page?.destroy() }

    /** Called by the backend when a page finished loading. */
    fun pageFinished(u: String?) { client?.onPageFinished(this, u) }

    companion object {
        @JvmStatic @Volatile var backend: Backend? = null
        @JvmStatic fun setWebContentsDebuggingEnabled(@Suppress("UNUSED_PARAMETER") on: Boolean) = Unit
    }
}

/** android.webkit.WebSettings: only the user agent matters on the desktop; the rest is accepted and ignored. */
open class WebSettings(private val onUserAgent: (String?) -> Unit = {}) {
    private var ua: String? = null
    open fun setJavaScriptEnabled(on: Boolean) = Unit
    open fun getJavaScriptEnabled(): Boolean = true
    open fun setDomStorageEnabled(on: Boolean) = Unit
    open fun setDatabaseEnabled(on: Boolean) = Unit
    open fun setAllowFileAccess(on: Boolean) = Unit
    open fun setAllowContentAccess(on: Boolean) = Unit
    open fun setBlockNetworkImage(on: Boolean) = Unit
    open fun setBlockNetworkLoads(on: Boolean) = Unit
    open fun setLoadsImagesAutomatically(on: Boolean) = Unit
    open fun setMediaPlaybackRequiresUserGesture(on: Boolean) = Unit
    open fun setJavaScriptCanOpenWindowsAutomatically(on: Boolean) = Unit
    open fun setSupportMultipleWindows(on: Boolean) = Unit
    open fun setCacheMode(mode: Int) = Unit
    open fun setMixedContentMode(mode: Int) = Unit
    open fun setUseWideViewPort(on: Boolean) = Unit
    open fun setLoadWithOverviewMode(on: Boolean) = Unit
    open fun setUserAgentString(ua: String?) { this.ua = ua; onUserAgent(ua) }
    open fun getUserAgentString(): String? = ua

    companion object {
        const val LOAD_DEFAULT = -1
        const val LOAD_NO_CACHE = 2
        const val MIXED_CONTENT_ALWAYS_ALLOW = 0
        @JvmStatic fun getDefaultUserAgent(@Suppress("UNUSED_PARAMETER") context: android.content.Context?): String =
            "Mozilla/5.0 (Linux; Android 13) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Mobile Safari/537.36"
    }
}

/** android.webkit.WebViewClient: extensions override onPageFinished to know when the page is ready. */
open class WebViewClient {
    open fun onPageFinished(view: WebView?, url: String?) = Unit
    open fun onPageStarted(view: WebView?, url: String?, favicon: Any?) = Unit
    open fun shouldOverrideUrlLoading(view: WebView?, url: String?): Boolean = false
}

/** android.webkit.JavascriptInterface: marks the methods a page may call (all public methods are callable here). */
@Retention(AnnotationRetention.RUNTIME)
@Target(AnnotationTarget.FUNCTION)
annotation class JavascriptInterface

/** android.webkit.WebStorage: there is no WebView storage on the desktop, so clearing it does nothing. */
open class WebStorage {
    open fun deleteAllData() = Unit
    open fun deleteOrigin(origin: String?) = Unit

    companion object {
        private val instance = WebStorage()
        @JvmStatic fun getInstance(): WebStorage = instance
    }
}
