/*
 * 来源说明：本文件复制并最小修改自 Stream Goat（GPL-3.0，提交 d90b091c9d9143c9ebc6a96c787881391cf28a3c）的
 * app/src/main/kotlin/com/lagradost/cloudstream3/linux/PluginClassLoader.kt，
 * 许可与版权声明见 services/cloudstream-host/LICENSE、THIRD_PARTY_NOTICES.md 与 TRADEMARK.md。
 * 修改说明：仅把包名从 com.lagradost.cloudstream3.linux 改为 comicatlas.cloudstream，并补充本来源头；
 * AndroidStubLoader、PluginClassLoader、ComposeStable 的类加载与字节码补丁行为保持不变。
 */
package comicatlas.cloudstream

import org.objectweb.asm.ClassReader
import org.objectweb.asm.ClassWriter
import org.objectweb.asm.Opcodes
import org.objectweb.asm.tree.ClassNode
import java.io.File
import java.net.URLClassLoader
import java.util.zip.ZipFile

/**
 * 所有插件类加载器的父级兜底。插件实际用到的 Android/应用类由 android-shim 提供；
 * 其余 Android 包下的类型（Fragment、View、R 类等）在这里生成空占位类，
 * 让引用了设置页 UI 类型的扩展仍能加载并运行其 MainAPI；真正调用占位类时会按预期失败。
 */
object AndroidStubLoader : ClassLoader("android-stubs", AndroidStubLoader::class.java.classLoader) {
    private val stubPrefixes = listOf("android.", "androidx.", "com.google.android.", "dalvik.", "com.lagradost.cloudstream3.")
    private val interfaceHints = listOf("Listener", "Callback", "Watcher", "Observer", "Provider\$Factory")

    val generated = sortedSetOf<String>()

    override fun findClass(name: String): Class<*> {
        if (stubPrefixes.none { name.startsWith(it) }) throw ClassNotFoundException(name)
        val isInterface = interfaceHints.any { name.substringAfterLast('.').contains(it) }
        val writer = ClassWriter(0)
        val internal = name.replace('.', '/')
        if (isInterface) {
            writer.visit(Opcodes.V11, Opcodes.ACC_PUBLIC or Opcodes.ACC_INTERFACE or Opcodes.ACC_ABSTRACT,
                internal, null, "java/lang/Object", null)
        } else {
            writer.visit(Opcodes.V11, Opcodes.ACC_PUBLIC, internal, null, "java/lang/Object", null)
            writer.visitMethod(Opcodes.ACC_PUBLIC, "<init>", "()V", null, null).apply {
                visitCode()
                visitVarInsn(Opcodes.ALOAD, 0)
                visitMethodInsn(Opcodes.INVOKESPECIAL, "java/lang/Object", "<init>", "()V", false)
                visitInsn(Opcodes.RETURN)
                visitMaxs(1, 1)
                visitEnd()
            }
        }
        writer.visitEnd()
        val bytes = writer.toByteArray()
        synchronized(generated) { generated += name }
        return defineClass(name, bytes, 0, bytes.size)
    }
}

/**
 * 每个插件一个类加载器，对应上游 Android 的每个 .cs3 一个 PathClassLoader。
 * 查找顺序：宿主（cs-library + android-shim）→ 插件自身类 → 生成的 Android 占位类。
 */
