package com.autogo.vdm;

import android.graphics.Bitmap;
import android.graphics.PixelFormat;
import android.graphics.Rect;
import android.media.Image;
import android.media.ImageReader;
import android.os.Handler;
import android.os.HandlerThread;
import android.util.AtomicFile;
import dev.agov.compat.DisplayMirror;
import java.io.File;
import java.io.FileOutputStream;
import java.nio.ByteBuffer;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

public final class Main {
    private Main() {}
    public static void main(String[] args) throws Exception {
        if (args.length == 3 && args[0].equals("2") && screenshotVirtualDisplay(Integer.parseInt(args[1]), args[2])) return;
        System.exit(1);
    }

    public static boolean screenshotVirtualDisplay(int id, String filename) throws Exception {
        if (id <= 0) return false;
        Class<?> manager = Class.forName("android.hardware.display.DisplayManagerGlobal");
        Object info = manager.getMethod("getDisplayInfo", int.class).invoke(manager.getMethod("getInstance").invoke(null), id);
        if (info == null) return false;
        Class<?> type = info.getClass();
        int w = type.getField("logicalWidth").getInt(info), h = type.getField("logicalHeight").getInt(info);
        int stack = type.getField("layerStack").getInt(info);
        if (stack <= 0 || w <= 0 || h <= 0 || (long)w*h > 16777216) return false;
        HandlerThread worker = new HandlerThread("vdisplay-snapshot");
        worker.start();
        try (ImageReader reader = ImageReader.newInstance(w, h, PixelFormat.RGBA_8888, 2)) {
            CountDownLatch available = new CountDownLatch(1);
            reader.setOnImageAvailableListener(r -> available.countDown(), new Handler(worker.getLooper()));
            try (AutoCloseable mirror = DisplayMirror.attach(id,w,h,stack,new Rect(0,0,w,h),reader.getSurface())) {
                if (!available.await(3, TimeUnit.SECONDS)) return false;
                try (Image image = reader.acquireLatestImage()) {
                    if (image == null) return false;
                    Image.Plane plane = image.getPlanes()[0];
                    ByteBuffer pixels = plane.getBuffer();
                    int row = w*4, stride = plane.getRowStride(), start = pixels.position();
                    if (plane.getPixelStride()!=4 || stride<row || (long)(h-1)*stride+row>pixels.remaining()) return false;
                    ByteBuffer packed = ByteBuffer.allocateDirect(row*h);
                    for (int y=0; y<h; y++) {
                        ByteBuffer line = pixels.duplicate();
                        line.position(start+y*stride).limit(start+y*stride+row);
                        packed.put(line);
                    }
                    packed.flip();
                    Bitmap bmp = Bitmap.createBitmap(w,h,Bitmap.Config.ARGB_8888);
                    try {
                        bmp.copyPixelsFromBuffer(packed);
                        File file = new File(filename);
                        File parent = file.getAbsoluteFile().getParentFile();
                        if (!parent.isDirectory() && !parent.mkdirs() && !parent.isDirectory()) return false;
                        AtomicFile output = new AtomicFile(file);
                        FileOutputStream stream = output.startWrite();
                        try {
                            if (!bmp.compress(Bitmap.CompressFormat.PNG,100,stream)) return false;
                            output.finishWrite(stream);
                            stream = null;
                            return true;
                        } finally { if (stream != null) output.failWrite(stream); }
                    } finally { bmp.recycle(); }
                }
            }
        } finally { worker.quitSafely(); worker.join(); }
    }
}
