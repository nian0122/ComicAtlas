package androidx.preference;

import android.content.Context;
import android.content.SharedPreferences;

import java.util.Collections;
import java.util.HashSet;
import java.util.Set;

/**
 * 最小 Preference 实现：保存展示字段与共享偏好，不依赖 Android 视图层级。
 * 扩展通过 setupPreferenceScreen 声明控件，宿主读取当前值生成协议描述。
 */
@SuppressWarnings("unused")
public class Preference {

    protected Context context;

    private boolean visible = true;
    private boolean enabled = true;
    private String key;
    private CharSequence title;
    private CharSequence summary;
    private Object defaultValue;
    private SharedPreferences sharedPreferences;
    private OnPreferenceChangeListener changeListener;
    private OnPreferenceClickListener clickListener;

    public Preference(Context context) {
        this.context = context;
    }

    public Context getContext() {
        return context;
    }

    public void setOnPreferenceChangeListener(OnPreferenceChangeListener listener) {
        this.changeListener = listener;
    }

    public void setOnPreferenceClickListener(OnPreferenceClickListener listener) {
        this.clickListener = listener;
    }

    public CharSequence getTitle() {
        return title;
    }

    public void setTitle(CharSequence title) {
        this.title = title;
    }

    public CharSequence getSummary() {
        return summary;
    }

    public void setSummary(CharSequence summary) {
        this.summary = summary;
    }

    public void setEnabled(boolean enabled) {
        this.enabled = enabled;
    }

    public boolean isEnabled() {
        return enabled;
    }

    public void setVisible(boolean visible) {
        this.visible = visible;
    }

    public boolean isVisible() {
        return visible;
    }

    public String getKey() {
        return key;
    }

    public void setKey(String key) {
        this.key = key;
    }

    public void setDefaultValue(Object defaultValue) {
        this.defaultValue = defaultValue;
    }

    public Object getDefaultValue() {
        return defaultValue;
    }

    public SharedPreferences getSharedPreferences() {
        return sharedPreferences;
    }

    public void setSharedPreferences(SharedPreferences sharedPreferences) {
        this.sharedPreferences = sharedPreferences;
    }

    public boolean callChangeListener(Object newValue) {
        return changeListener == null || changeListener.onPreferenceChange(this, newValue);
    }

    public boolean performClick() {
        return clickListener != null && clickListener.onPreferenceClick(this);
    }

    /** 供宿主序列化使用的类型名；子类按自己的值类型覆盖。 */
    public String getDefaultValueType() {
        if (defaultValue instanceof Boolean) return "Boolean";
        if (defaultValue instanceof Set) return "Set<String>";
        return "String";
    }

    /** 读取当前值；没有 key 或共享偏好时回退到默认值。 */
    public Object getCurrentValue() {
        if (key == null || key.isEmpty() || sharedPreferences == null) return fallbackValue();
        switch (getDefaultValueType()) {
            case "Boolean":
                return sharedPreferences.getBoolean(key, fallbackValue() instanceof Boolean && (Boolean) fallbackValue());
            case "Set<String>":
                return sharedPreferences.getStringSet(key, (Set<String>) fallbackValue());
            default:
                return sharedPreferences.getString(key, fallbackValue().toString());
        }
    }

    /** 写入当前值；没有 key 或共享偏好时忽略。 */
    public void saveNewValue(Object value) {
        if (key == null || key.isEmpty() || sharedPreferences == null) return;
        SharedPreferences.Editor editor = sharedPreferences.edit();
        switch (getDefaultValueType()) {
            case "Boolean":
                editor.putBoolean(key, (Boolean) value);
                break;
            case "Set<String>":
                editor.putStringSet(key, (Set<String>) value);
                break;
            default:
                editor.putString(key, value == null ? "" : value.toString());
                break;
        }
        editor.apply();
    }

    private Object fallbackValue() {
        if (defaultValue != null) return defaultValue;
        switch (getDefaultValueType()) {
            case "Boolean":
                return false;
            case "Set<String>":
                return Collections.emptySet();
            default:
                return "";
        }
    }

    /* 扩展常用的纯展示设置；宿主没有视图层级，保留为空操作。 */
    public void setIcon(int iconRes) {
    }

    public void setIconSpaceReserved(boolean reserved) {
    }

    public void setSingleLineTitle(boolean singleLineTitle) {
    }

    public void setAllowDividerAbove(boolean allowDividerAbove) {
    }

    public void setAllowDividerBelow(boolean allowDividerBelow) {
    }

    public void setViewId(String viewId) {
    }

    public void setPersistent(boolean persistent) {
    }

    public void setSelectable(boolean selectable) {
    }

    public void setOrder(int order) {
    }

    public void setDependency(String dependencyKey) {
    }

    public interface OnPreferenceChangeListener {
        boolean onPreferenceChange(Preference preference, Object newValue);
    }

    public interface OnPreferenceClickListener {
        boolean onPreferenceClick(Preference preference);
    }
}
