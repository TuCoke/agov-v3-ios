package com.gomaton.local.shot;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.PixelFormat;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.media.Image;
import android.media.ImageReader;
import android.media.projection.MediaProjection;
import android.media.projection.MediaProjectionManager;
import android.os.Build;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.IBinder;
import android.util.DisplayMetrics;
import android.util.Log;
import android.view.WindowManager;

import com.gomaton.local.Activation;
import com.gomaton.local.activator.Activator;

import java.io.File;
import java.io.FileOutputStream;
import java.nio.ByteBuffer;

/**
 * 录屏抓帧 —— 为的是**自己把系统那个「与设备配对」框里的 6 位码读出来**。
 *
 * 【为什么要走这条路】安卓 11+ 免电脑拿 shell,只有"无线调试 + 一次六位配对码"一条路,
 * 而那个码只能在系统的配对框还在屏幕上时提交。真机(小米 12S Pro / HyperOS)实测三条
 * 填码入口全被堵死:
 *   · 悬浮窗 —— 配对框那一屏 mForceHideNonSystemOverlayWindow=true,系统强制隐藏;
 *   · 我们自己的输入框 —— 一打开,Settings 就 onStop,配对会话当场作废(连上去 7ms 被拒);
 *   · 通知栏内联回复 —— 这个 ROM 压根不渲染输入框,RemoteInput 送过来是空的。
 * 录屏是唯一不打断那个框的读法:它跑在服务里,不抢焦点,用户一个字都不用打。
 *
 * 【先验能不能抓到】有些页面会加 FLAG_SECURE,录屏只会得到一片黑。所以这一版先只做
 * "抓一帧存成 PNG",确认那个配对框抓得到、字看得清,再去接 OCR —— 顺序反了的话,
 * OCR 那一堆(JNI 壳 + 模型)可能是白做的。
 */
public class ShotService extends Service {

    private static final String TAG = "Gomaton";
    private static final String CH = "gomaton_shot";
    private static final int NOTI = 5;

    public static final String EXTRA_CODE = "code";
    public static final String EXTRA_DATA = "data";

    /**
     * 抓到的最新一帧存这儿 —— **应用私有目录**。
     *
     * 【别放 /sdcard】那是整屏截图,可能带着用户的任何内容。调试阶段为了能 adb pull
     * 出来看,曾经放在外部私有目录;功能跑通之后必须收回来,否则等于把用户的屏幕
     * 往一个别的应用也能翻到的地方写。
     */
    public static File shotFile(Context c) { return new File(c.getFilesDir(), "shot.png"); }

    private MediaProjection mp;
    private VirtualDisplay vd;
    private ImageReader reader;
    private HandlerThread th;
    private Handler bg;

    @Override public IBinder onBind(Intent i) { return null; }

    @Override
    public int onStartCommand(Intent i, int flags, int startId) {
        if (i == null) return START_NOT_STICKY;

        // 【必须先 startForeground 再 getMediaProjection】安卓 10 起顺序反了会直接抛
        // SecurityException("Media projections require a foreground service of type
        // ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION")。
        foreground();

        int code = i.getIntExtra(EXTRA_CODE, 0);
        Intent data = i.getParcelableExtra(EXTRA_DATA);
        if (data == null) { Log.w(TAG, "录屏:没拿到授权数据"); stopSelf(); return START_NOT_STICKY; }

        try {
            start(code, data);
        } catch (Throwable e) {
            Log.w(TAG, "录屏启动失败", e);
            stopSelf();
        }
        return START_NOT_STICKY;
    }

