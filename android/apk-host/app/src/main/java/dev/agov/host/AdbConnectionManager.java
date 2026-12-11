package dev.agov.host;

import android.content.Context;
import android.os.Build;
import io.github.muntashirakon.adb.AbsAdbConnectionManager;
import io.github.muntashirakon.adb.AdbStream;
import org.bouncycastle.asn1.x500.X500Name;
import org.bouncycastle.cert.X509CertificateHolder;
import org.bouncycastle.cert.jcajce.JcaX509CertificateConverter;
import org.bouncycastle.cert.jcajce.JcaX509v3CertificateBuilder;
import org.bouncycastle.operator.ContentSigner;
import org.bouncycastle.operator.jcajce.JcaContentSignerBuilder;

import java.io.ByteArrayInputStream;
import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.math.BigInteger;
import java.nio.file.Files;
import java.security.KeyFactory;
import java.security.KeyPair;
import java.security.KeyPairGenerator;
import java.security.PrivateKey;
import java.security.SecureRandom;
import java.security.cert.Certificate;
import java.security.cert.CertificateFactory;
import java.security.cert.X509Certificate;
import java.security.spec.PKCS8EncodedKeySpec;
import java.util.Date;

/**
 * Local Wireless ADB connection manager (Android 11+ TLS 1.3 + SPAKE2+ pairing & shell activation).
 * 本机无线调试 ADB 连接管理器：持久化 RSA 密钥与 X.509 证书，支持免电脑、免 Shizuku 完成无线配对并拉起底座。
 */
public final class AdbConnectionManager extends AbsAdbConnectionManager {
    private static volatile AdbConnectionManager instance;

    private final PrivateKey privateKey;
    private final Certificate certificate;

    private AdbConnectionManager(Context ctx) throws Exception {
        setApi(Build.VERSION.SDK_INT);
        File keyFile = new File(ctx.getFilesDir(), "agov_adb_key.pk8");
        File certFile = new File(ctx.getFilesDir(), "agov_adb_cert.der");

        PrivateKey loadedKey = null;
        X509Certificate loadedCert = null;
        if (keyFile.exists() && certFile.exists()) {
            try {
                byte[] keyBytes = readAllBytes(keyFile);
                byte[] certBytes = readAllBytes(certFile);
                loadedKey = KeyFactory.getInstance("RSA").generatePrivate(new PKCS8EncodedKeySpec(keyBytes));
                loadedCert = (X509Certificate) CertificateFactory.getInstance("X.509")
                        .generateCertificate(new ByteArrayInputStream(certBytes));
            } catch (Throwable ignored) {
                loadedKey = null;
                loadedCert = null;
            }
        }

        if (loadedKey == null || loadedCert == null) {
            KeyPairGenerator kpg = KeyPairGenerator.getInstance("RSA");
            kpg.initialize(2048, new SecureRandom());
            KeyPair kp = kpg.generateKeyPair();
            loadedKey = kp.getPrivate();

            long now = System.currentTimeMillis();
            Date notBefore = new Date(now - 24L * 3600L * 1000L);
            Date notAfter = new Date(now + 10L * 365L * 24L * 3600L * 1000L);
            X500Name subject = new X500Name("CN=AGOVCloud");
            JcaX509v3CertificateBuilder builder = new JcaX509v3CertificateBuilder(
                    subject,
                    BigInteger.valueOf(now),
                    notBefore,
                    notAfter,
                    subject,
                    kp.getPublic()
            );
            ContentSigner signer = new JcaContentSignerBuilder("SHA256withRSA").build(loadedKey);
            X509CertificateHolder holder = builder.build(signer);
            loadedCert = new JcaX509CertificateConverter().getCertificate(holder);

            writeAllBytes(keyFile, loadedKey.getEncoded());
            writeAllBytes(certFile, loadedCert.getEncoded());
        }

        this.privateKey = loadedKey;
        this.certificate = loadedCert;
    }

    public static synchronized AdbConnectionManager getInstance(Context ctx) throws Exception {
        if (instance == null) {
            instance = new AdbConnectionManager(ctx.getApplicationContext());
        }
        return instance;
    }

    @Override
    protected PrivateKey getPrivateKey() {
        return privateKey;
    }

    @Override
    protected Certificate getCertificate() {
        return certificate;
    }

    @Override
    protected String getDeviceName() {
        return "AGOVCloud";
    }

    /**
     * Pairs via Android 11+ Wireless Debugging, auto-connects, and launches libagov_script.so under shell UID 2000.
     * 执行无线调试配对、自动连接调试端口并以 shell 权限后台脱离拉起 libagov_script.so。
     */
    public static String pairAndLaunch(Context ctx, String host, int pairPort, String pairingCode) {
        try {
            AdbConnectionManager mgr = getInstance(ctx);
            // Prefer 127.0.0.1 first on local device to avoid IPv6 link-local failures on Samsung/Pixel/OPPO/vivo.
            // 本机配对优先使用 127.0.0.1，避免三星/Pixel/OPPO/vivo 双栈 Wi-Fi 返回 fe80:: IPv6 导致配对失败。
            boolean paired = false;
            boolean connectFailed = false;
            try {
                paired = mgr.pair("127.0.0.1", pairPort, pairingCode);
            } catch (java.net.ConnectException | java.net.SocketTimeoutException | java.net.NoRouteToHostException netErr) {
                connectFailed = true;
            }
            // Only fallback to discovered Wi-Fi IP if 127.0.0.1 failed at TCP connect level (never consume a 6-digit code twice).
            // 仅在 127.0.0.1 无法建立 TCP 连接时才回退到局域网 IP，绝不重复消耗一次性 6 位配对码。
            if (!paired && connectFailed && host != null && !host.isEmpty() && !"127.0.0.1".equals(host)) {
                paired = mgr.pair(host, pairPort, pairingCode);
            }
            if (!paired) {
                return "配对失败：配对码可能已过期或输入错误，请重试";
            }
            return connectAndLaunch(ctx, mgr);
        } catch (Throwable e) {
            return "无线配对异常: " + (e.getMessage() != null ? e.getMessage() : e.getClass().getSimpleName());
        }
    }

