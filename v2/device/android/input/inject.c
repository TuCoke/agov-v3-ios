// 触控注入(C 实现,Go 经 cgo 调用)。
// 关键:struct input_event 大小随架构自动正确(32位=16字节,64位=24字节)——
// 这是必须用 C 的原因:Go 里硬编码字节数会在 32 位(如 x86 模拟器)写失败(invalid argument)。
// 多点协议 B,参考 minitouch/scrcpy。设备路径与 X/Y max 由 Go 侧解析 getevent 传入。
#include <linux/input.h>
#include <fcntl.h>
#include <unistd.h>
#include <string.h>
#include <stdint.h>
#include <stdlib.h>
#include <errno.h>
#include <math.h>
#include <sys/ioctl.h>

static int   g_fd = -1;
static int   g_mx = 1080, g_my = 1920;
static int32_t g_track = 0;
// 压力/接触面积轴的 raw max(<=0 = 该设备不声明这条轴 → 不发,免造出设备本没有的信号)。
// 保留现有压力和接触面积模型，仅向设备声明支持的轴写入数据。
static int   g_pmax = 0, g_mmax = 0;
static int   g_frame[2] = {0, 0}; // 每个触点独立记录帧序。
static int   g_slots = 1;
static int   g_mask = 0; // 本进程可能已按下的触点；写失败时保留，供清理。

static int emit(uint16_t type, uint16_t code, int32_t val) {
    struct input_event ev;
    memset(&ev, 0, sizeof(ev));
    ev.type = type;
    ev.code = code;
    ev.value = val;
    // sizeof(ev) 由编译器按目标架构决定,32/64 位都对
    ssize_t n;
    do { n = write(g_fd, &ev, sizeof(ev)); } while (n < 0 && errno == EINTR);
    return n == (ssize_t)sizeof(ev) ? 0 : -1;
}

static float frnd(void) { return (float)rand() / (float)RAND_MAX; }

// raw_pressure 归一化压力模型 → 该设备 raw 单位。落下略轻→稳态偏重,叠噪声。
// 夹在 [1, g_pmax]:不发 0(0=离屏,会被判成抬起)。设备 raw max 越粗(如雷电=2)分辨率越低,
// 但这就是该硬件真手指的上限,粗也是"对"的。
static int raw_pressure(int slot) {
    // 归一化压力带取得较宽(落下 0.40~0.65,稳态 0.50~0.90):既在细分辨率设备(pmax 255+)上
    // 平滑变化,又能在【粗分辨率设备(如雷电 pmax=2,只有 1bit)】上真正在 raw 1↔2 间跳变而非卡死。
    float base = (g_frame[slot] < 2) ? (0.40f + frnd() * 0.25f) : (0.50f + frnd() * 0.40f);
    float p = base + (frnd() - 0.5f) * 0.06f;
    int raw = (int)(p * g_pmax + 0.5f);
    if (raw < 1) raw = 1;
    if (raw > g_pmax) raw = g_pmax;
    return raw;
}
// raw_major 接触面积(指腹),归一化小值 → raw。
static int raw_major(void) {
    float s = 0.08f + frnd() * 0.06f;
    int raw = (int)(s * g_mmax + 0.5f);
    if (raw < 1) raw = 1;
    if (raw > g_mmax) raw = g_mmax;
    return raw;
}

// inj_open 打开触摸设备,记录坐标最大值 + 压力/接触面积轴的 raw max(<=0 = 无该轴)。返回 0 成功。
int inj_open(const char* dev, int mx, int my, int pmax, int mmax) {
    if (g_fd >= 0) { close(g_fd); g_fd = -1; }
    g_fd = open(dev, O_WRONLY);
    if (g_fd < 0) return -1;
    if (mx > 0) g_mx = mx;
    if (my > 0) g_my = my;
    g_pmax = pmax > 0 ? pmax : 0;
    g_mmax = mmax > 0 ? mmax : 0;
    g_mask = 0;
    memset(g_frame, 0, sizeof(g_frame));
    // 从内核读取slot数量，无法确认时只启用已知的单指能力。
    struct input_absinfo slots;
    g_slots = ioctl(g_fd, EVIOCGABS(ABS_MT_SLOT), &slots) == 0 && slots.minimum == 0 && slots.maximum >= 1 ? 2 : 1;
    srand((unsigned)(getpid() ^ (uintptr_t)&g_fd)); // 每进程不同种子,免所有设备同一压力序列
    return 0;
}

// inj_probe 写一个无害的 SYN_REPORT,探测该设备是否真能写(尺寸/权限不对会失败)。
int inj_probe(void) {
    if (g_fd < 0) return -1;
    return emit(EV_SYN, SYN_REPORT, 0);
}

// inj_slots 返回当前实现能使用的触点数，最多两个；不是假定所有触屏都支持双指。
int inj_slots(void) { return g_fd >= 0 ? g_slots : 0; }

// inj_frame 一次写入两个触点的完整状态，最后仅发一个SYN_REPORT。
// 每个slot有独立tracking id；只有最后一个触点离开时才清除BTN_TOUCH。
int inj_frame(int mask, double x0, double y0, double x1, double y1) {
    if (g_fd < 0 || mask < 0 || mask >= (1 << g_slots)) return -1;
    double xs[2] = {x0, x1}, ys[2] = {y0, y1};
    for (int slot = 0; slot < g_slots; slot++) {
        if ((mask & (1 << slot)) &&
            (!isfinite(xs[slot]) || !isfinite(ys[slot]) || xs[slot] < 0 || xs[slot] > 1 || ys[slot] < 0 || ys[slot] > 1)) return -1;
    }
    int old = g_mask, r = 0;
    // BTN_TOUCH放在帧首；保持任意一指按下时为1。
    r |= emit(EV_KEY, BTN_TOUCH, mask != 0);
    for (int slot = 0; slot < g_slots; slot++) {
        int bit = 1 << slot;
        if (!((mask | old) & bit)) continue;
        r |= emit(EV_ABS, ABS_MT_SLOT, slot);
        if (!(mask & bit)) {
            r |= emit(EV_ABS, ABS_MT_TRACKING_ID, -1);
            continue;
        }
        if (!(old & bit)) {
            if (++g_track > 65000) g_track = 1;
            g_frame[slot] = 0;
            r |= emit(EV_ABS, ABS_MT_TRACKING_ID, g_track);
        } else { g_frame[slot]++; }
        r |= emit(EV_ABS, ABS_MT_POSITION_X, (int)(xs[slot] * g_mx));
        r |= emit(EV_ABS, ABS_MT_POSITION_Y, (int)(ys[slot] * g_my));
        if (g_pmax > 0) r |= emit(EV_ABS, ABS_MT_PRESSURE, raw_pressure(slot));
        if (g_mmax > 0) r |= emit(EV_ABS, ABS_MT_TOUCH_MAJOR, raw_major());
    }
    r |= emit(EV_SYN, SYN_REPORT, 0);
    // 部分写入后无法确定驱动状态；保留所有可能按下的slot，禁止直接遗忘。
    g_mask = r == 0 ? mask : (old | mask);
    return r;
}

void inj_close(void) {
    if (g_fd >= 0) {
        if (g_mask) (void)inj_frame(0, 0, 0, 0, 0);
        close(g_fd);
        g_fd = -1;
    }
    g_mask = 0;
}
