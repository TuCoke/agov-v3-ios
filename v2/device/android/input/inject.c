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

static int   g_fd = -1;
static int   g_mx = 1080, g_my = 1920;
static int32_t g_track = 0;
// 压力/接触面积轴的 raw max(<=0 = 该设备不声明这条轴 → 不发,免造出设备本没有的信号)。
// 反检测:真手指的 pressure/size 逐帧在变,我们原来只发坐标 → 到 app 侧 pressure 恒定,
// 一条 SQL(方差为 0?)即判机器。这里【仅在设备声明该轴时】按 raw max 发一条会变的值。
static int   g_pmax = 0, g_mmax = 0;
static int   g_frame = 0; // 本次触摸的帧序(down=0),用来区分"刚落下"与"稳态"

static int emit(uint16_t type, uint16_t code, int32_t val) {
    struct input_event ev;
    memset(&ev, 0, sizeof(ev));
    ev.type = type;
    ev.code = code;
    ev.value = val;
    // sizeof(ev) 由编译器按目标架构决定,32/64 位都对
    return write(g_fd, &ev, sizeof(ev)) == (ssize_t)sizeof(ev) ? 0 : -1;
}

static float frnd(void) { return (float)rand() / (float)RAND_MAX; }

// raw_pressure 归一化压力模型 → 该设备 raw 单位。落下略轻→稳态偏重,叠噪声。
// 夹在 [1, g_pmax]:不发 0(0=离屏,会被判成抬起)。设备 raw max 越粗(如雷电=2)分辨率越低,
// 但这就是该硬件真手指的上限,粗也是"对"的。
static int raw_pressure(void) {
    // 归一化压力带取得较宽(落下 0.40~0.65,稳态 0.50~0.90):既在细分辨率设备(pmax 255+)上
    // 平滑变化,又能在【粗分辨率设备(如雷电 pmax=2,只有 1bit)】上真正在 raw 1↔2 间跳变而非卡死。
    float base = (g_frame < 2) ? (0.40f + frnd() * 0.25f) : (0.50f + frnd() * 0.40f);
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
    srand((unsigned)(getpid() ^ (uintptr_t)&g_fd)); // 每进程不同种子,免所有设备同一压力序列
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
    g_frame = 0;
    int r = 0;
    r |= emit(EV_ABS, ABS_MT_SLOT, 0);
    r |= emit(EV_ABS, ABS_MT_TRACKING_ID, g_track);
    r |= emit(EV_KEY, BTN_TOUCH, 1);
    r |= emit(EV_ABS, ABS_MT_POSITION_X, x);
    r |= emit(EV_ABS, ABS_MT_POSITION_Y, y);
    if (g_pmax > 0) r |= emit(EV_ABS, ABS_MT_PRESSURE, raw_pressure()); // 仅当设备声明该轴
    if (g_mmax > 0) r |= emit(EV_ABS, ABS_MT_TOUCH_MAJOR, raw_major());
    r |= emit(EV_SYN, SYN_REPORT, 0);
    return r;
}

int inj_move(double nx, double ny) {
    if (g_fd < 0) return -1;
    int x = (int)(nx * g_mx), y = (int)(ny * g_my);
    g_frame++;
    int r = 0;
    r |= emit(EV_ABS, ABS_MT_SLOT, 0);
    r |= emit(EV_ABS, ABS_MT_POSITION_X, x);
    r |= emit(EV_ABS, ABS_MT_POSITION_Y, y);
    if (g_pmax > 0) r |= emit(EV_ABS, ABS_MT_PRESSURE, raw_pressure()); // 逐帧变,打破恒定
    if (g_mmax > 0) r |= emit(EV_ABS, ABS_MT_TOUCH_MAJOR, raw_major());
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
