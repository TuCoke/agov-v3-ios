package com.gomaton.local.shizuku;

import android.content.ComponentName;
import android.content.Context;
import android.content.ServiceConnection;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.IBinder;
import android.util.Log;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

import rikka.shizuku.Shizuku;

/**
 * Shizuku 后端 —— 免电脑激活现在只走这一条。
 *
 * 【为什么是它,而不是我们自己配对】安卓 11+ 想在没有电脑的情况下拿到 shell 身份,
 * 系统只留了一条路:无线调试 + 一次六位配对码。这是授权边界,不是实现差距 ——
 * Shizuku 官方手册里免电脑启动的第 4 步原文就是 "Enter pairing code in Shizuku's
 * notification"。真机日志也印证过:我们自己的密钥去连无线调试端口,adbd 直接回
 * "ADB pairing is required"。
 *
 * 所以与其让每个用户在我们这儿再输一次码,不如认准 Shizuku:用户在它那里输过的那一次,
 * 我们直接复用 —— 我们这边一个输入框都不出现。
 *
 * 【拿到的是什么身份】Shizuku.getUid() 返回 2000(adb shell);有 root 的机器上是 0。
 * 两种都够内核用。
 */
public final class Shz {

    private static final String TAG = "Gomaton";

    /** Shizuku 应用的包名(管理器本体)。 */
    public static final String PKG = "moe.shizuku.privileged.api";

    /** 我们向 Shizuku 要权限时用的请求码。 */
    public static final int REQ_CODE = 3731;

    /** 装了 Shizuku 吗。没装的话要引导去装,而不是报"连不上"。 */
    public static boolean installed(Context c) {
        try {
            c.getPackageManager().getPackageInfo(PKG, 0);
            return true;
        } catch (PackageManager.NameNotFoundException e) {
            return false;
        } catch (Throwable e) {
            return false;
        }
    }

    /**
     * Shizuku 服务正在跑吗。
     *
     * 【装了 ≠ 在跑】Shizuku 自己每次重启后也要被激活一次。这两种情况给用户的提示
     * 完全不同(去装 / 去打开 Shizuku 点启动),混在一起说他就不知道该干嘛。
     */
    public static boolean running() {
        try {
            return Shizuku.pingBinder();
        } catch (Throwable e) {
            return false;
        }
    }

    /** 用户在 Shizuku 里允许我们了吗。 */
    public static boolean granted() {
        try {
            // v10 及更早没有权限这套机制,我们直接不支持 —— 那些版本早该升了。
            if (Shizuku.isPreV11()) return false;
            return Shizuku.checkSelfPermission() == PackageManager.PERMISSION_GRANTED;
        } catch (Throwable e) {
            return false;
        }
    }

    /**
     * 弹 Shizuku 的授权框。**必须在 Activity 还在前台时调**,否则那个框出不来。
     * 结果通过 Shizuku.addRequestPermissionResultListener 回来。
     */
    public static void request() {
        try {
            Shizuku.requestPermission(REQ_CODE);
        } catch (Throwable e) {
            Log.w(TAG, "向 Shizuku 要权限失败: " + e);
        }
    }

    /** 用户明确拒绝过(拒绝之后再 requestPermission 是不会弹框的,得引导他去 Shizuku 里改)。 */
    public static boolean denied() {
        try {
            return !Shizuku.isPreV11() && Shizuku.shouldShowRequestPermissionRationale();
        } catch (Throwable e) {
            return false;
        }
    }

    /** 一句话说清现在卡在哪 —— 没问题时返回 null。 */
    public static String why(Context c) {
        if (!installed(c)) return "没装 Shizuku";
        if (!running()) return "Shizuku 装了但没在运行(要在 Shizuku 里启动一次)";
        if (denied()) return "在 Shizuku 里被拒绝过(要去 Shizuku 的「已授权应用」里改回来)";
        if (!granted()) return "还没在 Shizuku 里允许我们";
        return null;
    }

    // ---- 随包带的 Shizuku 安装包 ----

    /** assets 里那份 Shizuku 安装包的名字(由 build-apk.ps1 铺进去)。 */
    private static final String ASSET = "shizuku.apk";

    /** 包里带 Shizuku 安装包吗。老版本的包没有,那就只能叫用户自己去下。 */
    public static boolean bundled(Context c) {
        try {
            c.getAssets().open(ASSET).close();
            return true;
        } catch (Throwable e) {
            return false;
        }
    }

