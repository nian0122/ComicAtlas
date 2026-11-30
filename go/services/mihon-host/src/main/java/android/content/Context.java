package android.content;

import java.io.File;
import java.util.HashMap;
import java.util.Map;

/** 最小 android.content.Context 桩，提供扩展需要的缓存目录与偏好存储。 */
public class Context {

    public static final int MODE_PRIVATE = 0;

    private final File cacheDirectory;
    private final Map<String, SharedPreferences> preferences = new HashMap<>();

    public Context(File cacheDirectory) {
        this.cacheDirectory = cacheDirectory;
    }

    public Context getApplicationContext() {
        return this;
    }

    public File getCacheDir() {
        return cacheDirectory;
    }

    public File getFilesDir() {
        File parent = cacheDirectory == null ? null : cacheDirectory.getParentFile();
        return parent == null ? new File("files") : new File(parent, "files");
    }

    /** 扩展把 Cookie、Cloudflare 会话等写到外部缓存；宿主统一落在数据目录内。 */
    public File getExternalCacheDir() {
        File parent = cacheDirectory == null ? null : cacheDirectory.getParentFile();
        File directory = parent == null ? new File("external-cache") : new File(parent, "external-cache");
        directory.mkdirs();
        return directory;
    }

    public String getPackageName() {
        return "comicatlas.mihon-host";
    }

    /** 扩展常用 context.getString；宿主未解析 APK 资源，返回空串由前端回退到 key。 */
    public String getString(int resourceId) {
        return "";
    }

    public String getString(int resourceId, Object... formatArgs) {
        return "";
    }

    public synchronized SharedPreferences getSharedPreferences(String name, int mode) {
        return preferences.computeIfAbsent(name == null ? "default" : name, key -> new MemorySharedPreferences());
    }
}
