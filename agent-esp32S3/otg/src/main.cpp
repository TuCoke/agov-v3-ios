// ESP32-S3 USB HID —— OTG 版(复合设备:多点触摸屏 + 键盘/Consumer/System)
// ---------------------------------------------------------------------------
// 手机当 USB 主机(OTG),本板当 USB 设备。一个 HID 接口里塞 4 组能力,各用独立 Report ID:
//   ID 1  触摸屏(digitizer,2 触点,Win8 合规)—— 点击/滑动/拖动/长按/双指缩放
//   ID 2  Feature:Contact Count Maximum(host 问支持几指)
//   ID 3  键盘 —— 英文打字(中文打不了,走软件)
//   ID 4  Consumer Control —— 返回/主页/最近/音量/静音/播放
//   ID 5  System Control —— 电源/休眠/唤醒
// 控制通道(见 common/netcmd.h):WiFi(连路由或自开热点)上的 HTTP GET / 裸文本 TCP + 串口。
// 坐标一律归一化 0.0..1.0,内部映射到 0..32767。
//
// 【已实测】Win8 多点描述符被 Windows/安卓认成真触摸屏(2026-08-31 真机滑动通过)。
// Arduino IDE 对应设置:USB Mode = "USB-OTG (TinyUSB)",USB CDC On Boot = "Disabled"。
// ---------------------------------------------------------------------------

#include <Arduino.h>
#include <WiFi.h>      // 必须留在 main.cpp:PlatformIO 库扫描只看工程源码的 include,不跟进 ../common
#include "USB.h"
#include "USBHID.h"
#include "appcfg.h"
#include "netcmd.h"

// ===================== 配置 =====================
static String WIFI_SSID, WIFI_PASS, BOARD_ID, TOKEN, SERVER_URL, AP_NAME;
static uint16_t TCP_PORT = 8080;

// ===================== 复合 HID 报告描述符 =====================
static const uint8_t REPORT_DESCRIPTOR[] = {
    // ---------- 触摸屏(Report ID 1):2 触点 ----------
    0x05, 0x0D,        // Usage Page (Digitizer)
    0x09, 0x04,        // Usage (Touch Screen)
    0xA1, 0x01,        // Collection (Application)
    0x85, 0x01,        //   Report ID (1)
    // -- 触点 0 --
    0x09, 0x22,        //   Usage (Finger)
    0xA1, 0x02,        //   Collection (Logical)
    0x09, 0x42, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x01, 0x81, 0x02, //   Tip Switch
    0x09, 0x32, 0x81, 0x02,                                                 //   In Range
    0x95, 0x06, 0x81, 0x03,                                                 //   6bit padding
    0x75, 0x08, 0x09, 0x51, 0x95, 0x01, 0x81, 0x02,                         //   Contact Identifier
    0x05, 0x01, 0x15, 0x00, 0x26, 0xFF, 0x7F, 0x75, 0x10, 0x95, 0x01,       //   GenDesktop, 0..32767, 16bit
    0x09, 0x30, 0x81, 0x02,                                                 //   X
    0x09, 0x31, 0x81, 0x02,                                                 //   Y
    0xC0,              //   End Collection (Finger 0)
    // -- 触点 1 --
    0x05, 0x0D, 0x09, 0x22, 0xA1, 0x02,
    0x09, 0x42, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x01, 0x81, 0x02,
    0x09, 0x32, 0x81, 0x02,
    0x95, 0x06, 0x81, 0x03,
    0x75, 0x08, 0x09, 0x51, 0x95, 0x01, 0x81, 0x02,
    0x05, 0x01, 0x15, 0x00, 0x26, 0xFF, 0x7F, 0x75, 0x10, 0x95, 0x01,
    0x09, 0x30, 0x81, 0x02,
    0x09, 0x31, 0x81, 0x02,
    0xC0,              //   End Collection (Finger 1)
    // -- Contact Count --
    0x05, 0x0D, 0x09, 0x54, 0x15, 0x00, 0x25, 0x0A, 0x75, 0x08, 0x95, 0x01, 0x81, 0x02,
    // -- Feature: Contact Count Maximum --
    0x85, 0x02, 0x09, 0x55, 0x25, 0x0A, 0x75, 0x08, 0x95, 0x01, 0xB1, 0x02,
    0xC0,              // End Collection (Touch)

    // ---------- 键盘(Report ID 3)----------
    0x05, 0x01, 0x09, 0x06, 0xA1, 0x01,
    0x85, 0x03,        //   Report ID (3)
    0x05, 0x07, 0x19, 0xE0, 0x29, 0xE7, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x08, 0x81, 0x02, // modifiers
    0x95, 0x01, 0x75, 0x08, 0x81, 0x03,                                                             // reserved
    0x95, 0x06, 0x75, 0x08, 0x15, 0x00, 0x25, 0xFF, 0x05, 0x07, 0x19, 0x00, 0x29, 0xFF, 0x81, 0x00, // 6 keys
    0xC0,

    // ---------- Consumer Control(Report ID 4)16bit usage ----------
    0x05, 0x0C, 0x09, 0x01, 0xA1, 0x01,
    0x85, 0x04,        //   Report ID (4)
    0x15, 0x00, 0x26, 0xFF, 0x03, 0x19, 0x00, 0x2A, 0xFF, 0x03, 0x75, 0x10, 0x95, 0x01, 0x81, 0x00,
    0xC0,

    // ---------- System Control(Report ID 5)----------
    0x05, 0x01, 0x09, 0x80, 0xA1, 0x01,
    0x85, 0x05,        //   Report ID (5)
    0x15, 0x00, 0x26, 0xFF, 0x00, 0x19, 0x00, 0x29, 0xFF, 0x75, 0x08, 0x95, 0x01, 0x81, 0x00,
    0xC0
};

