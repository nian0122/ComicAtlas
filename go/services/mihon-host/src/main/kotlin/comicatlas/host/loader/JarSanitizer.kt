package comicatlas.host.loader

import org.objectweb.asm.ClassReader
import org.objectweb.asm.ClassWriter
import org.objectweb.asm.Opcodes
import org.objectweb.asm.Type
import org.objectweb.asm.tree.AbstractInsnNode
import org.objectweb.asm.tree.ClassNode
import org.objectweb.asm.tree.FieldInsnNode
import org.objectweb.asm.tree.InsnNode
import org.objectweb.asm.tree.MethodInsnNode
import org.objectweb.asm.tree.MethodNode
import org.objectweb.asm.tree.TypeInsnNode
import org.objectweb.asm.tree.VarInsnNode
import java.io.File
import java.util.jar.JarEntry
import java.util.jar.JarOutputStream
import java.util.zip.ZipFile

/**
 * dex2jar 对 R8 产物有两处会生成 HotSpot 无法校验的字节码：
 * - R8 删除空类的构造器后，dex 直接调用祖先构造器，dex2jar 原样翻译；
 * - `new-instance X; Object.<init>` 中 X 的信息丢失，被翻译成 `new Object`。
 *
 * 另外 dex2jar 不输出 StackMapTable。这里集中修补并重算栈帧。
 */
internal object JarSanitizer {

    fun sanitize(jar: File, constructors: Map<String, List<DexConstructorCall>> = emptyMap()) {
        val entries = readEntries(jar)
        val classes = entries
            .filterKeys { it.endsWith(".class") }
            .mapValues { (_, bytes) -> ClassNode().also { ClassReader(bytes).accept(it, 0) } }
        val byInternalName = classes.values.associateBy { it.name }
        val additions = HashMap<String, MutableList<MethodNode>>()

        classes.values.forEach { ensureConstructor(it, byInternalName) }
        classes.values.forEach { repairSuperConstructor(it, byInternalName) }
        classes.values.forEach { classNode ->
            repairEnumConstants(classNode)
            classNode.methods.forEach {
                repairObjectAllocation(classNode, it, byInternalName, constructors, additions)
            }
            classNode.methods.forEach(::repairMangledKotlinNames)
        }
        // 转发构造器要等所有方法都扫描完再挂到类上，避免边遍历边修改方法表。
        additions.forEach { (name, methods) -> byInternalName.getValue(name).methods.addAll(methods) }

        val temporary = File(jar.parentFile, "${jar.name}.tmp")
        JarOutputStream(temporary.outputStream()).use { output ->
            for ((name, content) in entries) {
                val bytes = if (name.endsWith(".class")) {
                    val writer = FrameClassWriter(byInternalName)
                    classes.getValue(name).accept(writer)
                    writer.toByteArray()
                } else {
                    content
                }
                output.putNextEntry(JarEntry(name))
                output.write(bytes)
                output.closeEntry()
            }
        }
        if (!jar.delete() || !temporary.renameTo(jar)) {
            temporary.delete()
            error("无法替换转换后的 JAR: ${jar.name}")
        }
    }

    private fun readEntries(jar: File): LinkedHashMap<String, ByteArray> {
        val entries = LinkedHashMap<String, ByteArray>()
        ZipFile(jar).use { zip ->
            val iterator = zip.entries()
            while (iterator.hasMoreElements()) {
                val entry = iterator.nextElement()
                if (entry.isDirectory) continue
                entries[entry.name] = zip.getInputStream(entry).use { it.readBytes() }
            }
        }
        return entries
    }

    private fun ensureConstructor(node: ClassNode, classes: Map<String, ClassNode>) {
        if ((node.access and Opcodes.ACC_INTERFACE) != 0) return
        if (node.methods.any { it.name == "<init>" }) return
        val superName = node.superName ?: return
        // 父类没有可访问的无参构造器时不能补默认构造器，否则会产出非法字节码；
        // 此时保持原样，由后续真正实例化该类的调用显式失败。
        if (!superHasNoArgConstructor(superName, classes)) return
        node.methods.add(defaultConstructor(node))
    }

