package androidx.preference;

import android.content.Context;

import java.util.Collections;
import java.util.HashSet;
import java.util.Set;

/** 多选列表偏好；值以字符串集合保存。 */
@SuppressWarnings("unused")
public class MultiSelectListPreference extends DialogPreference {

    private CharSequence[] entries;
    private CharSequence[] entryValues;

    public MultiSelectListPreference(Context context) {
        super(context);
        setDefaultValue(Collections.emptySet());
    }

    public void setEntries(CharSequence[] entries) {
        this.entries = entries;
    }

    public CharSequence[] getEntries() {
        return entries;
    }

    public void setEntryValues(CharSequence[] entryValues) {
        this.entryValues = entryValues;
    }

    public CharSequence[] getEntryValues() {
        return entryValues;
    }

    public void setValues(Set<String> values) {
        saveNewValue(values == null ? Collections.emptySet() : new HashSet<>(values));
    }

    public Set<String> getValues() {
        return (Set<String>) getCurrentValue();
    }

    public int findIndexOfValue(String value) {
        if (value == null || entryValues == null) return -1;
        for (int index = entryValues.length - 1; index >= 0; index--) {
            if (value.equals(entryValues[index].toString())) return index;
        }
        return -1;
    }

    @Override
    public String getDefaultValueType() {
        return "Set<String>";
    }
}
