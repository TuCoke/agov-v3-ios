package com.gomaton.local.activator;

import android.content.Context;
import android.os.Build;

import org.bouncycastle.asn1.x500.X500Name;
import org.bouncycastle.asn1.x509.SubjectPublicKeyInfo;
import org.bouncycastle.cert.X509v3CertificateBuilder;
import org.bouncycastle.cert.jcajce.JcaX509CertificateConverter;
import org.bouncycastle.jce.provider.BouncyCastleProvider;
import org.bouncycastle.operator.ContentSigner;
import org.bouncycastle.operator.jcajce.JcaContentSignerBuilder;

import java.io.File;
import java.io.FileInputStream;
import java.io.FileOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.math.BigInteger;
import java.security.KeyFactory;
import java.security.KeyPair;
import java.security.KeyPairGenerator;
import java.security.PrivateKey;
import java.security.PublicKey;
import java.security.Security;
import java.security.cert.Certificate;
import java.security.cert.CertificateFactory;
import java.security.spec.PKCS8EncodedKeySpec;
import java.security.spec.RSAKeyGenParameterSpec;
import java.util.Date;
import java.util.Locale;

import io.github.muntashirakon.adb.AbsAdbConnectionManager;
import io.github.muntashirakon.adb.AdbStream;

/**
 * App 内置 adb 客户端(对标 AutoGo privshell,用开源 libadb-android + BouncyCastle 自写,不引其闭源件)。
 * 生成/持久化 RSA-2048 + 自签 X.509(adb 认证要),支持:
 *   pairCode(无线调试配对)/ exec(shell: 跑命令)/ tcpip(开稳定 adb-tcp 端口)。
 */
public final class AdbConnectionManager extends AbsAdbConnectionManager {
    /**
     * exec 读输出的上限。脚本正常会打 DONE_MARK,读到就走 —— 这个数只是兜底
     * (脚本没跑到最后、或者输出被吞了)。给足 cp 66MB 的时间。
     */
    private static final int READ_MS = 20000;

    private static AdbConnectionManager instance;
    private final Context ctx;
    private PrivateKey privateKey;
    private Certificate certificate;

    public static synchronized AdbConnectionManager get(Context c) throws Exception {
        if (instance == null) instance = new AdbConnectionManager(c.getApplicationContext());
        return instance;
    }

    private AdbConnectionManager(Context c) throws Exception {
        this.ctx = c;
        setApi(Build.VERSION.SDK_INT);
        Security.addProvider(new BouncyCastleProvider());
        if (!load()) {
            gen();
            save();
        }
    }

    @Override
    protected PrivateKey getPrivateKey() { return privateKey; }

    @Override
    protected Certificate getCertificate() { return certificate; }

    @Override
    protected String getDeviceName() { return "Gomaton"; }

    /** 无线调试配对(host/port 来自 mDNS _adb-tls-pairing,code 用户输入)。 */
    /**
     * 【失败原因必须留下来】原来这里是 `catch (Throwable e) { return false; }` ——
     * 把真实异常整个吞掉,上层只能拿到一个 false,于是文案只好猜"码输错了或者框关了",
     * 而真机上排查时完全无从下手(明明码是对的、框也开着,就是失败)。
     * 现在把异常记下来,并通过 lastPairError() 交给上层显示。
     */
    private static volatile String lastPairError = "";

    public static String lastPairError() { return lastPairError; }

    public synchronized boolean pairCode(String host, int port, String code) {
        lastPairError = "";
        try {
            boolean ok = pair(host, port, code);
            if (!ok) lastPairError = "配对被拒(adbd 没接受这个码)";
            android.util.Log.i("Gomaton", "pair(" + host + ":" + port + ") = " + ok);
            return ok;
        } catch (Throwable e) {
            lastPairError = e.getClass().getSimpleName() + ": " + e.getMessage();
            android.util.Log.w("Gomaton", "pair 抛异常 " + host + ":" + port, e);
            return false;
        }
    }

