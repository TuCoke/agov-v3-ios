package com.autoagent;

import android.content.Context;
import android.os.Build;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;

/**
 * 把 APK assets 里打包的 agent.bin + native 库 + 模型,部署到 /data/local/tmp/autogov2。
 * assets 布局:  assets/<abi>/agent.bin, assets/<abi>/*.so, assets/models/*
 * app 自己写不了 /data/local/tmp/autogov2,所以先拷到 app 私有目录,再用 su cp 过去 + 赋权。
 */
public class AgentDeployer {
    public static final String TMP = "/data/local/tmp/autogov2";
    static final String[] LIBS = {"libc++_shared.so", "libopencv_java4.so", "libyolo.so", "libppocr.so"};
    static final String[] MODELS = {"yolov8n.bin", "yolov8n.param",
            "ocr_det.bin", "ocr_det.param", "ocr_rec.bin", "ocr_rec.param"};

    /** 设备主 abi(给日志和上报用,不参与挑资产)。 */
    public static String deviceAbi() {
        return Build.SUPPORTED_ABIS.length > 0 ? Build.SUPPORTED_ABIS[0] : "";
    }

    /**
     * 实际用哪套资产:【按设备自报的 SUPPORTED_ABIS 顺序,挑第一个 assets 里真有的】。
     *
     * 不写架构白名单 —— 原来是 `arm64-v8a / x86 / x86_64` 三个硬编码的名字加一条
     * "x86_64 没打包就回退 x86"的特例。每加一个架构就要在这儿补一条特例,漏了就是
     * 【设备明明能跑却说不支持】。而 SUPPORTED_ABIS 本身就是按"这台机器最想用哪个"
     * 排好的、并且天然包含所有兼容降级(x86_64 的机器列表里有 x86,arm64 的有 v7a),
     * 所以顺着它找就够了,回退逻辑是白送的。
     *
     * 一个都找不到(比如 arm64-only 的发布包装到了模拟器上)就返回主 abi,
     * 让调用方打出"assets 里没有 <abi>/agent.bin",而不是在拷文件时抛 IOException。
     */
    public static String assetAbi(Context c) {
        for (String a : Build.SUPPORTED_ABIS) {
            if (hasAsset(c, a + "/agent.bin")) return a;
        }
        return deviceAbi();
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
            // 源 asset 名多带 .bin:AGP 对 .so 后缀强制不压缩,存成 libX.so.bin 才压得掉;
            // 落地文件名仍是真 libX.so,加载不变。和 Assets.prepare 同款(见那里的注释)。
            for (String l : LIBS) copyAsset(c, abi + "/" + l + ".bin", new File(dir, l));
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
