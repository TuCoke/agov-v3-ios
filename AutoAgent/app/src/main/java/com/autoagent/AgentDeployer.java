package com.autoagent;

import android.content.Context;
import android.os.Build;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;

/**
 * 把 APK assets 里打包的 agent.bin + native 库 + 模型,部署到 /data/local/tmp。
 * assets 布局:  assets/<abi>/agent.bin, assets/<abi>/*.so, assets/models/*
 * app 自己写不了 /data/local/tmp,所以先拷到 app 私有目录,再用 su cp 过去 + 赋权。
 */
public class AgentDeployer {
    public static final String TMP = "/data/local/tmp";
    static final String[] LIBS = {"libc++_shared.so", "libopencv_java4.so", "libyolo.so", "libppocr.so"};
    static final String[] MODELS = {"yolov8n.bin", "yolov8n.param",
            "ocr_det.bin", "ocr_det.param", "ocr_rec.bin", "ocr_rec.param"};

    /** 设备主 abi。 */
    public static String deviceAbi() {
        for (String a : Build.SUPPORTED_ABIS) {
            if (a.equals("arm64-v8a") || a.equals("x86") || a.equals("x86_64")) return a;
        }
        return Build.SUPPORTED_ABIS[0];
    }

    /** 实际用哪套资产:优先设备 abi;x86_64 没打包就回退 x86(32 位 agent,和 deploy.bat 一致)。 */
    static String assetAbi(Context c) {
        String dev = deviceAbi();
        if (hasAsset(c, dev + "/agent.bin")) return dev;
        if (dev.equals("x86_64") && hasAsset(c, "x86/agent.bin")) return "x86";
        return dev;
    }

    static boolean hasAsset(Context c, String path) {
        try (InputStream is = c.getAssets().open(path)) { return true; }
        catch (Exception e) { return false; }
    }

    /** 部署(需 root)。返回可读日志。 */
    public static String deploy(Context c) {
        StringBuilder log = new StringBuilder();
        String abi = assetAbi(c);
        log.append("abi=").append(abi).append('\n');
        if (!hasAsset(c, abi + "/agent.bin"))
            return log.append("[X] assets 里没有 ").append(abi).append("/agent.bin(构建时没放进去?)").toString();

        boolean hasDex = hasAsset(c, "utils.dex"); // utils.dex 与 abi 无关(Java 框架桥)
        File dir = c.getFilesDir();
        try {
            copyAsset(c, abi + "/agent.bin", new File(dir, "agent.bin"));
            for (String l : LIBS) copyAsset(c, abi + "/" + l, new File(dir, l));
            for (String m : MODELS) copyAsset(c, "models/" + m, new File(dir, m));
            if (hasDex) copyAsset(c, "utils.dex", new File(dir, "utils.dex"));
        } catch (IOException e) {
            return log.append("[X] 拷 assets 失败: ").append(e.getMessage()).toString();
        }

        String d = dir.getAbsolutePath();
        Shell.su("cp -f " + d + "/agent.bin " + TMP + "/agent.bin");
        for (String l : LIBS) Shell.su("cp -f " + d + "/" + l + " " + TMP + "/" + l);
        for (String m : MODELS) Shell.su("cp -f " + d + "/" + m + " " + TMP + "/" + m);
        if (hasDex) Shell.su("cp -f " + d + "/utils.dex " + TMP + "/utils.dex");
        Shell.su("chmod 755 " + TMP + "/agent.bin");
        // verify:上面每条 su 的返回都没人看,su 会话若失效就是一条没执行。
        // 无条件返回 [OK] 会把"其实什么都没拷"显示成部署成功。
        String probe = Shell.su("ls -l " + TMP + "/agent.bin").trim();
        if (probe.isEmpty() || probe.contains("No such file")) {
            return log.append("[X] 部署失败:").append(TMP)
                    .append("/agent.bin 不存在(su 不可用?无 root 请走「激活」)").toString();
        }
        return log.append("[OK] 已部署到 ").append(TMP).append("\n").append(probe).toString();
    }

    static void copyAsset(Context c, String assetPath, File out) throws IOException {
        try (InputStream is = c.getAssets().open(assetPath);
             FileOutputStream os = new FileOutputStream(out)) {
            byte[] buf = new byte[65536];
            int n;
            while ((n = is.read(buf)) > 0) os.write(buf, 0, n);
        }
    }
}
