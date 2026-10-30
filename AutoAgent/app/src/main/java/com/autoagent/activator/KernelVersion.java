package com.autoagent.activator;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.net.HttpURLConnection;
import java.net.URL;

/**
 * 内核版本比对:本机跑的是哪版、服务端最新是哪版、是不是已经最新。
 *
 * 版本号规则是【时间戳 yyyyMMddHHmm】(如 202608111250):
 *   - 天然递增,后出的一定更大
 *   - 定长,直接字符串比较就能判新旧,不用解析语义化版本
 *   - 一眼看得出这版是什么时候出的
 * 早先用 1.0.1/1.0.2 这种手编号,既看不出先后也容易撞号。
 */
public final class KernelVersion {

    /**
     * 服务端上该架构的目标版本号;取不到返回空串(网络不通/没配服务端都算取不到)。
     *
     * 【v2 接口】GET /api/kernels/target?arch=amd64  →  {"version":"20261030170000"}
     * 只要设备级读权限,回一个字段。以前这里调的是 /api/kernels?arch=x86 并解析
     * 中文字段"版本" —— 那是 v1 的形状,v2 早就不返回它了,于是界面永远显示"最新版未知"。
     *
     * 架构名用 v2 的 GOARCH(amd64/arm64),不是 Android 的 ABI 名(x86_64/arm64-v8a):
     * 内核包文件名就是 kernel-<版本>-<GOARCH>.bin。
     */
    public static String latestFromServer(String serverUrl, String token, String abi) {
        String base = httpBase(serverUrl);
        if (base.isEmpty()) return "";
        String arch = (abi != null && abi.startsWith("x86")) ? "amd64" : "arm64";
        String body = get(base + "/api/kernels/target?arch=" + arch, token);
        if (body.isEmpty()) return "";
        String v = jsonString(body, "version");
        return v == null ? "" : v;
    }

    /** 极简 JSON 取值:找 "key":"value"。够用,不引第三方库。 */
    static String jsonString(String body, String key) {
        if (body == null) return null;
        String needle = "\"" + key + "\":\"";
        int i = body.indexOf(needle);
        if (i < 0) return null;
        int start = i + needle.length();
        int end = body.indexOf('"', start);
        return end > start ? body.substring(start, end) : null;
    }
    /**
     * 把 agent 的 ws(s):// 端点转成 http(s):// 基址。
     *
     * 壳里存的是给 agent 用的 WebSocket 地址(…/agent),而查版本要走 HTTP。
     * 直接拿 ws:// 去请求会失败,而失败在界面上只表现为"版本未知",很难看出原因。
     */
    static String httpBase(String ws) {
        if (ws == null) return "";
        String s = ws.trim();
        if (s.isEmpty()) return "";
        if (s.startsWith("wss://")) s = "https://" + s.substring(6);
        else if (s.startsWith("ws://")) s = "http://" + s.substring(5);
        else if (!s.startsWith("http")) s = "http://" + s; // 只填了 ip:port 的情况
        int i = s.indexOf("/agent");
        if (i > 0) s = s.substring(0, i);
        while (s.endsWith("/")) s = s.substring(0, s.length() - 1);
        return s;
    }

    /** true = 本机已是最新。取不到任一版本时返回 false(宁可显示"未知"也别谎报最新)。 */
    public static boolean isLatest(String local, String latest) {
        if (local == null || latest == null) return false;
        local = local.trim(); latest = latest.trim();
        if (local.isEmpty() || latest.isEmpty()) return false;
        return local.compareTo(latest) >= 0; // 时间戳定长,字典序即时间序
    }

    private static String get(String url, String token) {
        HttpURLConnection c = null;
        try {
            c = (HttpURLConnection) new URL(url).openConnection();
            if (token != null && !token.isEmpty()) c.setRequestProperty("Authorization", "Bearer " + token);
            c.setConnectTimeout(3000);  // 界面上 3 秒一刷,超时要短,不能把 UI 线程外的刷新拖住
            c.setReadTimeout(3000);
            if (c.getResponseCode() != 200) return "";
            try (InputStream in = c.getInputStream()) {
                ByteArrayOutputStream out = new ByteArrayOutputStream();
                byte[] buf = new byte[4096];
                int n;
                while ((n = in.read(buf)) > 0 && out.size() < 65536) out.write(buf, 0, n);
                return out.toString("UTF-8");
            }
        } catch (Exception e) {
            return "";
        } finally {
            if (c != null) c.disconnect();
        }
    }

    private KernelVersion() {}
}
