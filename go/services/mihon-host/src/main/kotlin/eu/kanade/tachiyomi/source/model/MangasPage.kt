package eu.kanade.tachiyomi.source.model

@Suppress("UNUSED")
class MangasPage(val mangas: List<SManga>, val hasNextPage: Boolean) {

    @Deprecated("MangasPage 现在是普通类")
    operator fun component1(): List<SManga> = mangas

    @Deprecated("MangasPage 现在是普通类")
    operator fun component2(): Boolean = hasNextPage

    @Deprecated("MangasPage 现在是普通类")
    fun copy(
        mangas: List<SManga> = this.mangas,
        hasNextPage: Boolean = this.hasNextPage,
    ): MangasPage = MangasPage(mangas, hasNextPage)
}