    private void start(int code, Intent data) {
        MediaProjectionManager mpm =
                (MediaProjectionManager) getSystemService(Context.MEDIA_PROJECTION_SERVICE);
        mp = mpm.getMediaProjection(code, data);
        if (mp == null) { Log.w(TAG, "录屏:MediaProjection 为空"); stopSelf(); return; }

        th = new HandlerThread("gomaton-shot");
        th.start();
        bg = new Handler(th.getLooper());

        // 【安卓 14 起必须先注册 Callback 再建虚拟屏】否则 createVirtualDisplay 抛异常。
        mp.registerCallback(new MediaProjection.Callback() {
            @Override public void onStop() { Log.i(TAG, "录屏被系统停止"); cleanup(); }
        }, bg);

        DisplayMetrics dm = new DisplayMetrics();
        ((WindowManager) getSystemService(WINDOW_SERVICE)).getDefaultDisplay().getRealMetrics(dm);
        final int w = dm.widthPixels, h = dm.heightPixels;

        reader = ImageReader.newInstance(w, h, PixelFormat.RGBA_8888, 2);
        vd = mp.createVirtualDisplay("gomaton-shot", w, h, dm.densityDpi,
                DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR,
                reader.getSurface(), null, bg);

        Log.i(TAG, "录屏已开始 " + w + "x" + h);
        Activator.setAutoPairing(true);   // 让看护让路,别两条线抢同一个 adb 连接

        // 【在后台线程准备 OCR】第一次要释放 20MB 的 so + 11MB 模型再 dlopen,
        // 放主线程会直接 ANR。抓帧那边 detect 在没准备好时返回 null,不会崩。
        new Thread(() -> Ocr.prepare(getApplicationContext()), "ocr-prepare").start();
        bg.postDelayed(new Runnable() {
            int n = 0;
            @Override public void run() {
                grab();
                // 【必须有上限】读到码之后 onPairInfo 会立刻 stopSelf;但用户可能一直
                // 没去点那个配对框 —— 不设上限的话就变成一个一直在录屏的服务,
                // 又费电、状态栏又一直挂着录屏图标,用户会以为我们在偷录。
                if (++n < 90) {                       // 90 × 2s = 3 分钟
                    bg.postDelayed(this, 2000);
                } else {
                    Log.i(TAG, "3 分钟没读到配对码,停止录屏");
                    Activation.get().needsUser(
                            "没读到配对码 —— 录屏开着的时候,要在「无线调试」里点一次"
                            + "「使用配对码配对设备」,让那个 6 位码的框出现。\n\n"
                            + "也可以回主界面点「填配对码」自己输。");
                    stopSelf();
                }
            }
        }, 1500);
    }

    /** 抓一帧,存成 PNG。 */
    private void grab() {
        Image img = null;
        try {
            img = reader.acquireLatestImage();
            if (img == null) return;
            Image.Plane p = img.getPlanes()[0];
            int w = img.getWidth(), h = img.getHeight();
            // 【rowStride 不等于 width*4】虚拟屏的缓冲区按硬件对齐补过边,
            // 直接按 width 读会得到一张斜掉的图 —— 必须按 stride 创建再裁。
            int stride = p.getRowStride(), pixel = p.getPixelStride();
            int pad = stride - pixel * w;
            ByteBuffer buf = p.getBuffer();
            Bitmap full = Bitmap.createBitmap(w + pad / pixel, h, Bitmap.Config.ARGB_8888);
            full.copyPixelsFromBuffer(buf);
            Bitmap bmp = Bitmap.createBitmap(full, 0, 0, w, h);
            full.recycle();

            File f = shotFile(this);
            try (FileOutputStream os = new FileOutputStream(f)) {
                bmp.compress(Bitmap.CompressFormat.PNG, 90, os);
            }
            Log.i(TAG, "抓到一帧 -> " + f + " (" + f.length() + " 字节)");

            // 认字:配对码和 IP:端口都在这一屏上,一次读全,连 mDNS 都不用了。
            //
            // 【先缩小再喂】整屏 1440x3200 = 13.8MB 的 RGB,ppocr 内部还要再翻几份;
            // 而配对码那几个数字很大,缩到一半照样认得出来。顺带也快不少。
            Bitmap small = scaleDown(bmp, 1600);
            String json = Ocr.detect(small);
            if (small != bmp) small.recycle();
            bmp.recycle();
            if (json != null) {
                String[] got = PairScan.scan(json);
                if (got != null) {
                    Log.i(TAG, "读到配对信息: 码=" + got[0] + " 端口=" + got[1]);
                    onPairInfo(got[0], got[1]);
                }
            }
            return;
        } catch (Throwable e) {
            Log.w(TAG, "抓帧失败", e);
        } finally {
            if (img != null) img.close();
        }
    }