static const uint8_t ID_TOUCH = 1, ID_TOUCH_FEAT = 2, ID_KBD = 3, ID_CONSUMER = 4, ID_SYSTEM = 5;
static const uint8_t MAX_CONTACTS = 10;
static const uint16_t LOGICAL_MAX = 32767;

USBHID HID;

class Hid : public USBHIDDevice {
public:
    Hid() { HID.addDevice(this, sizeof(REPORT_DESCRIPTOR)); }
    void begin() { HID.begin(); }
    uint16_t _onGetDescriptor(uint8_t *dst) override {
        memcpy(dst, REPORT_DESCRIPTOR, sizeof(REPORT_DESCRIPTOR));
        return sizeof(REPORT_DESCRIPTOR);
    }
    uint16_t _onGetFeature(uint8_t report_id, uint8_t *buffer, uint16_t len) override {
        if (report_id == ID_TOUCH_FEAT && len >= 1) { buffer[0] = MAX_CONTACTS; return 1; }
        return 0;
    }
    // 触摸:两触点各 [flags,id,xLE,yLE] + count。单指用时 c1 给 tip=0。
    void touch(uint8_t t0, uint8_t r0, uint8_t id0, uint16_t x0, uint16_t y0,
               uint8_t t1, uint8_t r1, uint8_t id1, uint16_t x1, uint16_t y1, uint8_t count) {
        uint8_t r[13];
        r[0] = (t0 ? 1 : 0) | (r0 ? 2 : 0);
        r[1] = id0; r[2] = x0 & 0xFF; r[3] = x0 >> 8; r[4] = y0 & 0xFF; r[5] = y0 >> 8;
        r[6] = (t1 ? 1 : 0) | (r1 ? 2 : 0);
        r[7] = id1; r[8] = x1 & 0xFF; r[9] = x1 >> 8; r[10] = y1 & 0xFF; r[11] = y1 >> 8;
        r[12] = count;
        HID.SendReport(ID_TOUCH, r, sizeof(r));
    }
    void key(uint8_t mod, uint8_t code) {
        uint8_t r[8] = { mod, 0, code, 0, 0, 0, 0, 0 };
        HID.SendReport(ID_KBD, r, sizeof(r));
    }
    void consumer(uint16_t usage) {
        uint8_t r[2] = { (uint8_t)(usage & 0xFF), (uint8_t)(usage >> 8) };
        HID.SendReport(ID_CONSUMER, r, sizeof(r));
    }
    void system(uint8_t usage) {
        uint8_t r[1] = { usage };
        HID.SendReport(ID_SYSTEM, r, sizeof(r));
    }
};
Hid Dev;

