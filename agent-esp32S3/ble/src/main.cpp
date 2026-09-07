// ESP32-S3 蓝牙 HID —— BLE 版
// ---------------------------------------------------------------------------
// 本板配对成一个【蓝牙输入设备】,无线把触摸/点击打进手机,不用插线。
// 手机侧只需蓝牙配对一次。控制通道:WiFi TCP(端口 8080)或 串口。命令同 OTG 版。
//
// ⚠️ 安卓对"蓝牙绝对触摸(digitizer)"支持弱,很多机型不认成触摸屏。
//    默认用触摸屏描述符;不认就把 USE_ABS_MOUSE 改成 1,退成"蓝牙绝对鼠标"(带光标、能点精确坐标)。
//    两个都得在你手机上真验,见根 README。
//
// 坐标:归一化 0.0..1.0,内部映射到 0..32767。
// WiFi+BLE 同时开是软件共存,能跑但更吃资源;只想验蓝牙可不配 WiFi、只用串口发命令。
// ---------------------------------------------------------------------------

#include <Arduino.h>
#include <WiFi.h>
#include <BLEDevice.h>
#include <BLEServer.h>
#include <BLEHIDDevice.h>
#include <BLEUtils.h>
#include <BLE2902.h>
#include "appcfg.h"
#include "netcmd.h"

// ===================== 配置 =====================
// 描述符档在编译期决定(烧录器按档选不同 .bin);platformio.ini 用 -D USE_ABS_MOUSE=1 覆盖。
#ifndef USE_ABS_MOUSE
#define USE_ABS_MOUSE 0                 // 0=触摸屏(真触摸,最理想但最挑);1=绝对鼠标(带光标,更可能被认)
#endif
// 以下开机从镜像内 CONFIG 区读(烧录器 flasher/ 写入);没烧配置则 ssid 为空 -> 只用串口。
static String WIFI_SSID, WIFI_PASS, BOARD_ID, TOKEN, SERVER_URL, BLE_NAME = "AutoAgent Touch";
static uint16_t TCP_PORT = 8080;

// ===================== HID 报告描述符 =====================
#if USE_ABS_MOUSE
// 【相对鼠标】—— 真蓝牙鼠标同款(报 dx/dy 增量),安卓才会渲染光标并响应。
// 之前的"绝对鼠标"(报 0..32767 坐标)安卓 BLE 不认(和触摸屏同类,notify=on 也无光标,已实测)。
// 绝对定位靠"怼到左上角(连发 -127,-127)→ 按校准步长小步挪到目标"实现,躲开指针加速。
// report(含 ID 1):[按键1][dx int8][dy int8][wheel int8] = 4 字节。
static const uint8_t HID_REPORT_DESC[] = {
    0x05, 0x01, 0x09, 0x02, 0xA1, 0x01, 0x85, 0x01, // Generic Desktop, Mouse, App, Report ID 1
    0x09, 0x01, 0xA1, 0x00,                         // Pointer, Physical
    0x05, 0x09, 0x19, 0x01, 0x29, 0x03,             // Buttons 1..3
    0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x03, 0x81, 0x02,
    0x75, 0x05, 0x95, 0x01, 0x81, 0x03,             // 5bit padding
    0x05, 0x01, 0x09, 0x30, 0x09, 0x31, 0x09, 0x38, // X, Y, Wheel
    0x15, 0x81, 0x25, 0x7F, 0x75, 0x08, 0x95, 0x03, 0x81, 0x06, // 3× int8 relative
    0xC0, 0xC0
};
#else
// 单指绝对触摸屏(digitizer)。report(含 ID 1):[tip 1字节][X 小端2][Y 小端2]。
static const uint8_t HID_REPORT_DESC[] = {
    0x05, 0x0D, 0x09, 0x04, 0xA1, 0x01, 0x85, 0x01, // Digitizer, Touch Screen, App, Report ID 1
    0x09, 0x22, 0xA1, 0x02,                         // Finger, Logical
    0x09, 0x42, 0x15, 0x00, 0x25, 0x01, 0x75, 0x01, 0x95, 0x01, 0x81, 0x02, // Tip Switch
    0x75, 0x07, 0x95, 0x01, 0x81, 0x03,             // 7bit padding
    0x05, 0x01, 0x09, 0x30, 0x09, 0x31,             // X, Y
    0x16, 0x00, 0x00, 0x26, 0xFF, 0x7F,             // Logical 0..32767
    0x75, 0x10, 0x95, 0x02, 0x81, 0x02,             // 2×16bit absolute
    0xC0, 0xC0
};
#endif
static const uint8_t HID_RPT_ID = 1;
static const uint16_t COORD_MAX = 32767;

