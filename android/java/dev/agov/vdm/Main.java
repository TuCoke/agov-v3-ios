package dev.agov.vdm;

import android.graphics.Bitmap;
import android.media.Image;
import android.media.ImageReader;
import com.genymobile.scrcpy.wrappers.DisplayManager;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.nio.ByteBuffer;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.atomic.AtomicReference;

public class Main {
    public static void main(String[] strArr) throws Exception {
        if (strArr[0].equals("1")) {
            getVirtualScreenFullInfo();
            System.exit(0);
        } else if (strArr[0].equals("2")) {
            System.exit(!screenshotVirtualDisplay(Integer.parseInt(strArr[1]), strArr[2]) ? 1 : 0);
        }
    }

    /* JADX WARN: Removed duplicated region for block: B:28:0x00dd A[Catch: InterruptedException -> 0x00e5, TRY_LEAVE, TryCatch #0 {InterruptedException -> 0x00e5, blocks: (B:26:0x00d3, B:28:0x00dd), top: B:52:0x00d3 }] */
    /* JADX WARN: Removed duplicated region for block: B:36:0x0107  */
    /* JADX WARN: Removed duplicated region for block: B:39:0x0118  */
    /* JADX WARN: Removed duplicated region for block: B:41:0x0120  */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    public static boolean screenshotVirtualDisplay(int displayId, String outputPath) throws java.lang.Exception {
        com.genymobile.scrcpy.device.DisplayInfo info = ServiceManager.getDisplayManager().getDisplayInfo(displayId);
        if (info == null) {
            return false;
        }
        int width = info.getSize().getWidth();
        int height = info.getSize().getHeight();
        if (width <= 0 || height <= 0) {
            return false;
        }
        android.os.HandlerThread thread = new android.os.HandlerThread("vdm-screenshot");
        thread.start();
        ImageReader reader = ImageReader.newInstance(width, height, android.graphics.PixelFormat.RGBA_8888, 2);
        final AtomicReference<Bitmap> ref = new AtomicReference<>();
        final CountDownLatch latch = new CountDownLatch(1);
        android.hardware.display.VirtualDisplay vd = null;
        try {
            reader.setOnImageAvailableListener(new ImageReader.OnImageAvailableListener() {
                @Override
                public void onImageAvailable(ImageReader imageReader) {
                    lambda$screenshotVirtualDisplay$0(ref, latch, imageReader);
                }
            }, new android.os.Handler(thread.getLooper()));
            vd = ServiceManager.getDisplayManager().createVirtualDisplay("agov-vdm-cap", width, height, displayId, reader.getSurface());
            latch.await(3, java.util.concurrent.TimeUnit.SECONDS);
            Bitmap bmp = ref.get();
            if (bmp == null) {
                return false;
            }
            try {
                return saveBitmapToFile(bmp, outputPath);
            } finally {
                bmp.recycle();
            }
        } finally {
            if (vd != null) {
                vd.release();
            }
            reader.close();
            thread.quitSafely();
        }
    }

    static /* synthetic */ void lambda$screenshotVirtualDisplay$0(AtomicReference atomicReference, CountDownLatch countDownLatch, ImageReader imageReader) {
        try {
            Image imageAcquireLatestImage = imageReader.acquireLatestImage();
            if (imageAcquireLatestImage != null) {
                atomicReference.set(imageToBitmap(imageAcquireLatestImage));
                imageAcquireLatestImage.close();
                countDownLatch.countDown();
            }
        } catch (Exception e) {
            System.err.println("处理图像失败: " + e.getMessage());
            countDownLatch.countDown();
        }
    }

    private static Bitmap imageToBitmap(Image image) {
        int width = image.getWidth();
        int height = image.getHeight();
        Image.Plane[] planes = image.getPlanes();
        ByteBuffer buffer = planes[0].getBuffer();
        int pixelStride = planes[0].getPixelStride();
        int rowStride = planes[0].getRowStride() - (pixelStride * width);
        Bitmap bitmapCreateBitmap = Bitmap.createBitmap((rowStride / pixelStride) + width, height, Bitmap.Config.ARGB_8888);
        bitmapCreateBitmap.copyPixelsFromBuffer(buffer);
        if (rowStride <= 0) {
            return bitmapCreateBitmap;
        }
        Bitmap bitmapCreateBitmap2 = Bitmap.createBitmap(bitmapCreateBitmap, 0, 0, width, height);
        bitmapCreateBitmap.recycle();
        return bitmapCreateBitmap2;
    }

    private static boolean saveBitmapToFile(Bitmap bitmap, String str) throws IOException {
        try {
            File file = new File(str);
            File parentFile = file.getParentFile();
            if (parentFile != null && !parentFile.exists()) {
                parentFile.mkdirs();
            }
            FileOutputStream fileOutputStream = new FileOutputStream(file);
            bitmap.compress(Bitmap.CompressFormat.PNG, 100, fileOutputStream);
            fileOutputStream.flush();
            fileOutputStream.close();
            bitmap.recycle();
            return true;
        } catch (Exception e) {
            System.err.println("保存截图失败: " + e.getMessage());
            return false;
        }
    }

    public static void getVirtualScreenFullInfo() {
        DisplayManager displayManager = ServiceManager.getDisplayManager();
        if (displayManager != null) {
            int[] displayIds = displayManager.getDisplayIds();
            for (int i = 0; i < displayIds.length; i++) {
                int i2 = displayIds[i];
                if (i2 > 0) {
                    try {
                        String uniqueId = displayManager.getDisplayInfo(i2).getUniqueId();
                        if (uniqueId != null && uniqueId.contains("autogo")) {
                            System.out.println(displayIds[i]);
                        }
                    } catch (Exception unused) {
                    }
                }
            }
        }
    }
}