    /** R8 内联枚举构造器后，dex2jar 把常量错误还原为直接实例化 Enum。 */
    private fun repairEnumConstants(node: ClassNode) {
        if (node.access and Opcodes.ACC_ENUM == 0 || node.superName != "java/lang/Enum") return
        val init = node.methods.firstOrNull { it.name == "<clinit>" } ?: return
        val signature = "(Ljava/lang/String;I)V"
        val allocations = init.instructions.filterIsInstance<TypeInsnNode>()
            .filter { it.opcode == Opcodes.NEW && it.desc == node.superName }
        if (allocations.isEmpty()) return
        val calls = init.instructions.filterIsInstance<MethodInsnNode>().filter {
            it.opcode == Opcodes.INVOKESPECIAL && it.owner == node.superName && it.name == "<init>" && it.desc == signature
        }
        require(allocations.size == calls.size) { "枚举常量构造指令不完整" }
        if (node.methods.none { it.name == "<init>" && it.desc == signature }) {
            val ctor = MethodNode(Opcodes.ACC_PRIVATE, "<init>", signature, null, null)
            ctor.instructions.add(VarInsnNode(Opcodes.ALOAD, 0))
            ctor.instructions.add(VarInsnNode(Opcodes.ALOAD, 1))
            ctor.instructions.add(VarInsnNode(Opcodes.ILOAD, 2))
            ctor.instructions.add(MethodInsnNode(Opcodes.INVOKESPECIAL, node.superName, "<init>", signature, false))
            ctor.instructions.add(InsnNode(Opcodes.RETURN))
            node.methods.add(ctor)
        }
        allocations.forEach { it.desc = node.name }
        calls.forEach { it.owner = node.name }
    }

    private fun superHasNoArgConstructor(superName: String, classes: Map<String, ClassNode>): Boolean {
        classes[superName]?.let { superNode ->
            val constructor = superNode.methods.firstOrNull { it.name == "<init>" && it.desc == "()V" }
                ?: return false
            return (constructor.access and Opcodes.ACC_PRIVATE) == 0
        }
        return try {
            val constructor = Class.forName(superName.replace('/', '.'), false, JarSanitizer::class.java.classLoader)
                .getDeclaredConstructor()
            !java.lang.reflect.Modifier.isPrivate(constructor.modifiers)
        } catch (_: Throwable) {
            false
        }
    }

    private fun defaultConstructor(node: ClassNode): MethodNode {
        val method = MethodNode(Opcodes.ACC_PUBLIC, "<init>", "()V", null, null)
        method.instructions.add(VarInsnNode(Opcodes.ALOAD, 0))
        method.instructions.add(
            MethodInsnNode(
                Opcodes.INVOKESPECIAL,
                node.superName ?: "java/lang/Object",
                "<init>",
                "()V",
                false,
            ),
        )
        method.instructions.add(InsnNode(Opcodes.RETURN))
        return method
    }

    /**
     * dex 允许子类构造器直接调用任意祖先构造器；JVM 只允许直接父类。
     * 仅重写“调用目标确实是当前类祖先”的那条构造器调用，避免把
     * `super(new X())` 里 X 的构造器误判成父类调用。
     */
    private fun repairSuperConstructor(node: ClassNode, classes: Map<String, ClassNode>) {
        val constructor = node.methods.firstOrNull { it.name == "<init>" } ?: return
        val first = constructor.instructions.firstOrNull { it.opcode >= 0 }
        if (first?.opcode != Opcodes.ALOAD || first !is VarInsnNode || first.`var` != 0) return
        val superName = node.superName ?: return
        if (superName == "java/lang/Object") return
        for (instruction in constructor.instructions) {
            if (instruction !is MethodInsnNode ||
                instruction.opcode != Opcodes.INVOKESPECIAL ||
                instruction.name != "<init>"
            ) {
                continue
            }
            if (instruction.owner == node.name || instruction.owner == superName) return
            if (!isStrictAncestor(instruction.owner, superName, classes)) continue
            if (!hasConstructor(superName, instruction.desc, classes)) continue
            instruction.owner = superName
            return
        }
    }

    private fun isStrictAncestor(owner: String, descendant: String, classes: Map<String, ClassNode>): Boolean {
        var current: String? = descendant
        var depth = 0
        while (current != null && depth++ < 64) {
            val next = classes[current]?.superName ?: try {
                Class.forName(current.replace('/', '.'), false, JarSanitizer::class.java.classLoader)
                    .superclass
                    ?.name
                    ?.replace('.', '/')
            } catch (_: Throwable) {
                null
            }
            if (next == owner) return true
            current = next
        }
        return false
    }

