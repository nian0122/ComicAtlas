package android.content;

import java.io.File;

/** 最小 android.content.ContextWrapper 桩。 */
public class ContextWrapper extends Context {

    private final Context base;

    public ContextWrapper(Context base) {
        super(base == null ? null : base.getCacheDir());
        this.base = base;
    }

    protected void attachBaseContext(Context base) {
    }

    public Context getBaseContext() {
        return base;
    }

    @Override
    public Context getApplicationContext() {
        return base == null ? this : base.getApplicationContext();
    }

    @Override
    public File getCacheDir() {
        return base == null ? super.getCacheDir() : base.getCacheDir();
    }

    @Override
    public File getFilesDir() {
        return base == null ? super.getFilesDir() : base.getFilesDir();
    }

    @Override
    public File getExternalCacheDir() {
        return base == null ? super.getExternalCacheDir() : base.getExternalCacheDir();
    }

    @Override
    public String getPackageName() {
        return base == null ? super.getPackageName() : base.getPackageName();
    }

    @Override
    public SharedPreferences getSharedPreferences(String name, int mode) {
        return base == null ? super.getSharedPreferences(name, mode) : base.getSharedPreferences(name, mode);
    }
}
