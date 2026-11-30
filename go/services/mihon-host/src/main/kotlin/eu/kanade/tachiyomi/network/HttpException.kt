package eu.kanade.tachiyomi.network

/** OkHttp 认为不成功的 HTTP 状态码统一异常。 */
class HttpException(val code: Int) : IllegalStateException("HTTP error $code")
