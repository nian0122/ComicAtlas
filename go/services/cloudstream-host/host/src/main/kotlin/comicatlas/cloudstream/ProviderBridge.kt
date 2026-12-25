package comicatlas.cloudstream

import com.lagradost.cloudstream3.AnimeLoadResponse
import com.lagradost.cloudstream3.Episode
import com.lagradost.cloudstream3.LiveStreamLoadResponse
import com.lagradost.cloudstream3.LoadResponse
import com.lagradost.cloudstream3.MainAPI
import com.lagradost.cloudstream3.MainPageRequest
import com.lagradost.cloudstream3.MovieLoadResponse
import com.lagradost.cloudstream3.SearchResponse
import com.lagradost.cloudstream3.SubtitleFile
import com.lagradost.cloudstream3.TorrentLoadResponse
import com.lagradost.cloudstream3.TvSeriesLoadResponse
import com.lagradost.cloudstream3.utils.ExtractorLink
import com.lagradost.cloudstream3.utils.ExtractorLinkType
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.TimeoutCancellationException
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.withTimeoutOrNull
import java.util.Locale

/** 一个宿主生成的稳定 Provider id 与其已加载的 MainAPI。 */
data class ProviderEntry(val id: String, val api: MainAPI)

/**
 * 把 CloudStream 插件对象显式投影为协议 DTO。每个 Provider 一把 Mutex，同一 Provider 串行、不同 Provider 可并发；
 * 所有超时、未实现与异常都映射为稳定错误类别，不回传插件异常消息、堆栈、URL、请求头或 Cookie。
 */