// ===================== 原语 =====================
static inline uint16_t norm(float v) {
    if (v < 0) v = 0;
    if (v > 1) v = 1;
    return (uint16_t)(v * LOGICAL_MAX + 0.5f);
}
static bool fingerDown = false;

// 单指
static inline void press(uint16_t x, uint16_t y)   { Dev.touch(1, 1, 0, x, y, 0, 0, 1, 0, 0, 1); }
static inline void release(uint16_t x, uint16_t y) { Dev.touch(0, 0, 0, x, y, 0, 0, 1, 0, 0, 1); }
// 双指
static inline void press2(uint16_t ax, uint16_t ay, uint16_t bx, uint16_t by)   { Dev.touch(1, 1, 0, ax, ay, 1, 1, 1, bx, by, 2); }
static inline void release2(uint16_t ax, uint16_t ay, uint16_t bx, uint16_t by) { Dev.touch(0, 0, 0, ax, ay, 0, 0, 1, bx, by, 2); }

// ===================== 触摸动作 =====================
void tap(float x, float y) {
    press(norm(x), norm(y)); delay(25);
    release(norm(x), norm(y)); delay(10);
}
void doubletap(float x, float y) { tap(x, y); delay(90); tap(x, y); }
void longpress(float x, float y, int ms) {
    if (ms < 100) ms = 100;
    press(norm(x), norm(y));
    delay(ms);
    release(norm(x), norm(y));
}
void swipe(float x1, float y1, float x2, float y2, int ms) {
    if (ms < 30) ms = 30;
    int steps = ms / 12; if (steps < 2) steps = 2;
    press(norm(x1), norm(y1));
    for (int i = 1; i <= steps; i++) {
        float t = (float)i / steps;
        press(norm(x1 + (x2 - x1) * t), norm(y1 + (y2 - y1) * t));
        delay(ms / steps);
    }
    release(norm(x2), norm(y2));
}
// 双指缩放:中心 (cx,cy),两指沿竖轴,半间距 g0 -> g1(0..0.5)。g0<g1=放大,g0>g1=缩小。
void pinch(float cx, float cy, float g0, float g1, int ms) {
    if (ms < 60) ms = 60;
    int steps = ms / 12; if (steps < 3) steps = 3;
    auto ay = [&](float g) { return norm(cy - g); };
    auto by = [&](float g) { return norm(cy + g); };
    uint16_t X = norm(cx);
    press2(X, ay(g0), X, by(g0));
    for (int i = 1; i <= steps; i++) {
        float t = (float)i / steps;
        float g = g0 + (g1 - g0) * t;
        press2(X, ay(g), X, by(g));
        delay(ms / steps);
    }
    release2(X, ay(g1), X, by(g1));
}

