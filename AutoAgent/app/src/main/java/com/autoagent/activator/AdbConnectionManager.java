package com.autoagent.activator;

import android.content.Context;

import com.autoagent.adb.AdbKit;

import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.security.KeyPair;

/**
 * App 内置 adb 客户端：配对 / 跑 shell 命令 / 开 tcpip 端口。
 *
 * 【为什么从 libadb-android 换成自带的协议栈】
 * libadb 3.1.1（上游最新）在小米 12S Pro 上配对必失败，38 毫秒就抛：
 *
 *   SSLException: java.lang.NoSuchMethodException:
 *     com.android.org.conscrypt.Conscrypt.exportKeyingMaterial(
 *         class javax.net.ssl.SSLSocket, class java.lang.String, class [B, int)
 *
 * 它用反射调 Conscrypt 的内部方法导出 TLS 密钥材料，而这台 ROM 里那个重载不是 public，
 * 反射找不到；换 ROM 就可能换签名，属于"押在别人的私有实现上"。
 *
 * 现在用的是 com.autoagent.adb（源自 Mika 的 core/adb，Apache-2.0），导出密钥材料走
 * 系统公开入口 android.net.ssl.SSLSockets.exportKeyingMaterial —— 这是 android.jar 里
 * 就有的 API，不再依赖某个 ROM 的 Conscrypt 实现。
 *
 * 身份仍是 RSA-2048 + 自签名证书，私钥存 App 私有目录（adb_key），配对一次后设备认得它。
 */
public final class AdbConnectionManager {
    private static final String DEVICE_NAME = "AutoAgent";
    private static AdbConnectionManager instance;

    private final Context ctx;
    private KeyPair keyPair;

    public static synchronized AdbConnectionManager get(Context c) throws Exception {
        if (instance == null) instance = new AdbConnectionManager(c.getApplicationContext());
        return instance;
    }

    private AdbConnectionManager(Context c) throws Exception {
        this.ctx = c;
        if (!load()) {
            gen();
            save();
        }
        if (keyPair == null) throw new IllegalStateException("adb 身份初始化失败");
    }

    /**
     * 无线调试配对（host/port 来自配对框或 mDNS，code 是用户输入或无障碍读到的）。
     *
     * @return null 表示成功；否则是失败原因（含异常类型，便于排查）
     */
    public synchronized String pairError(String host, int port, String code) {
        try {
            return AdbKit.pair(keyPair, DEVICE_NAME, host, port, code, 15000);
        } catch (Throwable e) {
            String m = e.getMessage();
            return e.getClass().getSimpleName() + (m == null ? "" : (": " + m));
        }
    }

    /** 兼容老调用方的布尔版本。 */
    public synchronized boolean pairCode(String host, int port, String code) {
        return pairError(host, port, code) == null;
    }

    /** 连 host:port 跑一条 shell 命令，返回输出。 */
    public synchronized String exec(String host, int port, String cmd) throws Exception {
        return AdbKit.shell(keyPair, DEVICE_NAME, host, port, cmd, 15000);
    }

    /**
     * 走无线调试的 TLS 连接跑一条 shell 命令（连接端点自己扫出来）。
     *
     * 这条是配对成功后的正路：不依赖 mDNS、不碰 5555 明文端口。
     */
    public synchronized String execTls(String cmd) throws Exception {
        return AdbKit.shellViaScannedPort(keyPair, DEVICE_NAME, cmd, 15000);
    }

    /** 连 host:port 发 tcpip:target，开一个稳定的明文 adb-tcp 端口。 */
    public synchronized void tcpip(String host, int port, int target) {
        try {
            AdbKit.exec(keyPair, DEVICE_NAME, host, port, "tcpip:" + target, 15000);
        } catch (Throwable ignored) {
        }
    }

    public synchronized void closeQuietly() {
        // 每条命令都是独立连接，这里没有长连接要关；保留方法是为了不破坏调用方。
    }

    // ---- 身份存取 ----

    private void gen() throws Exception {
        // 生成交给协议栈（它同时产出自签名证书），我们只持久化 PKCS#8 私钥。
        keyPair = AdbKit.generateIdentity(DEVICE_NAME).keyPair;
    }

    private boolean load() {
        try {
            File k = new File(ctx.getFilesDir(), "adb_key");
            if (!k.exists()) return false;
            byte[] kb = new byte[(int) k.length()];
            try (FileInputStream in = new FileInputStream(k)) {
                if (in.read(kb) != kb.length) return false;
            }
            keyPair = AdbKit.loadIdentity(kb, DEVICE_NAME);
            return keyPair != null;
        } catch (Exception e) {
            new File(ctx.getFilesDir(), "adb_key").delete();
            new File(ctx.getFilesDir(), "adb.crt").delete();
            return false;
        }
    }

    private void save() {
        try {
            byte[] pkcs8 = keyPair.getPrivate().getEncoded();
            try (FileOutputStream o = new FileOutputStream(new File(ctx.getFilesDir(), "adb_key"))) {
                o.write(pkcs8);
            }
        } catch (Exception ignored) {
        }
    }
}
