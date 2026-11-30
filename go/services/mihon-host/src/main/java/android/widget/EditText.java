package android.widget;

/** 最小 android.widget.EditText 桩，只有扩展在偏好界面里直接使用的成员。 */
public class EditText extends android.view.View {

    private String text = "";
    private String hint = "";

    public void setText(CharSequence value) {
        this.text = value == null ? "" : value.toString();
    }

    public CharSequence getText() {
        return text;
    }

    public void setHint(CharSequence value) {
        this.hint = value == null ? "" : value.toString();
    }

    public CharSequence getHint() {
        return hint;
    }

    public void setHorizontallyScrolling(boolean value) {
    }

    public void selectAll() {
    }

    public void addTextChangedListener(android.text.TextWatcher watcher) {
    }
}
