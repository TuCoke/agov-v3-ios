package com.autoagent.net;

import android.content.Context;

import com.autoagent.Config;

import org.json.JSONArray;
import org.json.JSONObject;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.util.ArrayList;
import java.util.List;

/**
 * 只读接口客户端：卡密当 Bearer 调服务端。
 *
 * 【为什么不用 Retrofit/OkHttp】现在只用五个接口，加两个依赖要处理混淆和体积；
 * HttpURLConnection 在 Android 上够用，也不需要线程池（调用都在工作线程里）。
 *
 * 【为什么从 ws 地址推 api 地址】用户只填一个服务端地址（wss://host/agent），
 * 而 REST 在同一个 host 上。这里把 ws/wss 换成 http/https、去掉 /agent 尾巴，
 * 避免让用户再填一遍 API 地址。
 */
public final class ApiClient {

    public static final class Me {
        public String name = "";
        public String roleName = "";
        public int usedSlots = 0;
        public int maxDevices = 0;
        public long expiresAt = 0;
    }

    public static final class Device {
        public String id = "";
        public String name = "";
        public String model = "";
        public long updatedAt = 0;
    }

    public static final class Template {
        public String id = "";
        public String version = "";
        public String digest = "";
        public String name = "";
        public String description = "";
        public int timeoutSec = 0;
    }

    private ApiClient() {}

    /** 由 Config.server 推出 REST 基地址；推不出来时返回空串。 */
    public static String base(Context c) {
        String s = Config.server(c);
        if (s == null) return "";
        s = s.trim();
        if (s.isEmpty()) return "";
        // 允许用户直接填 http(s) 地址（高级页里可能这么写）
        String out = s;
        if (out.startsWith("wss://")) out = "https://" + out.substring(6);
        else if (out.startsWith("ws://")) out = "http://" + out.substring(5);
        int slash = out.indexOf('/', out.indexOf("//") + 2);
        if (slash > 0) out = out.substring(0, slash);
        return out;
    }

    /** 卡密是否已经填过（登录页据此决定要不要跳过）。 */
    public static boolean hasToken(Context c) {
        String t = Config.token(c);
        return t != null && !t.trim().isEmpty();
    }

    public static Me me(Context c) throws Exception {
        JSONObject o = new JSONObject(get(c, "/api/me"));
        Me m = new Me();
        m.name = o.optString("name", "");
        m.roleName = o.optString("roleName", "");
        m.usedSlots = o.optInt("usedSlots", 0);
        m.maxDevices = o.optInt("maxDevices", 0);
        m.expiresAt = o.optLong("expiresAt", 0);
        return m;
    }

    public static List<Device> devices(Context c) throws Exception {
        JSONArray arr = new JSONArray(get(c, "/api/devices"));
        List<Device> out = new ArrayList<Device>();
        for (int i = 0; i < arr.length(); i++) {
            JSONObject o = arr.getJSONObject(i);
            Device d = new Device();
            d.id = o.optString("id", "");
            d.name = o.optString("name", d.id);
            d.model = o.optString("model", "");
            d.updatedAt = o.optLong("updatedAt", 0);
            out.add(d);
        }
        return out;
    }

    public static List<Template> templates(Context c) throws Exception {
        JSONObject o = new JSONObject(get(c, "/api/script-templates"));
        JSONArray arr = o.optJSONArray("items");
        List<Template> out = new ArrayList<Template>();
        if (arr == null) return out;
        for (int i = 0; i < arr.length(); i++) {
            JSONObject t = arr.getJSONObject(i);
            Template x = new Template();
            x.id = t.optString("id", "");
            x.version = t.optString("version", "");
            x.digest = t.optString("digest", "");
            x.name = t.optString("name", x.id);
            x.description = t.optString("description", "");
            x.timeoutSec = t.optInt("timeoutSec", 0);
            out.add(x);
        }
        return out;
    }

    /** 下发一次模板任务；返回 operation id，失败抛异常。 */
    public static String dispatch(Context c, Template t, String deviceId) throws Exception {
        JSONObject input = new JSONObject();
        input.put("templateId", t.id);
        input.put("version", t.version);
        input.put("digest", t.digest);
        JSONArray ids = new JSONArray();
        ids.put(deviceId);
        input.put("deviceIds", ids);
        input.put("params", new JSONObject());

        JSONObject body = new JSONObject();
        body.put("capability", "script.dispatch");
        JSONObject target = new JSONObject();
        target.put("kind", "function");
        target.put("id", "script.dispatch");
        body.put("target", target);
        body.put("input", input);

        JSONObject resp = new JSONObject(post(c, "/api/operations", body.toString()));
        JSONObject op = resp.optJSONObject("operation");
        if (op == null) throw new Exception("服务端没有返回操作");
        String state = op.optString("state", "");
        if (!"succeeded".equals(state)) {
            throw new Exception("预约未成功：" + op.optString("errorCode", state));
        }
        JSONObject output = op.optJSONObject("output");
        return output == null ? "" : output.optString("batchId", "");
    }

    // ---- HTTP ----

    private static String get(Context c, String path) throws Exception {
        return request(c, "GET", path, null);
    }

    private static String post(Context c, String path, String body) throws Exception {
        return request(c, "POST", path, body);
    }

    private static String request(Context c, String method, String path, String body) throws Exception {
        String base = base(c);
        if (base.isEmpty()) throw new Exception("还没配置服务端地址");
        String token = Config.token(c);
        if (token == null || token.trim().isEmpty()) throw new Exception("还没填卡密");

        HttpURLConnection conn = null;
        try {
            conn = (HttpURLConnection) new URL(base + path).openConnection();
            conn.setRequestMethod(method);
            conn.setConnectTimeout(10000);
            conn.setReadTimeout(20000);
            conn.setRequestProperty("Authorization", "Bearer " + token.trim());
            conn.setRequestProperty("Accept", "application/json");
            if (body != null) {
                conn.setDoOutput(true);
                conn.setRequestProperty("Content-Type", "application/json; charset=utf-8");
                OutputStream os = conn.getOutputStream();
                os.write(body.getBytes("UTF-8"));
                os.flush();
                os.close();
            }
            int code = conn.getResponseCode();
            if (code == 401) throw new Exception("卡密无效或已过期");
            if (code >= 400) {
                String err = read(conn.getErrorStream());
                if (err == null || err.trim().isEmpty()) err = "HTTP " + code;
                throw new Exception(err.trim());
            }
            return read(conn.getInputStream());
        } finally {
            if (conn != null) conn.disconnect();
        }
    }

    private static String read(InputStream in) throws Exception {
        if (in == null) return "";
        try {
            ByteArrayOutputStream bos = new ByteArrayOutputStream();
            byte[] buf = new byte[4096];
            int n;
            while ((n = in.read(buf)) > 0) bos.write(buf, 0, n);
            return new String(bos.toByteArray(), "UTF-8");
        } finally {
            try { in.close(); } catch (Exception ignored) {}
        }
    }
}
