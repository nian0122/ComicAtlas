package comicatlas.cloudstream

import com.fasterxml.jackson.databind.JsonNode
import com.sun.net.httpserver.HttpExchange
import com.sun.net.httpserver.HttpServer
import kotlinx.coroutines.runBlocking
import java.net.InetAddress
import java.net.InetSocketAddress
import java.security.MessageDigest
import java.util.Locale
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicInteger

/**
 * 回环协议服务：只绑定 127.0.0.1 的随机端口，提供
 * `GET /v1/health`、`GET /v1/providers` 与 `POST /v1/home|search|media|streams`。
 * 所有接口都校验 `Authorization: Bearer <token>`（常量时间比较）；未知路径 404、缺少/格式错误凭证 401、
 * 错误凭证 403、方法不符 405、非法请求 400/413/415。请求由有界守护线程池处理，插件调用在 `runBlocking` 中执行；
 * 不记录 token、Cookie、请求头、请求体或上游 URL，对外错误只给稳定类别与安全文案。
 */
class ProtocolServer(
    private val token: String,
    private val health: () -> HealthInfo,
    private val bridge: ProviderBridge,
) : AutoCloseable {
    private enum class Route(val method: String) {
        HEALTH("GET"),
        PROVIDERS("GET"),
        HOME("POST"),
        SEARCH("POST"),
        MEDIA("POST"),
        STREAMS("POST"),
    }

    private val tokenBytes = token.toByteArray(Charsets.UTF_8)
    private var server: HttpServer? = null
    private var executor: ExecutorService? = null

    init {
        require(token.isNotBlank() && token == token.trim()) { "bearer token 不能为空或包含首尾空白" }
    }

    /** 启动并返回实际绑定的回环端口；失败时已创建的资源会被回收。 */
    @Synchronized
    fun start(): Int {
        check(server == null) { "协议服务已启动" }
        val http = HttpServer.create(InetSocketAddress(InetAddress.getByName("127.0.0.1"), 0), 0)
        val threads = AtomicInteger()
        val pool = Executors.newFixedThreadPool(HTTP_THREADS) { runnable ->
            Thread(runnable, "cloudstream-http-${threads.incrementAndGet()}").apply { isDaemon = true }
        }
        http.executor = pool
        http.createContext("/") { exchange -> handle(exchange) }
        try {
            http.start()
        } catch (t: Throwable) {
            runCatching { http.stop(0) }
            pool.shutdownNow()
            throw t
        }
        server = http
        executor = pool
        return http.address.port
    }

    @Synchronized
    override fun close() {
        val http = server ?: return
        server = null
        runCatching { http.stop(0) }
        executor?.shutdownNow()
        executor = null
    }

    private fun handle(exchange: HttpExchange) {
        try {
            handleRoute(exchange)
        } catch (error: ProtocolException) {
            if (error.status == 401) exchange.responseHeaders.set("WWW-Authenticate", "Bearer")
            logError(error.code)
            runCatching {
                respondJson(exchange, error.status, ErrorEnvelope(ErrorDetail(error.code, error.message)))
            }
        } catch (_: Throwable) {
            // 不把内部异常、扩展堆栈、请求头或令牌写到响应或日志里。
            logError(ErrorCodes.INTERNAL_ERROR)
            runCatching {
                respondJson(
                    exchange,
                    500,
                    ErrorEnvelope(ErrorDetail(ErrorCodes.INTERNAL_ERROR, "宿主内部错误")),
                )
            }
        } finally {
            exchange.close()
        }
    }

    private fun handleRoute(exchange: HttpExchange) {
        val route = ROUTES[exchange.requestURI.path]
            ?: throw ProtocolException(ErrorCodes.NOT_FOUND, "未知接口", 404)
        authenticate(exchange.requestHeaders.getFirst("Authorization"))
        if (exchange.requestMethod != route.method) {
            exchange.responseHeaders.set("Allow", route.method)
            throw ProtocolException(ErrorCodes.METHOD_NOT_ALLOWED, "不支持的请求方法", 405)
        }
        when (route) {
            Route.HEALTH -> respondJson(exchange, 200, health())
            Route.PROVIDERS -> respondJson(exchange, 200, ProvidersResponse(bridge.providers))
            Route.HOME -> {
                val request = readHome(exchange)
                val providerId = requireText(request.providerId, "providerId")
                val section = requireSection(request.section)
                val page = pageOrDefault(request.page)
                respondJson(exchange, 200, runBlocking { bridge.home(providerId, section, page) })
            }
            Route.SEARCH -> {
                val request = readSearch(exchange)
                val providerId = requireText(request.providerId, "providerId")
                val query = requireText(request.query, "query")
                val page = pageOrDefault(request.page)
                respondJson(exchange, 200, runBlocking { bridge.search(providerId, query, page) })
            }
            Route.MEDIA -> {
                val request = readMedia(exchange)
                val providerId = requireText(request.providerId, "providerId")
                val url = requireText(request.url, "url")
                respondJson(exchange, 200, runBlocking { bridge.media(providerId, url) })
            }
            Route.STREAMS -> {
                val request = readStreams(exchange)
                val providerId = requireText(request.providerId, "providerId")
                val data = requireText(request.data, "data")
                respondJson(exchange, 200, runBlocking { bridge.streams(providerId, data, request.isMovie) })
            }
        }
    }

    private fun authenticate(header: String?) {
        if (header == null || !header.startsWith("Bearer ")) unauthorized()
        val supplied = header.substring("Bearer ".length)
        if (supplied.isEmpty()) unauthorized()
        if (!MessageDigest.isEqual(tokenBytes, supplied.toByteArray(Charsets.UTF_8))) {
            throw ProtocolException(ErrorCodes.FORBIDDEN, "bearer token 无效", 403)
        }
    }

    private fun unauthorized(): Nothing =
        throw ProtocolException(ErrorCodes.UNAUTHORIZED, "缺少或无效的 bearer token", 401)

    private fun readHome(exchange: HttpExchange): HomeRequest {
        val obj = readObject(exchange, setOf("providerId", "section", "page"))
        return HomeRequest(
            providerId = optionalText(obj, "providerId"),
            section = optionalInt(obj, "section"),
            page = optionalInt(obj, "page"),
        )
    }

    private fun readSearch(exchange: HttpExchange): SearchRequest {
        val obj = readObject(exchange, setOf("providerId", "query", "page"))
        return SearchRequest(
            providerId = optionalText(obj, "providerId"),
            query = optionalText(obj, "query"),
            page = optionalInt(obj, "page"),
        )
    }

    private fun readMedia(exchange: HttpExchange): MediaRequest {
        val obj = readObject(exchange, setOf("providerId", "url"))
        return MediaRequest(providerId = optionalText(obj, "providerId"), url = optionalText(obj, "url"))
    }

    private fun readStreams(exchange: HttpExchange): StreamsRequest {
        val obj = readObject(exchange, setOf("providerId", "data", "isMovie"))
        return StreamsRequest(
            providerId = optionalText(obj, "providerId"),
            data = optionalText(obj, "data"),
            isMovie = optionalBoolean(obj, "isMovie"),
        )
    }

    /** 读取请求体为 JSON 对象：严格 Content-Type、64KiB 上限、对象根、拒绝未知字段与尾随内容。 */
    private fun readObject(exchange: HttpExchange, allowedFields: Set<String>): JsonNode {
        val contentType = exchange.requestHeaders.getFirst("Content-Type")
        val mediaType = contentType?.substringBefore(';')?.trim()?.lowercase(Locale.ROOT)
        if (mediaType != "application/json") {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "Content-Type 必须为 application/json", 415)
        }
        val declaredLength = exchange.requestHeaders.getFirst("Content-Length")?.trim()?.toLongOrNull()
        if (declaredLength != null && declaredLength > MAX_BODY_BYTES) {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "请求体超过 64KiB 限制", 413)
        }
        val bytes = exchange.requestBody.use { it.readNBytes(MAX_BODY_BYTES + 1) }
        if (bytes.size > MAX_BODY_BYTES) {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "请求体超过 64KiB 限制", 413)
        }
        if (bytes.isEmpty()) {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "请求体不能为空", 400)
        }
        var parsed: JsonNode? = null
        try {
            ProtocolJson.mapper.factory.createParser(bytes).use { parser ->
                parsed = ProtocolJson.mapper.readTree(parser)
                if (parsed != null && parser.nextToken() != null) {
                    throw ProtocolException(ErrorCodes.INVALID_REQUEST, "请求体包含多余内容", 400)
                }
            }
        } catch (error: ProtocolException) {
            throw error
        } catch (_: Exception) {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "请求体不是有效的 JSON", 400)
        }
        val obj = parsed
            ?: throw ProtocolException(ErrorCodes.INVALID_REQUEST, "请求体不能为空", 400)
        if (!obj.isObject) {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "请求体必须为 JSON 对象", 400)
        }
        if (obj.fieldNames().asSequence().any { it !in allowedFields }) {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "请求体包含未知字段", 400)
        }
        return obj
    }

    private fun optionalText(obj: JsonNode, field: String): String? {
        val node = obj.get(field) ?: return null
        if (node.isNull) return null
        if (!node.isTextual) throw typeError(field)
        return node.textValue()
    }

    private fun optionalInt(obj: JsonNode, field: String): Int? {
        val node = obj.get(field) ?: return null
        if (node.isNull) return null
        if (!node.isIntegralNumber || !node.canConvertToInt()) throw typeError(field)
        return node.intValue()
    }

    private fun optionalBoolean(obj: JsonNode, field: String): Boolean? {
        val node = obj.get(field) ?: return null
        if (node.isNull) return null
        if (!node.isBoolean) throw typeError(field)
        return node.booleanValue()
    }

    private fun typeError(field: String): ProtocolException =
        ProtocolException(ErrorCodes.INVALID_REQUEST, "字段类型错误：$field", 400)

    private fun requireText(value: String?, field: String): String {
        if (value.isNullOrBlank()) {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "缺少或无效的字段：$field", 400)
        }
        return value
    }

    private fun pageOrDefault(page: Int?): Int {
        val resolved = page ?: 1
        if (resolved !in MIN_PAGE..MAX_PAGE) {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "page 必须在 1 到 1000 之间", 400)
        }
        return resolved
    }

    private fun requireSection(section: Int?): Int {
        if (section == null || section < 0) {
            throw ProtocolException(ErrorCodes.INVALID_REQUEST, "缺少或无效的字段：section", 400)
        }
        return section
    }

    private fun respondJson(exchange: HttpExchange, status: Int, payload: Any) {
        val body = ProtocolJson.mapper.writeValueAsBytes(payload)
        exchange.responseHeaders.set("Content-Type", "application/json; charset=utf-8")
        exchange.responseHeaders.set("Cache-Control", "no-store")
        exchange.responseHeaders.set("X-Content-Type-Options", "nosniff")
        exchange.sendResponseHeaders(status, body.size.toLong())
        exchange.responseBody.use { it.write(body) }
    }

    private fun logError(code: String) {
        // 只记录类别，不记录异常消息、堆栈、请求头、URL 或令牌。
        System.err.println("cloudstream-host 协议错误：$code")
    }

    private companion object {
        const val HTTP_THREADS = 4
        const val MAX_BODY_BYTES = 64 * 1024
        const val MIN_PAGE = 1
        const val MAX_PAGE = 1000
        val ROUTES = mapOf(
            "/v1/health" to Route.HEALTH,
            "/v1/providers" to Route.PROVIDERS,
            "/v1/home" to Route.HOME,
            "/v1/search" to Route.SEARCH,
            "/v1/media" to Route.MEDIA,
            "/v1/streams" to Route.STREAMS,
        )
    }
}
