package com.gomaton.local.activator;

import android.content.Context;
import com.gomaton.local.Activation;
import android.util.Log;

import java.io.File;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;

/**
 * 把 APK 里的内核铺到手机上,并生成一个启动脚本。
 *
 * 【为什么要绕这么一圈】三个身份互相看不见对方的地盘:
 *   · APK 是普通应用:写不了 /data/local/tmp/autogov2(那是 shell 的地盘)
 *   · 内核要 shell 身份才能注入点击/读控件树,所以必须由 adb/su 来拉起
 *   · /sdcard 挂了 noexec,放在那儿的二进制【不能直接执行】
 *
 * 所以流程是:APK 写到自己的外部私有目录(shell 读得到)→ 生成一个 sh 脚本 →
 * 由 adb/su 执行那个脚本,脚本把文件 cp 到 /data/local/tmp/autogov2 再 chmod +x 起来。
 * 这是 AutoAgent 上跑了很久的路子,原样沿用。
 */
public final class Deploy {

    private static final String TAG = "Gomaton";

    /** 启动脚本跑完时打出的标记,客户端读到它就知道可以断开了。 */
    public static final String DONE_MARK = "__GOMATON_STARTED__";

    /** 内核工作目录(shell 的地盘)。 */
    public static final String KDIR = "/data/local/tmp/autogov2/gk";

    /** 和 build-apk.ps1 里那份清单必须一致 —— 少一个 so,内核加载即崩。 */
    private static final String[] LIBS = {
            "libopencv_java4.so", "libyolo.so", "libppocr.so", "libc++_shared.so"
    };

    /**
     * 铺资源 + 写启动脚本,返回脚本在 shell 眼里的路径。
     *
     * @param apiToken 本地 API 的口令(APK 生成的随机串,一并传给内核)
     */
    public static String prepare(Context c, String apiToken) throws Exception {
        File ext = c.getExternalFilesDir(null);
        if (ext == null) throw new IllegalStateException("拿不到外部私有目录");
        File src = new File(ext, "gk");
        if (!src.exists() && !src.mkdirs()) throw new IllegalStateException("建目录失败: " + src);

        String abi = pickAbi(c);
        if (abi == null) throw new IllegalStateException("这个包里没有适合本机的内核(CPU 架构不匹配)");
        Log.i(TAG, "[deploy] 用 " + abi + " 的内核");

        // 【每铺完一样就报一步】这一段要拷 66MB,在真机上十几秒,是整个激活里最慢的。
        // 不报进展的话用户面对的是一个毫无变化的界面(真机上第一次用就卡在这儿)。
        // 权重:资源占 0~70%,后面试各条路占 70~100%(见 KernelService.doActivate)。
        Activation a = Activation.get();

        a.step("正在铺内核(" + abi + ")…", 8);
        copyAsset(c, abi + "/kernel.bin", new File(src, "kernel.bin"));

        for (int i = 0; i < LIBS.length; i++) {
            a.step("正在铺运行库 " + (i + 1) + "/" + LIBS.length + "…", 15 + i * 10);
            copyAsset(c, abi + "/" + LIBS[i] + ".bin", new File(src, LIBS[i]));
        }

        // 模型:所有架构共用。没有也不致命(只是找图/OCR/YOLO 不可用),
        // 所以这里失败只记日志 —— 别让"没打模型"把整个激活挡死。
        a.step("正在铺识别模型…", 58);
        copyAssetDirQuietly(c, "models", new File(src, "models"));
        copyAssetQuietly(c, "utils.dex", new File(src, "utils.dex"));
        a.step("资源铺好了", 68);

        String vis = shellVisible(c, ext);
        String script = buildScript(vis, apiToken, logPath(c));
        File f = new File(ext, "start-kernel.sh");
        try (OutputStream os = new FileOutputStream(f)) {
            os.write(script.getBytes("UTF-8"));
        }
        return vis + "/start-kernel.sh";
    }

    /** 内核日志写在哪(壳要能读,所以放外部私有目录)。 */
    public static String logPath(Context c) {
        File ext = c.getExternalFilesDir(null);
        return shellVisible(c, ext) + "/kernel.log";
    }

    /** 心跳文件(壳靠它的 mtime 判活)。 */
    public static String heartbeatPath(Context c) {
        File ext = c.getExternalFilesDir(null);
        return shellVisible(c, ext) + "/kernel.hb";
    }

    /**
     * 外部私有目录在 shell 眼里的路径。
     *
     * 【不能直接用 getAbsolutePath()】App 看到的可能是 /storage/emulated/0/…,
     * 而 shell 那边的挂载视图不一样(多用户/沙盒),同一个路径进去可能是空的。
     * /sdcard/Android/data/<包名>/files 是两边都认的写法。
     */
    private static String shellVisible(Context c, File ext) {
        return "/sdcard/Android/data/" + c.getPackageName() + "/files";
    }

