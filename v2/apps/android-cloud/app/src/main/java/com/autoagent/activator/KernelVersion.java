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

    /** 服务端上该架构的最新版本号;取不到返回空串(网络不通/没配服务端都算取不到)。 */
    public static String latestFromServer(String serverUrl, String token, String abi) {
        String base = httpBase(serverUrl);
        if (base.isEmpty()) return "";
        String arch = abi != null && abi.startsWith("x86") ? "x86" : "arm64";
        String url = base + "/api/kernels?arch=" + arch;
        if (token != null && !token.isEmpty()) url += "&token=" + token;
        String body = get(url);
        if (body.isEmpty()) return "";
        // 服务端返回 {"版本":"202608111250",...};字段名是中文,按字面找即可
        int i = body.indexOf("\"版本\":\"");
        if (i < 0) return "";
        int j = body.indexOf('"', i + 7);
        return j > i ? body.substring(i + 7, j) : "";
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

    private static String get(String url) {
        HttpURLConnection c = null;
        try {
            c = (HttpURLConnection) new URL(url).openConnection();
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
