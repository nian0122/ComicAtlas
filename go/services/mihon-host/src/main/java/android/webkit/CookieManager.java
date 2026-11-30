package android.webkit;

import java.net.CookieHandler;
import java.net.CookiePolicy;
import java.net.HttpCookie;
import java.net.URI;
import java.util.List;

/**
 * 扩展可用的最小 CookieManager。
 *
 * 与 Suwayomi 的 AndroidCompat 一致，使用进程级的 {@link java.net.CookieManager}
 * 作为存储；宿主没有 WebView，这里只实现扩展实际调用的 Cookie 读写入口。
 */
public class CookieManager {

    private static final java.net.CookieManager STORE = createStore();
    private static final CookieManager INSTANCE = new CookieManager();

    private CookieManager() {
    }

    private static java.net.CookieManager createStore() {
        CookieHandler current = CookieHandler.getDefault();
        if (current instanceof java.net.CookieManager manager) {
            return manager;
        }
        java.net.CookieManager manager = new java.net.CookieManager(null, CookiePolicy.ACCEPT_ALL);
        CookieHandler.setDefault(manager);
        return manager;
    }

    public static CookieManager getInstance() {
        return INSTANCE;
    }

    public void setCookie(String url, String value) {
        if (value == null) {
            return;
        }
        try {
            URI uri = uriOf(url);
            for (HttpCookie cookie : HttpCookie.parse(value)) {
                STORE.getCookieStore().add(uri, cookie);
            }
        } catch (RuntimeException ignored) {
            // 扩展传入的 Cookie 可能不符合 RFC；与 Android WebView 一样忽略无效值。
        }
    }

    public String getCookie(String url) {
        try {
            List<HttpCookie> cookies = STORE.getCookieStore().get(uriOf(url));
            StringBuilder result = new StringBuilder();
            for (HttpCookie cookie : cookies) {
                if (result.length() > 0) {
                    result.append("; ");
                }
                result.append(cookie.getName()).append('=').append(cookie.getValue());
            }
            return result.toString();
        } catch (RuntimeException ignored) {
            return "";
        }
    }

    public void setAcceptCookie(boolean accept) {
    }

    public boolean acceptCookie() {
        return true;
    }

    public void removeAllCookie() {
        STORE.getCookieStore().removeAll();
    }

    public boolean hasCookies() {
        return !STORE.getCookieStore().getCookies().isEmpty();
    }

    public void flush() {
    }

    private static URI uriOf(String url) {
        return URI.create(url.startsWith("http") ? url : "http://" + url);
    }
}
