package dev.agov.host;

import android.content.Context;
import java.io.File;
import java.io.FileOutputStream;
import java.io.OutputStream;
import java.io.RandomAccessFile;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.ByteBuffer;
import java.nio.ByteOrder;
import java.nio.charset.StandardCharsets;

/**
 * Reads dynamic JSON configuration injected into the APK v2/v3 Signing Block (ID 0x41474F56 "AGOV").
 * 从当前安装包的 APK v2/v3 签名块自定义扩展区（ID 0x41474F56）读取桌面端动态注入的连接配置。
 */
public final class ApkChannelReader {
    private static final int AGOV_CHANNEL_BLOCK_ID = 0x41474F56;
    private static final String APK_SIG_BLOCK_MAGIC = "APK Sig Block 42";
    private static final int EOCD_SIGNATURE = 0x06054b50;

    private static volatile boolean appliedThisSession = false;

    /**
     * Reads the injected JSON string from base.apk's Signing Block, or returns null if absent.
     * 从本机 base.apk 的签名块中读取动态注入的 JSON 字符串；若无预置块则返回 null。
     */
    public static String readPresetJson(Context ctx) {
        String apkPath = ctx.getApplicationInfo().sourceDir;
        if (apkPath == null || apkPath.isEmpty()) {
            return null;
        }
        try (RandomAccessFile raf = new RandomAccessFile(apkPath, "r")) {
            long fileLen = raf.length();
            if (fileLen < 22) return null;

            int tailLen = (int) Math.min(fileLen, 65535 + 22);
            byte[] tail = new byte[tailLen];
            raf.seek(fileLen - tailLen);
            raf.readFully(tail);

            int eocdRel = -1;
            for (int off = tailLen - 22; off >= 0; off--) {
                if (readU32LE(tail, off) == EOCD_SIGNATURE) {
                    int commentLen = readU16LE(tail, off + 20);
                    if (off + 22 + commentLen == tailLen) {
                        eocdRel = off;
                        break;
                    }
                }
            }
            if (eocdRel < 0) return null;

            long cdOff = readU32LE(tail, eocdRel + 16) & 0xFFFFFFFFL;
            if (cdOff < 32 || cdOff > fileLen) return null;

            byte[] footer = new byte[24];
            raf.seek(cdOff - 24);
            raf.readFully(footer);
            String magic = new String(footer, 8, 16, StandardCharsets.US_ASCII);
            if (!APK_SIG_BLOCK_MAGIC.equals(magic)) return null;

            long footerSize = ByteBuffer.wrap(footer, 0, 8).order(ByteOrder.LITTLE_ENDIAN).getLong();
            long blockStart = cdOff - (footerSize + 8);
            if (blockStart < 0 || footerSize > 4 * 1024 * 1024) return null;

            byte[] block = new byte[(int) (footerSize - 24)];
            raf.seek(blockStart + 8);
            raf.readFully(block);

            ByteBuffer bb = ByteBuffer.wrap(block).order(ByteOrder.LITTLE_ENDIAN);
            while (bb.remaining() >= 12) {
                long pairLen = bb.getLong();
                if (pairLen < 4 || pairLen > bb.remaining()) break;
                int id = bb.getInt();
                int valLen = (int) (pairLen - 4);
                if (id == AGOV_CHANNEL_BLOCK_ID) {
                    byte[] val = new byte[valLen];
                    bb.get(val);
                    String s = new String(val, StandardCharsets.UTF_8).trim();
                    return s.startsWith("{") ? s : null;
                }
                bb.position(bb.position() + valLen);
            }
        } catch (Throwable ignored) {
        }
        return null;
    }

    /**
     * Writes preset config to AGOV_RES/agov-agent-cloud.json if not yet present on disk.
     * 若本地尚未生成云控配置文件，则把 APK 预置配置写入 AGOV_RES/agov-agent-cloud.json。
     */
    public static void seedConfigFileIfAbsent(Context ctx, File resDir) {
        String preset = readPresetJson(ctx);
        if (preset == null || preset.isEmpty()) return;
        File cfgFile = new File(resDir, "agov-agent-cloud.json");
        if (cfgFile.exists() && cfgFile.length() > 10) return;
        try {
            resDir.mkdirs();
            try (FileOutputStream fos = new FileOutputStream(cfgFile)) {
                fos.write(preset.getBytes(StandardCharsets.UTF_8));
            }
        } catch (Throwable ignored) {
        }
    }

    /**
     * Automatically binds the running local agent whenever the APK carries a new/changed preset or is unbound.
     * 只要底座运行中且尚未绑定（或扫码重装了带新预置配置的 APK），自动静默提交 /v1/cloud/bind 完成上线，全程零人工点击。
     */
    public static void syncPresetIfNeeded(Context ctx) {
        String preset = readPresetJson(ctx);
        if (preset == null || preset.isEmpty()) {
            appliedThisSession = true;
            return;
        }
        android.content.SharedPreferences sp = ctx.getSharedPreferences("agov_apk_preset", Context.MODE_PRIVATE);
        String lastApplied = sp.getString("last_applied_json", "");
        boolean presetChanged = !preset.equals(lastApplied);
        if (appliedThisSession && !presetChanged) {
            return;
        }
        try {
            if (!presetChanged) {
                HttpURLConnection stConn = (HttpURLConnection) new URL("http://127.0.0.1:18821/v1/cloud/status").openConnection();
                stConn.setConnectTimeout(800);
                stConn.setReadTimeout(1000);
                stConn.setRequestMethod("GET");
                int code = stConn.getResponseCode();
                if (code >= 200 && code < 300) {
                    byte[] buf = new byte[2048];
                    int n = stConn.getInputStream().read(buf);
                    stConn.disconnect();
                    String body = n > 0 ? new String(buf, 0, n, StandardCharsets.UTF_8) : "";
                    if (body.contains("\"bound\":true")) {
                        appliedThisSession = true;
                        return;
                    }
                } else {
                    stConn.disconnect();
                    return;
                }
            }

            HttpURLConnection bindConn = (HttpURLConnection) new URL("http://127.0.0.1:18821/v1/cloud/bind").openConnection();
            bindConn.setConnectTimeout(1500);
            bindConn.setReadTimeout(2000);
            bindConn.setRequestMethod("POST");
            bindConn.setDoOutput(true);
            bindConn.setRequestProperty("Content-Type", "application/json");
            try (OutputStream os = bindConn.getOutputStream()) {
                os.write(preset.getBytes(StandardCharsets.UTF_8));
            }
            int bindCode = bindConn.getResponseCode();
            bindConn.disconnect();
            if (bindCode >= 200 && bindCode < 300) {
                sp.edit().putString("last_applied_json", preset).apply();
                appliedThisSession = true;
            }
        } catch (Throwable ignored) {
        }
    }

    public static void applyPresetIfUnbound(Context ctx) {
        syncPresetIfNeeded(ctx);
    }

    private static int readU16LE(byte[] b, int off) {
        return (b[off] & 0xFF) | ((b[off + 1] & 0xFF) << 8);
    }

    private static int readU32LE(byte[] b, int off) {
        return (b[off] & 0xFF)
                | ((b[off + 1] & 0xFF) << 8)
                | ((b[off + 2] & 0xFF) << 16)
                | ((b[off + 3] & 0xFF) << 24);
    }
}