    private fun hasConstructor(owner: String, descriptor: String, classes: Map<String, ClassNode>): Boolean {
        classes[owner]?.let { classNode ->
            return classNode.methods.any { it.name == "<init>" && it.desc == descriptor }
        }
        return try {
            Class.forName(owner.replace('/', '.'), false, JarSanitizer::class.java.classLoader)
                .declaredConstructors
                .any { Type.getConstructorDescriptor(it) == descriptor }
        } catch (_: Throwable) {
            false
        }
    }

    /**
     * D8 生成 dex 时会把 Kotlin 成员名里的 `-` 换成 `_`（dex 名称规则不允许连字符），
     * 例如内联类哈希后缀和值类的 `box-impl`/`equals-impl0`。只在宿主类上确实存在
     * 连字符版本时改写，避免误改普通下划线方法。
     */
    private fun repairMangledKotlinNames(method: MethodNode) {
        for (instruction in method.instructions) {
            when (instruction) {
                is MethodInsnNode -> {
                    val replacement = unmangle(instruction.owner, instruction.name, instruction.desc, isMethod = true)
                    if (replacement != null) instruction.name = replacement
                }

                is FieldInsnNode -> {
                    val replacement = unmangle(instruction.owner, instruction.name, instruction.desc, isMethod = false)
                    if (replacement != null) instruction.name = replacement
                }

                else -> Unit
            }
        }
    }

    private fun unmangle(owner: String, name: String, descriptor: String, isMethod: Boolean): String? {
        if (!name.contains('_')) return null
        for (index in name.indices) {
            if (name[index] != '_') continue
            val candidate = name.substring(0, index) + "-" + name.substring(index + 1)
            if (exists(owner, candidate, descriptor, isMethod)) return candidate
        }
        return null
    }

    private fun exists(owner: String, name: String, descriptor: String, isMethod: Boolean): Boolean {
        return try {
            val type = Class.forName(owner.replace('/', '.'), false, JarSanitizer::class.java.classLoader)
            if (isMethod) {
                type.declaredMethods.any { it.name == name && Type.getMethodDescriptor(it) == descriptor }
            } else {
                type.declaredFields.any { it.name == name && Type.getDescriptor(it.type) == descriptor }
            }
        } catch (_: Throwable) {
            false
        }
    }

    /**
     * 按原始 DEX 的构造器调用回填丢失的 `new` 类型。
     *
     * R8 会删除只转发参数的空构造器，把调用方改成直接调用祖先构造器；
     * dex2jar 于是把 `new-instance` 翻译成被调用构造器的类型，得到
     * `new` 抽象祖先或与字段类型不匹配的字节码。DEX 的构造器调用与
     * dex2jar 的 `invokespecial <init>` 一一对应且顺序一致；这里按调用
     * 顺序对齐，用 DEX 记录的接收者分配类型改写 `new` 与构造器调用，
     * 并在分配类缺少对应构造器时补一个只转发给父类的构造器。
     *
     * 构造器自身对 `this` 的初始化调用没有分配类型；Kotlin 会在它之前插入
     * 参数空检查，因此不能靠“方法首条指令是 aload_0”识别。这里同样按 DEX
     * 记录把它改回直接父类，否则 JVM 会拒绝调用更远祖先的构造器。
     */
    private fun repairObjectAllocation(
        node: ClassNode,
        method: MethodNode,
        classes: Map<String, ClassNode>,
        constructors: Map<String, List<DexConstructorCall>>,
        additions: MutableMap<String, MutableList<MethodNode>>,
    ) {
        val calls = constructors[DexConstructorCalls.methodKey(node.name, method.name, method.desc)]
        val initializers = method.instructions.filterIsInstance<MethodInsnNode>()
            .filter { it.opcode == Opcodes.INVOKESPECIAL && it.name == "<init>" }
        if (calls != null && calls.size == initializers.size) {
            val allocations = allocationsByInitializer(method)
            initializers.forEachIndexed { index, initializer ->
                val call = calls[index]
                // 调用目标对得上才说明索引没有错位，否则保持原样。
                if (initializer.owner != call.owner || initializer.desc != call.descriptor) return@forEachIndexed
                if (call.allocation == null) {
                    if (method.name == "<init>") repairThisConstructor(node, initializer, classes, additions)
                    return@forEachIndexed
                }
                if (initializer.owner == call.allocation) return@forEachIndexed
                val allocation = allocations[initializer] ?: return@forEachIndexed
                if (allocation.desc != initializer.owner) return@forEachIndexed
                val target = call.allocation
                if (!isStrictAncestor(initializer.owner, target, classes)) return@forEachIndexed
                val targetClass = classes[target] ?: return@forEachIndexed
                if (targetClass.access and (Opcodes.ACC_INTERFACE or Opcodes.ACC_ABSTRACT) != 0) {
                    return@forEachIndexed
                }
                if (!ensureForwardingConstructor(targetClass, initializer.desc, classes, additions)) {
                    return@forEachIndexed
                }
                allocation.desc = target
                initializer.owner = target
            }
            return
        }
        // 没有可对齐的 DEX 数据时（合成 JAR 或测试），退回使用点推断。
        method.instructions
            .filterIsInstance<TypeInsnNode>()
            .filter { it.opcode == Opcodes.NEW && it.desc == "java/lang/Object" }
            .forEach { repairObjectAllocationInferred(it, classes) }
    }