class PluginClassLoader(val jar: File, val original: File) :
    URLClassLoader(
        "plugin:${original.name}",
        listOfNotNull(jar, original.takeIf { it != jar }).map { it.toURI().toURL() }.toTypedArray(),
        PluginClassLoader::class.java.classLoader,
    ) {

    /**
     * 翻译后的 JAR 只打开一次并在 [close] 中关闭。不用 url.openStream()：它会在 JVM 级缓存里保持打开，
     * close() 关不到，Windows 上无法替换或删除插件包；也不能每个类新建连接：缓存文件被清理后，
     * 尚未加载的类会全部失败。
     */
    private var own: java.util.jar.JarFile? = null
    private var closed = false
    private val ownLock = Any()

    private fun ownBytes(path: String): ByteArray? = synchronized(ownLock) {
        if (closed) return null
        val j = own ?: runCatching { java.util.jar.JarFile(jar) }.getOrNull()?.also { own = it } ?: return null
        runCatching { j.getJarEntry(path)?.let { e -> j.getInputStream(e).use { it.readBytes() } } }.getOrNull()
    }

    override fun close() {
        try { super.close() } finally { synchronized(ownLock) { closed = true; runCatching { own?.close() }; own = null } }
    }

    override fun findClass(name: String): Class<*> {
        val path = name.replace('.', '/') + ".class"
        // 不在 JAR 中（或读取失败）：走加载器自身查找（JAR 已打开），再退回 Android 占位类。
        val bytes = ownBytes(path)
            ?: return try { super.findClass(name) } catch (e: ClassNotFoundException) { AndroidStubLoader.loadClass(name) }
        // 大多数类原样加载；只有读取 Compose 的 $stable 字段的类才需要打补丁。
        if (!ComposeStable.mentions(bytes)) return super.findClass(name)
        val patched = ComposeStable.patch(bytes) { owner -> findResource("$owner.class") != null }
        val pkg = name.substringBeforeLast('.', "")
        if (pkg.isNotEmpty() && getDefinedPackage(pkg) == null) runCatching { definePackage(pkg, null, null, null, null, null, null, null) }
        return defineClass(name, patched, 0, patched.size, java.security.CodeSource(jar.toURI().toURL(), null as Array<java.security.CodeSigner>?))
    }

    /** 与 gradle 插件 CompileDexTask 写 manifest.json 时相同的检测方式。 */
    fun findAnnotatedPluginClass(): String? = ZipFile(jar).use { zip ->
        zip.entries().asSequence().filter { it.name.endsWith(".class") }.firstNotNullOfOrNull { entry ->
            val node = ClassNode()
            ClassReader(zip.getInputStream(entry).readBytes()).accept(node, ClassReader.SKIP_CODE)
            val annotations = node.visibleAnnotations.orEmpty() + node.invisibleAnnotations.orEmpty()
            node.name.replace('/', '.').takeIf {
                annotations.any { a -> a.desc == "Lcom/lagradost/cloudstream3/plugins/CloudstreamPlugin;" }
            }
        }
    }
}

/**
 * 用 Jetpack Compose 构建的扩展会读取被继承类上的隐藏 `$stable` 字段（Compose 的稳定性标记），
 * 例如 `Plugin.$stable`。宿主侧的 Plugin/MainAPI 不是 Compose 编译的，没有这个字段，
 * 扩展会因 "does not have member field 'int $stable'" 加载失败。这里把读取非扩展自身类的
 * `$stable` 改为常量 0（“稳定”），这正是 Compose 会用它做的事；本宿主并不运行 Compose。
 */
object ComposeStable {
    private val marker = "\$stable".toByteArray()

    fun mentions(bytes: ByteArray): Boolean {
        outer@ for (i in 0..bytes.size - marker.size) {
            for (j in marker.indices) if (bytes[i + j] != marker[j]) continue@outer
            return true
        }
        return false
    }

    /** [own] 判断某内部类名是否属于扩展自身。 */
    fun patch(bytes: ByteArray, own: (String) -> Boolean): ByteArray {
        val reader = ClassReader(bytes)
        val writer = ClassWriter(reader, 0)
        reader.accept(object : org.objectweb.asm.ClassVisitor(Opcodes.ASM9, writer) {
            override fun visitMethod(access: Int, name: String?, descriptor: String?, signature: String?, exceptions: Array<out String>?) =
                object : org.objectweb.asm.MethodVisitor(Opcodes.ASM9, super.visitMethod(access, name, descriptor, signature, exceptions)) {
                    override fun visitFieldInsn(opcode: Int, owner: String, fieldName: String, fieldDescriptor: String) {
                        if (opcode == Opcodes.GETSTATIC && fieldName == "\$stable" && fieldDescriptor == "I" && !own(owner)) {
                            super.visitInsn(Opcodes.ICONST_0)
                        } else super.visitFieldInsn(opcode, owner, fieldName, fieldDescriptor)
                    }
                }
        }, 0)
        return writer.toByteArray()
    }
}
