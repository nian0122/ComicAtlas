/*
 * 来源说明：本文件依据 Stream Goat（GPL-3.0，提交 d90b091c9d9143c9ebc6a96c787881391cf28a3c）的
 * app/src/main/kotlin/com/lagradost/cloudstream3/linux/Platform.kt 与 Os.kt 的启动约定改写，
 * 许可与版权声明见 services/cloudstream-host/LICENSE、THIRD_PARTY_NOTICES.md 与 TRADEMARK.md。
 * 修改说明：数据目录只取宿主显式传入的 --data-dir；将 cloudstream.home 固定到该目录，
 * 不探测、不迁移也不写入用户真实的 APPDATA/XDG 目录。
 */
package comicatlas.cloudstream

import android.content.Context
import androidx.appcompat.app.AppCompatActivity
import com.lagradost.cloudstream3.CloudStreamApp
import com.lagradost.cloudstream3.CommonActivity
import java.io.File

/** 为扩展准备唯一的 Android 风格 Context，并把上游静态入口指向它。 */
object PlatformBoot {
    @Volatile
    private var current: Context? = null

    val context: Context
        get() = current ?: error("宿主上下文尚未初始化")

    /**
     * 初始化扩展到数据目录的映射。宿主正常运行时每个进程只调用一次；
     * 重复调用且目录相同时复用，目录变化（仅测试隔离需要）时重新创建 Context。
     */
    @Synchronized
    fun init(dataDir: File, envHome: String? = System.getenv("CLOUDSTREAM_HOME")): Context {
        val dir = dataDir.toPath().toAbsolutePath().normalize().toFile()
        // 进程环境变量无法在 JVM 内可靠删除；显式拒绝与 --data-dir 不一致的 CLOUDSTREAM_HOME，
        // 防止扩展或上游代码直接读取环境变量而绕开固定数据目录。
        if (!envHome.isNullOrBlank()) {
            val envPath = runCatching { File(envHome).toPath().toAbsolutePath().normalize() }.getOrNull()
            val same = envPath == dir.toPath() || (
                envPath != null && dir.isDirectory &&
                    runCatching { envPath.toRealPath() }.getOrNull() == runCatching { dir.toPath().toRealPath() }.getOrNull()
                )
            if (!same) throw IllegalStateException("CLOUDSTREAM_HOME 与 --data-dir 不一致，拒绝启动")
        }
        // 每次初始化都重新固定系统属性，覆盖任何指向别处的旧值（即使复用已创建的 Context）。
        System.setProperty("cloudstream.home", dir.absolutePath)
        current?.takeIf { it.dataDir == dir }?.let { return it }
        if (!dir.isDirectory && !dir.mkdirs()) error("数据目录不可用")
        val context = AppCompatActivity(dir)
        CloudStreamApp.context = context
        CommonActivity.activity = context
        current = context
        return context
    }
}
