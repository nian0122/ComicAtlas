package android.text;

/** 最小 android.text.Editable 桩。 */
public interface Editable extends CharSequence {

    Editable replace(int start, int end, CharSequence text);

    Editable insert(int where, CharSequence text);

    Editable delete(int start, int end);

    void clear();

    void setText(CharSequence text);
}
