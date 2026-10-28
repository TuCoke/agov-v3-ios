// appcfg.h —— 固件内"烧录即配置"区
// ---------------------------------------------------------------------------
// 一段带 magic 的 512 字节常量,编译进固件镜像。烧录器(flasher/patch-config.ps1)
// 在 firmware.bin 里搜到 magic 后,把它后面的字节覆盖成用户填的 "key=value" 文本;
// 固件开机把这段当普通文本读出来解析 -> 于是"每块板不同配置"在烧录那一刻就定了。
//
// magic 后没被覆盖(全 0)-> 所有字段为空 -> 固件走"仅串口"默认,裸固件也能开机调试。
//
// volatile 关键:值可能在编译之后被烧录器改写进 flash,必须强制真读,
//               否则编译器会拿初始值(全 0)做常量折叠,永远读不到烧进去的配置。
// ---------------------------------------------------------------------------
#pragma once
#include <Arduino.h>

#ifndef APPCFG_SIZE
#define APPCFG_SIZE 512
#endif

// 配置区本体:前 8 字节是 magic "AAGCFG\0\1",其后是 "key=value\n" 文本、\0 收尾、余下补 0。
// magic 若改动,flasher/patch-config.ps1 里的 $MAGIC 必须同步改。
// used+aligned:防止被链接器优化掉;固定 512 字节整块落在 .rodata(flash),可被搜索+覆盖。
static const volatile uint8_t APPCFG_BLOB[APPCFG_SIZE]
    __attribute__((used, aligned(4))) = {
        'A', 'A', 'G', 'C', 'F', 'G', 0x00, 0x01,
        // 其后默认全 0 -> 未烧配置时字段为空
};

struct AppCfg {
    String ssid;     // WiFi 名(空 -> 只用串口)
    String pass;     // WiFi 密码
    String boardId;  // 板子编号(便于识别/以后绑定)
    String token;    // 鉴权(以后接云端用)
    String url;      // 云端地址(以后接远程派发用)
    String bleName;  // 蓝牙广播名(BLE 档)
    uint16_t port;   // TCP 命令端口
};

// 逐字节(volatile 真读)取出 magic 之后的文本,遇 \0 或到尾停。
inline String appcfgText() {
    String s;
    s.reserve(APPCFG_SIZE);
    for (int i = 8; i < APPCFG_SIZE; i++) {
        uint8_t c = APPCFG_BLOB[i];  // volatile -> 强制从 flash 真读
        if (c == 0) break;
        s += (char)c;
    }
    return s;
}

// 在文本里按行找 "key=" 的值(行首匹配,取到行尾)。找不到返回 def。
inline String appcfgGet(const String &text, const char *key, const String &def) {
    String k = String(key) + "=";
    int idx = 0;
    while (idx < (int)text.length()) {
        int nl = text.indexOf('\n', idx);
        if (nl < 0) nl = text.length();
        String line = text.substring(idx, nl);
        line.trim();
        if (line.startsWith(k)) return line.substring(k.length());
        idx = nl + 1;
    }
    return def;
}

// 一次性解析出全部字段;缺失项给默认值。defBleName 为该固件的默认蓝牙名。
inline AppCfg loadAppCfg(const char *defBleName) {
    String t = appcfgText();
    AppCfg c;
    c.ssid = appcfgGet(t, "ssid", "");
    c.pass = appcfgGet(t, "pass", "");
    c.boardId = appcfgGet(t, "id", "");
    c.token = appcfgGet(t, "token", "");
    c.url = appcfgGet(t, "url", "");
    c.bleName = appcfgGet(t, "name", defBleName ? String(defBleName) : String("AutoAgent Touch"));
    c.port = (uint16_t)appcfgGet(t, "port", "8080").toInt();
    if (c.port == 0) c.port = 8080;
    return c;
}
