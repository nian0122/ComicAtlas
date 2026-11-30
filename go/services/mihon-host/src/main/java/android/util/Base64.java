package android.util;

/** 最小 android.util.Base64 桩，代理解码到 JDK 实现。 */
public final class Base64 {

    public static final int DEFAULT = 0;
    public static final int NO_PADDING = 1;
    public static final int NO_WRAP = 2;
    public static final int CRLF = 4;
    public static final int URL_SAFE = 8;
    public static final int NO_CLOSE = 16;

    private Base64() {
    }

    public static byte[] decode(String str, int flags) {
        return decode(str.getBytes(java.nio.charset.StandardCharsets.US_ASCII), flags);
    }

    public static byte[] decode(byte[] input, int flags) {
        String text = new String(input, java.nio.charset.StandardCharsets.US_ASCII)
                .replaceAll("\\s", "");
        return (flags & URL_SAFE) != 0
                ? java.util.Base64.getUrlDecoder().decode(text)
                : java.util.Base64.getDecoder().decode(text);
    }

    public static String encodeToString(byte[] input, int flags) {
        String text = (flags & URL_SAFE) != 0
                ? java.util.Base64.getUrlEncoder().encodeToString(input)
                : java.util.Base64.getEncoder().encodeToString(input);
        return (flags & NO_WRAP) != 0 ? text : text.replaceAll("(.{76})", "$1\n");
    }

    public static String encode(byte[] input, int flags) {
        return encodeToString(input, flags);
    }
}