    /**
     * Attempts silent activation using previously saved pairing keys (no pairing code needed).
     * 使用已保存的配对密钥尝试静默自动连接并激活（已配对过的设备无需再输配对码）。
     */
    public static String tryAutoConnectAndLaunch(Context ctx) {
        try {
            AdbConnectionManager mgr = getInstance(ctx);
            return connectAndLaunch(ctx, mgr);
        } catch (Throwable e) {
            return "自动无线连接失败: " + (e.getMessage() != null ? e.getMessage() : e.getClass().getSimpleName());
        }
    }

    private static String connectAndLaunch(Context ctx, AdbConnectionManager mgr) throws Exception {
        boolean connected = mgr.autoConnect(ctx, 6000);
        if (!connected) {
            return "无线调试连接失败：请确认系统「无线调试」开关已打开";
        }
        String nativeLibDir = ctx.getApplicationInfo().nativeLibraryDir;
        File bin = new File(nativeLibDir, "libagov_script.so");
        if (!bin.exists()) {
            return "未找到底座程序: " + bin.getAbsolutePath();
        }
        // Step 1: disable Phantom Process Killer (best-effort) and kill old agent processes in a SEPARATE stream
        // using bracketed regex ([l]ibagov_script.so) so pkill NEVER self-kills its own sh -c command line!
        // 步骤 1：在独立 shell 流中关闭幽灵进程限制并清理旧进程；必须用 [l] 字符类技巧，防止 pkill -f 误杀自身 sh -c 导致后续启动命令不执行！
        String prepCmd = "(device_config set_sync_disabled_for_tests persistent 2>/dev/null; "
                + "device_config put activity_manager max_phantom_processes 2147483647 2>/dev/null) || true; "
                + "pkill -9 -f '[d]ev.agov.server.Main' 2>/dev/null || true; "
                + "pkill -9 -f '[l]ibagov_script.so' 2>/dev/null || true; "
                + "pkill -9 -f '[a]gov-agent' 2>/dev/null || true";
        try (AdbStream prepStream = mgr.openStream("shell:" + prepCmd)) {
            Thread.sleep(350);
        }

        // Step 2: launch the new libagov_script.so cleanly via nohup sh -c (verified on Android 11~15 / HyperOS).
        // 步骤 2：使用实测全机型通用的 nohup sh -c 脱离拉起新版 libagov_script.so，彻底杜绝 setsid/env 参数兼容问题。
        String launchCmd = "nohup sh -c 'LD_LIBRARY_PATH=\"" + nativeLibDir + "\" \"" + bin.getAbsolutePath()
                + "\"' >/data/local/tmp/agov-agent.log 2>&1 </dev/null &";
        try (AdbStream launchStream = mgr.openStream("shell:" + launchCmd)) {
            Thread.sleep(500);
        }
        for (int i = 0; i < 15; i++) {
            if (ActivationManager.isAgentAlive()) {
                ApkChannelReader.syncPresetIfNeeded(ctx);
                return "OK";
            }
            Thread.sleep(300);
        }
        // Read last few lines of /data/local/tmp/agov-agent.log so any startup error is visible immediately.
        // 若启动超时，直接读取 /data/local/tmp/agov-agent.log 尾部报错返回，彻底告别盲猜。
        String errTail = "";
        try (AdbStream logStream = mgr.openStream("shell:tail -n 5 /data/local/tmp/agov-agent.log 2>&1")) {
            java.io.InputStream in = logStream.openInputStream();
            byte[] buf = new byte[512];
            int n = in.read(buf);
            if (n > 0) {
                errTail = " | 日志: " + new String(buf, 0, n, java.nio.charset.StandardCharsets.UTF_8).trim();
            }
        } catch (Throwable ignored) {
        }
        return "已通过无线调试下发启动命令，但 127.0.0.1:18821 暂未响应" + errTail;
    }

    private static byte[] readAllBytes(File f) throws IOException {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            return Files.readAllBytes(f.toPath());
        }
        byte[] out = new byte[(int) f.length()];
        try (java.io.FileInputStream fis = new java.io.FileInputStream(f)) {
            int off = 0;
            while (off < out.length) {
                int n = fis.read(out, off, out.length - off);
                if (n <= 0) break;
                off += n;
            }
        }
        return out;
    }

    private static void writeAllBytes(File f, byte[] data) throws IOException {
        try (FileOutputStream fos = new FileOutputStream(f)) {
            fos.write(data);
        }
    }
}
