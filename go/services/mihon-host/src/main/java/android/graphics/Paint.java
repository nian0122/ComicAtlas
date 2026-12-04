package android.graphics;

/**
 * 最小 android.graphics.Paint 桩：保存扩展读取或设置的绘制属性。
 *
 * Canvas 绘制位图时不使用画笔，颜色与线宽只供调用方往返读写，不伪造文本或路径绘制能力。
 */
public final class Paint {

    public static final int ANTI_ALIAS_FLAG = 0x01;
    public static final int FILTER_BITMAP_FLAG = 0x02;
    public static final int DITHER_FLAG = 0x04;
    public static final int UNDERLINE_TEXT_FLAG = 0x08;
    public static final int STRIKE_THRU_TEXT_FLAG = 0x10;
    public static final int FAKE_BOLD_TEXT_FLAG = 0x20;

    public enum Style {
        FILL,
        STROKE,
        FILL_AND_STROKE,
    }

    public enum Cap {
        BUTT,
        ROUND,
        SQUARE,
    }

    public enum Join {
        MITER,
        ROUND,
        BEVEL,
    }

    public enum Align {
        LEFT,
        CENTER,
        RIGHT,
    }

    private int flags;
    private int color = 0xFF000000;
    private Style style = Style.FILL;
    private float strokeWidth = 1.0f;
    private Cap strokeCap = Cap.BUTT;
    private Join strokeJoin = Join.MITER;
    private float textSize = 12.0f;
    private Align textAlign = Align.LEFT;

    public Paint() {
        this(ANTI_ALIAS_FLAG);
    }

    public Paint(int flags) {
        this.flags = flags;
    }

    public Paint(Paint source) {
        set(source);
    }

    public void set(Paint source) {
        flags = source.flags;
        color = source.color;
        style = source.style;
        strokeWidth = source.strokeWidth;
        strokeCap = source.strokeCap;
        strokeJoin = source.strokeJoin;
        textSize = source.textSize;
        textAlign = source.textAlign;
    }

    public void reset() {
        flags = ANTI_ALIAS_FLAG;
        color = 0xFF000000;
        style = Style.FILL;
        strokeWidth = 1.0f;
        strokeCap = Cap.BUTT;
        strokeJoin = Join.MITER;
        textSize = 12.0f;
        textAlign = Align.LEFT;
    }

    public int getFlags() {
        return flags;
    }

    public void setFlags(int flags) {
        this.flags = flags;
    }

    public boolean isAntiAlias() {
        return (flags & ANTI_ALIAS_FLAG) != 0;
    }

    public void setAntiAlias(boolean antiAlias) {
        flags = antiAlias ? flags | ANTI_ALIAS_FLAG : flags & ~ANTI_ALIAS_FLAG;
    }

    public boolean isDither() {
        return (flags & DITHER_FLAG) != 0;
    }

    public void setDither(boolean dither) {
        flags = dither ? flags | DITHER_FLAG : flags & ~DITHER_FLAG;
    }

    public boolean isFilterBitmap() {
        return (flags & FILTER_BITMAP_FLAG) != 0;
    }

    public void setFilterBitmap(boolean filter) {
        flags = filter ? flags | FILTER_BITMAP_FLAG : flags & ~FILTER_BITMAP_FLAG;
    }

    public int getColor() {
        return color;
    }

    public void setColor(int color) {
        this.color = color;
    }

    public void setARGB(int alpha, int red, int green, int blue) {
        color = (alpha << 24) | (red << 16) | (green << 8) | blue;
    }

    public int getAlpha() {
        return color >>> 24;
    }

    public void setAlpha(int alpha) {
        color = (color & 0x00FFFFFF) | ((alpha & 0xFF) << 24);
    }

    public Style getStyle() {
        return style;
    }

    public void setStyle(Style style) {
        this.style = style;
    }

    public float getStrokeWidth() {
        return strokeWidth;
    }

    public void setStrokeWidth(float width) {
        strokeWidth = width;
    }

    public Cap getStrokeCap() {
        return strokeCap;
    }

    public void setStrokeCap(Cap cap) {
        strokeCap = cap;
    }

    public Join getStrokeJoin() {
        return strokeJoin;
    }

    public void setStrokeJoin(Join join) {
        strokeJoin = join;
    }

    public float getTextSize() {
        return textSize;
    }

    public void setTextSize(float size) {
        textSize = size;
    }

    public Align getTextAlign() {
        return textAlign;
    }

    public void setTextAlign(Align align) {
        textAlign = align;
    }
}
