package comicatlas.host.server

/** 宿主内已加载的来源；source 为扩展实现对象。 */
internal class HostSource(
    val digest: String,
    val id: Long,
    val name: String,
    val language: String,
    val source: Any,
)

/** 一个扩展包及其来源。 */
internal class HostPackage(
    val packageName: String,
    val versionName: String,
    val versionCode: Long,
    val extensionApi: String,
    val signerSha256: String,
    val sources: List<HostSource>,
)

/** 按 APK 摘要隔离安装版本，同一来源的两个版本可以独立装卸。 */
internal class Registry {

    private val packages = LinkedHashMap<String, HostPackage>()
    private val sources = LinkedHashMap<String, HostSource>()

    @Synchronized
    fun put(digest: String, hostPackage: HostPackage) {
        require(hostPackage.sources.distinctBy { it.id }.size == hostPackage.sources.size) { "扩展包含重复来源" }
        remove(digest)
        packages[digest] = hostPackage
        hostPackage.sources.forEach { sources["$digest/${it.id}"] = it }
    }

    @Synchronized
    fun remove(digest: String): Boolean {
        val removed = packages.remove(digest) ?: return false
        removed.sources.forEach { sources.remove("$digest/${it.id}") }
        return true
    }

    @Synchronized
    fun source(id: String): HostSource? = sources[id]

    @Synchronized
    fun packages(): List<HostPackage> = packages.values.toList()

    @Synchronized
    fun clear() {
        packages.clear()
        sources.clear()
    }
}