    /**
     * 读到配对信息了 —— 直接配对 + 激活,用户一个字都不用打。
     *
     * 【读到就停录屏】录屏是很重的权限,活儿干完立刻撒手;留着它在后台录一整屏,
     * 既费电又会让用户在状态栏一直看到录屏图标,心里发毛。
     */
    private void onPairInfo(final String code, final String hostPort) {
        if (!done.compareAndSet(false, true)) return;   // 每 2 秒一帧,别重复配对
        final Context app = getApplicationContext();
        new Thread(() -> {
            try {
                String[] a = hostPort.split(":");
                boolean ok = Activator.wirelessActivate(
                        app, a[0], Integer.parseInt(a[1]), code,
                        s -> {
                            Log.i(TAG, "自动配对: " + s);
                            com.gomaton.local.Activation.get().step(s, 60);
                        });
                if (ok) {
                    com.gomaton.local.Cfg.setPairedOnce(app, true);
                    com.gomaton.local.Activation.get().ok("wireless");
                }
                // 失败时 wirelessActivate 已经把真实原因 say 出去了(那个回调写进了激活卡),
                // 这里不要再盖一句套话 —— 盖掉之后排查就只剩"失败"两个字。
            } finally {
                // 【一定要放开】不放的话看护会一直以为还在配对,内核挂了也不去拉。
                Activator.setAutoPairing(false);
            }
        }, "auto-pair").start();
        // 读到码就撒手:录屏是很重的权限,活儿干完立刻停,别让用户盯着状态栏的录屏图标发毛。
        stopSelf();
    }

    private final java.util.concurrent.atomic.AtomicBoolean done =
            new java.util.concurrent.atomic.AtomicBoolean(false);

    /** 按长边等比缩到 max 以内;本来就够小就原样返回(调用方靠引用相等判断要不要 recycle)。 */
    private static Bitmap scaleDown(Bitmap src, int max) {
        int w = src.getWidth(), h = src.getHeight();
        int longSide = Math.max(w, h);
        if (longSide <= max) return src;
        float k = (float) max / longSide;
        // 【必须是 ARGB_8888】JNI 那边只认这个格式(见 ocr_jni.cpp),
        // createScaledBitmap 会沿用源图的配置,而源图就是 ARGB_8888,所以这里是安全的。
        return Bitmap.createScaledBitmap(src, Math.round(w * k), Math.round(h * k), true);
    }

    private void foreground() {
        NotificationManager nm = (NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        if (Build.VERSION.SDK_INT >= 26 && nm != null) {
            nm.createNotificationChannel(
                    new NotificationChannel(CH, "读取配对码", NotificationManager.IMPORTANCE_LOW));
        }
        Notification.Builder b = Build.VERSION.SDK_INT >= 26
                ? new Notification.Builder(this, CH) : new Notification.Builder(this);
        Notification n = b.setContentTitle("正在读取配对码")
                .setContentText("打开「使用配对码配对设备」,我会自己把码读出来")
                .setSmallIcon(android.R.drawable.ic_menu_camera)
                .setOngoing(true)
                .build();
        if (Build.VERSION.SDK_INT >= 29) {
            startForeground(NOTI, n, android.content.pm.ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION);
        } else {
            startForeground(NOTI, n);
        }
    }

    private void cleanup() {
        // 【别把还在跑的配对也一起放掉】只有"没读到码就退场"才算结束;
        // 读到了的话 onPairInfo 那条线还在配对,由它自己在 finally 里放。
        if (!done.get()) Activator.setAutoPairing(false);
        try { if (vd != null) vd.release(); } catch (Throwable ignored) {}
        try { if (reader != null) reader.close(); } catch (Throwable ignored) {}
        try { if (mp != null) mp.stop(); } catch (Throwable ignored) {}
        try { if (th != null) th.quitSafely(); } catch (Throwable ignored) {}
        vd = null; reader = null; mp = null; th = null;
    }

    @Override public void onDestroy() { cleanup(); super.onDestroy(); }
}
