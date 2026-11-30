package comicatlas.host.loader

import com.googlecode.d2j.Method
import com.googlecode.d2j.reader.DexFileReader
import com.googlecode.d2j.reader.Op
import com.googlecode.d2j.visitors.DexClassVisitor
import com.googlecode.d2j.visitors.DexCodeVisitor
import com.googlecode.d2j.visitors.DexFileVisitor
import com.googlecode.d2j.visitors.DexMethodVisitor
import java.io.File

/** 原始 DEX 里的构造器调用：调用目标与接收者的分配类型。 */
internal class DexConstructorCall(
    val owner: String,
    val descriptor: String,
    val allocation: String?,
)

/**
 * 从原始 DEX 读取每个方法的构造器调用（`invoke-direct ... <init>`）。
 *
 * R8 会删除只转发参数的空构造器，把调用方改成直接调用祖先构造器，
 * dex2jar 因此把 `new-instance` 的类型翻译成被调用构造器的类型，
 * 产生 `new` 抽象祖先或字段类型不匹配的字节码。这里按 DEX 寄存器
 * 记录每个构造器调用的接收者分配类型，作为转换后字节码的权威来源。
 *
 * 只跟踪分配与 `move-object`：DEX 校验保证 `<init>` 的接收者只能是
 * 尚未初始化的 `new-instance` 结果，寄存器不能被其它指令合法复用，
 * 因此不需要为每条指令维护寄存器失效。
 */
internal object DexConstructorCalls {

    fun read(files: List<File>): Map<String, List<DexConstructorCall>> {
        val calls = HashMap<String, List<DexConstructorCall>>()
        for (file in files) {
            DexFileReader(file.toPath()).accept(object : DexFileVisitor() {
                override fun visit(version: Int, name: String, superName: String, interfaces: Array<String>?): DexClassVisitor {
                    val owner = name.removePrefix("L").removeSuffix(";")
                    return object : DexClassVisitor() {
                        override fun visitMethod(access: Int, method: Method): DexMethodVisitor {
                            val found = mutableListOf<DexConstructorCall>()
                            return object : DexMethodVisitor() {
                                override fun visitCode(): DexCodeVisitor =
                                    object : DexCodeVisitor() {
                                        private val allocations = HashMap<Int, String>()

                                        override fun visitTypeStmt(op: Op, a: Int, b: Int, type: String) {
                                            if (op == Op.NEW_INSTANCE) {
                                                allocations[a] = type.removePrefix("L").removeSuffix(";")
                                            }
                                            super.visitTypeStmt(op, a, b, type)
                                        }

                                        override fun visitStmt2R(op: Op, a: Int, b: Int) {
                                            if (op.name.startsWith("MOVE_OBJECT")) {
                                                val allocation = allocations[b]
                                                if (allocation != null) allocations[a] = allocation
                                            }
                                            super.visitStmt2R(op, a, b)
                                        }

                                        override fun visitMethodStmt(op: Op, args: IntArray, method: Method) {
                                            if ((op == Op.INVOKE_DIRECT || op == Op.INVOKE_DIRECT_RANGE) &&
                                                method.name == "<init>" &&
                                                args.isNotEmpty()
                                            ) {
                                                found += DexConstructorCall(
                                                    owner = method.owner.removePrefix("L").removeSuffix(";"),
                                                    descriptor = method.desc,
                                                    allocation = allocations[args[0]],
                                                )
                                            }
                                            super.visitMethodStmt(op, args, method)
                                        }
                                    }

                                override fun visitEnd() {
                                    if (found.isNotEmpty()) {
                                        calls[methodKey(owner, method.name, method.desc)] = found
                                    }
                                    super.visitEnd()
                                }
                            }
                        }
                    }
                }
            })
        }
        return calls
    }

    fun methodKey(owner: String, name: String, descriptor: String): String = "$owner.$name$descriptor"
}
