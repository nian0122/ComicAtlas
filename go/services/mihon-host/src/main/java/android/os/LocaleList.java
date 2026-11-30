package android.os;

import java.util.Locale;

/** 最小 android.os.LocaleList 桩。 */
public final class LocaleList {

    private static final LocaleList EMPTY = new LocaleList();
    private static final LocaleList DEFAULT = new LocaleList(Locale.getDefault());

    private final Locale[] locales;

    public LocaleList(Locale... locales) {
        this.locales = locales == null ? new Locale[0] : locales.clone();
    }

    public static LocaleList getDefault() {
        return DEFAULT;
    }

    public static LocaleList getEmptyLocaleList() {
        return EMPTY;
    }

    public static LocaleList forLanguageTags(String languageTags) {
        if (languageTags == null || languageTags.isEmpty()) {
            return EMPTY;
        }
        String[] parts = languageTags.split(",");
        Locale[] values = new Locale[parts.length];
        for (int index = 0; index < parts.length; index++) {
            values[index] = Locale.forLanguageTag(parts[index].trim().replace('_', '-'));
        }
        return new LocaleList(values);
    }

    public int size() {
        return locales.length;
    }

    public Locale get(int index) {
        return index >= 0 && index < locales.length ? locales[index] : null;
    }

    public boolean isEmpty() {
        return locales.length == 0;
    }

    public boolean equals(Object other) {
        if (!(other instanceof LocaleList)) {
            return false;
        }
        return java.util.Arrays.equals(locales, ((LocaleList) other).locales);
    }

    public int hashCode() {
        return java.util.Arrays.hashCode(locales);
    }

    public String toLanguageTags() {
        StringBuilder builder = new StringBuilder();
        for (Locale locale : locales) {
            if (builder.length() > 0) {
                builder.append(',');
            }
            builder.append(locale.toLanguageTag());
        }
        return builder.toString();
    }

    @Override
    public String toString() {
        return toLanguageTags();
    }
}
