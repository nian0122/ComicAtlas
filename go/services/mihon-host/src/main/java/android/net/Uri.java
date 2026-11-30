package android.net;

/** 最小 android.net.Uri 桩，仅保留扩展可能直接使用的解析与字符串转换。 */
public final class Uri {

    private final String value;

    private Uri(String value) {
        this.value = value;
    }

    public static Uri parse(String value) {
        return new Uri(value == null ? "" : value);
    }

    public static Uri fromFile(java.io.File file) {
        return new Uri(file.toURI().toString());
    }

    public String getScheme() {
        int index = value.indexOf("://");
        return index < 0 ? null : value.substring(0, index);
    }

    public String getHost() {
        int start = value.indexOf("://");
        if (start < 0) {
            return null;
        }
        start += 3;
        int end = value.length();
        int slash = value.indexOf('/', start);
        if (slash >= 0) {
            end = slash;
        }
        int colon = value.indexOf(':', start);
        if (colon >= 0 && colon < end) {
            end = colon;
        }
        return start == end ? null : value.substring(start, end);
    }

    public String getLastPathSegment() {
        int slash = value.lastIndexOf('/');
        return slash < 0 || slash == value.length() - 1 ? null : value.substring(slash + 1);
    }

    @Override
    public String toString() {
        return value;
    }

    @Override
    public boolean equals(Object other) {
        return other instanceof Uri && ((Uri) other).value.equals(value);
    }

    @Override
    public int hashCode() {
        return value.hashCode();
    }
}
