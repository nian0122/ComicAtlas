package eu.kanade.tachiyomi.network

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.buildJsonArray
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.doubleOrNull
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.put
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okio.Buffer
import java.net.CookieStore
import java.net.HttpCookie
import java.net.Proxy
import java.util.concurrent.TimeUnit

/** 求解器设置；来自宿主环境变量，由 Go 注入。 */
data class SolverSettings(val url: String, val timeoutMillis: Long, val fallback: Boolean) {
    companion object {
        fun fromEnvironment(): SolverSettings? {
            val url = System.getenv("COMICATLAS_MIHON_SOLVER_URL")?.trim()?.trimEnd('/')
            if (url.isNullOrEmpty()) return null
            val timeout = (System.getenv("COMICATLAS_MIHON_SOLVER_TIMEOUT_MS")?.toLongOrNull() ?: 60_000L)
                .coerceIn(5_000L, 180_000L)
            val fallback = System.getenv("COMICATLAS_MIHON_SOLVER_FALLBACK")?.toBooleanStrictOrNull() ?: true
            return SolverSettings(url, timeout, fallback)
        }
    }
}

/** FlareSolverr /v1 的解析结果；Byparr 兼容同一协议。 */
data class SolverResponse(
    val message: String,
    val userAgent: String?,
    val cookies: List<HttpCookie>,
    val status: Int,
    val body: String?,
) {
    val hasClearance: Boolean get() = cookies.any { it.name == "cf_clearance" }
}

class ChallengeSolver(
    private val settings: SolverSettings,
    private val cookieStore: CookieStore,
    private val proxyUrl: String? = solverProxy(),
    private val client: OkHttpClient = solverClient(settings),
) {
    private val json = Json { ignoreUnknownKeys = true }

    fun solve(request: Request): SolverResponse {
        val payload = buildJsonObject {
            put("cmd", "request.${request.method.lowercase()}")
            put("url", request.url.toString())
            put("maxTimeout", settings.timeoutMillis)
            // cf_clearance 正是要重新求得的凭证，回传旧值会被求解器判为无需处理。
            cookieStore.get(request.url.toJavaUri())
                .filter { it.name != "cf_clearance" }
                .map { SolverCookie(it.name, it.value.orEmpty()) }
                .takeIf { it.isNotEmpty() }
                ?.let { cookies ->
                    put(
                        "cookies",
                        buildJsonArray {
                            cookies.forEach { cookie ->
                                add(
                                    buildJsonObject {
                                        put("name", cookie.name)
                                        put("value", cookie.value)
                                    },
                                )
                            }
                        },
                    )
                }
            if (request.method == "POST") bodyText(request)?.let { put("postData", it) }
            proxyUrl?.let { put("proxy", buildJsonObject { put("url", it) }) }
            // 兜底模式要让求解器带回页面；只要 Cookie 时必须显式要求精简响应。
            if (!settings.fallback) put("returnOnlyCookies", true)
        }
        val call = Request.Builder()
            .url(settings.url + "/v1")
            .post(json.encodeToString(JsonElement.serializer(), payload).toRequestBody(JSON))
            .apply { proxyUrl?.let { header("X-Proxy-Server", it) } }
            .build()
        val response = try {
            client.newCall(call).execute()
        } catch (error: Exception) {
            // 不拼接 URL：查询串可能带来源凭据。
            throw ChallengeException(ChallengeFailure.SOLVER_UNREACHABLE, "求解器不可达")
        }
        response.use {
            if (!response.isSuccessful) {
                throw ChallengeException(ChallengeFailure.SOLVER_UNREACHABLE, "求解器返回异常状态")
            }
            val root = runCatching {
                json.parseToJsonElement(response.body.string())
            }.getOrNull() as? JsonObject
                ?: throw ChallengeException(ChallengeFailure.SOLVER_UNREACHABLE, "求解器响应无法解析")
            val solution = root["solution"] as? JsonObject
            return SolverResponse(
                message = root["message"].asString().orEmpty(),
                userAgent = solution?.get("userAgent").asString(),
                cookies = (solution?.get("cookies") as? JsonArray)
                    ?.mapNotNull { parseCookie(it) }
                    .orEmpty(),
                status = solution?.get("status").asInt() ?: 0,
                body = solution?.get("response").asString(),
            )
        }
    }

    private fun bodyText(request: Request): String? {
        val body = request.body ?: return null
        val buffer = Buffer()
        body.writeTo(buffer)
        return buffer.readUtf8()
    }

    private fun parseCookie(element: JsonElement): HttpCookie? {
        val dto = element as? JsonObject ?: return null
        val name = dto["name"].asString().orEmpty()
        if (name.isBlank()) return null
        val domain = dto["domain"].asString().orEmpty()
        if (domain.isBlank()) return null
        return HttpCookie(name, dto["value"].asString().orEmpty()).apply {
            this.domain = domain
            path = dto["path"].asString() ?: "/"
            secure = dto["secure"].asBoolean() ?: false
            isHttpOnly = dto["httpOnly"].asBoolean() ?: false
            val expires = dto["expires"].asDouble()
            maxAge = if (expires != null && expires > 0) {
                (expires - System.currentTimeMillis() / 1000.0).toLong().coerceAtLeast(0)
            } else {
                -1
            }
        }
    }

    private fun okhttp3.HttpUrl.toJavaUri(): java.net.URI = java.net.URI(toString())

    private data class SolverCookie(val name: String, val value: String)

    private companion object {
        val JSON = "application/json".toMediaType()
    }
}

private fun JsonElement?.asString(): String? = (this as? JsonPrimitive)?.contentOrNull

private fun JsonElement?.asInt(): Int? = (this as? JsonPrimitive)?.intOrNull

private fun JsonElement?.asDouble(): Double? = (this as? JsonPrimitive)?.doubleOrNull

private fun JsonElement?.asBoolean(): Boolean? = (this as? JsonPrimitive)?.booleanOrNull

/** 求解器客户端固定 NO_PROXY：JVM 全局代理只服务来源请求，本机求解器不能被代理绕走。 */
private fun solverClient(settings: SolverSettings): OkHttpClient = OkHttpClient.Builder()
    .proxy(Proxy.NO_PROXY)
    .callTimeout(settings.timeoutMillis + 10_000, TimeUnit.MILLISECONDS)
    .readTimeout(settings.timeoutMillis + 5_000, TimeUnit.MILLISECONDS)
    .build()

/** 从 JVM 属性还原来源代理地址，交给求解器使用，保证出口 IP 一致。 */
private fun solverProxy(): String? {
    val host = System.getProperty("http.proxyHost")?.takeIf { it.isNotBlank() } ?: return null
    val port = System.getProperty("http.proxyPort")?.toIntOrNull() ?: 80
    return "http://$host:$port"
}
