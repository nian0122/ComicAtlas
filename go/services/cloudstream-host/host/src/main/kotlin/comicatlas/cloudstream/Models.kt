package comicatlas.cloudstream

import com.fasterxml.jackson.annotation.JsonInclude
import com.fasterxml.jackson.core.StreamReadFeature
import com.fasterxml.jackson.databind.ObjectMapper
import com.fasterxml.jackson.databind.json.JsonMapper
import com.fasterxml.jackson.module.kotlin.kotlinModule

/** 协议稳定错误码；HTTP 层只输出这些类别与安全文案，不回传插件异常内容。 */
object ErrorCodes {
    const val INVALID_REQUEST = "INVALID_REQUEST"
    const val PROVIDER_NOT_FOUND = "PROVIDER_NOT_FOUND"
    const val PLUGIN_CALL_FAILED = "PLUGIN_CALL_FAILED"
    const val PLUGIN_TIMEOUT = "PLUGIN_TIMEOUT"
    const val PLUGIN_UNSUPPORTED = "PLUGIN_UNSUPPORTED"
    const val UNAUTHORIZED = "UNAUTHORIZED"
    const val FORBIDDEN = "FORBIDDEN"
    const val NOT_FOUND = "NOT_FOUND"
    const val METHOD_NOT_ALLOWED = "METHOD_NOT_ALLOWED"
    const val INTERNAL_ERROR = "INTERNAL_ERROR"
}

class ProtocolException(
    val code: String,
    override val message: String,
    val status: Int,
    cause: Throwable? = null,
) : Exception(message, cause)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class ErrorDetail(val code: String, val message: String)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class ErrorEnvelope(val error: ErrorDetail)

/** 协议专用 Jackson 映射：严格拒绝重复 JSON 字段；响应省略 null 可选字段；请求由 HTTP 层按 JsonNode 精确校验类型与未知字段。 */
object ProtocolJson {
    val mapper: ObjectMapper = JsonMapper.builder()
        .addModule(kotlinModule())
        .enable(StreamReadFeature.STRICT_DUPLICATE_DETECTION)
        .build()
        .setSerializationInclusion(JsonInclude.Include.NON_NULL)
}

const val DEFAULT_TIMEOUT_MS = 45_000L
const val CLOUDSTREAM_PROTOCOL_VERSION = 3

@JsonInclude(JsonInclude.Include.NON_NULL)
data class MainPageEntry(val name: String, val data: String, val horizontalImages: Boolean)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class ProviderTimeouts(
    val getMainPage: Long = DEFAULT_TIMEOUT_MS,
    val search: Long = DEFAULT_TIMEOUT_MS,
    val load: Long = DEFAULT_TIMEOUT_MS,
    val loadLinks: Long = DEFAULT_TIMEOUT_MS,
)

/** /v1/health 与 /v1/providers 共用的 Provider DTO。 */
@JsonInclude(JsonInclude.Include.NON_NULL)
data class ProviderInfo(
    val id: String,
    val name: String,
    val lang: String,
    val supportedTypes: List<String> = emptyList(),
    val mainPage: List<MainPageEntry> = emptyList(),
    val timeouts: ProviderTimeouts = ProviderTimeouts(),
    val usesWebView: Boolean = false,
)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class ProvidersResponse(val providers: List<ProviderInfo>)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class HealthInfo(
    val status: String,
    val protocol: Int = CLOUDSTREAM_PROTOCOL_VERSION,
    val runtime: String = "cloudstream",
    val pluginId: String,
    val version: String,
    val providers: List<ProviderInfo>,
)

// ---------- 请求 DTO：字段可为空，由 HTTP 层统一校验为 INVALID_REQUEST ----------

@JsonInclude(JsonInclude.Include.NON_NULL)
data class HomeRequest(val providerId: String? = null, val section: Int? = null, val page: Int? = null)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class SearchRequest(val providerId: String? = null, val query: String? = null, val page: Int? = null)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class MediaRequest(val providerId: String? = null, val url: String? = null)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class StreamsRequest(val providerId: String? = null, val data: String? = null, val isMovie: Boolean? = null)

// ---------- 响应 DTO：对插件对象做显式投影，不序列化插件任意对象 ----------

@JsonInclude(JsonInclude.Include.NON_NULL)
data class MediaSummaryDto(
    val name: String,
    val url: String,
    val posterUrl: String? = null,
    val type: String? = null,
)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class HomeTabDto(val index: Int, val name: String)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class HomeResponseDto(
    val tabs: List<HomeTabDto>,
    val items: List<MediaSummaryDto>,
    val hasNext: Boolean = false,
)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class SearchResponseDto(val items: List<MediaSummaryDto>, val hasNext: Boolean = false)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class EpisodeDto(
    val name: String,
    val data: String,
    val season: Int? = null,
    val episode: Int? = null,
)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class MediaDetailDto(
    val name: String,
    val url: String,
    val posterUrl: String? = null,
    val plot: String? = null,
    val year: Int? = null,
    val tags: List<String> = emptyList(),
    val type: String? = null,
    val episodes: List<EpisodeDto> = emptyList(),
)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class SubtitleDto(
    val url: String,
    val lang: String? = null,
    val format: String? = null,
    val headers: Map<String, String> = emptyMap(),
)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class StreamLinkDto(
    val source: String,
    val url: String,
    val quality: Int? = null,
    val type: String,
    val headers: Map<String, String> = emptyMap(),
    val referer: String? = null,
    val subtitles: List<SubtitleDto> = emptyList(),
)

@JsonInclude(JsonInclude.Include.NON_NULL)
data class StreamsResponseDto(
    val links: List<StreamLinkDto> = emptyList(),
    val timedOut: Boolean = false,
)