// ===================== 键盘 / 系统键 =====================
// ASCII -> HID keycode(US 布局);返回 false 表示打不出(比如中文)。mod bit1=Shift(0x02)。
static bool asciiToKey(char c, uint8_t &mod, uint8_t &code) {
    mod = 0;
    if (c >= 'a' && c <= 'z') { code = 0x04 + (c - 'a'); return true; }
    if (c >= 'A' && c <= 'Z') { mod = 0x02; code = 0x04 + (c - 'A'); return true; }
    if (c >= '1' && c <= '9') { code = 0x1E + (c - '1'); return true; }
    switch (c) {
        case '0': code = 0x27; return true;
        case ' ': code = 0x2C; return true;
        case '\n': case '\r': code = 0x28; return true;
        case '\t': code = 0x2B; return true;
        case '-': code = 0x2D; return true;   case '_': mod = 0x02; code = 0x2D; return true;
        case '=': code = 0x2E; return true;   case '+': mod = 0x02; code = 0x2E; return true;
        case '[': code = 0x2F; return true;   case '{': mod = 0x02; code = 0x2F; return true;
        case ']': code = 0x30; return true;   case '}': mod = 0x02; code = 0x30; return true;
        case '\\': code = 0x31; return true;  case '|': mod = 0x02; code = 0x31; return true;
        case ';': code = 0x33; return true;   case ':': mod = 0x02; code = 0x33; return true;
        case '\'': code = 0x34; return true;  case '"': mod = 0x02; code = 0x34; return true;
        case '`': code = 0x35; return true;   case '~': mod = 0x02; code = 0x35; return true;
        case ',': code = 0x36; return true;   case '<': mod = 0x02; code = 0x36; return true;
        case '.': code = 0x37; return true;   case '>': mod = 0x02; code = 0x37; return true;
        case '/': code = 0x38; return true;   case '?': mod = 0x02; code = 0x38; return true;
        case '!': mod = 0x02; code = 0x1E; return true;
        case '@': mod = 0x02; code = 0x1F; return true;
        case '#': mod = 0x02; code = 0x20; return true;
        case '$': mod = 0x02; code = 0x21; return true;
        case '%': mod = 0x02; code = 0x22; return true;
        case '^': mod = 0x02; code = 0x23; return true;
        case '&': mod = 0x02; code = 0x24; return true;
        case '*': mod = 0x02; code = 0x25; return true;
        case '(': mod = 0x02; code = 0x26; return true;
        case ')': mod = 0x02; code = 0x27; return true;
    }
    return false;
}
// 打一串英文;返回打出的字符数(遇到打不出的字符跳过)
int typeText(const String &s) {
    int typed = 0;
    for (size_t i = 0; i < s.length(); i++) {
        uint8_t mod, code;
        if (asciiToKey(s[i], mod, code)) {
            Dev.key(mod, code); delay(8);
            Dev.key(0, 0); delay(8);
            typed++;
        }
    }
    return typed;
}
// 命名系统/媒体键 -> 发一下(按下+抬起)。返回 false=未知键名。
static bool namedKey(const String &name) {
    // Consumer usages
    if (name == "back")    { Dev.consumer(0x0224); delay(15); Dev.consumer(0); return true; } // AC Back
    if (name == "home")    { Dev.consumer(0x0223); delay(15); Dev.consumer(0); return true; } // AC Home
    if (name == "recents") { Dev.consumer(0x029F); delay(15); Dev.consumer(0); return true; } // Show All Windows(实验)
    if (name == "menu")    { Dev.consumer(0x0040); delay(15); Dev.consumer(0); return true; } // Menu
    if (name == "search")  { Dev.consumer(0x0221); delay(15); Dev.consumer(0); return true; } // AC Search
    if (name == "volup")   { Dev.consumer(0x00E9); delay(15); Dev.consumer(0); return true; }
    if (name == "voldown") { Dev.consumer(0x00EA); delay(15); Dev.consumer(0); return true; }
    if (name == "mute")    { Dev.consumer(0x00E2); delay(15); Dev.consumer(0); return true; }
    if (name == "play")    { Dev.consumer(0x00CD); delay(15); Dev.consumer(0); return true; } // Play/Pause
    if (name == "next")    { Dev.consumer(0x00B5); delay(15); Dev.consumer(0); return true; }
    if (name == "prev")    { Dev.consumer(0x00B6); delay(15); Dev.consumer(0); return true; }
    // System usages
    if (name == "power" || name == "sleep") { Dev.system(0x82); delay(15); Dev.system(0); return true; } // System Sleep
    if (name == "wake")    { Dev.system(0x83); delay(15); Dev.system(0); return true; }
    // 键盘特殊键
    if (name == "enter")   { Dev.key(0, 0x28); delay(8); Dev.key(0, 0); return true; }
    if (name == "backspace" || name == "del") { Dev.key(0, 0x2A); delay(8); Dev.key(0, 0); return true; }
    if (name == "tab")     { Dev.key(0, 0x2B); delay(8); Dev.key(0, 0); return true; }
    if (name == "esc")     { Dev.key(0, 0x29); delay(8); Dev.key(0, 0); return true; }
    return false;
}

