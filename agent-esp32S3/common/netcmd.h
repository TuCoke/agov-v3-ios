// netcmd.h —— 板子的网络命令通道(两档固件共用)
// ---------------------------------------------------------------------------
// 1) WiFi:config 填了 ssid 就连路由(STA);没填或 15s 连不上 -> 板子自己开热点(AP),
//    SSID=name(与蓝牙名同),密码=token(不足 8 位则开放),IP 固定 192.168.4.1。
//    这样没有路由/不想给密码/OTG 档只有一个 USB 口时,照样能远程发命令。
// 2) 同一个 TCP 端口(config 的 port)自动识别两种协议:
//    - 第一行以 "GET " 开头 -> 当 HTTP 请求处理,回 JSON 后断开(浏览器/curl/任何 HTTP 客户端)
//    - 否则 -> 裸文本命令(tap/swipe/...),每行一条,长连接(nc / 以后手机 agent 中继)
// 3) HTTP 路由(坐标 0.0~1.0):
//    GET /ping                                    -> {"ok":true,"id":..,"reply":"pong ..."}
//    GET /tap?x=0.5&y=0.5
//    GET /doubletap?x=&y=
//    GET /longpress?x=&y=[&ms=800]
//    GET /swipe?n=5[&dir=down|up|left|right][&ms=400][&gap=500]   n 次滑动,默认向下
//    GET /swipe?x1=&y1=&x2=&y2=[&n=][&ms=][&gap=]                 显式起止点
//    GET /pinch?x=0.5&y=0.5&dir=in|out[&ms=400]                   双指缩放(in=放大)
//    GET /pinch?x=&y=&g0=&g1=[&ms=]                               显式半间距 0..0.5
//    GET /down?x=&y=   /move?x=&y=   /up
//    GET /key?name=back|home|recents|menu|search|volup|voldown|mute|play|next|prev|power|wake|enter|backspace|tab|esc
//    GET /text?s=hello+world                       -> 英文打字(中文打不了)
//    GET /cmd?c=tap+0.5+0.5                       -> 裸命令透传(URL 编码)
//    GET /  或 /help                              -> 纯文本帮助
// 实现上 HTTP 只是把请求翻成一条条文本命令交给 handleLine(),所以两档固件零重复、协议只有一份。
// ---------------------------------------------------------------------------
#pragma once
#include <Arduino.h>
#include <WiFi.h>

// 各固件实现:执行一条文本命令,回复写到 reply
void handleLine(const String &raw, Print *reply);

