package androidx.preference;

import android.content.Context;

/** 带对话框标题与说明的偏好基类；宿主只序列化标题与说明。 */
@SuppressWarnings("unused")
public abstract class DialogPreference extends Preference {

    private CharSequence dialogTitle;
    private CharSequence dialogMessage;

    public DialogPreference(Context context) {
        super(context);
    }

    public CharSequence getDialogTitle() {
        return dialogTitle;
    }

    public void setDialogTitle(CharSequence dialogTitle) {
        this.dialogTitle = dialogTitle;
    }

    public CharSequence getDialogMessage() {
        return dialogMessage;
    }

    public void setDialogMessage(CharSequence dialogMessage) {
        this.dialogMessage = dialogMessage;
    }
}