    /** 把构造器对 `this` 的初始化调用改回直接父类；父类缺少构造器时补转发构造器。 */
    private fun repairThisConstructor(
        node: ClassNode,
        initializer: MethodInsnNode,
        classes: Map<String, ClassNode>,
        additions: MutableMap<String, MutableList<MethodNode>>,
    ) {
        if (initializer.owner == node.name) return
        val superName = node.superName ?: return
        if (initializer.owner == superName) return
        if (!isStrictAncestor(initializer.owner, superName, classes)) return
        val superClass = classes[superName] ?: return
        if (!ensureForwardingConstructor(superClass, initializer.desc, classes, additions)) return
        initializer.owner = superName
    }


    /** 按栈顺序把 `new` 与消费它的构造器调用配对；构造器方法里的 this/super 调用没有对应分配。 */
    private fun allocationsByInitializer(method: MethodNode): Map<MethodInsnNode, TypeInsnNode> {
        val pending = ArrayDeque<TypeInsnNode>()
        val result = HashMap<MethodInsnNode, TypeInsnNode>()
        for (instruction in method.instructions) {
            when {
                instruction is TypeInsnNode && instruction.opcode == Opcodes.NEW ->
                    pending.addLast(instruction)

                instruction is MethodInsnNode &&
                    instruction.opcode == Opcodes.INVOKESPECIAL &&
                    instruction.name == "<init>" &&
                    pending.isNotEmpty() -> result[instruction] = pending.removeLast()
            }
        }
        return result
    }

    /**
     * 分配类缺少该签名的构造器时，补一个只把参数转发给父类构造器的构造器。
     *
     * R8 会把只转发参数的空构造器整条链一起删除，因此父类同样可能没有该构造器；
     * 这里沿扩展类链逐级补齐。JVM 只允许构造器调用直接父类的构造器，不能跳过中间层。
     */
    private fun ensureForwardingConstructor(
        target: ClassNode,
        descriptor: String,
        classes: Map<String, ClassNode>,
        additions: MutableMap<String, MutableList<MethodNode>>,
    ): Boolean {
        if (target.methods.any { it.name == "<init>" && it.desc == descriptor }) return true
        if (additions[target.name]?.any { it.desc == descriptor } == true) return true
        val superName = target.superName ?: return false
        val superClass = classes[superName]
        if (superClass != null) {
            if (!ensureForwardingConstructor(superClass, descriptor, classes, additions)) return false
        } else if (!hasConstructor(superName, descriptor, classes)) {
            return false
        }
        additions.getOrPut(target.name) { mutableListOf() } += forwardingConstructor(superName, descriptor)
        return true
    }

    private fun forwardingConstructor(superName: String, descriptor: String): MethodNode {
        val method = MethodNode(Opcodes.ACC_PUBLIC, "<init>", descriptor, null, null)
        method.instructions.add(VarInsnNode(Opcodes.ALOAD, 0))
        var slot = 1
        for (argument in Type.getArgumentTypes(descriptor)) {
            method.instructions.add(VarInsnNode(argument.getOpcode(Opcodes.ILOAD), slot))
            slot += argument.size
        }
        method.instructions.add(MethodInsnNode(Opcodes.INVOKESPECIAL, superName, "<init>", descriptor, false))
        method.instructions.add(InsnNode(Opcodes.RETURN))
        return method
    }

