package androidx.preference;

import android.content.Context;

/** 下拉选择偏好；值按 entryValues 保存为字符串。 */
@SuppressWarnings("unused")
public class ListPreference extends Preference {

    private CharSequence[] entries;
    private CharSequence[] entryValues;

    public ListPreference(Context context) {
        super(context);
    }

    public CharSequence[] getEntries() {
        return entries;
    }

    public void setEntries(CharSequence[] entries) {
        this.entries = entries;
    }

    public int findIndexOfValue(String value) {
        if (value == null || entryValues == null) return -1;
        for (int index = entryValues.length - 1; index >= 0; index--) {
            if (value.equals(entryValues[index].toString())) return index;
        }
        return -1;
    }

    public CharSequence[] getEntryValues() {
        return entryValues;
    }

    public void setEntryValues(CharSequence[] entryValues) {
        this.entryValues = entryValues;
    }

    public void setValueIndex(int index) {
        if (entryValues == null || index < 0 || index >= entryValues.length) return;
        setValue(entryValues[index].toString());
    }

    public String getValue() {
        return (String) getCurrentValue();
    }

    public void setValue(String value) {
        saveNewValue(value == null ? "" : value);
    }

    @Override
    public String getDefaultValueType() {
        return "String";
    }
}
