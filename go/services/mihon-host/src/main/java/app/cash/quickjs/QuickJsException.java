package app.cash.quickjs;

/** 扩展可捕获的 JavaScript 执行异常。 */
public final class QuickJsException extends RuntimeException {
    public QuickJsException(String message, Throwable cause) {
        super(message, cause);
    }
}
