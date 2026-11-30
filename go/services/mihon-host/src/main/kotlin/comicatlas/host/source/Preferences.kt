package comicatlas.host.source

import android.content.Context
import android.content.SharedPreferences
import androidx.preference.CheckBoxPreference
import androidx.preference.EditTextPreference
import androidx.preference.ListPreference
import androidx.preference.MultiSelectListPreference
import androidx.preference.Preference
import androidx.preference.PreferenceScreen
import androidx.preference.SwitchPreferenceCompat
import androidx.preference.TwoStatePreference
import comicatlas.host.compat.AndroidRuntime
import comicatlas.host.server.HostSource
import comicatlas.host.server.Protocol
import eu.kanade.tachiyomi.source.ConfigurableSource
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonArray
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.buildJsonArray
import kotlinx.serialization.json.buildJsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import java.io.File
import java.util.concurrent.ConcurrentHashMap

/**
 * 来源偏好：宿主按来源 ID 读写自己的私有 JSON，扩展通过 ConfigurableSource
 * 直接读取 SharedPreferences。Go 只代理展示与写入，不保存偏好副本。
 */
internal class Preferences(private val dataDirectory: File) {

    private val json = Json { ignoreUnknownKeys = true }
    private val loaded = ConcurrentHashMap<Long, Boolean>()
    private val lock = Any()

    /** 在调用扩展前载入已保存偏好；非可配置来源直接跳过。 */
    fun ensure(source: HostSource) {
        if (source.source !is ConfigurableSource) return
        if (loaded.containsKey(source.id)) return
        synchronized(lock) {
            if (loaded.containsKey(source.id)) return
            load(source)
            loaded[source.id] = true
        }
    }

    /** 应用一组值并持久化；值必须与扩展声明的控件类型一致。 */
    fun apply(source: HostSource, values: Map<String, Any?>) {
        ensure(source)
        val definitions = screenOf(source).preferences
            .mapNotNull { preference -> preference.key?.let { key -> key to preference } }
            .toMap()
        values.forEach { (key, value) ->
            val preference = definitions[key] ?: throw IllegalArgumentException("未知偏好键")
            require(matches(preference, value)) { "偏好值类型不匹配" }
        }
        val editor = preferences(source).edit()
        values.forEach { (key, value) ->
            when (value) {
                is Boolean -> editor.putBoolean(key, value)
                is String -> editor.putString(key, value)
                is List<*> -> editor.putStringSet(key, value.mapNotNull { it?.toString() }.toSet())
            }
        }
        editor.apply()
        save(source.id, preferences(source))
    }

    /** 生成协议描述；不支持偏好的来源返回空列表。 */
    fun describe(source: HostSource): List<String> {
        ensure(source)
        if (source.source !is ConfigurableSource) return emptyList()
        return screenOf(source).preferences.mapNotNull(::describePreference)
    }

    private fun screenOf(source: HostSource): PreferenceScreen {
        val configurable = source.source as ConfigurableSource
        val screen = PreferenceScreen(AndroidRuntime.install(dataDirectory))
        screen.setSharedPreferences(preferences(source))
        configurable.setupPreferenceScreen(screen)
        return screen
    }

    private fun matches(preference: Preference, value: Any?): Boolean = when (preference) {
        is MultiSelectListPreference -> value is List<*> && value.all { it is String }
        is TwoStatePreference -> value is Boolean
        is ListPreference, is EditTextPreference -> value is String
        else -> false
    }

    /** 解析请求里的 values；null 表示只读请求，非法类型抛出 IllegalArgumentException。 */
    fun valuesOf(element: JsonObject?): Map<String, Any?>? {
        if (element == null) return null
        require(element.size <= 200) { "偏好项过多" }
        return element.mapValues { (key, value) ->
            require(key.length in 1..200) { "偏好键无效" }
            when (value) {
                is JsonPrimitive -> {
                    if (value.isString) {
                        val text = value.content
                        require(text.length <= 2000) { "偏好值过长" }
                        text
                    } else {
                        value.booleanOrNull ?: throw IllegalArgumentException("偏好值类型不支持")
                    }
                }

                is JsonArray -> {
                    require(value.size <= 200) { "偏好值过多" }
                    value.map { item -> item.jsonPrimitive.contentOrNull ?: throw IllegalArgumentException("偏好值类型不支持") }
                }

                else -> throw IllegalArgumentException("偏好值类型不支持")
            }
        }
    }

