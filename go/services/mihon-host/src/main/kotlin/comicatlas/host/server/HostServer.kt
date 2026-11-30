package comicatlas.host.server

import comicatlas.host.loader.ApkMetadata
import comicatlas.host.loader.DexConverter
import comicatlas.host.loader.ExtensionLoader
import comicatlas.host.loader.SignatureVerifier
import comicatlas.host.source.Filters
import comicatlas.host.source.ImageStream
import comicatlas.host.source.Preferences
import comicatlas.host.source.SourceInvoker
import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import eu.kanade.tachiyomi.source.ConfigurableSource
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import eu.kanade.tachiyomi.source.model.MangasPage
import eu.kanade.tachiyomi.source.model.SChapter
import eu.kanade.tachiyomi.source.model.SManga
import eu.kanade.tachiyomi.source.model.Page
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import java.io.File
import java.net.InetSocketAddress
import java.net.URI
import java.nio.charset.StandardCharsets
import java.util.concurrent.ConcurrentHashMap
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
) {
    private var server: HttpServer? = null
    private val pageCache = ConcurrentHashMap<String, CachedPages>()
    private val preferences = Preferences(dataDirectory)

    private class CachedPages(val fetchedAt: Long, val pages: List<Page>)

    /** 启动服务并返回握手行（stdout 首行）。 */
    fun start(): String {
        val http = HttpServer.create(InetSocketAddress("127.0.0.1", 0), 0)
        http.createContext("/") { exchange -> serve(exchange) }
        http.executor = Executors.newFixedThreadPool(4)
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
            val length = when {
                response.stream != null -> 0
                response.status == 204 -> -1
                else -> response.body.size.toLong()
            }
            exchange.sendResponseHeaders(response.status, length)
            if (response.stream != null) {
                response.stream.use { stream -> stream.content.use { it.copyTo(exchange.responseBody) } }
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
                return json(manga(SourceInvoker.detail(source, url)))
            }

            path == "/v1/chapters" && method == "POST" -> {
                val request = Protocol.request(body)
                val source = requireSource(request.text("sourceId"))
                val url = requireText(request.text("url"), "作品地址不能为空")
                return json(
                    Protocol.objectOf("items" to chapters(SourceInvoker.chapters(source, url))),
                )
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
                val pages = loadPages(source, workUrl, chapterUrl)
                val page = pages.firstOrNull { it.index == index }
                    ?: return error(404, "PAGE_NOT_FOUND", "页不存在")
                val image = SourceInvoker.image(source, page)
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
        val sources = ExtensionLoader.load(jar, meta.entryClass)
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

    private fun loadPages(source: HostSource, workUrl: String, chapterUrl: String): List<Page> {
        val key = "${source.digest}/${source.id}\u0000$workUrl\u0000$chapterUrl"
        val now = System.currentTimeMillis()
        val cached = pageCache[key]
        if (cached != null && now - cached.fetchedAt < PAGE_CACHE_MILLIS) return cached.pages
        val pages = SourceInvoker.pages(source, workUrl, chapterUrl)
        pageCache[key] = CachedPages(now, pages)
        return pages
    }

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

    private fun failure(error: Throwable): HostResponse = when (error) {
        is SourceNotFound -> error(404, "SOURCE_NOT_FOUND", "来源未加载")
        is IllegalArgumentException -> error(400, "INVALID_ARGUMENT", error.message ?: "参数无效")
        is java.io.FileNotFoundException, is java.nio.file.NoSuchFileException ->
            error(400, "INVALID_ARGUMENT", "APK 不存在")
        else -> error(502, "UPSTREAM_ERROR", error.message ?: "扩展调用失败")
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
        const val PAGE_CACHE_MILLIS = 5 * 60 * 1000L
    }
}