    /**
     * 装随包带的那份 Shizuku。返回 null = 安装器已经拉起来了,否则返回要告诉用户的话。
     *
     * 【为什么要随包带】免电脑激活只剩 Shizuku 这一条路,而让不懂的用户自己去 GitHub
     * 找 APK 基本等于劝退。Shizuku 是 Apache-2.0,原样分发没问题,而且我们一个字节都不改 ——
     * 装上去显示的就是 Shizuku 本尊,以后它自己也能正常升级。
     */
    public static String installBundled(Context c) {
        if (installed(c)) return "已经装过 Shizuku 了";
        if (!bundled(c)) return "这个安装包里没带 Shizuku —— 去 github.com/RikkaApps/Shizuku 下一个";

        // 安卓 8 起装包要「安装未知应用」这个开关,而且它是**按来源应用**给的。
        // 【不静默失败】没开的话安装器根本不会出现,用户以为点了没反应。
        if (android.os.Build.VERSION.SDK_INT >= 26
                && !c.getPackageManager().canRequestPackageInstalls()) {
            try {
                c.startActivity(new android.content.Intent(
                        android.provider.Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,
                        Uri.parse("package:" + c.getPackageName()))
                        .addFlags(android.content.Intent.FLAG_ACTIVITY_NEW_TASK));
            } catch (Throwable ignored) {
            }
            return "先允许 Gomaton 安装应用(刚打开的那一页,把开关打开),再回来点一次";
        }

        try {
            File f = new File(c.getCacheDir(), ApkProvider.NAME);
            // 【比对大小,不是只看存在】上次拷到一半被杀掉的话文件是在的但装不了,
            // 而报出来的是"安装包已损坏",完全看不出是我们没拷完。
            long want = assetSize(c);
            if (!f.exists() || f.length() != want) {
                try (InputStream in = c.getAssets().open(ASSET);
                     OutputStream out = new FileOutputStream(f)) {
                    byte[] buf = new byte[64 * 1024];
                    int n;
                    while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
                }
            }
            Uri u = Uri.parse("content://" + ApkProvider.AUTH + "/" + ApkProvider.NAME);
            c.startActivity(new android.content.Intent(android.content.Intent.ACTION_VIEW)
                    .setDataAndType(u, "application/vnd.android.package-archive")
                    .addFlags(android.content.Intent.FLAG_GRANT_READ_URI_PERMISSION
                            | android.content.Intent.FLAG_ACTIVITY_NEW_TASK));
            return null;
        } catch (Throwable e) {
            Log.w(TAG, "装 Shizuku 失败", e);
            return "没能拉起安装器:" + e;
        }
    }

    private static long assetSize(Context c) {
        long n = 0;
        try (InputStream in = c.getAssets().open(ASSET)) {
            byte[] buf = new byte[64 * 1024];
            int r;
            while ((r = in.read(buf)) > 0) n += r;
        } catch (Throwable ignored) {
        }
        return n;
    }

    // ---- 跑命令 ----

    private static final Shizuku.UserServiceArgs ARGS = new Shizuku.UserServiceArgs(
            new ComponentName("com.gomaton.local", ShellService.class.getName()))
            .daemon(false)                    // 跟着我们的进程走,不常驻 —— 内核自己是 detach 的,不靠它活着
            .processNameSuffix("shell")
            .debuggable(false)
            .version(1);

    /**
     * 借 Shizuku 用 shell 身份跑一条命令。失败抛异常(原因是能给用户看的话)。
     *
     * 【必须在子线程调】onServiceConnected 回调是在主线程上来的,在主线程等这个闩
     * 会自己把自己锁死。调用方(Activator)本来就跑在 gomaton-activate 线程上。
     */
    public static String exec(final String cmd) throws Exception {
        if (!running()) throw new IllegalStateException("Shizuku 没在运行");
        if (!granted()) throw new IllegalStateException("Shizuku 还没允许我们");

        final CountDownLatch latch = new CountDownLatch(1);
        final String[] out = new String[1];
        final Throwable[] err = new Throwable[1];

        ServiceConnection conn = new ServiceConnection() {
            @Override public void onServiceConnected(ComponentName cn, IBinder binder) {
                try {
                    if (binder == null || !binder.pingBinder()) {
                        err[0] = new IllegalStateException("Shizuku 给回来的 binder 是空的");
                    } else {
                        IShellService s = IShellService.Stub.asInterface(binder);
                        Log.i(TAG, "Shizuku shell 身份: " + s.whoami());
                        out[0] = s.exec(cmd);
                    }
                } catch (Throwable t) {
                    err[0] = t;
                } finally {
                    latch.countDown();
                }
            }
            @Override public void onServiceDisconnected(ComponentName cn) {
                latch.countDown();
            }
        };

        Shizuku.bindUserService(ARGS, conn);
        // 【给到 40 秒】第一次绑要现拉一个 app_process 起来,而命令本身要拷 66MB 资源。
        boolean ok = latch.await(40, TimeUnit.SECONDS);
        try {
            Shizuku.unbindUserService(ARGS, conn, true);
        } catch (Throwable ignored) {
        }

        if (!ok) throw new IllegalStateException("Shizuku 服务 40 秒没连上");
        if (err[0] != null) throw new Exception("Shizuku 跑命令失败: " + err[0], err[0]);
        return out[0] == null ? "" : out[0];
    }

    private Shz() {}
}