// ===================== 命令解析 =====================
// tap/doubletap/longpress/swipe/down/move/up/pinch/key/text/ping
void handleLine(const String &raw, Print *reply) {
    String line = raw;
    line.trim();
    if (line.length() == 0) return;

    // text 特殊:整行剩余都是内容,单独先处理
    if (line.startsWith("text ")) {
        int n = typeText(line.substring(5));
        reply->print("ok text "); reply->println(n);
        return;
    }

    String tok[7];
    int n = 0, start = 0;
    for (int i = 0; i <= (int)line.length() && n < 7; i++) {
        if (i == (int)line.length() || line[i] == ' ' || line[i] == '\t') {
            if (i > start) tok[n++] = line.substring(start, i);
            start = i + 1;
        }
    }
    if (n == 0) return;
    String cmd = tok[0]; cmd.toLowerCase();
    auto f = [&](int i) { return (i < n) ? tok[i].toFloat() : 0.0f; };

    if (cmd == "ping") {
        reply->println("pong");
    } else if (cmd == "tap" && n >= 3) {
        tap(f(1), f(2)); reply->println("ok tap");
    } else if ((cmd == "doubletap" || cmd == "dtap") && n >= 3) {
        doubletap(f(1), f(2)); reply->println("ok doubletap");
    } else if ((cmd == "longpress" || cmd == "long") && n >= 3) {
        longpress(f(1), f(2), (n >= 4) ? tok[3].toInt() : 800); reply->println("ok longpress");
    } else if (cmd == "swipe" && n >= 5) {
        swipe(f(1), f(2), f(3), f(4), (n >= 6) ? tok[5].toInt() : 300); reply->println("ok swipe");
    } else if (cmd == "pinch" && n >= 5) {
        // pinch CX CY G0 G1 [MS]
        pinch(f(1), f(2), f(3), f(4), (n >= 6) ? tok[5].toInt() : 400); reply->println("ok pinch");
    } else if (cmd == "down" && n >= 3) {
        press(norm(f(1)), norm(f(2))); fingerDown = true; reply->println("ok down");
    } else if (cmd == "move" && n >= 3) {
        Dev.touch(fingerDown ? 1 : 0, 1, 0, norm(f(1)), norm(f(2)), 0, 0, 1, 0, 0, 1); reply->println("ok move");
    } else if (cmd == "up") {
        release(norm(0.5), norm(0.5)); fingerDown = false; reply->println("ok up");
    } else if (cmd == "key" && n >= 2) {
        String name = tok[1]; name.toLowerCase();
        reply->println(namedKey(name) ? "ok key" : "err 未知键名");
    } else {
        reply->println("err 未知命令(tap/doubletap/longpress/swipe/pinch/down/move/up/key/text/ping)");
    }
}

// ===================== 启动 / 主循环 =====================
String serialBuf;

void setup() {
    Serial.begin(115200);
    delay(300);
    Serial.println();
    Serial.println("[esp32-otg] USB HID 复合设备(触摸+键盘+媒体键)启动中…");

    AppCfg cfg = loadAppCfg(nullptr);
    WIFI_SSID = cfg.ssid; WIFI_PASS = cfg.pass; TCP_PORT = cfg.port;
    BOARD_ID = cfg.boardId; TOKEN = cfg.token; SERVER_URL = cfg.url; AP_NAME = cfg.bleName;
    Serial.printf("[esp32-otg] 配置: id=%s wifi=%s port=%u\n",
                  BOARD_ID.length() ? BOARD_ID.c_str() : "(未配)",
                  WIFI_SSID.length() ? WIFI_SSID.c_str() : "(未配,自开热点)", TCP_PORT);

    Dev.begin();
    USB.begin();
    Serial.println("[esp32-otg] USB HID 已启动(把原生 USB 口插进手机 OTG)。");

    netcmd::begin(WIFI_SSID, WIFI_PASS, TCP_PORT, AP_NAME, TOKEN, "[esp32-otg]", BOARD_ID);
    Serial.println("[esp32-otg] 就绪。tap/doubletap/longpress/swipe/pinch/down/move/up/key/text/ping");
}

void loop() {
    while (Serial.available()) {
        char c = (char)Serial.read();
        if (c == '\n' || c == '\r') {
            if (serialBuf.length()) { handleLine(serialBuf, &Serial); serialBuf = ""; }
        } else if (serialBuf.length() < 250) {
            serialBuf += c;
        }
    }
    netcmd::loop();
    delay(1);
}
