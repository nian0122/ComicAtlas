package comicatlas.cloudstream

import kotlinx.coroutines.InternalCoroutinesApi
import kotlinx.coroutines.MainCoroutineDispatcher
import kotlinx.coroutines.internal.MainDispatcherFactory
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicInteger
import kotlin.coroutines.CoroutineContext

/**
 * 无界面守护进程对 `Dispatchers.Main` 的替代方案：固定到一个单线程守护执行器，不依赖 JavaFX/Android 工具箱。
 * 通过 `META-INF/services/kotlinx.coroutines.internal.MainDispatcherFactory` 注册。
 * 仅承接协程主调度器；若扩展直接依赖 JavaFX/Android UI 控件，仍需要对应运行环境并在实测中单独记录。
 */
@OptIn(InternalCoroutinesApi::class)
class HeadlessMainDispatcherFactory : MainDispatcherFactory {
    override val loadPriority: Int get() = 0

    override fun createDispatcher(allFactories: List<MainDispatcherFactory>): MainCoroutineDispatcher =
        HeadlessMainDispatcher

    override fun hintOnError(): String? = null
}

@OptIn(InternalCoroutinesApi::class)
internal object HeadlessMainDispatcher : MainCoroutineDispatcher() {
    private val threadIds = AtomicInteger()
    private val executor = Executors.newSingleThreadExecutor { runnable ->
        Thread(runnable, "cloudstream-main-${threadIds.incrementAndGet()}").apply { isDaemon = true }
    }

    override val immediate: MainCoroutineDispatcher get() = this

    override fun dispatch(context: CoroutineContext, block: Runnable) {
        executor.execute(block)
    }

    override fun toString(): String = "cloudstream-main"
}
