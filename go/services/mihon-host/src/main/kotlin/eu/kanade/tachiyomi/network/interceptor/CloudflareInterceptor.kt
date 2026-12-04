package eu.kanade.tachiyomi.network.interceptor

import eu.kanade.tachiyomi.network.ChallengeException
import eu.kanade.tachiyomi.network.ChallengeFailure
import eu.kanade.tachiyomi.network.ChallengeSolver
import eu.kanade.tachiyomi.network.HostCookies
import eu.kanade.tachiyomi.network.SolverSettings
import okhttp3.Interceptor
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import java.util.concurrent.CompletableFuture
import java.util.concurrent.ConcurrentHashMap
import java.util.concurrent.ExecutionException

/**
 * Cloudflare 类人机校验：识别后交给外置求解器，取回 Cookie 与 UA 再重放一次。
 * 同一 host 的并发请求共用一次求解；不重载扩展，按 host 覆盖 UA。
 */
class CloudflareInterceptor(
    private val settings: SolverSettings? = SolverSettings.fromEnvironment(),
    private val solver: ChallengeSolver? = settings?.let {
        ChallengeSolver(it, HostCookies.manager.cookieStore)
    },
) : Interceptor {

    private val inflight = ConcurrentHashMap<String, CompletableFuture<SolveOutcome>>()

    override fun intercept(chain: Interceptor.Chain): Response {
        val request = chain.request()
        if (request.method != "GET" && request.method != "POST") return chain.proceed(request)

        val host = request.url.host
        val response = chain.proceed(withIdentity(request, host))
        if (!isChallenge(response)) return response

        val active = solver
        if (active == null) {
            response.close()
            throw ChallengeException(ChallengeFailure.DISABLED, "来源启用了人机校验，未配置求解器")
        }

        response.close()
        val mine = CompletableFuture<SolveOutcome>()
        val existing = inflight.putIfAbsent(host, mine)
        if (existing != null) {
            return apply(await(existing), chain, request, host, response)
        }

        try {
            val outcome = resolve(active, request, host)
            // 先完成 future 再重放：等待者拿到同一结果，兜底时也返回同一份 200 正文。
            mine.complete(outcome)
            return apply(outcome, chain, request, host, response)
        } catch (error: Throwable) {
            mine.completeExceptionally(error)
            throw error
        } finally {
            inflight.remove(host, mine)
        }
    }

    /** 调用求解器并把结果归类；非挑战异常统一归入求解器不可达。 */
    private fun resolve(active: ChallengeSolver, request: okhttp3.Request, host: String): SolveOutcome {
        val result = try {
            active.solve(request)
        } catch (error: ChallengeException) {
            throw error
        } catch (error: Throwable) {
            throw ChallengeException(ChallengeFailure.SOLVER_UNREACHABLE, "求解器响应异常")
        }

        if (result.hasClearance) {
            HostCookies.store(result.cookies)
            result.userAgent?.takeIf { it.isNotBlank() }?.let { HostCookies.saveUserAgent(host, it) }
        }

        val body = result.body
        if (settings?.fallback == true &&
            (result.message.contains("not detected", ignoreCase = true) || !result.hasClearance) &&
            result.status in 200..299 &&
            !body.isNullOrBlank() &&
            !IMAGE_TEMPLATE.containsMatchIn(body) &&
            !CHALLENGE_PAGE.containsMatchIn(body)
        ) {
            return SolveOutcome.Fallback(result.status, body, request.url.toString())
        }

        if (result.hasClearance) return SolveOutcome.Cleared(result.userAgent)
        throw ChallengeException(ChallengeFailure.UNRESOLVED, "来源人机校验未通过")
    }

    /** 按单飞结果返回：已清除则重放并检查是否仍被挑战，兜底则直接返回求解器正文。 */
    private fun apply(
        outcome: SolveOutcome,
        chain: Interceptor.Chain,
        request: okhttp3.Request,
        host: String,
        response: Response,
    ): Response = when (outcome) {
        is SolveOutcome.Cleared -> replay(chain, request, host)
        is SolveOutcome.Fallback -> {
            // 兜底正文属于产生它的请求 URL；其他 URL 的等待者不能拿到别人的正文。
            if (outcome.url != request.url.toString()) {
                throw ChallengeException(ChallengeFailure.UNRESOLVED, "来源人机校验未通过")
            }
            response.newBuilder()
                .code(outcome.status)
                .body(outcome.body.toResponseBody())
                .build()
        }
    }

    /** 每个请求只重放一次；仍命中挑战即失败，不再二次求解。 */
    private fun replay(chain: Interceptor.Chain, request: okhttp3.Request, host: String): Response {
        val replay = chain.proceed(withIdentity(request, host))
        if (isChallenge(replay)) {
            replay.close()
            throw ChallengeException(ChallengeFailure.UNRESOLVED, "来源人机校验未通过")
        }
        return replay
    }

    private fun withIdentity(request: okhttp3.Request, host: String): okhttp3.Request =
        HostCookies.userAgent(host)?.let { request.newBuilder().header("User-Agent", it).build() } ?: request

    private fun isChallenge(response: Response): Boolean {
        if (response.code != 403 && response.code != 503) return false
        if (response.header("Server").orEmpty().contains("cloudflare", ignoreCase = true)) return true
        return response.header("cf-mitigated")?.equals("challenge", ignoreCase = true) == true
    }

    private fun await(future: CompletableFuture<SolveOutcome>): SolveOutcome {
        try {
            return future.get()
        } catch (error: ExecutionException) {
            throw error.cause ?: error
        }
    }

    private sealed interface SolveOutcome {
        data class Cleared(val userAgent: String?) : SolveOutcome
        data class Fallback(val status: Int, val body: String, val url: String) : SolveOutcome
    }

    private companion object {
        val IMAGE_TEMPLATE = Regex("""<title>.*? \(\d+×\d+\)</title>""")

        // 求解器可能把本地化的挑战插页误报成 not detected；这类正文不能当兜底结果返回。
        val CHALLENGE_PAGE = Regex(
            """<title>[^<]*(Just a moment|请稍候|Attention Required|DDoS-Guard|Verifying you are human)[^<]*</title>""",
            RegexOption.IGNORE_CASE,
        )
    }
}
