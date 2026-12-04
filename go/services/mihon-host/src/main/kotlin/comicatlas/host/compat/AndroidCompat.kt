@file:OptIn(kotlinx.serialization.ExperimentalSerializationApi::class)

package comicatlas.host.compat

import android.app.Application
import eu.kanade.tachiyomi.network.HostUserAgent
import eu.kanade.tachiyomi.network.JavaScriptEngine
import eu.kanade.tachiyomi.network.NetworkHelper
import kotlinx.serialization.json.Json
import kotlinx.serialization.protobuf.ProtoBuf
import nl.adaptivity.xmlutil.XmlDeclMode
import nl.adaptivity.xmlutil.core.XmlVersion
import nl.adaptivity.xmlutil.serialization.XML
import org.koin.core.context.startKoin
import org.koin.dsl.module
import org.koin.mp.KoinPlatformTools
import java.io.File

/**
 * 宿主运行兼容面：按 Suwayomi 的扩展运行依赖注册单例。
 *
 * 扩展通过 Injekt 取依赖，宿主用 injekt-koin 把 Injekt 调用桥接到 Koin，
 * 注册项与 Suwayomi AppModule 保持一致：Application、NetworkHelper、
 * JavaScriptEngine、Json、XML、ProtoBuf。Json 必须忽略未知键且不输出显式
 * null，新版 Keiyoushi 扩展会在解析 JSON 的静态初始化里直接取用。
 */
object AndroidRuntime {

    @Volatile
    private var application: Application? = null

    fun install(dataDirectory: File): Application {
        application?.let { return it }
        synchronized(this) {
            application?.let { return it }
            val app = Application(File(dataDirectory, "cache").apply { mkdirs() })
            System.setProperty("http.agent", HostUserAgent.DEFAULT)
            if (KoinPlatformTools.defaultContext().getOrNull() == null) {
                startKoin { modules(runtimeModule(app)) }
            }
            application = app
            return app
        }
    }

    /** 与 Suwayomi AppModule 相同的扩展运行依赖；新增类型先在这里注册再暴露给扩展。 */
    private fun runtimeModule(app: Application) = module {
        single<Application> { app }
        single { NetworkHelper(app) }
        single { JavaScriptEngine(app) }
        single<Json> {
            Json {
                ignoreUnknownKeys = true
                explicitNulls = false
            }
        }
        single<XML> {
            XML.v1 {
                policy {
                    ignoreUnknownChildren()
                    autoPolymorphic = true
                }
                xmlDeclMode = XmlDeclMode.Charset
                xmlVersion = XmlVersion.XML10
                setIndent(2)
            }
        }
        single<ProtoBuf> { ProtoBuf }
    }
}
