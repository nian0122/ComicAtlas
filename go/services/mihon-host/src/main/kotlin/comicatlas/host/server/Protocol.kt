package comicatlas.host.server

import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive

/** 宿主协议的 JSON 编解码；协议版本变化时递增 VERSION。 */
internal object Protocol {

    const val VERSION = 5

    private val json = Json { ignoreUnknownKeys = true }

    fun objectOf(vararg members: Pair<String, String>): String =
        members.joinToString(separator = ",", prefix = "{", postfix = "}") { (name, value) -> "${string(name)}:$value" }

    fun arrayOf(values: List<String>): String = values.joinToString(separator = ",", prefix = "[", postfix = "]")

    fun string(value: String): String = buildString(value.length + 2) {
        append('"')
        for (character in value) {
            when (character) {
                '"' -> append("\\\"")
                '\\' -> append("\\\\")
                '\n' -> append("\\n")
                '\r' -> append("\\r")
                '\t' -> append("\\t")
                else -> if (character < ' ') append("\\u%04x".format(character.code)) else append(character)
            }
        }
        append('"')
    }

    fun error(code: String, message: String): String =
        objectOf("error" to objectOf("code" to string(code), "message" to string(message)))

    fun request(body: String): JsonObject = json.parseToJsonElement(body).jsonObject
}

/** 读取可选字符串字段；缺失或非字符串返回 null。 */
internal fun JsonObject.text(name: String): String? = this[name]?.jsonPrimitive?.contentOrNull

/** 读取整数分页字段；缺失时使用默认值。 */
internal fun JsonObject.integer(name: String, fallback: Int = 1): Int = this[name]?.jsonPrimitive?.intOrNull ?: fallback
