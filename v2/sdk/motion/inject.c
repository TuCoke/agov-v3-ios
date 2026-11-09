// Linux触摸事件驱动：能力探测、最多十个触点、批量提交和同通道清理。
#define _GNU_SOURCE
#include <linux/input.h>
#include <fcntl.h>
#include <unistd.h>
#include <string.h>
#include <stdint.h>
#include <stdlib.h>
#include <errno.h>
#include <math.h>
#include <sys/ioctl.h>

#define CONTACTS 10
#define AXES 8
#define DEVICE_SLOTS 256
#define BITS(n) (((n) + 8 * sizeof(unsigned long) - 1) / (8 * sizeof(unsigned long)))
static int fd = -1, slots, device_slots, type_b, owned;
static int ids[CONTACTS], frames[CONTACTS], track, track_min, track_max;
static struct input_absinfo axis[AXES];
static int present[AXES];
static const int codes[AXES] = {ABS_MT_POSITION_X, ABS_MT_POSITION_Y, ABS_MT_PRESSURE,
    ABS_MT_TOUCH_MAJOR, ABS_MT_TOUCH_MINOR, ABS_MT_WIDTH_MAJOR, ABS_MT_WIDTH_MINOR, ABS_MT_ORIENTATION};
static unsigned long keys[BITS(KEY_MAX + 1)];
static int physical[DEVICE_SLOTS + 1], can_read_slots, has_tracking;
static int bit(const unsigned long *bits, int n) { return (bits[n / (8 * sizeof(unsigned long))] >> (n % (8 * sizeof(unsigned long)))) & 1; }
static int emit(int type, int code, int value) {
    struct input_event event;
    memset(&event, 0, sizeof(event));
    event.type = (uint16_t)type; event.code = (uint16_t)code; event.value = value;
    ssize_t n;
    do { n = write(fd, &event, sizeof(event)); } while (n < 0 && errno == EINTR);
    return n == (ssize_t)sizeof(event) ? 0 : -1;
}
static int key(int code, int value) { return bit(keys, code) ? emit(EV_KEY, code, value) : 0; }
static int read_slots(void) {
    if (!type_b) return -1;
    physical[0] = ABS_MT_TRACKING_ID;
    int result = ioctl(fd, EVIOCGMTSLOTS((device_slots + 1) * sizeof(int)), physical);
    can_read_slots = result >= 0;
    return result < 0 ? -1 : 0;
}
// 只识别本进程记录且tracking id仍匹配的触点，避免清理真人后来占用的slot。
static int foreign_contacts(void) {
    if (read_slots() != 0) return -1;
    int count = 0;
    for (int i = 0; i < device_slots; i++) {
        int ours = i < slots && (owned & (1 << i)) && physical[i + 1] == ids[i];
        if (physical[i + 1] >= 0 && !ours) count++;
    }
    return count;
}
static int tool_keys(int count) {
    int result = key(BTN_TOUCH, count > 0);
    const int tools[] = {BTN_TOOL_FINGER, BTN_TOOL_DOUBLETAP, BTN_TOOL_TRIPLETAP, BTN_TOOL_QUADTAP, BTN_TOOL_QUINTTAP};
    for (int i = 0; i < 5; i++) result |= key(tools[i], count == i + 1);
    return result;
}
int inj_owned(void) { return owned; }
int inj_slots(void) { return fd >= 0 ? slots : 0; }
int inj_protocol(void) { return type_b ? 2 : 1; }
int inj_axes(void) { int mask = 0; for (int i = 0; i < AXES; i++) if (present[i]) mask |= 1 << i; return mask; }
int inj_busy(void) { return fd >= 0 ? foreign_contacts() : -1; }
int inj_slot_query(void) { return can_read_slots; }
int inj_reset(int force);
void inj_close(void) {
    if (fd >= 0) { (void)inj_reset(0); close(fd); }
    fd = -1; owned = 0; slots = 0;
}
int inj_open(const char *path, int mx, int my, int pmax, int mmax) {
    (void)pmax; (void)mmax;
    inj_close();
    fd = open(path, O_RDWR | O_NONBLOCK | O_CLOEXEC);
    if (fd < 0) return -1;
    memset(present, 0, sizeof(present)); memset(keys, 0, sizeof(keys));
    memset(frames, 0, sizeof(frames));
    for (int i = 0; i < CONTACTS; i++) ids[i] = -1;
    unsigned long absbits[BITS(ABS_MAX + 1)]; memset(absbits, 0, sizeof(absbits));
    if (ioctl(fd, EVIOCGBIT(EV_ABS, sizeof(absbits)), absbits) < 0) goto fail;
    for (int i = 0; i < AXES; i++) present[i] = bit(absbits, codes[i]) && ioctl(fd, EVIOCGABS(codes[i]), &axis[i]) >= 0;
    has_tracking = bit(absbits, ABS_MT_TRACKING_ID);
    // 位置轴必须由内核确认，不能拿默认分辨率冒充真实输入范围。
    if (!present[0] || !present[1] || axis[0].maximum <= axis[0].minimum || axis[1].maximum <= axis[1].minimum) goto fail;
    (void)mx; (void)my;
    struct input_absinfo slot, tracking;
    type_b = bit(absbits, ABS_MT_SLOT) && ioctl(fd, EVIOCGABS(ABS_MT_SLOT), &slot) >= 0;
    if (type_b && !has_tracking) goto fail;
    if (type_b && (slot.minimum != 0 || slot.maximum < 0 || slot.maximum >= DEVICE_SLOTS)) goto fail;
    device_slots = type_b ? slot.maximum + 1 : CONTACTS;
    slots = device_slots < CONTACTS ? device_slots : CONTACTS;
    track_min = 0; track_max = 65535;
    if (has_tracking && ioctl(fd, EVIOCGABS(ABS_MT_TRACKING_ID), &tracking) >= 0 && tracking.maximum >= 0) {
        track_min = tracking.minimum > 0 ? tracking.minimum : 0;
        track_max = tracking.maximum;
    }
    if (track_max < track_min) goto fail;
    if ((int64_t)track_max - track_min + 1 < slots) slots = track_max - track_min + 1;
    track = track_min;
    (void)ioctl(fd, EVIOCGBIT(EV_KEY, sizeof(keys)), keys);
    can_read_slots = 0; (void)read_slots();
    return 0;
fail:
    close(fd); fd = -1; slots = 0; return -1;
}
int inj_probe(void) { return fd >= 0 ? emit(EV_SYN, SYN_REPORT, 0) : -1; }
static int next_id(void) {
    for (int n = 0; n < DEVICE_SLOTS + CONTACTS + 1; n++) {
        track = track >= track_max ? track_min : track + 1;
        int used = 0;
        for (int i = 0; i < slots; i++) if ((owned & (1 << i)) && ids[i] == track) used = 1;
        if (can_read_slots) for (int i = 0; i < device_slots; i++) if (physical[i + 1] == track) used = 1;
        if (!used) return track;
    }
    return -1;
}
static int raw_value(int a, double value) {
    return axis[a].minimum + (int)(value * ((double)axis[a].maximum - axis[a].minimum) + .5);
}
static double uniform(void) { return (double)rand() / RAND_MAX; }
// 保留原有压力/接触面积参数模型；其他可选轴仅在显式提供且设备支持时写入。
static double automatic(int a, int slot) {
    if (a == 2) { double v = (frames[slot] < 2 ? .40 + uniform() * .25 : .50 + uniform() * .40) + (uniform() - .5) * .06; return v < 0 ? 0 : (v > 1 ? 1 : v); }
    if (a == 3) return .08 + uniform() * .06;
    return -1;
}
// values为十个触点，每点八个归一化轴；可选轴-1表示使用默认值或不发送。
int inj_frame_n(int mask, const double *values) {
    if (fd < 0 || !values || mask < 0 || mask >= (1 << slots)) return -EINVAL;
    for (int i = 0; i < slots; i++) if (mask & (1 << i)) {
        for (int a = 0; a < AXES; a++) {
            double v = values[i * AXES + a];
            if (a >= 2 && v >= 0 && !present[a]) return -EOPNOTSUPP;
            if (!isfinite(v) || (a < 2 ? (v < 0 || v > 1) : (v != -1 && (v < 0 || v > 1)))) return -EINVAL;
        }
    }
    int foreign = foreign_contacts();
    // 新动作不抢占真人触点；执行中出现额外触点也停止，交给Go层清理本次动作。
    if (mask && foreign > 0) return -EBUSY;
    int old = owned, result = 0, count = foreign > 0 ? foreign : 0;
    for (int i = 0; i < slots; i++) if ((mask & ~old) & (1 << i)) {
        ids[i] = next_id(); if (ids[i] < 0) { owned = old; return -ENOSPC; }
        owned |= 1 << i; frames[i] = 0;
    }
    for (int i = 0; i < slots; i++) if (mask & (1 << i)) count++;
    result |= tool_keys(count);
    for (int i = 0; i < slots; i++) {
        int flag = 1 << i;
        if (!((mask | old) & flag)) continue;
        // 原slot已被其他触点替换时不抬起它，也不覆盖它的位置。
        if (type_b && can_read_slots && (old & flag) && physical[i + 1] >= 0 && physical[i + 1] != ids[i]) {
            if (mask & flag) return -EBUSY;
            continue;
        }
        if (type_b) result |= emit(EV_ABS, ABS_MT_SLOT, i);
        if (!(mask & flag)) {
            if (type_b) result |= emit(EV_ABS, ABS_MT_TRACKING_ID, -1);
            continue;
        }
        if (has_tracking && (!type_b || !(old & flag))) result |= emit(EV_ABS, ABS_MT_TRACKING_ID, ids[i]);
        if (old & flag) frames[i]++;
        for (int a = 0; a < AXES; a++) if (present[a]) {
            double v = values[i * AXES + a]; int auto_value = v == -1;
            if (auto_value) v = automatic(a, i);
            if (v >= 0) {
                int raw = raw_value(a, v);
                if (auto_value && (a == 2 || a == 3) && raw == axis[a].minimum && axis[a].maximum > raw) raw++;
                result |= emit(EV_ABS, codes[a], raw);
            }
        }
        if (!type_b) result |= emit(EV_SYN, SYN_MT_REPORT, 0);
    }
    if (!type_b && !mask) result |= emit(EV_SYN, SYN_MT_REPORT, 0);
    result |= emit(EV_SYN, SYN_REPORT, 0);
    owned = result == 0 ? mask : (old | mask);
    return result;
}
// 保留两点包装，现有调用和小型诊断程序可继续使用。
int inj_frame(int mask, double x0, double y0, double x1, double y1) {
    double v[CONTACTS * AXES]; for (int i = 0; i < CONTACTS * AXES; i++) v[i] = -1;
    v[0] = x0; v[1] = y0; v[AXES] = x1; v[AXES + 1] = y1;
    return inj_frame_n(mask, v);
}
int inj_reset(int force) {
    if (fd < 0) return 0;
    if (!force) {
        double v[CONTACTS * AXES]; memset(v, 0, sizeof(v));
        return inj_frame_n(0, v);
    }
    // 强制重置只由显式操作触发，可解除进程被强杀后无法归属的残留触点。
    int result = tool_keys(0);
    if (type_b) for (int i = 0; i < device_slots; i++) {
        result |= emit(EV_ABS, ABS_MT_SLOT, i);
        result |= emit(EV_ABS, ABS_MT_TRACKING_ID, -1);
    } else result |= emit(EV_SYN, SYN_MT_REPORT, 0);
    result |= emit(EV_SYN, SYN_REPORT, 0);
    if (!result) owned = 0;
    return result;
}
