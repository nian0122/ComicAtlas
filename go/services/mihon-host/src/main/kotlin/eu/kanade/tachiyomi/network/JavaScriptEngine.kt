package eu.kanade.tachiyomi.network

import android.content.Context
import app.cash.quickjs.QuickJs

/**
 * 扩展兼容面的 JavaScript 执行入口。
 *
 * 与扩展直接调用 QuickJs 共用同一引擎，每次执行独立创建并关闭上下文。
 */
class JavaScriptEngine(
    @Suppress("UNUSED_PARAMETER") context: Context,
) {
    @Suppress("UNCHECKED_CAST")
    suspend fun <T> evaluate(script: String): T = QuickJs.create().use { it.evaluate(script) as T }
}
