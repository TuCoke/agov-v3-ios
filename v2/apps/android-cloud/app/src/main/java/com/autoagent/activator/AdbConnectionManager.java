package com.autoagent.activator;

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
    protected String getDeviceName() { return "AutoAgent"; }

    /** 无线调试配对(host/port 来自 mDNS _adb-tls-pairing,code 用户输入)。 */
    public synchronized boolean pairCode(String host, int port, String code) {
        try {
            return pair(host, port, code);
        } catch (Throwable e) {
            return false;
        }
    }

    /** 连 host:port 跑一条 shell 命令,返回输出。 */
    public synchronized String exec(String host, int port, String cmd) throws Exception {
        return dest(host, port, "shell:" + cmd);
    }

    /** 连 host:port 发 tcpip:target,开一个稳定的明文 adb-tcp 端口(配对后用,便于后续直连)。 */
    public synchronized void tcpip(String host, int port, int target) {
        try {
            dest(host, port, "tcpip:" + target);
        } catch (Exception ignored) {
        }
    }

    private String dest(String host, int port, String destination) throws Exception {
        disconnect();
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
                new X500Name("CN=AutoAgent"), BigInteger.ONE, from, to, Locale.ROOT,
                new X500Name("CN=AutoAgent"), SubjectPublicKeyInfo.getInstance(pub.getEncoded()));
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
