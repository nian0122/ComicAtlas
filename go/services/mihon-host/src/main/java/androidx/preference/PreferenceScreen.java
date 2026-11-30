package androidx.preference;

import android.content.Context;

import java.util.ArrayList;
import java.util.List;

/** 扩展 setupPreferenceScreen 的根节点；子控件共享同一份来源偏好。 */
@SuppressWarnings("unused")
public class PreferenceScreen extends Preference {

    private final List<Preference> preferences = new ArrayList<>();

    public PreferenceScreen(Context context) {
        super(context);
    }

    public boolean addPreference(Preference preference) {
        preference.setSharedPreferences(getSharedPreferences());
        preferences.add(preference);
        return true;
    }

    public List<Preference> getPreferences() {
        return preferences;
    }

    public int getPreferenceCount() {
        return preferences.size();
    }

    public Preference getPreference(int index) {
        return preferences.get(index);
    }

    public void removeAll() {
        preferences.clear();
    }

    @Override
    public void setSharedPreferences(android.content.SharedPreferences sharedPreferences) {
        super.setSharedPreferences(sharedPreferences);
        for (Preference preference : preferences) {
            preference.setSharedPreferences(sharedPreferences);
        }
    }
}
