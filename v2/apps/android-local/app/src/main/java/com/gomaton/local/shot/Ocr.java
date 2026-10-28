package com.gomaton.local.shot;

import android.content.Context;
import android.graphics.Bitmap;
import android.os.Build;
import android.util.Log;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;

/**
 * 在 APK 进程里跑 PaddleOCR(复用我们内核那套 libppocr,不引第三方 OCR)。
 *
 * 【只为一件事】读系统「与设备配对」框里的 6 位配对码和 IP:端口。那个码只能在框还
 * 在屏幕上时用,任何会抢焦点的输入方式都会让配对当场作废(见 ShotService 的注释),
 * 所以只能录屏 + 自己认字。
 *
 * 【加载顺序不能乱】libppocr 依赖 libopencv_java4,后者又依赖 libc++_shared。
 * 必须先按这个顺序 System.load 绝对路径,把它们装进进程,最后 loadLibrary("ocrjni")
 * 时链接器才能按 soname 把依赖对上。顺序反了报的是
 * "dlopen failed: library libopencv_java4.so not found",很容易误判成文件没释放出来。
 */
public final class Ocr {

    private static final String TAG = "Gomaton";

    private static native boolean nOpen(String soPath);
    private static native int nLoad(String detParam, String detBin,
                                    String recParam, String recBin, int targetSize);
    private static native String nDetect(Bitmap bmp);
    private static native void nClose();

    private static volatile boolean ready;

    /** 准备好了吗(第一次要释放 20MB 的 so + 11MB 模型,别在主线程调)。 */
    public static synchronized boolean prepare(Context c) {
        if (ready) return true;
        try {
            String abi = Build.SUPPORTED_ABIS != null && Build.SUPPORTED_ABIS.length > 0
                    ? Build.SUPPORTED_ABIS[0] : "arm64-v8a";
            File dir = new File(c.getFilesDir(), "ocr");
            if (!dir.exists() && !dir.mkdirs()) { Log.w(TAG, "OCR 目录建不了"); return false; }

            // 【assets 里 .so 带了 .bin 后缀】aapt 会把 assets 里的 .so 当原生库处理/压缩,
            // 取出来就不完整了 —— 所以打包时改了后缀,这里再改回来。
            // libc++_shared / libopencv_java4 是 libppocr 的依赖,先按绝对路径装进进程;
            // 它们都有 SONAME,libppocr 的 DT_NEEDED 能对上。
            String[] so = { "libc++_shared.so", "libopencv_java4.so", "libppocr.so" };
            File ppocr = null;
            for (String s : so) {
                File f = new File(dir, s);
                copyAsset(c, abi + "/" + s + ".bin", f);
                System.load(f.getAbsolutePath());
                if (s.equals("libppocr.so")) ppocr = f;
            }
            System.loadLibrary("ocrjni");
            // 【符号要自己 dlsym,不能靠链接】libppocr 没有 SONAME,链进去的话
            // libocrjni 加载时会报 library "libppocr.so" not found(真机实测)。
            if (!nOpen(ppocr.getAbsolutePath())) { Log.w(TAG, "拿不到 libppocr 的符号"); return false; }

            String[] models = { "det.param", "det.bin", "rec.param", "rec.bin" };
            for (String m : models) copyAsset(c, "models/ocr/" + m, new File(dir, m));

            int rc = nLoad(new File(dir, "det.param").getAbsolutePath(),
                    new File(dir, "det.bin").getAbsolutePath(),
                    new File(dir, "rec.param").getAbsolutePath(),
                    new File(dir, "rec.bin").getAbsolutePath(),
                    640);
            if (rc != 0) { Log.w(TAG, "ppocr_load 失败 rc=" + rc); return false; }
            ready = true;
            Log.i(TAG, "OCR 就绪");
            return true;
        } catch (Throwable e) {
            Log.w(TAG, "OCR 准备失败", e);
            return false;
        }
    }

    /** 整屏认字,返回 ppocr 的 JSON;没准备好或失败返回 null。 */
    public static String detect(Bitmap bmp) {
        if (!ready || bmp == null) return null;
        try {
            return nDetect(bmp);
        } catch (Throwable e) {
            Log.w(TAG, "OCR 识别失败", e);
            return null;
        }
    }

    public static void close() {
        if (!ready) return;
        try { nClose(); } catch (Throwable ignored) {}
        ready = false;
    }

    /**
     * 【比对大小,不是只看存在】上次拷到一半被杀掉的话文件是在的但加载必崩,
     * 而报出来的是 dlopen 的天书错误,完全看不出是我们没拷完。
     */
    private static void copyAsset(Context c, String name, File to) throws Exception {
        long want = assetSize(c, name);
        if (to.exists() && to.length() == want && want > 0) return;
        try (InputStream in = c.getAssets().open(name);
             OutputStream out = new FileOutputStream(to)) {
            byte[] buf = new byte[128 * 1024];
            int n;
            while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
        }
    }

    private static long assetSize(Context c, String name) {
        long n = 0;
        try (InputStream in = c.getAssets().open(name)) {
            byte[] buf = new byte[128 * 1024];
            int r;
            while ((r = in.read(buf)) > 0) n += r;
        } catch (Throwable ignored) {
        }
        return n;
    }

    private Ocr() {}
}
