package android.app;

import android.content.Context;
import android.content.ContextWrapper;

import java.io.File;

/** 最小 android.app.Application 桩，宿主在启动时注入单例。 */
public class Application extends ContextWrapper {

    public Application(File cacheDirectory) {
        super(new Context(cacheDirectory));
    }

    public void onCreate() {
    }

    public void onTerminate() {
    }
}