    /**
     * 挑一个本机能用的架构。
     *
     * 【按设备自己的偏好顺序挑,不按我们的】Build.SUPPORTED_ABIS 第一个就是它最想要的;
     * 我们只需要在里面找到第一个"包里恰好有"的。反过来(我们定顺序)会在
     * 64 位设备上挑出 32 位内核,能跑但慢一截。
     */
    private static String pickAbi(Context c) {
        try {
            String[] have = c.getAssets().list("");
            for (String want : android.os.Build.SUPPORTED_ABIS) {
                for (String h : have) {
                    if (h.equals(want)) return h;
                }
            }
        } catch (Exception e) {
            Log.w(TAG, "[deploy] 列 assets 失败: " + e);
        }
        return null;
    }

    /**
     * 启动脚本。由 shell 身份执行。
     *
     * 几处都是真机上踩出来的,别随手改:
     *  · **先 pkill 再 cp**:正在运行的二进制被覆盖会 ETXTBSY(文本文件忙),cp 直接失败
     *  · **`-x kernel.bin`**(按进程名精确匹配)而不是 `-f`:脚本自己是 sh,用 -f 会把自己杀掉
     *  · **重定向放最外层**:让内核的 fd0/1/2 全脱离 adb 管道,否则 adb 一断连内核跟着走
     *  · **LD_LIBRARY_PATH 和二进制指向同一个目录**:写成两处必然有一天漏改一处
     *  · **`</dev/null` + `& exit`**:adb shell 才会立刻返回;少了它这条命令会一直挂着
     */
    private static String buildScript(String src, String apiToken, String log) {
        StringBuilder sh = new StringBuilder();
        sh.append("set -e\n");
        sh.append("S=").append(src).append("/gk\n");
        sh.append("K=").append(KDIR).append("\n");
        sh.append("mkdir -p $K\n");
        // 旧内核先停:ETXTBSY 之外,还避免新旧两个进程抢单例锁
        sh.append("pkill -x kernel.bin 2>/dev/null || true\n");
        sh.append("sleep 1\n");
        sh.append("cp -f $S/kernel.bin $K/kernel.bin\n");
        for (String l : LIBS) sh.append("cp -f $S/").append(l).append(" $K/").append(l).append("\n");
        sh.append("[ -d $S/models ] && cp -rf $S/models/. $K/ 2>/dev/null || true\n");
        sh.append("[ -f $S/utils.dex ] && cp -f $S/utils.dex /data/local/tmp/autogov2/utils.dex || true\n");
        sh.append("chmod 755 $K/kernel.bin\n");
        sh.append("cd $K\n");
        String args = "-id " + "phone" + " -apitoken " + apiToken
                + " -heartbeat " + log.replace("kernel.log", "kernel.hb");
        sh.append("LD_LIBRARY_PATH=$K nohup $K/kernel.bin ").append(args)
                .append(" </dev/null >").append(log).append(" 2>&1 &\n");
        // 【打一个完成标记】客户端靠它知道"脚本跑完了,可以断开连接了"。
        // 没有它就只能靠超时:定短了会在 cp 那 66MB 的中途把 shell 掐掉(脚本半途而废),
        // 定长了每次激活都白等十几秒。见 AdbConnectionManager.exec 里的注释。
        sh.append("echo ").append(DONE_MARK).append("\n");
        sh.append("exit 0\n");
        return sh.toString();
    }

    // ---- assets 搬运 ----

    private static void copyAsset(Context c, String name, File dst) throws Exception {
        try (InputStream in = c.getAssets().open(name); OutputStream out = new FileOutputStream(dst)) {
            byte[] buf = new byte[64 * 1024];
            int n;
            while ((n = in.read(buf)) > 0) out.write(buf, 0, n);
        }
    }

    private static void copyAssetQuietly(Context c, String name, File dst) {
        try {
            copyAsset(c, name, dst);
        } catch (Exception e) {
            Log.w(TAG, "[deploy] 可选资源缺失 " + name + ": " + e);
        }
    }

    /**
     * 递归铺一个 assets 目录。
     *
     * 【必须递归】models 下面还有 ocr/ 和 yolo/ 两层。只铺一层的话
     * AssetManager.open("models/ocr") 会抛 FileNotFoundException(它是目录不是文件),
     * 表现是"找图/OCR/YOLO 静默不可用",而日志里只有一行看起来无害的"可选资源缺失"。
     */
    private static void copyAssetDirQuietly(Context c, String dir, File dst) {
        try {
            String[] names = c.getAssets().list(dir);
            if (names == null || names.length == 0) return;
            if (!dst.exists() && !dst.mkdirs()) return;
            for (String n : names) {
                String child = dir + "/" + n;
                String[] sub = c.getAssets().list(child);
                if (sub != null && sub.length > 0) {
                    copyAssetDirQuietly(c, child, new File(dst, n)); // 是目录,往下走
                } else {
                    copyAssetQuietly(c, child, new File(dst, n));
                }
            }
        } catch (Exception e) {
            Log.w(TAG, "[deploy] 铺 " + dir + " 失败: " + e);
        }
    }

    private Deploy() {}
}
