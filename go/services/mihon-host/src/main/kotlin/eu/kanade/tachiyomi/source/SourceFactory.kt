package eu.kanade.tachiyomi.source

/** 在运行时创建来源实例的工厂。 */
interface SourceFactory {

    fun createSources(): List<Source>
}
