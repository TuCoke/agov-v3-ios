#include "agovkit.h"
// 触控注入(C 实现,Go 经 cgo 调用)。
// 关键:struct input_event 大小随架构自动正确(32位=16字节,64位=24字节)——
// 这是必须用 C 的原因:Go 里硬编码字节数会在 32 位(如 x86 模拟器)写失败(invalid argument)。
// 多点协议 B,参考 minitouch/scrcpy。设备路径与 X/Y max 由 Go 侧解析 getevent 传入。
#include <linux/input.h>
#include <fcntl.h>
#include <unistd.h>
#include <string.h>
#include <stdint.h>

static int   g_fd = -1;
static int   g_mx = 1080, g_my = 1920;
static int32_t g_track = 0;

static int emit(uint16_t type, uint16_t code, int32_t val) {
    struct input_event ev;
    memset(&ev, 0, sizeof(ev));
    ev.type = type;
    ev.code = code;
    ev.value = val;
    // sizeof(ev) 由编译器按目标架构决定,32/64 位都对
    return write(g_fd, &ev, sizeof(ev)) == (ssize_t)sizeof(ev) ? 0 : -1;
}

// inj_open 打开触摸设备,记录坐标最大值。返回 0 成功。
int inj_open(const char* dev, int mx, int my) {
    if (g_fd >= 0) { close(g_fd); g_fd = -1; }
    g_fd = open(dev, O_WRONLY);
    if (g_fd < 0) return -1;
    if (mx > 0) g_mx = mx;
    if (my > 0) g_my = my;
    return 0;
}

// inj_probe 写一个无害的 SYN_REPORT,探测该设备是否真能写(尺寸/权限不对会失败)。
int inj_probe(void) {
    if (g_fd < 0) return -1;
    return emit(EV_SYN, SYN_REPORT, 0);
}

// 归一化 0..1 -> 设备坐标
int inj_down(double nx, double ny) {
    if (g_fd < 0) return -1;
    int x = (int)(nx * g_mx), y = (int)(ny * g_my);
    if (++g_track > 65000) g_track = 1;
    int r = 0;
    r |= emit(EV_ABS, ABS_MT_SLOT, 0);
    r |= emit(EV_ABS, ABS_MT_TRACKING_ID, g_track);
    r |= emit(EV_KEY, BTN_TOUCH, 1);
    r |= emit(EV_ABS, ABS_MT_POSITION_X, x);
    r |= emit(EV_ABS, ABS_MT_POSITION_Y, y);
    r |= emit(EV_SYN, SYN_REPORT, 0);
    return r;
}

int inj_move(double nx, double ny) {
    if (g_fd < 0) return -1;
    int x = (int)(nx * g_mx), y = (int)(ny * g_my);
    int r = 0;
    r |= emit(EV_ABS, ABS_MT_SLOT, 0);
    r |= emit(EV_ABS, ABS_MT_POSITION_X, x);
    r |= emit(EV_ABS, ABS_MT_POSITION_Y, y);
    r |= emit(EV_SYN, SYN_REPORT, 0);
    return r;
}

int inj_up(void) {
    if (g_fd < 0) return -1;
    int r = 0;
    r |= emit(EV_ABS, ABS_MT_SLOT, 0);
    r |= emit(EV_ABS, ABS_MT_TRACKING_ID, -1);
    r |= emit(EV_KEY, BTN_TOUCH, 0);
    r |= emit(EV_SYN, SYN_REPORT, 0);
    return r;
}

void inj_close(void) {
    if (g_fd >= 0) { close(g_fd); g_fd = -1; }
}