    private fun load(source: HostSource) {
        val file = file(source.id)
        if (!file.isFile) return
        try {
            val root = json.parseToJsonElement(file.readText()).jsonObject
            val editor = preferences(source).edit()
            root.forEach { (key, value) ->
                when (value) {
                    is JsonPrimitive -> when {
                        value.isString -> editor.putString(key, value.content)
                        value.booleanOrNull != null -> editor.putBoolean(key, value.booleanOrNull!!)
                    }

                    is JsonArray -> editor.putStringSet(key, value.mapNotNull { it.jsonPrimitive.contentOrNull }.toSet())
                    else -> Unit
                }
            }
            editor.apply()
        } catch (_: Exception) {
            // 损坏的偏好文件按默认值继续，避免来源整体不可用。
        }
    }

    private fun save(sourceId: Long, preferences: SharedPreferences) {
        val root = buildJsonObject {
            preferences.all.forEach { (key, value) ->
                when (value) {
                    is Boolean -> put(key, JsonPrimitive(value))
                    is String -> put(key, JsonPrimitive(value))
                    is Set<*> -> put(key, buildJsonArray { value.forEach { add(JsonPrimitive(it.toString())) } })
                    else -> Unit
                }
            }
        }
        val directory = File(dataDirectory, "preferences").apply { mkdirs() }
        val target = File(directory, "$sourceId.json")
        val temporary = File(directory, "$sourceId.json.tmp")
        temporary.writeText(root.toString())
        if (!temporary.renameTo(target)) {
            target.delete()
            temporary.renameTo(target)
        }
    }

    private fun file(sourceId: Long): File = File(File(dataDirectory, "preferences"), "$sourceId.json")

    private fun preferences(source: HostSource): SharedPreferences =
        AndroidRuntime.install(dataDirectory).getSharedPreferences("source_${source.id}", Context.MODE_PRIVATE)

    private fun describePreference(preference: Preference): String? {
        if (preference is PreferenceScreen) return null
        val parts = mutableListOf<Pair<String, String>>()
        fun put(name: String, value: String) {
            parts += name to value
        }

        fun common() {
            put("key", Protocol.string(preference.key.orEmpty()))
            put("title", Protocol.string(preference.title?.toString().orEmpty()))
            put("summary", Protocol.string(preference.summary?.toString().orEmpty()))
            put("enabled", preference.isEnabled.toString())
            put("visible", preference.isVisible.toString())
        }

        when (preference) {
            is SwitchPreferenceCompat -> {
                put("type", Protocol.string("switch"))
                common()
                put("value", preference.isChecked.toString())
                put("default", ((preference.defaultValue as? Boolean) ?: false).toString())
            }

            is CheckBoxPreference -> {
                put("type", Protocol.string("checkbox"))
                common()
                put("value", preference.isChecked.toString())
                put("default", ((preference.defaultValue as? Boolean) ?: false).toString())
            }

            is ListPreference -> {
                put("type", Protocol.string("list"))
                common()
                put("value", Protocol.string(preference.value.orEmpty()))
                put("default", Protocol.string((preference.defaultValue as? String).orEmpty()))
                put("entries", stringArray(preference.entries))
                put("entryValues", stringArray(preference.entryValues))
            }

            is EditTextPreference -> {
                put("type", Protocol.string("text"))
                common()
                put("value", Protocol.string(preference.text.orEmpty()))
                put("default", Protocol.string((preference.defaultValue as? String).orEmpty()))
                put("dialogTitle", Protocol.string(preference.dialogTitle?.toString().orEmpty()))
                put("dialogMessage", Protocol.string(preference.dialogMessage?.toString().orEmpty()))
            }

            is MultiSelectListPreference -> {
                put("type", Protocol.string("multiSelect"))
                common()
                put("value", stringArray(preference.values.toTypedArray()))
                put("default", stringArray((preference.defaultValue as? Set<*>)?.map { it.toString() }?.toTypedArray()))
                put("entries", stringArray(preference.entries))
                put("entryValues", stringArray(preference.entryValues))
                put("dialogTitle", Protocol.string(preference.dialogTitle?.toString().orEmpty()))
                put("dialogMessage", Protocol.string(preference.dialogMessage?.toString().orEmpty()))
            }

            is TwoStatePreference -> {
                put("type", Protocol.string("switch"))
                common()
                put("value", preference.isChecked.toString())
                put("default", ((preference.defaultValue as? Boolean) ?: false).toString())
            }

            else -> {
                val title = preference.title?.toString().orEmpty()
                val summary = preference.summary?.toString().orEmpty()
                if (title.isBlank() && summary.isBlank()) return null
                put("type", Protocol.string("info"))
                common()
            }
        }
        return Protocol.objectOf(*parts.toTypedArray())
    }

    private fun stringArray(values: Array<out CharSequence>?): String =
        Protocol.arrayOf((values ?: emptyArray()).map { Protocol.string(it.toString()) })
}
