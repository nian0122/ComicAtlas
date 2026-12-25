package comicatlas.host.server

import comicatlas.host.loader.ApkMetadata
import comicatlas.host.loader.DexConverter
import comicatlas.host.loader.ExtensionLoader
import comicatlas.host.loader.SignatureVerifier
import comicatlas.host.source.Filters
import comicatlas.host.source.ImageRequestException
import comicatlas.host.source.ImageStream
import comicatlas.host.source.Preferences
import comicatlas.host.source.SourceInvoker
import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import eu.kanade.tachiyomi.network.ChallengeException
import eu.kanade.tachiyomi.network.ChallengeFailure
import eu.kanade.tachiyomi.network.HostCookies
import eu.kanade.tachiyomi.source.ConfigurableSource
import eu.kanade.tachiyomi.source.online.HttpSource
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import eu.kanade.tachiyomi.source.model.MangasPage
import eu.kanade.tachiyomi.source.model.SChapter
import eu.kanade.tachiyomi.source.model.SManga
import eu.kanade.tachiyomi.source.model.Page
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import java.io.File
import java.io.IOException
import java.net.InetSocketAddress
import java.net.URI
import java.nio.charset.StandardCharsets
import java.util.concurrent.Executors

/** 协议响应；body 为空而 stream 非空时按流式图片返回。 */
internal class HostResponse(
    val status: Int,
    val body: ByteArray = ByteArray(0),
    val contentType: String = "application/json; charset=utf-8",
    val stream: ImageStream? = null,
) {
    fun text(): String = String(body, StandardCharsets.UTF_8)
}

/**
 * 宿主回环控制面：只绑定 127.0.0.1 的随机端口，所有请求校验令牌。
 * 协议版本与端点在 Protocol.VERSION 变化时同步。
 */
