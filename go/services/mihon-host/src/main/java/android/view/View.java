package android.view;

/** 最小 android.view.View 桩。 */
public class View {

    public void post(Runnable action) {
        action.run();
    }

    public View getRootView() {
        return this;
    }

    public void setEnabled(boolean enabled) {
    }

    public boolean isEnabled() {
        return true;
    }
}