// ===================== BLE HID =====================
static BLEHIDDevice *hid = nullptr;
static BLECharacteristic *input = nullptr;
static volatile bool bleConnected = false;

class ServerCB : public BLEServerCallbacks {
    void onConnect(BLEServer *s) override { bleConnected = true; }
    void onDisconnect(BLEServer *s) override {
        bleConnected = false;
        BLEDevice::startAdvertising(); // 断开后重新广播,等手机回连
    }
};

void bleInit() {
    BLEDevice::init(BLE_NAME.c_str());
    BLEServer *server = BLEDevice::createServer();
    server->setCallbacks(new ServerCB());

    hid = new BLEHIDDevice(server);
    input = hid->inputReport(HID_RPT_ID);
    hid->manufacturer()->setValue("AutoAgent");
    hid->pnp(0x02, 0x1234, 0x0001, 0x0100);
    hid->hidInfo(0x00, 0x01);
    hid->reportMap((uint8_t *)HID_REPORT_DESC, sizeof(HID_REPORT_DESC));
    hid->startServices();

    // 绑定(配对):手机第一次配对后记住,之后自动回连。
    BLESecurity *sec = new BLESecurity();
    sec->setAuthenticationMode(ESP_LE_AUTH_BOND);

    BLEAdvertising *adv = BLEDevice::getAdvertising();
    // 0x03C2=HID Mouse;有的手机认成 mouse 才当指针设备。不行可试 0x03C0(generic HID)。
    adv->setAppearance(0x03C2);
    adv->addServiceUUID(hid->hidService()->getUUID());
    adv->setScanResponse(true);
    BLEDevice::startAdvertising();
}

// 手机有没有在输入报告的 CCCD 上打开通知。没打开 = 手机根本没把它当输入设备(或没解析我们的报告图),
// 这时 notify 全是发给空气,板子照样回 ok —— 这是"板子说 ok 手机没反应"最先要查的一项。
static bool inputSubscribed() {
    if (!input) return false;
    BLEDescriptor *d = input->getDescriptorByUUID(BLEUUID((uint16_t)0x2902));
    return d && ((BLE2902 *)d)->getNotifications();
}

static bool fingerDown = false;

#if USE_ABS_MOUSE
// ===================== 相对鼠标(带绝对定位)=====================
// 校准量:走完整屏所需的"鼠标计数"。可运行时用命令 span X Y 改;默认按 1080x1920 猜。
static int SPAN_X = 1200, SPAN_Y = 2100;
static const int STEP = 40;      // 每帧位移(固定,保证计数->像素比例稳定、躲加速)
static uint8_t curBtn = 0;       // 当前按键状态(拖动用)
// 估计的当前光标位置(计数,左上=0,0;每次 tap 前会重新怼角校准)
static long curX = 0, curY = 0;

