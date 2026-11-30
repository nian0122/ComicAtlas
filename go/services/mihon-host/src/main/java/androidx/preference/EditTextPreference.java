package androidx.preference;

import android.content.Context;
import android.widget.EditText;

/** 文本输入偏好；当前值来自共享偏好，空默认值按空字符串处理。 */
@SuppressWarnings("unused")
public class EditTextPreference extends DialogPreference {

    private final EditText editText = new EditText();
    private OnBindEditTextListener onBindEditTextListener;

    public EditTextPreference(Context context) {
        super(context);
    }

    public String getText() {
        return (String) getCurrentValue();
    }

    public void setText(String text) {
        saveNewValue(text == null ? "" : text);
    }

    public EditText getEditText() {
        return editText;
    }

    public void setOnBindEditTextListener(OnBindEditTextListener listener) {
        this.onBindEditTextListener = listener;
        if (listener != null) listener.onBindEditText(editText);
    }

    OnBindEditTextListener getOnBindEditTextListener() {
        return onBindEditTextListener;
    }

    @Override
    public String getDefaultValueType() {
        return "String";
    }

    public interface OnBindEditTextListener {
        void onBindEditText(EditText editText);
    }
}
