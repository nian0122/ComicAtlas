package app.cash.quickjs;

import java.io.Closeable;
import java.nio.charset.StandardCharsets;
import org.graalvm.polyglot.Context;
import org.graalvm.polyglot.HostAccess;
import org.graalvm.polyglot.Value;

/** 扩展 QuickJS 调用面；按 Suwayomi 的流程用 GraalJS 执行，实例独立并显式关闭。 */
public final class QuickJs implements Closeable {
    private final Context context = Context.newBuilder("js")
            .allowHostAccess(HostAccess.ALL)
            .allowHostClassLookup(name -> false)
            .allowHostClassLoading(false)
            .build();

    public static QuickJs create() { return new QuickJs(); }

    public Object evaluate(String script) {
        try {
            return result(context.eval("js", script));
        } catch (RuntimeException error) {
            throw new QuickJsException(error.getMessage(), error);
        }
    }

    public Object evaluate(String script, String fileName) { return evaluate(script); }

    private static Object result(Value value) {
        if (value.isNull()) return null;
        if (value.isBoolean()) return value.asBoolean();
        if (value.isString()) return value.asString();
        if (value.fitsInInt()) return value.asInt();
        if (value.fitsInLong()) return value.asLong();
        if (value.isNumber()) return value.asDouble();
        if (value.hasArrayElements()) {
            int length = Math.toIntExact(value.getArraySize());
            if (length == 0) return new int[0];
            Value first = value.getArrayElement(0);
            if (first.isBoolean()) return value.as(boolean[].class);
            if (first.isString()) return value.as(String[].class);
            if (first.fitsInInt()) return value.as(int[].class);
            if (first.fitsInLong()) return value.as(long[].class);
            if (first.isNumber()) return value.as(double[].class);
        }
        if (value.isHostObject()) return value.asHostObject();
        return value;
    }

    // 宿主不产生原生 QuickJS 字节码，编译产物只用于当前实例 API 的往返执行。
    public byte[] compile(String script, String fileName) { return script.getBytes(StandardCharsets.UTF_8); }
    public Object execute(byte[] compiled) { return evaluate(new String(compiled, StandardCharsets.UTF_8)); }
    public <T> void set(String name, Class<T> type, T object) { context.getBindings("js").putMember(name, object); }
    @Override public void close() { context.close(); }
}
