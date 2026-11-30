package androidx.preference;

import android.content.Context;

/** 开关偏好；行为与复选框一致。 */
@SuppressWarnings("unused")
public class SwitchPreferenceCompat extends TwoStatePreference {

    public SwitchPreferenceCompat(Context context) {
        super(context);
    }
}
