package androidx.preference;

import android.content.Context;

/** 开关与复选框共用的布尔偏好。 */
@SuppressWarnings("unused")
public class TwoStatePreference extends Preference {

    private CharSequence summaryOn;
    private CharSequence summaryOff;

    public TwoStatePreference(Context context) {
        super(context);
        setDefaultValue(false);
    }

    public boolean isChecked() {
        return (Boolean) getCurrentValue();
    }

    public void setChecked(boolean checked) {
        saveNewValue(checked);
    }

    public CharSequence getSummaryOn() {
        return summaryOn;
    }

    public void setSummaryOn(CharSequence summary) {
        this.summaryOn = summary;
    }

    public CharSequence getSummaryOff() {
        return summaryOff;
    }

    public void setSummaryOff(CharSequence summary) {
        this.summaryOff = summary;
    }

    public boolean getDisableDependentsState() {
        return false;
    }

    public void setDisableDependentsState(boolean disableDependentsState) {
    }

    @Override
    public CharSequence getSummary() {
        CharSequence summary = super.getSummary();
        if (summary != null) return summary;
        return isChecked() ? summaryOn : summaryOff;
    }

    @Override
    public String getDefaultValueType() {
        return "Boolean";
    }
}
