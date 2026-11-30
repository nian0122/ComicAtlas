package eu.kanade.tachiyomi.source

import android.app.Application
import android.content.Context
import android.content.SharedPreferences
import androidx.preference.PreferenceScreen
import uy.kohesive.injekt.Injekt
import uy.kohesive.injekt.api.get

/** 声明可通过偏好设置配置的来源。 */
interface ConfigurableSource : Source {

    fun setupPreferenceScreen(screen: PreferenceScreen)

    /** 与 Mihon 扩展库保持同名默认实现，供扩展直接读取设置。 */
    fun getSourcePreferences(): SharedPreferences =
        Injekt.get<Application>().getSharedPreferences("source_$id", Context.MODE_PRIVATE)
}

/** 旧版扩展库使用的扩展函数；新代码直接实现 getSourcePreferences。 */
fun ConfigurableSource.sourcePreferences(): SharedPreferences = getSourcePreferences()