namespace netcmd {

// 把 handleLine 的回复收进字符串
class StringPrint : public Print {
public:
    String s;
    size_t write(uint8_t c) override { s += (char)c; return 1; }
    size_t write(const uint8_t *b, size_t n) override { s.concat((const char *)b, n); return n; }
};

static WiFiServer server(8080);
static WiFiClient client;
static String buf;
static bool up = false;
static uint16_t port = 8080;
static const char *tag = "[net]";
static String boardId;
static const int MAX_REPEAT = 50;  // /swipe?n= 上限,免得一个请求把板子占几分钟

static String run(const String &cmd) {
    StringPrint p;
    handleLine(cmd, &p);
    p.s.trim();
    return p.s;
}

static String urldecode(const String &s) {
    String o;
    o.reserve(s.length());
    for (int i = 0; i < (int)s.length(); i++) {
        char c = s[i];
        if (c == '+') o += ' ';
        else if (c == '%' && i + 2 < (int)s.length()) {
            char h[3] = { s[i + 1], s[i + 2], 0 };
            o += (char)strtol(h, nullptr, 16);
            i += 2;
        } else o += c;
    }
    return o;
}

// query "a=1&b=2" 里取 key 的值(已 URL 解码),没有返回 def
static String qp(const String &q, const char *key, const String &def) {
    String k = String(key) + "=";
    int i = 0;
    while (i <= (int)q.length()) {
        int amp = q.indexOf('&', i);
        if (amp < 0) amp = q.length();
        String kv = q.substring(i, amp);
        if (kv.startsWith(k)) return urldecode(kv.substring(k.length()));
        i = amp + 1;
    }
    return def;
}
static bool has(const String &q, const char *key) { return qp(q, key, "\x01") != "\x01"; }

static String jsonEsc(const String &s) {
    String o;
    for (size_t i = 0; i < s.length(); i++) {
        char c = s[i];
        if (c == '"' || c == '\\') { o += '\\'; o += c; }
        else if (c == '\n') o += "\\n";
        else if (c != '\r') o += c;
    }
    return o;
}

static void sendHttp(WiFiClient &c, int code, const String &body, const char *ctype = "application/json") {
    const char *st = code == 200 ? "OK" : (code == 404 ? "Not Found" : "Bad Request");
    c.printf("HTTP/1.1 %d %s\r\nContent-Type: %s; charset=utf-8\r\n"
             "Access-Control-Allow-Origin: *\r\nConnection: close\r\nContent-Length: %u\r\n\r\n",
             code, st, ctype, (unsigned)body.length());
    c.print(body);
    c.flush();
}

static const char HELP[] =
    "board HTTP API (coords 0.0~1.0)\n"
    "GET /ping\n"
    "GET /tap?x=0.5&y=0.5\n"
    "GET /doubletap?x=0.5&y=0.5\n"
    "GET /longpress?x=0.5&y=0.5[&ms=800]\n"
    "GET /swipe?n=5[&dir=down|up|left|right][&ms=400][&gap=500]\n"
    "GET /swipe?x1=0.5&y1=0.3&x2=0.5&y2=0.75[&n=1][&ms=400][&gap=500]\n"
    "GET /pinch?x=0.5&y=0.5&dir=in|out[&ms=400]   (in=zoom in)\n"
    "GET /pinch?x=0.5&y=0.5&g0=0.05&g1=0.35[&ms=400]\n"
    "GET /down?x=&y=   GET /move?x=&y=   GET /up\n"
    "GET /key?name=back|home|recents|menu|search|volup|voldown|mute|play|next|prev|power|wake|enter|backspace|tab|esc\n"
    "GET /text?s=hello+world   (ASCII only)\n"
    "GET /cmd?c=tap+0.5+0.5   (raw command passthrough)\n"
    "raw text on same port: nc <ip> <port> then type: tap 0.5 0.5\n";

static void handleHttp(WiFiClient &c, const String &reqLine) {
    // "GET /swipe?n=5 HTTP/1.1"
    int sp1 = reqLine.indexOf(' ');
    int sp2 = reqLine.indexOf(' ', sp1 + 1);
    String target = sp1 > 0 ? reqLine.substring(sp1 + 1, sp2 > 0 ? sp2 : (int)reqLine.length()) : "/";
    // 吃掉请求头直到空行
    uint32_t t0 = millis();
    while (c.connected() && millis() - t0 < 800) {
        String h = c.readStringUntil('\n');
        h.trim();
        if (h.length() == 0) break;
    }
    String path = target, query;
    int qm = target.indexOf('?');
    if (qm >= 0) { path = target.substring(0, qm); query = target.substring(qm + 1); }

    if (path == "/" || path == "/help") { sendHttp(c, 200, HELP, "text/plain"); return; }
    if (path == "/ping") {
        sendHttp(c, 200, "{\"ok\":true,\"id\":\"" + jsonEsc(boardId) + "\",\"reply\":\"" + jsonEsc(run("ping")) + "\"}");
        return;
    }
    if (path == "/tap" || path == "/down" || path == "/move" || path == "/doubletap") {
        if (!has(query, "x") || !has(query, "y")) { sendHttp(c, 400, "{\"ok\":false,\"err\":\"need x&y\"}"); return; }
        String r = run(path.substring(1) + " " + qp(query, "x", "") + " " + qp(query, "y", ""));
        sendHttp(c, 200, "{\"ok\":true,\"reply\":\"" + jsonEsc(r) + "\"}");
        return;
    }
    if (path == "/longpress") {
        if (!has(query, "x") || !has(query, "y")) { sendHttp(c, 400, "{\"ok\":false,\"err\":\"need x&y\"}"); return; }
        String r = run("longpress " + qp(query, "x", "") + " " + qp(query, "y", "") + " " + qp(query, "ms", "800"));
        sendHttp(c, 200, "{\"ok\":true,\"reply\":\"" + jsonEsc(r) + "\"}");
        return;
    }
    if (path == "/pinch") {
        if (!has(query, "x") || !has(query, "y")) { sendHttp(c, 400, "{\"ok\":false,\"err\":\"need x&y\"}"); return; }
        String g0 = "0.05", g1 = "0.35";
        String dir = qp(query, "dir", "");
        if (dir == "out") { g0 = "0.35"; g1 = "0.05"; }         // out=缩小(两指靠拢)
        if (has(query, "g0")) g0 = qp(query, "g0", g0);
        if (has(query, "g1")) g1 = qp(query, "g1", g1);
        String r = run("pinch " + qp(query, "x", "") + " " + qp(query, "y", "") + " " + g0 + " " + g1 + " " + qp(query, "ms", "400"));
        sendHttp(c, 200, "{\"ok\":true,\"dir\":\"" + jsonEsc(dir.length() ? dir : String("custom")) + "\",\"reply\":\"" + jsonEsc(r) + "\"}");
        return;
    }
    if (path == "/up") { sendHttp(c, 200, "{\"ok\":true,\"reply\":\"" + jsonEsc(run("up")) + "\"}"); return; }
    if (path == "/key") {
        if (!has(query, "name")) { sendHttp(c, 400, "{\"ok\":false,\"err\":\"need name\"}"); return; }
        String r = run("key " + qp(query, "name", ""));
        sendHttp(c, r.startsWith("ok") ? 200 : 400, "{\"ok\":" + String(r.startsWith("ok") ? "true" : "false") + ",\"reply\":\"" + jsonEsc(r) + "\"}");
        return;
    }
    if (path == "/text") {
        if (!has(query, "s")) { sendHttp(c, 400, "{\"ok\":false,\"err\":\"need s\"}"); return; }
        String r = run("text " + qp(query, "s", ""));
        sendHttp(c, 200, "{\"ok\":true,\"reply\":\"" + jsonEsc(r) + "\"}");
        return;
    }
    if (path == "/cmd") {
        if (!has(query, "c")) { sendHttp(c, 400, "{\"ok\":false,\"err\":\"need c\"}"); return; }
        sendHttp(c, 200, "{\"ok\":true,\"reply\":\"" + jsonEsc(run(qp(query, "c", ""))) + "\"}");
        return;
    }
    if (path == "/swipe") {
        int n = qp(query, "n", "1").toInt();
        if (n < 1) n = 1;
        if (n > MAX_REPEAT) n = MAX_REPEAT;
        int ms = qp(query, "ms", "400").toInt();
        int gap = qp(query, "gap", "500").toInt();
        String dir = qp(query, "dir", "down");
        // 默认按方向给起止点(屏幕中线,30%~75%),显式 x1..y2 优先
        float x1 = 0.5f, y1 = 0.3f, x2 = 0.5f, y2 = 0.75f;   // down:手指从上往下划(内容往上翻)
        if (dir == "up")         { y1 = 0.75f; y2 = 0.3f; }
        else if (dir == "left")  { x1 = 0.8f; y1 = 0.5f; x2 = 0.2f; y2 = 0.5f; }
        else if (dir == "right") { x1 = 0.2f; y1 = 0.5f; x2 = 0.8f; y2 = 0.5f; }
        if (has(query, "x1")) x1 = qp(query, "x1", "").toFloat();
        if (has(query, "y1")) y1 = qp(query, "y1", "").toFloat();
        if (has(query, "x2")) x2 = qp(query, "x2", "").toFloat();
        if (has(query, "y2")) y2 = qp(query, "y2", "").toFloat();
        String cmd = "swipe " + String(x1, 3) + " " + String(y1, 3) + " " + String(x2, 3) + " " + String(y2, 3) + " " + String(ms);
        String last;
        for (int i = 0; i < n; i++) {
            last = run(cmd);
            if (i + 1 < n) delay(gap);
        }
        sendHttp(c, 200, "{\"ok\":true,\"count\":" + String(n) + ",\"dir\":\"" + jsonEsc(dir) + "\",\"cmd\":\"" + jsonEsc(cmd) + "\",\"last\":\"" + jsonEsc(last) + "\"}");
        return;
    }
    sendHttp(c, 404, "{\"ok\":false,\"err\":\"unknown path, GET / for help\"}");
}

// 开网 + 起服务。apName 用 config 的 name(与蓝牙名同),apPass 用 token(<8 位则开放)
static void begin(const String &ssid, const String &pass, uint16_t p,
                  const String &apName, const String &apPass, const char *t, const String &id) {
    port = p; tag = t; boardId = id;
    bool sta = false;
    if (ssid.length()) {
        Serial.printf("%s 连 WiFi: %s …\n", tag, ssid.c_str());
        WiFi.mode(WIFI_STA);
        WiFi.begin(ssid.c_str(), pass.c_str());
        uint32_t t0 = millis();
        while (WiFi.status() != WL_CONNECTED && millis() - t0 < 15000) { delay(300); Serial.print("."); }
        Serial.println();
        sta = WiFi.status() == WL_CONNECTED;
        if (!sta) Serial.printf("%s WiFi 没连上,改开热点。\n", tag);
    }
    String ip;
    if (sta) {
        ip = WiFi.localIP().toString();
        Serial.printf("%s WiFi 连上,IP=%s\n", tag, ip.c_str());
    } else {
        WiFi.mode(WIFI_AP);
        const char *pw = apPass.length() >= 8 ? apPass.c_str() : nullptr;
        String an = apName.length() ? apName : String("AutoAgent-") + id;
        WiFi.softAP(an.c_str(), pw);
        ip = WiFi.softAPIP().toString();
        Serial.printf("%s 热点已开: SSID=\"%s\" 密码=%s IP=%s(电脑/手机连这个热点再发命令)\n",
                      tag, an.c_str(), pw ? pw : "(开放,无密码)", ip.c_str());
    }
    server.begin(port);
    server.setNoDelay(true);
    up = true;
    Serial.printf("%s 命令端口 %u:\n", tag, port);
    Serial.printf("   HTTP  http://%s:%u/swipe?n=5   http://%s:%u/tap?x=0.5&y=0.5   http://%s:%u/ping\n",
                  ip.c_str(), port, ip.c_str(), port, ip.c_str(), port);
    Serial.printf("   裸文本 nc %s %u  然后敲 tap 0.5 0.5\n", ip.c_str(), port);
}

static void loop() {
    if (!up) return;
    // 单客户端,来一个新的就换掉旧的
    if (server.hasClient()) {
        WiFiClient nc = server.available();
        if (client && client.connected()) client.stop();
        client = nc;
        client.setNoDelay(true);
        client.setTimeout(300);
        buf = "";
    }
    if (client && client.connected()) {
        while (client.available()) {
            char ch = (char)client.read();
            if (ch == '\n' || ch == '\r') {
                if (buf.length()) {
                    if (buf.startsWith("GET ")) {   // HTTP:处理完即断开
                        handleHttp(client, buf);
                        buf = "";
                        client.stop();
                        return;
                    }
                    handleLine(buf, &client);      // 裸文本:长连接逐行执行
                    buf = "";
                }
            } else if (buf.length() < 400) {
                buf += ch;
            }
        }
    }
}

}  // namespace netcmd
