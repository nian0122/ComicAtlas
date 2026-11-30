package eu.kanade.tachiyomi.source.online

import eu.kanade.tachiyomi.network.NetworkHelper
import eu.kanade.tachiyomi.source.CatalogueSource
import eu.kanade.tachiyomi.source.model.Page
import eu.kanade.tachiyomi.source.model.SChapter
import eu.kanade.tachiyomi.source.model.SManga
import okhttp3.Headers
import okhttp3.OkHttpClient
import okhttp3.Request
import uy.kohesive.injekt.injectLazy
import java.net.URI
import java.net.URISyntaxException
import java.security.MessageDigest

/**
 * 扩展来源的公共基类。
 *
 * 成员签名与 Keiyoushi extensions-lib 1.6 保持一致；扩展（如 KeiSource）会通过反射
 * 替换 `headers$delegate`，因此保留 Kotlin 委托属性生成的真实字段。
 */
@Suppress("UNUSED")
abstract class HttpSource : CatalogueSource {

    protected val network: NetworkHelper by injectLazy()

    abstract val baseUrl: String

    open fun getHomeUrl(): String = baseUrl

    open val versionId: Int = 1

    override val id: Long by lazy { generateId(name, lang, versionId) }

    val headers: Headers by lazy { headersBuilder().build() }

    open val client: OkHttpClient get() = network.client

    protected open fun headersBuilder(): Headers.Builder =
        Headers.Builder().add("User-Agent", System.getProperty("http.agent") ?: DEFAULT_USER_AGENT)

    override fun toString(): String = "$name (${lang.uppercase()})"

    open suspend fun getImageUrl(page: Page): String = page.imageUrl ?: page.url

    protected open fun imageRequest(page: Page): Request = Request.Builder()
        .url(page.imageUrl ?: page.url)
        .headers(headers)
        .build()

    // 宿主取图入口：扩展通过 imageRequest 定制取图地址、请求头与方法，宿主必须沿用该请求。
    fun imageRequestForHost(page: Page): Request = imageRequest(page)

    fun SChapter.setUrlWithoutDomain(url: String) {
        this.url = getUrlWithoutDomain(url)
    }

    fun SManga.setUrlWithoutDomain(url: String) {
        this.url = getUrlWithoutDomain(url)
    }

    private fun getUrlWithoutDomain(orig: String): String = try {
        val uri = URI(orig)
        if (uri.host == null) {
            orig
        } else {
            buildString {
                append(uri.rawPath.orEmpty())
                uri.rawQuery?.let { append('?').append(it) }
            }
        }
    } catch (_: URISyntaxException) {
        orig
    }

    protected fun generateId(name: String, lang: String, versionId: Int): Long {
        val key = "${name.lowercase()}/$lang/$versionId"
        val bytes = MessageDigest.getInstance("MD5").digest(key.toByteArray())
        return (0..7)
            .map { bytes[it].toLong() and 0xff shl 8 * (7 - it) }
            .reduce(Long::or) and Long.MAX_VALUE
    }

    abstract fun getMangaUrl(manga: SManga): String

    abstract fun getChapterUrl(chapter: SChapter): String

    private companion object {
        const val DEFAULT_USER_AGENT = "ComicAtlas-MihonHost/1"
    }
}