// 发一帧相对报告
static void rel(int dx, int dy, uint8_t btn) {
    if (!bleConnected || input == nullptr) return;
    int8_t x = dx > 127 ? 127 : (dx < -127 ? -127 : dx);
    int8_t y = dy > 127 ? 127 : (dy < -127 ? -127 : dy);
    uint8_t r[4] = { btn, (uint8_t)x, (uint8_t)y, 0 };
    input->setValue(r, sizeof(r));
    input->notify();
}
// 怼到左上角(连发 -127,-127),把估计位置归零
static void pinCorner() {
    for (int i = 0; i < 60; i++) { rel(-127, -127, curBtn); delay(4); }
    curX = 0; curY = 0;
}
// 从当前估计位置移动到目标计数 (tx,ty),按 STEP 小步走
static void moveToCounts(long tx, long ty) {
    while (curX != tx || curY != ty) {
        int dx = tx - curX, dy = ty - curY;
        if (dx > STEP) dx = STEP; if (dx < -STEP) dx = -STEP;
        if (dy > STEP) dy = STEP; if (dy < -STEP) dy = -STEP;
        rel(dx, dy, curBtn);
        curX += dx; curY += dy;
        delay(5);
    }
}
// 绝对定位:先怼角再走到 (nx,ny) 归一化坐标
static void moveToNorm(float nx, float ny) {
    if (nx < 0) nx = 0; if (nx > 1) nx = 1;
    if (ny < 0) ny = 0; if (ny > 1) ny = 1;
    pinCorner();
    moveToCounts((long)(nx * SPAN_X), (long)(ny * SPAN_Y));
}
static void click() {
    rel(0, 0, 0x01); delay(30);   // 左键按下
    rel(0, 0, 0x00); delay(10);   // 抬起
}
void tap(float x, float y) { moveToNorm(x, y); click(); }
void swipe(float x1, float y1, float x2, float y2, int ms) {
    moveToNorm(x1, y1);
    curBtn = 0x01; rel(0, 0, curBtn); delay(30);        // 按住
    moveToCounts((long)(x2 * SPAN_X), (long)(y2 * SPAN_Y));
    curBtn = 0x00; rel(0, 0, curBtn); delay(10);        // 松开
}

#else
// ===================== 触摸屏(digitizer)=====================
static inline uint16_t norm(float v) {
    if (v < 0) v = 0;
    if (v > 1) v = 1;
    return (uint16_t)(v * COORD_MAX + 0.5f);
}
// b0=tip(0/1);report:[tip][X 小端2][Y 小端2]
void bleSend(uint8_t b0, uint16_t x, uint16_t y) {
    if (!bleConnected || input == nullptr) return;
    uint8_t r[5];
    r[0] = b0;
    r[1] = x & 0xFF; r[2] = (x >> 8) & 0xFF;
    r[3] = y & 0xFF; r[4] = (y >> 8) & 0xFF;
    input->setValue(r, sizeof(r));
    input->notify();
}
void tap(float x, float y) {
    bleSend(1, norm(x), norm(y));
    delay(25);
    bleSend(0, norm(x), norm(y));
    delay(10);
}
void swipe(float x1, float y1, float x2, float y2, int ms) {
    if (ms < 30) ms = 30;
    int steps = ms / 12;
    if (steps < 2) steps = 2;
    bleSend(1, norm(x1), norm(y1));
    for (int i = 1; i <= steps; i++) {
        float t = (float)i / steps;
        bleSend(1, norm(x1 + (x2 - x1) * t), norm(y1 + (y2 - y1) * t));
        delay(ms / steps);
    }
    bleSend(0, norm(x2), norm(y2));
}
#endif

