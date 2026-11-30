package comicatlas.host.source

import comicatlas.host.server.HostSource
import eu.kanade.tachiyomi.source.CatalogueSource
import eu.kanade.tachiyomi.source.Source
import eu.kanade.tachiyomi.source.model.FilterList
import eu.kanade.tachiyomi.source.model.MangasPage
import eu.kanade.tachiyomi.source.model.Page
import eu.kanade.tachiyomi.source.model.SChapter
import eu.kanade.tachiyomi.source.model.SManga
import eu.kanade.tachiyomi.source.online.HttpSource
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import okhttp3.Response
import java.io.InputStream
import java.util.concurrent.ConcurrentHashMap

/** 取图结果；调用方负责关闭 response。 */
internal class ImageStream(
    val content: InputStream,
    val contentType: String,
    private val response: Response,
) : AutoCloseable {
    override fun close() = response.close()
}

/**
 * 把宿主协议操作映射到扩展 API。
 *
 * 扩展 API 是挂起函数，宿主在自己的工作线程上用 runBlocking 调用；
 * 同一作品的 `getMangaUpdate` 按扩展契约不可并发，因此 detail/chapters
 * 共用按作品划分的互斥锁（与 Suwayomi 的 mangaInfoMutex 一致）。
 * 站点异常原样抛出，由协议层映射成明确错误码。
 */
internal object SourceInvoker {

    /** 按来源与作品隔离的锁；detail 与 chapters 共用，避免并发 getMangaUpdate。 */
    private val workLocks = ConcurrentHashMap<String, Mutex>()

    private fun workLock(hostSource: HostSource, url: String): Mutex =
        workLocks.computeIfAbsent("${hostSource.id}\u0000$url") { Mutex() }

    fun search(hostSource: HostSource, keyword: String, page: Int, filters: FilterList): MangasPage = runBlocking {
        catalogue(hostSource).getSearchManga(page, keyword, filters)
    }

    fun popular(hostSource: HostSource, page: Int): MangasPage = runBlocking {
        catalogue(hostSource).getPopularManga(page)
    }

    fun latest(hostSource: HostSource, page: Int): MangasPage = runBlocking {
        catalogue(hostSource).getLatestUpdates(page)
    }

    fun detail(hostSource: HostSource, url: String): SManga = runBlocking {
        workLock(hostSource, url).withLock {
            catalogue(hostSource).getMangaUpdate(mangaOf(url), emptyList(), fetchDetails = true, fetchChapters = false).manga
        }
    }

    fun chapters(hostSource: HostSource, url: String): List<SChapter> = runBlocking {
        workLock(hostSource, url).withLock {
            catalogue(hostSource).getMangaUpdate(mangaOf(url), emptyList(), fetchDetails = false, fetchChapters = true).chapters
        }
    }

    fun pages(hostSource: HostSource, workUrl: String, chapterUrl: String): List<Page> {
        // 扩展会把取页所需的 albumId 等放进章节 memo。URL 不能还原完整章节，
        // 宿主不保存业务资料，因此缓存未命中时重新从扩展取得该章节对象。
        val chapter = chapters(hostSource, workUrl).firstOrNull { it.url == chapterUrl }
            ?: throw java.io.IOException("章节已不可用")
        return runBlocking { catalogue(hostSource).getPageList(chapter) }
    }

    fun image(hostSource: HostSource, page: Page): ImageStream {
        val source = hostSource.source
        require(source is HttpSource) { "来源不支持取图" }
        if (page.imageUrl.isNullOrEmpty()) {
            page.imageUrl = runBlocking { source.getImageUrl(page) }
        }
        val request = source.imageRequestForHost(page)
        val response = source.client.newCall(request).execute()
        if (!response.isSuccessful) {
            response.close()
            error("页面请求失败: HTTP ${response.code}")
        }
        val body = response.body
        val contentType = body.contentType()?.toString() ?: "application/octet-stream"
        return ImageStream(body.byteStream(), contentType, response)
    }

    /** 按来源取单张图片（在线封面等）；沿用扩展的取图请求头与地址。 */
    fun imageByUrl(hostSource: HostSource, url: String): ImageStream = image(hostSource, Page(0, imageUrl = url))

    private fun catalogue(hostSource: HostSource): CatalogueSource {
        val source: Source = hostSource.source as? Source ?: error("来源实现不合法")
        return source as? CatalogueSource ?: error("来源不支持目录浏览")
    }

    private fun mangaOf(url: String): SManga = SManga.create().apply { this.url = url }

}
