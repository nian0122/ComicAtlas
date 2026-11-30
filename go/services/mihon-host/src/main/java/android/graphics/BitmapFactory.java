package android.graphics;

import java.awt.Graphics2D;
import java.awt.image.BufferedImage;
import java.io.ByteArrayInputStream;
import java.io.IOException;

import javax.imageio.ImageIO;

/** 最小 android.graphics.BitmapFactory 桩：按字节解码为 {@link Bitmap}。 */
public final class BitmapFactory {

    private BitmapFactory() {
    }

    /** 解码失败与 Android 一致返回 null，由扩展决定回退行为。 */
    public static Bitmap decodeByteArray(byte[] data, int offset, int length) {
        if (data == null || offset < 0 || length <= 0 || (long) offset + length > data.length) {
            return null;
        }
        try (ByteArrayInputStream input = new ByteArrayInputStream(data, offset, length)) {
            BufferedImage image = ImageIO.read(input);
            return image == null ? null : new Bitmap(toArgb(image));
        } catch (IOException error) {
            return null;
        }
    }

    private static BufferedImage toArgb(BufferedImage source) {
        if (source.getType() == BufferedImage.TYPE_INT_ARGB) {
            return source;
        }
        BufferedImage copy = new BufferedImage(source.getWidth(), source.getHeight(), BufferedImage.TYPE_INT_ARGB);
        Graphics2D graphics = copy.createGraphics();
        try {
            graphics.drawImage(source, 0, 0, null);
        } finally {
            graphics.dispose();
        }
        return copy;
    }
}