class ProviderBridge(
    entries: List<ProviderEntry>,
    private val log: (String) -> Unit = { System.err.println(it) },
) {
    private class Entry(
        val info: ProviderInfo,
        val api: MainAPI,
    ) {
        val mutex: Mutex = Mutex()
        val timeouts: ProviderTimeouts = info.timeouts
    }

    private class StreamStats(
        val links: List<StreamLinkDto>,
        val subtitles: List<SubtitleDto>,
        val skippedLinks: Int,
        val truncatedLinks: Int,
        val skippedSubtitles: Int,
        val truncatedSubtitles: Int,
    )

    private val entries: List<Entry> = entries.map { entry -> Entry(info = infoOf(entry.id, entry.api), api = entry.api) }
    private val byId: Map<String, Entry> = this.entries.associateBy { it.info.id }

    /** 与 /v1/health 中 providers 完全相同的 Provider DTO 列表，保持注册顺序。 */
    val providers: List<ProviderInfo> = this.entries.map { it.info }

    suspend fun home(providerId: String, section: Int, page: Int = 1): HomeResponseDto {
        val entry = entry(providerId)
        val tabs = entry.api.mainPage.mapIndexed { index, pageData -> HomeTabDto(index, pageData.name) }
        val pageData = entry.api.mainPage.getOrNull(section)
            ?: throw ProtocolException(ErrorCodes.INVALID_REQUEST, "section 超出分区范围", 400)
        return callWithTimeout(entry, entry.timeouts.getMainPage) {
            val response = entry.api.getMainPage(
                page,
                MainPageRequest(pageData.name, pageData.data, pageData.horizontalImages),
            )
            val items = response?.items.orEmpty().flatMap { it.list }.map(::searchToDto)
            HomeResponseDto(tabs = tabs, items = items, hasNext = response?.hasNext == true)
        }
    }

    suspend fun search(providerId: String, query: String, page: Int = 1): SearchResponseDto {
        val entry = entry(providerId)
        return callWithTimeout(entry, entry.timeouts.search) {
            val response = entry.api.search(query, page)
            val items = response?.items.orEmpty().map { searchToDto(it) }
            SearchResponseDto(
                items = items,
                hasNext = response?.hasNext == true && items.isNotEmpty(),
            )
        }
    }

    suspend fun media(providerId: String, url: String): MediaDetailDto {
        val entry = entry(providerId)
        return callWithTimeout(entry, entry.timeouts.load) {
            val response = entry.api.load(url)
                ?: throw ProtocolException(ErrorCodes.PLUGIN_CALL_FAILED, "插件未返回媒体详情", 502)
            mediaToDto(response)
        }
    }

    @Suppress("UNUSED_PARAMETER")
    suspend fun streams(providerId: String, data: String, isMovie: Boolean? = null): StreamsResponseDto {
        val entry = entry(providerId)
        val links = ArrayList<StreamLinkDto>()
        val subtitles = ArrayList<SubtitleDto>()
        val lock = Any()
        var skippedLinks = 0
        var truncatedLinks = 0
        var skippedSubtitles = 0
        var truncatedSubtitles = 0

        val timedOut = try {
            val result = withTimeoutOrNull(entry.timeouts.loadLinks) {
                entry.mutex.withLock {
                    entry.api.loadLinks(
                        data,
                        false,
                        { subtitle ->
                            val dto = subtitleToDto(subtitle)
                            synchronized(lock) {
                                when {
                                    dto == null -> skippedSubtitles++
                                    subtitles.size >= MAX_SUBTITLES -> truncatedSubtitles++
                                    else -> subtitles += dto
                                }
                            }
                        },
                        { link ->
                            val dto = linkToDto(link)
                            synchronized(lock) {
                                when {
                                    dto == null -> skippedLinks++
                                    links.size >= MAX_LINKS -> truncatedLinks++
                                    else -> links += dto
                                }
                            }
                        },
                    )
                }
            }
            result == null
        } catch (e: NotImplementedError) {
            throw unsupported(e)
        } catch (e: UnsupportedOperationException) {
            throw unsupported(e)
        } catch (e: CancellationException) {
            throw e
        } catch (e: Throwable) {
            throw failed(e)
        }

        val stats = synchronized(lock) {
            StreamStats(
                links = links.toList(),
                subtitles = subtitles.toList(),
                skippedLinks = skippedLinks,
                truncatedLinks = truncatedLinks,
                skippedSubtitles = skippedSubtitles,
                truncatedSubtitles = truncatedSubtitles,
            )
        }
        if (stats.skippedLinks > 0 || stats.truncatedLinks > 0 || stats.skippedSubtitles > 0 || stats.truncatedSubtitles > 0) {
            log(
                "cloudstream-host streams 过滤统计：skippedLinks=${stats.skippedLinks}, " +
                    "truncatedLinks=${stats.truncatedLinks}, skippedSubtitles=${stats.skippedSubtitles}, " +
                    "truncatedSubtitles=${stats.truncatedSubtitles}",
            )
        }
        return StreamsResponseDto(
            links = stats.links.map { it.copy(subtitles = stats.subtitles) },
            timedOut = timedOut,
        )
    }

    private fun entry(providerId: String): Entry =
        byId[providerId] ?: throw ProtocolException(ErrorCodes.PROVIDER_NOT_FOUND, "未找到指定的 Provider", 404)

    private suspend fun <T> callWithTimeout(entry: Entry, timeoutMs: Long, block: suspend () -> T): T {
        return try {
            withTimeout(timeoutMs) {
                entry.mutex.withLock { block() }
            }
        } catch (e: TimeoutCancellationException) {
            throw ProtocolException(ErrorCodes.PLUGIN_TIMEOUT, "插件调用超时", 504, e)
        } catch (e: NotImplementedError) {
            throw unsupported(e)
        } catch (e: UnsupportedOperationException) {
            throw unsupported(e)
        } catch (e: ProtocolException) {
            throw e
        } catch (e: CancellationException) {
            throw e
        } catch (e: Throwable) {
            throw failed(e)
        }
    }

    private fun unsupported(cause: Throwable): ProtocolException =
        ProtocolException(ErrorCodes.PLUGIN_UNSUPPORTED, "插件不支持该操作", 501, cause)

    private fun failed(cause: Throwable): ProtocolException =
        ProtocolException(ErrorCodes.PLUGIN_CALL_FAILED, "插件调用失败", 502, cause)

    private fun infoOf(id: String, api: MainAPI): ProviderInfo = ProviderInfo(
        id = id,
        name = api.name,
        lang = api.lang,
        supportedTypes = api.supportedTypes.map { it.name }.sorted(),
        mainPage = api.mainPage.map { MainPageEntry(it.name, it.data, it.horizontalImages) },
        timeouts = ProviderTimeouts(
            getMainPage = effectiveTimeout(api.getMainPageTimeoutMs),
            search = effectiveTimeout(api.searchTimeoutMs),
            load = effectiveTimeout(api.loadTimeoutMs),
            loadLinks = effectiveTimeout(api.loadLinksTimeoutMs),
        ),
        usesWebView = api.usesWebView,
    )

    private fun effectiveTimeout(value: Long?): Long =
        value?.takeIf { it > 0 } ?: DEFAULT_TIMEOUT_MS

    private fun searchToDto(item: SearchResponse): MediaSummaryDto = MediaSummaryDto(
        name = item.name,
        url = item.url,
        posterUrl = item.posterUrl?.takeIf { it.isNotBlank() },
        type = item.type?.name,
    )

    private fun mediaToDto(response: LoadResponse): MediaDetailDto {
        val episodes: List<EpisodeDto> = when (response) {
            is AnimeLoadResponse -> response.episodes.values.flatten().map { episodeToDto(it) }
            is TvSeriesLoadResponse -> response.episodes.map { episodeToDto(it) }
            is MovieLoadResponse -> listOf(EpisodeDto(name = response.name, data = response.dataUrl))
            is LiveStreamLoadResponse -> listOf(EpisodeDto(name = response.name, data = response.dataUrl))
            is TorrentLoadResponse -> listOf(
                EpisodeDto(
                    name = response.name,
                    data = response.magnet?.takeIf { it.isNotBlank() }
                        ?: response.torrent?.takeIf { it.isNotBlank() }
                        ?: response.url,
                ),
            )
            else -> throw ProtocolException(ErrorCodes.PLUGIN_UNSUPPORTED, "不支持的媒体详情类型", 501)
        }
        return MediaDetailDto(
            name = response.name,
            url = response.url,
            posterUrl = response.posterUrl?.takeIf { it.isNotBlank() },
            plot = response.plot?.takeIf { it.isNotBlank() },
            year = response.year,
            tags = response.tags.orEmpty().toList(),
            type = response.type.name,
            episodes = episodes,
        )
    }

    private fun episodeToDto(episode: Episode): EpisodeDto = EpisodeDto(
        name = episode.name?.takeIf { it.isNotBlank() } ?: episode.episode?.toString().orEmpty(),
        data = episode.data,
        season = episode.season,
        episode = episode.episode,
    )

    private fun linkToDto(link: ExtractorLink): StreamLinkDto? {
        val type = when (link.type) {
            ExtractorLinkType.M3U8 -> "hls"
            ExtractorLinkType.VIDEO -> videoTypeFromUrl(link.url)
            ExtractorLinkType.DASH, ExtractorLinkType.TORRENT, ExtractorLinkType.MAGNET -> return null
        }
        if (link.url.isBlank()) return null
        return StreamLinkDto(
            source = link.source.ifBlank { link.name },
            url = link.url,
            quality = link.quality,
            type = type,
            headers = link.getAllHeaders().toMap(),
            referer = link.referer.takeIf { it.isNotBlank() },
            subtitles = emptyList(),
        )
    }

    private fun videoTypeFromUrl(url: String): String {
        val path = url.substringBefore('?').substringBefore('#').lowercase(Locale.ROOT)
        return when {
            path.endsWith(".m3u8") -> "hls"
            path.endsWith(".mp4") -> "mp4"
            path.endsWith(".webm") -> "webm"
            else -> "other"
        }
    }

    private fun subtitleToDto(subtitle: SubtitleFile): SubtitleDto? {
        if (subtitle.url.isBlank()) return null
        return SubtitleDto(
            url = subtitle.url,
            lang = subtitle.lang.takeIf { it.isNotBlank() },
            format = subtitleFormat(subtitle.url),
            headers = subtitle.headers?.toMap().orEmpty(),
        )
    }

    private fun subtitleFormat(url: String): String? {
        val path = url.substringBefore('?').substringBefore('#').lowercase(Locale.ROOT)
        val extension = path.substringAfterLast('.', missingDelimiterValue = "")
        return extension.takeIf { it in SUBTITLE_FORMATS }
    }

    private companion object {
        const val MAX_LINKS = 64
        const val MAX_SUBTITLES = 32
        val SUBTITLE_FORMATS = setOf("vtt", "srt", "ass", "ssa")
    }
}
