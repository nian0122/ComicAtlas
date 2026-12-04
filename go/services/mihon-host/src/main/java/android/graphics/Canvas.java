package android.graphics;

import java.awt.Graphics2D;
import java.awt.image.BufferedImage;

/**
 * 最小 android.graphics.Canvas 桩：把绘制指令落到目标 {@link Bitmap} 的像素上。
 *
 * 扩展的切片还原只需要按矩形搬移位图区域；文本、路径等未实现能力不伪造成功。
 */
public final class Canvas {

    private final BufferedImage image;
    private final Graphics2D graphics;

    public Canvas(Bitmap bitmap) {
        if (bitmap == null) {
            throw new IllegalArgumentException("画布目标位图不能为空");
        }
        image = bitmap.getImage();
        graphics = image.createGraphics();
    }

    /**
     * 把来源位图的 {@code src} 区域绘制到 {@code dst} 区域，尺寸不同时缩放。
     * {@code src} 为空表示整张位图；画笔只作为 Android 签名的一部分，不改变位图像素。
     */
    public void drawBitmap(Bitmap bitmap, Rect src, Rect dst, Paint paint) {
        if (bitmap == null || dst == null) {
            throw new IllegalArgumentException("来源位图与目标区域不能为空");
        }
        if (dst.getWidth() <= 0 || dst.getHeight() <= 0) {
            return;
        }
        BufferedImage source = bitmap.getImage();
        int left = src == null ? 0 : src.left;
        int top = src == null ? 0 : src.top;
        int width = src == null ? source.getWidth() : src.getWidth();
        int height = src == null ? source.getHeight() : src.getHeight();
        if (left < 0 || top < 0 || width <= 0 || height <= 0
                || left + width > source.getWidth() || top + height > source.getHeight()) {
            throw new IllegalArgumentException("来源区域超出位图");
        }
        graphics.drawImage(
                source.getSubimage(left, top, width, height),
                dst.left,
                dst.top,
                dst.getWidth(),
                dst.getHeight(),
                null);
    }

    public void drawBitmap(Bitmap bitmap, float left, float top, Paint paint) {
        if (bitmap == null) {
            throw new IllegalArgumentException("来源位图不能为空");
        }
        graphics.drawImage(bitmap.getImage(), Math.round(left), Math.round(top), null);
    }

    public int getWidth() {
        return image.getWidth();
    }

    public int getHeight() {
        return image.getHeight();
    }
}