    /**
     * 连 host:port 跑一条 shell 命令,返回输出。
     *
     * 【按 libadb 官方 README 的用法:开一个交互 shell,再把命令写进去】
     * 原来写的是 `openStream("shell:" + cmd)` 这种一次性形式 —— adb 协议本身认它,
     * 但 libadb 这么用会在读的时候抛 "Stream closed."。真机上花了很久才定位到:
     * adbd 侧日志明明是成功的(`Matched auth_key ... Gomaton` /
     * `Handshake succeeded` / `read thread spawning`),错却报在客户端这边,
     * 于是所有文案都在猜"没配对/没授权",而实际上连接一直是通的。
     * README 明确说这个 stream 要"先写后读",照它的路子走才稳。
     */
    public synchronized String exec(String host, int port, String cmd) throws Exception {
        if (!connect(host, port)) {
            throw new IllegalStateException("adb connect 失败: " + host + ":" + port);
        }
        StringBuilder out = new StringBuilder();
        AdbStream stream = null;
        try {
            stream = openStream("shell:");
            OutputStream os = stream.openOutputStream();
            // 末尾补 exit:不然这个 shell 一直开着,下面读输出会一直读不到 EOF
            os.write((cmd + "\nexit\n").getBytes(StandardCharsets.UTF_8));
            os.flush();
            // 【读取必须带超时,不能等 EOF】我们跑的脚本用 nohup 起了一个常驻进程
            // (内核)。只要有任何一个 fd 被它继承,这个流就【永远读不到 EOF】——
            // 表现是 exec 一直不返回,后面"内核起来了没"的检查根本执行不到,
            // 界面上的进度条就永远停在 85%,而内核其实已经在跑了(用户报的正是这个)。
            //
            // 用 available() 轮询而不是阻塞 read:拿到该拿的输出就走,反正这里的输出
            // 只用于失败时的诊断,不是任务结果。
            InputStream in = stream.openInputStream();
            byte[] buf = new byte[1024];
            long deadline = System.currentTimeMillis() + READ_MS;
            while (System.currentTimeMillis() < deadline) {
                int avail = in.available();
                if (avail > 0) {
                    int n = in.read(buf, 0, Math.min(avail, buf.length));
                    if (n < 0) break;
                    out.append(new String(buf, 0, n, StandardCharsets.UTF_8));
                    continue;
                }
                // 脚本自己打的完成标记 —— 读到它就确定跑完了,可以断开
                if (out.indexOf(Deploy.DONE_MARK) >= 0) break;
                try { Thread.sleep(50); } catch (InterruptedException e) { break; }
            }
        } finally {
            if (stream != null) try { stream.close(); } catch (Exception ignored) {}
            disconnect();
        }
        return out.toString();
    }

    /** 连 host:port 发 tcpip:target,开一个稳定的明文 adb-tcp 端口(配对后用,便于后续直连)。 */
    public synchronized void tcpip(String host, int port, int target) {
        try {
            dest(host, port, "tcpip:" + target);
        } catch (Exception ignored) {
        }
    }

    private String dest(String host, int port, String destination) throws Exception {
        // 【开头不要 disconnect】finally 里已经断过了,这一句是多余的;而且在"从未连接"
        // 的状态下调它,libadb 内部会进入已关闭状态 —— 接着 connect 虽然真的成功
        // (adbd 侧日志明确写着 Matched auth_key / Handshake succeeded / read thread spawning),
        // 但 openStream 拿到的是一个已经关掉的流,抛出来就是那句莫名的 "Stream closed."。
        // 真机上"配对也授权了却连不上端口"就是栽在这一句。
        if (!connect(host, port)) {
            throw new IllegalStateException("adb connect 失败: " + host + ":" + port);
        }
        StringBuilder out = new StringBuilder();
        AdbStream stream = null;
        try {
            stream = openStream(destination);
            try (InputStream in = stream.openInputStream()) {
                byte[] buf = new byte[1024];
                int n;
                while ((n = in.read(buf)) != -1) out.append(new String(buf, 0, n));
            }
        } finally {
            if (stream != null) try { stream.close(); } catch (Exception ignored) {}
            disconnect();
        }
        return out.toString();
    }

    public synchronized void closeQuietly() {
        try { disconnect(); } catch (Exception ignored) {}
    }

    // ---- RSA 密钥 + 自签证书(BouncyCastle)----
    private void gen() throws Exception {
        KeyPairGenerator g = KeyPairGenerator.getInstance("RSA");
        g.initialize(new RSAKeyGenParameterSpec(2048, RSAKeyGenParameterSpec.F4));
        KeyPair kp = g.generateKeyPair();
        privateKey = kp.getPrivate();
        PublicKey pub = kp.getPublic();
        ContentSigner signer = new JcaContentSignerBuilder("SHA256withRSA").build(privateKey);
        Date from = new Date(0L), to = new Date(2461449600000L); // ~2048
        X509v3CertificateBuilder cb = new X509v3CertificateBuilder(
                new X500Name("CN=Gomaton"), BigInteger.ONE, from, to, Locale.ROOT,
                new X500Name("CN=Gomaton"), SubjectPublicKeyInfo.getInstance(pub.getEncoded()));
        certificate = new JcaX509CertificateConverter().getCertificate(cb.build(signer));
    }

    private boolean load() {
        try {
            File k = new File(ctx.getFilesDir(), "adb_key");
            File c = new File(ctx.getFilesDir(), "adb.crt");
            if (!k.exists() || !c.exists()) return false;
            byte[] kb = new byte[(int) k.length()];
            try (FileInputStream in = new FileInputStream(k)) {
                if (in.read(kb) != kb.length) return false;
            }
            privateKey = KeyFactory.getInstance("RSA").generatePrivate(new PKCS8EncodedKeySpec(kb));
            try (FileInputStream in = new FileInputStream(c)) {
                certificate = CertificateFactory.getInstance("X.509").generateCertificate(in);
            }
            return true;
        } catch (Exception e) {
            new File(ctx.getFilesDir(), "adb_key").delete();
            new File(ctx.getFilesDir(), "adb.crt").delete();
            return false;
        }
    }

    private void save() {
        try {
            try (FileOutputStream o = new FileOutputStream(new File(ctx.getFilesDir(), "adb_key"))) {
                o.write(privateKey.getEncoded());
            }
            try (FileOutputStream o = new FileOutputStream(new File(ctx.getFilesDir(), "adb.crt"))) {
                o.write(certificate.getEncoded());
            }
        } catch (Exception ignored) {
        }
    }
}