    private fun repairObjectAllocationInferred(instruction: TypeInsnNode, classes: Map<String, ClassNode>) {
        if (instruction.desc != "java/lang/Object") return
        val duplicate = instruction.next ?: return
        val initializer = duplicate.next ?: return
        if (duplicate.opcode != Opcodes.DUP) return
        if (initializer !is MethodInsnNode ||
            initializer.opcode != Opcodes.INVOKESPECIAL ||
            initializer.owner != "java/lang/Object" ||
            initializer.name != "<init>"
        ) {
            return
        }
        val consumer = initializer.next ?: return
        val allocationType = allocationType(consumer)
            ?: storedAllocationType(consumer, classes)
            ?: return
        if (allocationType.sort != Type.OBJECT ||
            allocationType.internalName == "java/lang/Object"
        ) {
            return
        }
        // 推断结果可能是接口或抽象类；它们不可实例化，不能作为 new 的目标。
        val candidate = classes[allocationType.internalName] ?: return
        if (candidate.access and Opcodes.ACC_INTERFACE != 0 ||
            candidate.access and Opcodes.ACC_ABSTRACT != 0
        ) {
            return
        }
        instruction.desc = allocationType.internalName
        initializer.owner = allocationType.internalName
    }

    /**
     * dex2jar 有时先把丢失类型的实例存入局部变量，再从局部变量装载使用。
     * 此时按该局部变量首次可推断用途的装载点反推分配类型。
     */
    private fun storedAllocationType(consumer: AbstractInsnNode, classes: Map<String, ClassNode>): Type? {
        if (consumer !is VarInsnNode || consumer.opcode != Opcodes.ASTORE) return null
        val local = consumer.`var`
        var cursor = consumer.next
        while (cursor != null) {
            if (cursor is VarInsnNode && cursor.`var` == local) {
                if (cursor.opcode == Opcodes.ASTORE) return null
                if (cursor.opcode == Opcodes.ALOAD) {
                    val next = cursor.next
                    if (next != null) {
                        val inferred = allocationType(next)
                        if (inferred != null &&
                            inferred.sort == Type.OBJECT &&
                            inferred.internalName != "java/lang/Object" &&
                            classes.containsKey(inferred.internalName)
                        ) {
                            return inferred
                        }
                    }
                }
            }
            cursor = cursor.next
        }
        return null
    }

    /**
     * 紧随其后的使用点能反推出被丢失的分配类型：优先字段类型，其次最后参数类型，
     * 最后是调用接收者类型。
     */
    private fun allocationType(consumer: org.objectweb.asm.tree.AbstractInsnNode): Type? {
        return when (consumer) {
            is FieldInsnNode -> {
                if (consumer.opcode != Opcodes.PUTFIELD && consumer.opcode != Opcodes.PUTSTATIC) null
                else Type.getType(consumer.desc)
            }

            is MethodInsnNode -> {
                val arguments = Type.getArgumentTypes(consumer.desc)
                val last = arguments.lastOrNull()
                if (last != null && last.sort == Type.OBJECT && last.internalName != "java/lang/Object") {
                    last
                } else {
                    when (consumer.opcode) {
                        Opcodes.INVOKEVIRTUAL,
                        Opcodes.INVOKEINTERFACE,
                        Opcodes.INVOKESPECIAL,
                        -> Type.getObjectType(consumer.owner)

                        else -> null
                    }
                }
            }

            is TypeInsnNode -> {
                if (consumer.opcode == Opcodes.CHECKCAST) Type.getObjectType(consumer.desc) else null
            }

            else -> null
        }
    }

    /** 根据扩展类型和宿主类型的实际继承关系计算合流点的栈帧。 */
    private class FrameClassWriter(private val classes: Map<String, ClassNode>) :
        ClassWriter(ClassWriter.COMPUTE_FRAMES) {

        private fun parents(name: String): List<String> {
            classes[name]?.let { return listOfNotNull(it.superName) + it.interfaces }
            val loader = JarSanitizer::class.java.classLoader
            return loader.getResourceAsStream("$name.class")?.use {
                val type = ClassReader(it)
                listOfNotNull(type.superName) + type.interfaces
            }.orEmpty()
        }

        private fun ancestors(type: String): Set<String> {
            val found = mutableSetOf<String>()
            val pending = ArrayDeque<String>()
            pending.add(type)
            while (pending.isNotEmpty()) {
                val name = pending.removeLast()
                if (found.add(name)) pending.addAll(parents(name))
            }
            return found
        }

        override fun getCommonSuperClass(type1: String, type2: String): String {
            if (type1 == type2) return type1
            val second = ancestors(type2)
            if (type1 in second) return type1
            if (type2 in ancestors(type1)) return type2
            val seen = mutableSetOf<String>()
            var parent = parents(type1).firstOrNull()
            while (parent != null && seen.add(parent)) {
                if (parent in second) return parent
                parent = parents(parent).firstOrNull()
            }
            return "java/lang/Object"
        }
    }
}
