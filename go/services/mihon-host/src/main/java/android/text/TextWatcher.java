package android.text;

/** 最小 android.text.TextWatcher 桩。 */
public interface TextWatcher {

    void beforeTextChanged(CharSequence s, int start, int count, int after);

    void onTextChanged(CharSequence s, int start, int before, int count);

    void afterTextChanged(Editable s);
}
