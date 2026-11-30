package android.graphics;

import java.awt.Graphics2D;
import java.awt.image.BufferedImage;
import java.io.IOException;
import java.io.OutputStream;

import javax.imageio.IIOImage;
import javax.imageio.ImageIO;
import javax.imageio.ImageWriteParam;
import javax.imageio.ImageWriter;
import javax.imageio.stream.ImageOutputStream;

/**
 * 最小 android.graphics.Bitmap 桩：以 {@link BufferedImage} 承载像素。
 *
 * 扩展的取图拦截器会在 JVM 上做横幅检测与裁剪（getPixels、createBitmap、compress）；
 * 这里只实现这些操作的 Android 语义，不伪造成功，也不处理未经扩展使用的画布能力。
 */
public final class Bitmap {

    public enum CompressFormat {
        JPEG,
        PNG,
        WEBP,
    }

    public enum Config {
        ARGB_8888,
        RGB_565,
        ALPHA_8,
        HARDWARE,
    }

    private BufferedImage image;
    private boolean recycled;

    Bitmap(BufferedImage image) {
        this.image = image;
    }

    public int getWidth() {
        return image().getWidth();
    }

    public int getHeight() {
        return image().getHeight();
    }

    public boolean isRecycled() {
        return recycled;
    }

    public void getPixels(int[] pixels, int offset, int stride, int x, int y, int width, int height) {
        BufferedImage source = image();
        if (pixels == null) {
            throw new IllegalArgumentException("pixels 不能为空");
        }
        if (x < 0 || y < 0 || width < 0 || height < 0
                || x + width > source.getWidth() || y + height > source.getHeight()) {
            throw new IllegalArgumentException("读取范围超出位图");
        }
        if (offset < 0 || stride < width
                || (long) offset + (long) (height - 1) * stride + width > pixels.length) {
            throw new IllegalArgumentException("像素数组容量不足");
        }
        for (int row = 0; row < height; row++) {
            int base = offset + row * stride;
            for (int column = 0; column < width; column++) {
                pixels[base + column] = source.getRGB(x + column, y + row);
            }
        }
    }

    public static Bitmap createBitmap(Bitmap source, int x, int y, int width, int height) {
        if (source == null) {
            throw new IllegalArgumentException("来源位图不能为空");
        }
        BufferedImage image = source.image();
        if (x < 0 || y < 0 || width <= 0 || height <= 0
                || x + width > image.getWidth() || y + height > image.getHeight()) {
            throw new IllegalArgumentException("裁剪范围超出位图");
        }
        BufferedImage copy = new BufferedImage(width, height, BufferedImage.TYPE_INT_ARGB);
        Graphics2D graphics = copy.createGraphics();
        try {
            graphics.drawImage(image.getSubimage(x, y, width, height), 0, 0, null);
        } finally {
            graphics.dispose();
        }
        return new Bitmap(copy);
    }

    public boolean compress(CompressFormat format, int quality, OutputStream stream) {
        BufferedImage source = image();
        if (format == null || stream == null) {
            throw new IllegalArgumentException("压缩格式与输出流不能为空");
        }
        String name = switch (format) {
            case JPEG -> "jpeg";
            case PNG -> "png";
            case WEBP -> throw new IllegalArgumentException("不支持 WEBP 压缩");
        };
        BufferedImage output = format == CompressFormat.JPEG ? withoutAlpha(source) : source;
        ImageWriter writer = ImageIO.getImageWritersByFormatName(name).next();
        try (ImageOutputStream target = ImageIO.createImageOutputStream(stream)) {
            writer.setOutput(target);
            ImageWriteParam parameters = writer.getDefaultWriteParam();
            if (parameters.canWriteCompressed()) {
                parameters.setCompressionMode(ImageWriteParam.MODE_EXPLICIT);
                parameters.setCompressionQuality(Math.max(0, Math.min(100, quality)) / 100f);
            }
            writer.write(null, new IIOImage(output, null, null), parameters);
            return true;
        } catch (IOException error) {
            return false;
        } finally {
            writer.dispose();
        }
    }

    public void recycle() {
        recycled = true;
        image = null;
    }

    private BufferedImage image() {
        if (recycled || image == null) {
            throw new IllegalStateException("位图已回收");
        }
        return image;
    }

    private static BufferedImage withoutAlpha(BufferedImage source) {
        if (!source.getColorModel().hasAlpha()) {
            return source;
        }
        BufferedImage output = new BufferedImage(source.getWidth(), source.getHeight(), BufferedImage.TYPE_INT_RGB);
        Graphics2D graphics = output.createGraphics();
        try {
            graphics.drawImage(source, 0, 0, java.awt.Color.WHITE, null);
        } finally {
            graphics.dispose();
        }
        return output;
    }
}