// ===================== 命令解析(与 OTG 版一致)=====================
void handleLine(const String &raw, Print *reply) {
    String line = raw;
    line.trim();
    if (line.length() == 0) return;

    String tok[6];
    int n = 0, start = 0;
    for (int i = 0; i <= line.length() && n < 6; i++) {
        if (i == line.length() || line[i] == ' ' || line[i] == '\t') {
            if (i > start) tok[n++] = line.substring(start, i);
            start = i + 1;
        }
    }
    if (n == 0) return;
    String cmd = tok[0];
    cmd.toLowerCase();
    auto f = [&](int i) { return (i < n) ? tok[i].toFloat() : 0.0f; };

    if (cmd == "ping") {
        if (!bleConnected) reply->println("pong (BLE NOT connected — 去手机蓝牙里配对)");
        else reply->println(inputSubscribed() ? "pong (BLE connected, notify=on 手机已订阅输入报告)"
                                              : "pong (BLE connected, notify=OFF 手机没订阅输入报告 → 它没把我们当输入设备)");
    } else if (cmd == "tap" && n >= 3) {
        tap(f(1), f(2));
        reply->println("ok tap");
    } else if (cmd == "swipe" && n >= 5) {
        int ms = (n >= 6) ? tok[5].toInt() : 300;
        swipe(f(1), f(2), f(3), f(4), ms);
        reply->println("ok swipe");
#if USE_ABS_MOUSE
    } else if (cmd == "down" && n >= 3) {
        moveToNorm(f(1), f(2)); curBtn = 0x01; rel(0, 0, curBtn); fingerDown = true;
        reply->println("ok down");
    } else if (cmd == "move" && n >= 3) {
        moveToCounts((long)(f(1) * SPAN_X), (long)(f(2) * SPAN_Y));
        reply->println("ok move");
    } else if (cmd == "up") {
        curBtn = 0x00; rel(0, 0, curBtn); fingerDown = false;
        reply->println("ok up");
    } else if (cmd == "span" && n >= 3) {      // 校准:走完整屏的鼠标计数
        SPAN_X = tok[1].toInt(); SPAN_Y = tok[2].toInt();
        reply->print("ok span "); reply->print(SPAN_X); reply->print(" "); reply->println(SPAN_Y);
    } else if (cmd == "pin") {                 // 怼到左上角(校准/复位)
        pinCorner(); reply->println("ok pin");
    } else if (cmd == "rel" && n >= 3) {       // 裸相对位移(校准用):rel dx dy
        rel(tok[1].toInt(), tok[2].toInt(), curBtn); reply->println("ok rel");
    } else {
        reply->println("err 未知命令(tap/swipe/down/move/up/span/pin/rel/ping)");
    }
#else
    } else if (cmd == "down" && n >= 3) {
        bleSend(1, norm(f(1)), norm(f(2)));
        fingerDown = true;
        reply->println("ok down");
    } else if (cmd == "move" && n >= 3) {
        bleSend(fingerDown ? 1 : 0, norm(f(1)), norm(f(2)));
        reply->println("ok move");
    } else if (cmd == "up") {
        bleSend(0, norm(0.5), norm(0.5));
        fingerDown = false;
        reply->println("ok up");
    } else {
        reply->println("err 未知命令(tap/swipe/down/move/up/ping)");
    }
#endif
}

// ===================== 启动 / 主循环 =====================
// 网络(WiFi STA/自开热点 + 同端口 HTTP/裸文本)全在 common/netcmd.h,这里只管串口。
String serialBuf;

void setup() {
    Serial.begin(115200);
    delay(300);
    Serial.println();
    Serial.println("[esp32-ble] 蓝牙 HID 启动中…");

    // 读烧录时写进镜像的配置(bleInit 用到 BLE_NAME,必须先读)
    AppCfg cfg = loadAppCfg("AutoAgent Touch");
    WIFI_SSID = cfg.ssid; WIFI_PASS = cfg.pass; TCP_PORT = cfg.port;
    BOARD_ID = cfg.boardId; TOKEN = cfg.token; SERVER_URL = cfg.url; BLE_NAME = cfg.bleName;
    Serial.printf("[esp32-ble] 配置: id=%s wifi=%s port=%u\n",
                  BOARD_ID.length() ? BOARD_ID.c_str() : "(未配)",
                  WIFI_SSID.length() ? WIFI_SSID.c_str() : "(未配,自开热点)", TCP_PORT);
#if USE_ABS_MOUSE
    Serial.println("[esp32-ble] 描述符:绝对鼠标(带光标)");
#else
    Serial.println("[esp32-ble] 描述符:触摸屏 digitizer(真触摸;安卓不认就换鼠标档 .bin)");
#endif

    bleInit();
    Serial.printf("[esp32-ble] 已开始广播,蓝牙名:\"%s\" —— 去手机【设置→蓝牙】里配对它。\n", BLE_NAME.c_str());

    // 网络命令通道:填了 ssid 连路由,否则自开热点(SSID=name 与蓝牙名同,密码=token)
    netcmd::begin(WIFI_SSID, WIFI_PASS, TCP_PORT, BLE_NAME, TOKEN, "[esp32-ble]", BOARD_ID);
    Serial.println("[esp32-ble] 就绪。先在手机蓝牙里配对,再发命令: tap/swipe/down/move/up/ping");
}

void loop() {
    while (Serial.available()) {
        char c = (char)Serial.read();
        if (c == '\n' || c == '\r') {
            if (serialBuf.length()) { handleLine(serialBuf, &Serial); serialBuf = ""; }
        } else if (serialBuf.length() < 200) {
            serialBuf += c;
        }
    }
    netcmd::loop();
    delay(1);
}
