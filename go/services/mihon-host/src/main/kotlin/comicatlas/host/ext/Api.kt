package comicatlas.host.ext

import eu.kanade.tachiyomi.source.CatalogueSource
import eu.kanade.tachiyomi.source.Source

/** 成功加载并由宿主枚举出的来源。 */
data class LoadedSource(
    val id: Long,
    val name: String,
    val language: String,
    val source: Any,
)

internal fun Source.toLoadedSource(): LoadedSource = LoadedSource(
    id = id,
    name = name,
    language = if (this is CatalogueSource) lang else "",
    source = this,
)
