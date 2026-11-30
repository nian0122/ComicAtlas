package comicatlas.host.source

import comicatlas.host.server.HostSource
import eu.kanade.tachiyomi.source.Source
import eu.kanade.tachiyomi.source.model.Filter
import eu.kanade.tachiyomi.source.model.FilterList
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.buildJsonArray
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.jsonArray
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import kotlinx.serialization.json.put

/**
 * 把扩展声明的筛选器映射成宿主协议，并按位置把客户端状态写回新的筛选列表。
 *
 * 扩展的筛选器是可变对象且只存在于扩展自己的类加载器里，宿主不缓存状态：
 * 每次调用 `getFilterList()` 取当前默认值，再把本次请求的变化写进去。
 * 参考 Suwayomi 的 `Search.getFilterList` / `updateFilterList`；不同点是调用方
 * 每次携带完整变化，宿主不保存来源级筛选状态，也不需要 `setFilter` 端点。
 *
 * 协议里的 `state` 与 `value` 都使用同一个带类型字段的对象：
 * `{select}`、`{text}`、`{checkBox}`、`{triState}`、`{sort:{index,ascending}}`。
 */
internal object Filters {

    /** 输出筛选描述；结构由 `/v1/filters` 端点消费。 */
    fun describe(hostSource: HostSource): JsonArray =
        buildJsonArray {
            filtersOf(hostSource).forEach { add(describe(it)) }
        }

    /** 用请求携带的位置路径与值重建筛选列表；路径或类型不匹配时返回参数错误。 */
    fun apply(hostSource: HostSource, changes: JsonArray?): FilterList {
        val filterList = filtersOf(hostSource)
        changes?.forEach { element ->
            val change = element as? JsonObject ?: throw IllegalArgumentException("筛选状态必须是对象")
            val positions = change["positions"]?.jsonArray?.map { position(it) }
                ?: throw IllegalArgumentException("筛选位置不能为空")
            val value = change["value"] as? JsonObject ?: throw IllegalArgumentException("筛选值必须是对象")
            applyAt(filterList, positions, value)
        }
        return filterList
    }

    private fun filtersOf(hostSource: HostSource): FilterList {
        val source = hostSource.source as? Source ?: error("来源实现不合法")
        return source.getFilterList()
    }

    private fun describe(filter: Filter<*>): JsonObject =
        when (filter) {
            is Filter.Header -> buildJsonObject {
                put("type", "header")
                put("name", filter.name)
            }

            is Filter.Separator -> buildJsonObject {
                put("type", "separator")
            }

            is Filter.Select<*> -> buildJsonObject {
                put("type", "select")
                put("name", filter.name)
                put("values", textArray(filter.values.map { it.toString() }))
                put("state", buildJsonObject { put("select", filter.state) })
            }

            is Filter.Text -> buildJsonObject {
                put("type", "text")
                put("name", filter.name)
                put("state", buildJsonObject { put("text", filter.state) })
            }

            is Filter.CheckBox -> buildJsonObject {
                put("type", "checkbox")
                put("name", filter.name)
                put("state", buildJsonObject { put("checkBox", filter.state) })
            }

            is Filter.TriState -> buildJsonObject {
                put("type", "tristate")
                put("name", filter.name)
                put("state", buildJsonObject { put("triState", filter.state) })
            }

            is Filter.Group<*> -> buildJsonObject {
                put("type", "group")
                put("name", filter.name)
                put(
                    "items",
                    buildJsonArray {
                        filter.state.forEach { add(describe(it as Filter<*>)) }
                    },
                )
            }

            is Filter.Sort -> buildJsonObject {
                put("type", "sort")
                put("name", filter.name)
                put("values", textArray(filter.values.toList()))
                put(
                    "state",
                    filter.state?.let { selection ->
                        buildJsonObject {
                            put(
                                "sort",
                                buildJsonObject {
                                    put("index", selection.index)
                                    put("ascending", selection.ascending)
                                },
                            )
                        }
                    } ?: JsonNull,
                )
            }
        }

    private fun applyAt(
        filters: List<Filter<*>>,
        positions: List<Int>,
        value: JsonObject,
    ) {
        if (positions.isEmpty()) throw IllegalArgumentException("筛选位置不能为空")
        val index = positions.first()
        if (index < 0) throw IllegalArgumentException("筛选位置无效")
        val filter = filters.getOrNull(index) ?: throw IllegalArgumentException("筛选位置无效")
        if (positions.size > 1) {
            val group = filter as? Filter.Group<*> ?: throw IllegalArgumentException("筛选路径无效")
            @Suppress("UNCHECKED_CAST")
            applyAt(group.state as List<Filter<*>>, positions.drop(1), value)
            return
        }
        when (filter) {
            is Filter.Select<*> -> {
                val state = value.intValue("select")
                if (state !in filter.values.indices) throw IllegalArgumentException("下拉筛选值超出范围")
                filter.state = state
            }

            is Filter.Text -> filter.state = value.stringValue("text")

            is Filter.CheckBox -> filter.state = value.booleanValue("checkBox")

            is Filter.TriState -> {
                val state = value.intValue("triState")
                if (state !in 0..2) throw IllegalArgumentException("三态筛选值无效")
                filter.state = state
            }

            is Filter.Sort -> {
                val sort = value["sort"] as? JsonObject ?: throw IllegalArgumentException("排序筛选值必须是对象")
                val sortIndex = sort["index"]?.intValue("排序序号") ?: throw IllegalArgumentException("排序筛选缺少序号")
                if (sortIndex < 0) throw IllegalArgumentException("排序序号无效")
                val ascending = sort["ascending"]?.booleanValue("排序方向")
                    ?: throw IllegalArgumentException("排序筛选缺少方向")
                filter.state = Filter.Sort.Selection(sortIndex, ascending)
            }

            is Filter.Header, is Filter.Separator ->
                throw IllegalArgumentException("标题与分隔线不接受筛选值")

            is Filter.Group<*> ->
                throw IllegalArgumentException("分组筛选需要子位置")
        }
    }

    private fun position(element: JsonElement): Int {
        val value = element.jsonPrimitive.intOrNull ?: throw IllegalArgumentException("筛选位置必须是整数")
        if (value < 0) throw IllegalArgumentException("筛选位置无效")
        return value
    }

    private fun JsonObject.intValue(field: String): Int =
        this[field]?.jsonPrimitive?.intOrNull ?: throw IllegalArgumentException("缺少整数筛选值 $field")

    private fun JsonObject.stringValue(field: String): String {
        val value = this[field] as? JsonPrimitive ?: throw IllegalArgumentException("缺少字符串筛选值 $field")
        if (!value.isString) throw IllegalArgumentException("$field 必须是字符串")
        return value.content
    }

    private fun JsonObject.booleanValue(field: String): Boolean =
        this[field]?.jsonPrimitive?.booleanOrNull ?: throw IllegalArgumentException("缺少布尔筛选值 $field")

    private fun JsonElement.intValue(label: String): Int =
        jsonPrimitive.intOrNull ?: throw IllegalArgumentException("$label 必须是整数")

    private fun JsonElement.booleanValue(label: String): Boolean =
        jsonPrimitive.booleanOrNull ?: throw IllegalArgumentException("$label 必须是布尔值")

    private fun textArray(values: List<String>): JsonArray =
        buildJsonArray { values.forEach { add(JsonPrimitive(it)) } }
}
