package eu.kanade.tachiyomi.network

import android.content.Context
import okhttp3.Interceptor
import okhttp3.OkHttpClient
import okhttp3.Response
import java.util.concurrent.TimeUnit

/**
 * 宿主提供的网络客户端。
 *
 * KeiSource 构建自己的客户端时会检查默认客户端包含 UncaughtExceptionInterceptor、
 * UserAgentInterceptor 与 CloudflareInterceptor，因此这里以真实拦截器提供这三个名称。
 */
class NetworkHelper(context: Context) {

    @Suppress("UNUSED_PARAMETER")
    val client: OkHttpClient = OkHttpClient.Builder()
        // 扩展依赖响应 Cookie 的会话绑定（人机校验、登录态），默认客户端必须回传。
        .cookieJar(HostCookies.jar)
        .connectTimeout(30, TimeUnit.SECONDS)
        .readTimeout(30, TimeUnit.SECONDS)
        .addInterceptor(UncaughtExceptionInterceptor())
        .addInterceptor(UserAgentInterceptor())
        .addInterceptor(CloudflareInterceptor())
        .build()
}

private class UncaughtExceptionInterceptor : Interceptor {
    override fun intercept(chain: Interceptor.Chain): Response = chain.proceed(chain.request())
}

private class UserAgentInterceptor : Interceptor {
    override fun intercept(chain: Interceptor.Chain): Response {
        val request = chain.request()
        if (request.header("User-Agent") != null) return chain.proceed(request)
        val userAgent = System.getProperty("http.agent") ?: "ComicAtlas-MihonHost/1"
        return chain.proceed(request.newBuilder().header("User-Agent", userAgent).build())
    }
}

private class CloudflareInterceptor : Interceptor {
    override fun intercept(chain: Interceptor.Chain): Response = chain.proceed(chain.request())
}
