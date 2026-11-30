package eu.kanade.tachiyomi.source

import eu.kanade.tachiyomi.source.model.SManga

/** 支持语言与目录浏览的来源。 */
interface CatalogueSource : Source {

    val lang: String

    val supportsRelatedMangas: Boolean get() = false

    val disableRelatedMangasBySearch: Boolean get() = false

    val disableRelatedMangas: Boolean get() = false

    suspend fun fetchRelatedMangaList(manga: SManga): List<SManga> =
        throw UnsupportedOperationException("扩展不支持相关漫画")
}