internal class HostServer(
    private val registry: Registry,
    private val token: String,
    private val dataDirectory: File,
    // 测试可注入时钟，避免用真实等待验证缓存过期。
    private val now: () -> Long = System::currentTimeMillis,
) {
    private var server: HttpServer? = null
    private val chapterCache = TtlCache<String, List<SChapter>>(CHAPTER_CACHE_ENTRIES, CHAPTER_CACHE_MILLIS, now)
    private val detailCache = TtlCache<String, SManga>(DETAIL_CACHE_ENTRIES, DETAIL_CACHE_MILLIS, now)
    private val pageCache = TtlCache<String, List<Page>>(PAGE_CACHE_ENTRIES, PAGE_CACHE_MILLIS, now)
    private val locks = TtlCache<String, Any>(LOCK_CACHE_ENTRIES, LOCK_CACHE_MILLIS, now)
    private val preferences = Preferences(dataDirectory)

    /** 启动服务并返回握手行（stdout 首行）。 */
    fun start(): String {
        val http = HttpServer.create(InetSocketAddress("127.0.0.1", 0), 0)
        http.createContext("/") { exchange -> serve(exchange) }
        // 取图流在 serve() 内占住线程直到整张图片下完，固定 4 线程会把并发封面压成 4 张一批；
        // 线程数需覆盖并发封面与章节页预取，同时给搜索/详情等控制请求留出余量。
        http.executor = Executors.newFixedThreadPool(WORKER_THREADS)
        http.start()
        server = http
        return Protocol.objectOf(
            "protocol" to Protocol.VERSION.toString(),
            "port" to http.address.port.toString(),
        )
    }

    fun stop() {
        server?.stop(0)
        server = null
    }

    /** 测试与内部调用入口：不经过 HttpServer。 */
    fun handle(method: String, pathWithQuery: String, body: String = "", token: String? = null): HostResponse =
        try {
            route(method, URI.create(pathWithQuery), body, token)
        } catch (error: Throwable) {
            failure(error)
        }

    private fun serve(exchange: HttpExchange) {
        val response = try {
            val body = exchange.requestBody.use { it.readBytes().toString(StandardCharsets.UTF_8) }
            route(
                exchange.requestMethod,
                exchange.requestURI,
                body,
                exchange.requestHeaders.getFirst(TOKEN_HEADER),
            )
        } catch (error: Throwable) {
            failure(error)
        }
        try {
            exchange.responseHeaders.set("Content-Type", response.contentType)
            exchange.responseHeaders.set("Cache-Control", "no-store")
            val stream = response.stream
            val length = when {
                // 上游长度已知时显式下发，截断的响应体由 HTTP 客户端按短读失败处理。
                stream != null -> stream.contentLength.takeIf { it > 0 } ?: 0L
                response.status == 204 -> -1
                else -> response.body.size.toLong()
            }
            exchange.sendResponseHeaders(response.status, length)
            if (stream != null) {
                stream.use { image -> image.content.use { it.copyTo(exchange.responseBody) } }
                exchange.responseBody.close()
            } else {
                exchange.responseBody.use { it.write(response.body) }
            }
        } finally {
            exchange.close()
        }
    }

    private fun route(method: String, uri: URI, body: String, token: String?): HostResponse {
        if (token != this.token) return error(401, "UNAUTHORIZED", "令牌无效")
        val path = uri.path
        when {
            method == "GET" && path == "/v1/health" ->
                return json(Protocol.objectOf("protocol" to Protocol.VERSION.toString(), "packages" to registry.packages().size.toString()))

            path == "/v1/packages" && method == "POST" -> return install(body)
            method == "DELETE" && path.startsWith("/v1/packages/") -> {
                val packageName = path.removePrefix("/v1/packages/")
                return if (registry.remove(packageName)) empty(204) else error(404, "PACKAGE_NOT_FOUND", "扩展包未加载")
            }

            path == "/v1/search" && method == "POST" -> {
                val request = Protocol.request(body)
                val source = requireSource(request.text("sourceId"))
                val filters = Filters.apply(source, request["filters"]?.jsonArray)
                val page = SourceInvoker.search(
                    source,
                    request.text("keyword").orEmpty(),
                    request.integer("page"),
                    filters,
                )
                return json(mangasPage(page))
            }

            path == "/v1/filters" && method == "POST" -> {
                val request = Protocol.request(body)
                val source = requireSource(request.text("sourceId"))
                return json(Protocol.objectOf("filters" to Filters.describe(source).toString()))
            }

            path == "/v1/preferences" && method == "POST" -> {
                val request = Protocol.request(body)
                val source = requireSource(request.text("sourceId"))
                if (source.source !is ConfigurableSource) {
                    return error(501, "PREFERENCES_UNSUPPORTED", "来源不支持偏好设置")
                }
                val values = try {
                    preferences.valuesOf(request["values"]?.jsonObject)
                } catch (invalid: IllegalArgumentException) {
                    return error(400, "INVALID_ARGUMENT", invalid.message ?: "偏好值无效")
                }
                if (values != null) preferences.apply(source, values)
                return json(Protocol.objectOf("items" to Protocol.arrayOf(preferences.describe(source))))
            }

            path == "/v1/cookies" && method == "POST" -> {
                val request = Protocol.request(body)
                val source = requireSource(request.text("sourceId"))
                val baseUrl = loginCookieBaseUrl(source)
                val header = requireText(request.text("cookie"), "登录 Cookie 不能为空")
                val count = HostCookies.importHeader(baseUrl, header)
                val domain = baseUrl.toHttpUrlOrNull()?.host.orEmpty()
                return json(Protocol.objectOf("domain" to Protocol.string(domain), "count" to count.toString()))
            }

            path == "/v1/cookies" && method == "DELETE" -> {
                val source = requireSource(queryOf(uri.rawQuery)["sourceId"])
                HostCookies.clearHost(loginCookieBaseUrl(source))
                return empty(204)
            }

            path == "/v1/browse" && method == "POST" -> {
                val request = Protocol.request(body)
                val source = requireSource(request.text("sourceId"))
                val pageNumber = request.integer("page")
                val page = when (request.text("section")) {
                    "latest" -> SourceInvoker.latest(source, pageNumber)
                    "popular" -> SourceInvoker.popular(source, pageNumber)
                    else -> return error(400, "INVALID_ARGUMENT", "未知的浏览栏目")
                }
                return json(mangasPage(page))
            }

            path == "/v1/detail" && method == "POST" -> {
                val request = Protocol.request(body)
                val source = requireSource(request.text("sourceId"))
                val url = requireText(request.text("url"), "作品地址不能为空")
                return json(manga(loadDetail(source, url)))
            }

            path == "/v1/chapters" && method == "POST" -> {
                val request = Protocol.request(body)
                val source = requireSource(request.text("sourceId"))
                val url = requireText(request.text("url"), "作品地址不能为空")
                return json(Protocol.objectOf("items" to chapters(loadChapters(source, url))))
            }

            path == "/v1/pages" && method == "POST" -> {
                val request = Protocol.request(body)
                val source = requireSource(request.text("sourceId"))
                val workUrl = requireText(request.text("workUrl"), "作品地址不能为空")
                val chapterUrl = requireText(request.text("chapterUrl"), "章节地址不能为空")
                val pages = loadPages(source, workUrl, chapterUrl)
                return json(Protocol.objectOf("items" to pagesJson(pages)))
            }

            path == "/v1/page" && method == "GET" -> {
                val query = queryOf(uri.rawQuery)
                val source = requireSource(query["sourceId"])
                val workUrl = requireText(query["workUrl"], "作品地址不能为空")
                val chapterUrl = requireText(query["chapterUrl"], "章节地址不能为空")
                val index = query["index"]?.toIntOrNull() ?: return error(400, "INVALID_ARGUMENT", "页序号无效")
                val page = loadPages(source, workUrl, chapterUrl).firstOrNull { it.index == index }
                    ?: return error(404, "PAGE_NOT_FOUND", "页不存在")
                val image = try {
                    SourceInvoker.image(source, page)
                } catch (error: ImageRequestException) {
                    if (error.status !in STALE_IMAGE_STATUSES) throw error
                    pageCache.remove(pagesKey(source, workUrl, chapterUrl))
                    val refreshed = loadPages(source, workUrl, chapterUrl).firstOrNull { it.index == index }
                        ?: return error(404, "PAGE_NOT_FOUND", "页不存在")
                    SourceInvoker.image(source, refreshed)
                }
                return HostResponse(200, contentType = image.contentType, stream = image)
            }

            path == "/v1/image" && method == "GET" -> {
                val query = queryOf(uri.rawQuery)
                val source = requireSource(query["sourceId"])
                val url = requireText(query["url"], "图片地址不能为空")
                val host = url.toHttpUrlOrNull()?.host
                    ?: return error(400, "INVALID_ARGUMENT", "图片地址无效")
                if (!publicImageHost(host)) return error(400, "INVALID_ARGUMENT", "图片地址不可用")
                val image = SourceInvoker.imageByUrl(source, url)
                return HostResponse(200, contentType = image.contentType, stream = image)
            }

            else -> return error(404, "NOT_FOUND", "资源不存在")
        }
    }

    private fun install(body: String): HostResponse {
        val request = Protocol.request(body)
        val apkPath = requireText(request.text("apkPath"), "APK 路径不能为空")
        val apk = File(apkPath)
        val meta = ApkMetadata.read(apk)
        val signer = SignatureVerifier.verify(apk)
        if (request.text("packageName") != meta.packageName || request.text("versionCode") != meta.versionCode.toString())
            return error(409, "CATALOG_MISMATCH", "扩展身份与目录不一致")
        if (request.text("fingerprint") != signer) return error(409, "SIGNATURE_MISMATCH", "扩展签名与受信指纹不一致")
        val digest = DexConverter.sha256(apk)
        require(request.text("sha256") == digest) { "扩展包内容已改变" }
        val jar = DexConverter.convert(apk, File(dataDirectory, "extensions"))
        val sources = ExtensionLoader.load(jar, meta.entryClass, meta.packageName)
        val hostSources = sources.map { HostSource(digest, it.id, it.name, it.language, it.source) }
        registry.put(
            digest,
            HostPackage(
                packageName = meta.packageName,
                versionName = meta.versionName,
                versionCode = meta.versionCode,
                extensionApi = meta.versionName.split('.').take(2).joinToString("."),
                signerSha256 = signer,
                sources = hostSources,
            ),
        )
        return json(
            Protocol.objectOf(
                "packageName" to Protocol.string(meta.packageName),
                "versionCode" to meta.versionCode.toString(),
                "versionName" to Protocol.string(meta.versionName),
                "extensionApi" to Protocol.string(meta.versionName.split('.').take(2).joinToString(".")),
                "signerSha256" to Protocol.string(signer),
                "sources" to Protocol.arrayOf(
                    hostSources.map {
                        Protocol.objectOf(
                            "id" to Protocol.string(it.id.toString()),
                            "name" to Protocol.string(it.name),
                            "language" to Protocol.string(it.language),
                        )
                    },
                ),
            ),
        )
    }

    /** 章节列表按作品缓存，供列表、页清单与取图共用同一份带 memo 的章节对象。 */
    private fun loadChapters(source: HostSource, workUrl: String): List<SChapter> {
        val key = workKey(source, workUrl)
        chapterCache.get(key)?.let { return it }
        val lock = locks.getOrPut("chapters\u0000$key") { Any() }
        synchronized(lock) {
            chapterCache.get(key)?.let { return it }
            return SourceInvoker.chapters(source, workUrl).also { chapterCache.put(key, it) }
        }
    }

    private fun loadDetail(source: HostSource, workUrl: String): SManga {
        val key = workKey(source, workUrl)
        detailCache.get(key)?.let { return it }
        val lock = locks.getOrPut("detail\u0000$key") { Any() }
        synchronized(lock) {
            detailCache.get(key)?.let { return it }
            return SourceInvoker.detail(source, workUrl).also { detailCache.put(key, it) }
        }
    }

    private fun loadPages(source: HostSource, workUrl: String, chapterUrl: String): List<Page> {
        val key = pagesKey(source, workUrl, chapterUrl)
        pageCache.get(key)?.let { return it }
        val lock = locks.getOrPut(key) { Any() }
        synchronized(lock) {
            pageCache.get(key)?.let { return it }
            val chapter = loadChapters(source, workUrl).firstOrNull { it.url == chapterUrl }
                ?: throw IOException("章节已不可用")
            val pages = SourceInvoker.pageList(source, chapter)
            // 空页清单可能是节点临时故障，缓存会把一次失败固定到 TTL 结束。
            if (pages.isNotEmpty()) pageCache.put(key, pages)
            return pages
        }
    }

    private fun workKey(source: HostSource, workUrl: String): String = "${source.digest}/${source.id}\u0000$workUrl"

    private fun pagesKey(source: HostSource, workUrl: String, chapterUrl: String): String =
        "${workKey(source, workUrl)}\u0000$chapterUrl"

    private fun requireSource(id: String?): HostSource {
        val sourceId = requireText(id, "来源标识不能为空")
        val source = registry.source(sourceId) ?: throw SourceNotFound()
        preferences.ensure(source)
        return source
    }

    private fun requireText(value: String?, message: String): String {
        require(!value.isNullOrBlank()) { message }
        return value
    }

    /** 登录 Cookie 只对 HTTP 来源有意义；其余来源明确拒绝，不伪造成功。 */
    private fun loginCookieBaseUrl(source: HostSource): String =
        (source.source as? HttpSource)?.baseUrl
            ?: throw IllegalArgumentException("来源不支持登录 Cookie")

    internal fun failure(error: Throwable): HostResponse = when (error) {
        is SourceNotFound -> error(404, "SOURCE_NOT_FOUND", "来源未加载")
        is ChallengeException -> error(502, error.failure.code, challengeMessage(error.failure))
        // 上游限流是独立的失败类别：调用方按限流退避，而不是当成书源故障。
        is ImageRequestException -> when (error.status) {
            429 -> error(429, "SOURCE_RATE_LIMITED", "源站限流")
            else -> error(502, "UPSTREAM_ERROR", error.message ?: "扩展调用失败")
        }
        is IllegalArgumentException -> error(400, "INVALID_ARGUMENT", error.message ?: "参数无效")
        is java.io.FileNotFoundException, is java.nio.file.NoSuchFileException ->
            error(400, "INVALID_ARGUMENT", "APK 不存在")
        else -> error(502, "UPSTREAM_ERROR", error.message ?: "扩展调用失败")
    }

    private fun challengeMessage(failure: ChallengeFailure): String = when (failure) {
        ChallengeFailure.DISABLED -> "来源需要人机校验，未配置求解器"
        ChallengeFailure.SOLVER_UNREACHABLE -> "来源需要人机校验，求解器不可用"
        ChallengeFailure.UNRESOLVED -> "来源人机校验未通过"
    }

    private class SourceNotFound : RuntimeException("来源未加载")

    private fun mangasPage(page: MangasPage): String = Protocol.objectOf(
        "items" to Protocol.arrayOf(page.mangas.map(::manga)),
        "hasNext" to page.hasNextPage.toString(),
    )

    private fun manga(manga: SManga): String = Protocol.objectOf(
        "url" to Protocol.string(manga.url),
        "title" to Protocol.string(manga.title),
        "author" to Protocol.string(manga.author.orEmpty()),
        "description" to Protocol.string(manga.description.orEmpty()),
        "status" to manga.status.toString(),
        "thumbnail" to Protocol.string(manga.thumbnail_url.orEmpty()),
        // 扩展把分类写成逗号分隔的字符串；协议统一输出数组，空值输出空数组。
        "genres" to Protocol.arrayOf(
            manga.genre.orEmpty().split(',').map { it.trim() }.filter { it.isNotEmpty() }.map(Protocol::string),
        ),
    )

    private fun chapters(items: List<SChapter>): String = Protocol.arrayOf(
        items.map {
            Protocol.objectOf(
                "url" to Protocol.string(it.url),
                "name" to Protocol.string(it.name),
                "uploadDate" to it.date_upload.toString(),
                "number" to it.chapter_number.toString(),
            )
        },
    )

    private fun pagesJson(pages: List<Page>): String = Protocol.arrayOf(
        pages.map {
            Protocol.objectOf(
                "index" to it.index.toString(),
                "url" to Protocol.string(it.imageUrl ?: it.url),
                "width" to "0",
                "height" to "0",
            )
        },
    )

    private fun queryOf(rawQuery: String?): Map<String, String> =
        rawQuery.orEmpty()
            .split('&')
            .mapNotNull { part ->
                val (name, value) = part.split('=', limit = 2).takeIf { it.size == 2 } ?: return@mapNotNull null
                java.net.URLDecoder.decode(name, StandardCharsets.UTF_8) to
                    java.net.URLDecoder.decode(value, StandardCharsets.UTF_8)
            }
            .toMap()

    private fun json(payload: String) = HostResponse(200, payload.toByteArray(StandardCharsets.UTF_8))

    private fun empty(status: Int) = HostResponse(status)

    private fun error(status: Int, code: String, message: String) =
        HostResponse(status, Protocol.error(code, message).toByteArray(StandardCharsets.UTF_8))

    private companion object {
        const val TOKEN_HEADER = "X-ComicAtlas-Token"
        const val CHAPTER_CACHE_MILLIS = 5 * 60 * 1000L
        const val DETAIL_CACHE_MILLIS = 10 * 60 * 1000L
        const val PAGE_CACHE_MILLIS = 30 * 60 * 1000L
        const val LOCK_CACHE_MILLIS = 10 * 60 * 1000L
        const val CHAPTER_CACHE_ENTRIES = 64
        const val DETAIL_CACHE_ENTRIES = 64
        const val PAGE_CACHE_ENTRIES = 64
        const val LOCK_CACHE_ENTRIES = 256
        val STALE_IMAGE_STATUSES = setOf(401, 403, 404, 410)
        const val WORKER_THREADS = 16
    }
}

/** 有界 TTL 缓存：读取时校验过期，写入时淘汰最久未访问项。 */
private class TtlCache<K, V>(
    private val maxEntries: Int,
    private val ttlMillis: Long,
    private val now: () -> Long,
) {
    private class Entry<V>(val value: V, val storedAt: Long)

    private val entries = object : LinkedHashMap<K, Entry<V>>(16, 0.75f, true) {
        override fun removeEldestEntry(eldest: MutableMap.MutableEntry<K, Entry<V>>?): Boolean =
            size > maxEntries
    }

    @Synchronized
    fun get(key: K): V? {
        val entry = entries[key] ?: return null
        if (now() - entry.storedAt > ttlMillis) {
            entries.remove(key)
            return null
        }
        return entry.value
    }

    @Synchronized
    fun put(key: K, value: V) {
        entries[key] = Entry(value, now())
    }

    @Synchronized
    fun remove(key: K) {
        entries.remove(key)
    }

    @Synchronized
    fun getOrPut(key: K, create: () -> V): V {
        val entry = entries[key]
        if (entry != null && now() - entry.storedAt <= ttlMillis) return entry.value
        return create().also { entries[key] = Entry(it, now()) }
    }
}
