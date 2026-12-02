#ifndef AUTOGO_ANDROID_TOUCH_H
#define AUTOGO_ANDROID_TOUCH_H

#include <dirent.h>
#include <errno.h>
#include <fcntl.h>
#include <limits.h>
#include <linux/input.h>
#include <linux/uinput.h>
#include <math.h>
#include <pthread.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/ioctl.h>
#include <sys/time.h>
#include <time.h>
#include <unistd.h>

#define DEFAULT_MAX_SLOTS 10
#define TOUCH_RELAY_GEOMETRIC_SCALE 0.4541015625
#define TOUCH_FRAME_CAPACITY (6 * DEFAULT_MAX_SLOTS + 7)

typedef struct { int left, top, right, bottom; } touch_frame;
typedef struct {
    touch_frame logical, physical;
    int width, height, rotation; // 旋转后的完整物理屏
} touch_viewport;

typedef struct {
    int active, finger_id, tracking_id, x, y, major, minor;
    uint64_t token;
} touch_contact;

struct touch_ids {
    touch_contact slots[DEFAULT_MAX_SLOTS];
    int order[DEFAULT_MAX_SLOTS];
    int count, next_id;
    uint32_t rng;
};

typedef struct {
    int fd, axis_length;
    struct touch_ids ids;
    touch_viewport viewport; // 已开始的手势继续使用同一份快照
    touch_viewport viewports[4];
    unsigned cached_rotations;
} touch_device;

typedef struct {
    struct input_event events[TOUCH_FRAME_CAPACITY];
    size_t count;
    struct timeval stamp;
} touch_packet;

static pthread_mutex_t touch_mutex = PTHREAD_MUTEX_INITIALIZER;
static touch_device *g_device;
static uint64_t touch_next_token;
static uint32_t touch_curve_rng;

static int touch_error(int code) {
    errno = code;
    return -1;
}

static int64_t touch_now_ns(void) {
    struct timespec ts;
    if (clock_gettime(CLOCK_MONOTONIC, &ts) < 0) return -1;
    return (int64_t)ts.tv_sec * INT64_C(1000000000) + ts.tv_nsec;
}

static uint32_t touch_seed(void) {
    struct timespec now = {0};
    clock_gettime(CLOCK_MONOTONIC, &now);
    uint32_t seed = (uint32_t)now.tv_nsec ^ (uint32_t)now.tv_sec ^ (uint32_t)getpid();
    return seed ? seed : 0xa341316cu;
}

static uint32_t touch_random_u32(uint32_t *state) {
    uint32_t x = *state;
    x ^= x << 13;
    x ^= x >> 17;
    x ^= x << 5;
    return *state = x ? x : 0x6d2b79f5u;
}

static void touch_random_size(touch_contact *c, uint32_t *state) {
    c->major = 17 + (int)(touch_random_u32(state) % 2u);
    c->minor = c->major == 18 ? 17 + (int)(touch_random_u32(state) % 2u) : 17;
}

static int parse_touch_values(const char *line, const char *key, int *values,
                              int count, int bracketed) {
    const char *p = strstr(line, key);
    if (!p) return -1;
    p += strlen(key);
    if (bracketed && *p++ != '[') return -1;
    for (int i = 0; i < count; ++i) {
        p += strspn(p, " \t");
        if (*p < '0' || *p > '9') return -1;
        char *end;
        errno = 0;
        long number = strtol(p, &end, 10);
        if (errno == ERANGE || number > INT_MAX) return -1;
        values[i] = (int)number;
        p = end + strspn(end, " \t");
        if (i + 1 < count && *p++ != ',') return -1;
    }
    if (bracketed && *p++ != ']') return -1;
    return *p == '\0' || strchr(", \t\r\n", *p) ? 0 : -1;
}

static int parse_touch_frame(const char *line, const char *key, touch_frame *out) {
    int v[4];
    if (parse_touch_values(line, key, v, 4, 1) < 0 ||
        v[2] <= v[0] || v[3] <= v[1]) return -1;
    *out = (touch_frame){v[0], v[1], v[2], v[3]};
    return 0;
}

static int is_main_touch_viewport(const char *line) {
    const char prefix[] = "Viewport INTERNAL: displayId=0,";
    return strncmp(line + strspn(line, " \t"), prefix, sizeof(prefix) - 1) == 0;
}

static int parse_touch_viewport(const char *line, touch_viewport *out) {
    touch_viewport v;
    int dims[2], active = 1;
    if (!is_main_touch_viewport(line) ||
        (strstr(line, "isActive=") && parse_touch_values(line, "isActive=", &active, 1, 1) < 0) ||
        active != 1 ||
        parse_touch_values(line, "orientation=", &v.rotation, 1, 0) < 0 || v.rotation > 3 ||
        parse_touch_values(line, "deviceSize=", dims, 2, 1) < 0 ||
        parse_touch_frame(line, "logicalFrame=", &v.logical) < 0 ||
        parse_touch_frame(line, "physicalFrame=", &v.physical) < 0 ||
        v.physical.right > dims[0] || v.physical.bottom > dims[1]) return -1;
    v.width = dims[0];
    v.height = dims[1];
    *out = v;
    return 0;
}

static int read_touch_viewport(touch_viewport *out) {
    FILE *in = popen("/system/bin/dumpsys -t 1 input", "r");
    if (!in) return -1;
    char line[1024];
    touch_viewport v;
    int found = 0;
    while (fgets(line, sizeof(line), in)) {
        const int main = is_main_touch_viewport(line);
        if (!strchr(line, '\n') && !feof(in)) {
            if (main) found = 0;
            int ch;
            do { ch = fgetc(in); } while (ch != '\n' && ch != EOF);
            continue;
        }
        // 全局 Viewports 列表在各设备视口之后；末条主屏不合法则拒绝，而非复用前一条。
        if (main) found = parse_touch_viewport(line, &v) == 0;
    }
    int failed = ferror(in);
    if (pclose(in) != 0 || failed || !found) return touch_error(EIO);
    *out = v;
    return 0;
}

// 固定显示配置下每个方向只读取一次；已开始的手势仍使用开始时的快照。
static int touch_refresh_locked(touch_device *d, int rotation) {
    if (d->ids.count) return 0;
    if (rotation >= 0 && (d->cached_rotations & (1u << rotation))) {
        d->viewport = d->viewports[rotation];
        return 0;
    }

    touch_viewport next;
    if (read_touch_viewport(&next) < 0) return -1;
    // 旋转动画期间可能还读到旧方向；不把旧数据当成请求方向的缓存。
    if (rotation >= 0 && next.rotation != rotation) return touch_error(EAGAIN);
    d->viewports[next.rotation] = next;
    d->cached_rotations |= 1u << next.rotation;
    d->viewport = next;
    return 0;
}

static int touch_relay_axis_length(const touch_viewport *v) {
    const double w = v->logical.right - v->logical.left;
    const double h = v->logical.bottom - v->logical.top;
    const double axes = (w + h) / (2.0 * TOUCH_RELAY_GEOMETRIC_SCALE);
    if (axes <= 1024) return 1024;
    if (axes >= 16384) return 16384;
    return (int)lround(axes);
}

static int touch_inside(const touch_viewport *v, int x, int y) {
    return x >= v->logical.left && x < v->logical.right &&
           y >= v->logical.top && y < v->logical.bottom;
}

static double remap_touch_axis(int p, int l0, int l1, int p0, int p1) {
    if (p < l0) p = l0;
    if (p >= l1) p = l1 - 1;
    return p0 + (double)(p - l0) * (p1 - p0) / (l1 - l0);
}

static int quantize_touch_axis(double p, int extent, int axes) {
    long raw = lround(p * axes / extent);
    if (raw < 0) return 0;
    if (raw >= axes) return axes - 1;
    return (int)raw;
}

static void map_touch_coordinates(const touch_viewport *v, int axes, int *x, int *y) {
    const double px = remap_touch_axis(*x, v->logical.left, v->logical.right,
                                       v->physical.left, v->physical.right);
    const double py = remap_touch_axis(*y, v->logical.top, v->logical.bottom,
                                       v->physical.top, v->physical.bottom);
    const int dw = (v->rotation & 1) ? v->height : v->width;
    const int dh = (v->rotation & 1) ? v->width : v->height;
    double u = px, q = py;
    switch (v->rotation) {
    case 1: u = dw - py; q = px; break;
    case 2: u = dw - px; q = dh - py; break;
    case 3: u = py; q = dh - px; break;
    }
    *x = quantize_touch_axis(u, dw, axes);
    *y = quantize_touch_axis(q, dh, axes);
}

static int touch_has_bit(const unsigned char *bits, unsigned bit) {
    return (bits[bit / 8] & (1u << (bit % 8))) != 0;
}

// 只保留原有的命名策略；触屏能力和范围由 relay profile 定义。
static void find_touch_device_name(char name[UINPUT_MAX_NAME_SIZE]) {
    snprintf(name, UINPUT_MAX_NAME_SIZE, "%s", "fts");
    DIR *dir = opendir("/dev/input");
    if (!dir) return;
    int best = 0;
    struct dirent *entry;
    while ((entry = readdir(dir)) != NULL) {
        if (strncmp(entry->d_name, "event", 5) != 0) continue;
        char path[sizeof(entry->d_name) + 16], label[UINPUT_MAX_NAME_SIZE] = {0};
        snprintf(path, sizeof(path), "/dev/input/%s", entry->d_name);
        int fd = open(path, O_RDONLY | O_NONBLOCK | O_CLOEXEC);
        if (fd < 0) continue;
        unsigned char abs_bits[(ABS_MAX + 8) / 8] = {0}, ev_bits[(EV_MAX + 8) / 8] = {0};
        int ok = ioctl(fd, EVIOCGNAME(sizeof(label) - 1), label) >= 0 &&
                 ioctl(fd, EVIOCGBIT(0, sizeof(ev_bits)), ev_bits) >= 0 &&
                 touch_has_bit(ev_bits, EV_KEY) &&
                 ioctl(fd, EVIOCGBIT(EV_ABS, sizeof(abs_bits)), abs_bits) >= 0 &&
                 touch_has_bit(abs_bits, ABS_MT_POSITION_X) &&
                 touch_has_bit(abs_bits, ABS_MT_POSITION_Y);
        close(fd);
        if (!ok || !*label) continue;
        const size_t len = strlen(label);
        int priority = 1;
        if (strstr(label, "touchscreen"))
            priority = label[len - 1] >= '0' && label[len - 1] <= '9' ? 3 : 4;
        else if (strstr(label, "touch") && !strstr(label, "touchpad")) priority = 2;
        if (priority > best) {
            memcpy(name, label, len + 1);
            best = priority;
        }
    }
    closedir(dir);
}

static int setup_abs(int fd, uint16_t code, int max) {
    struct uinput_abs_setup abs = {.code = code, .absinfo.maximum = max};
    return ioctl(fd, UI_ABS_SETUP, &abs);
}

static void close_touch_fd(int fd) {
    if (fd < 0) return;
    ioctl(fd, UI_DEV_DESTROY);
    close(fd);
}

static int setup_touch_device(const char *name, int axis_length) {
    int fd = open("/dev/uinput", O_WRONLY | O_NONBLOCK | O_CLOEXEC);
    if (fd < 0) fd = open("/dev/misc/uinput", O_WRONLY | O_NONBLOCK | O_CLOEXEC);
    if (fd < 0) return -1;
    const int max = axis_length - 1;
    struct uinput_setup setup = {.id = {BUS_VIRTUAL, 0x18D1, 0x4E26, 1}};
    snprintf(setup.name, sizeof(setup.name), "%s", name);
    if (ioctl(fd, UI_SET_EVBIT, EV_SYN) < 0 || ioctl(fd, UI_SET_EVBIT, EV_ABS) < 0 ||
        ioctl(fd, UI_SET_EVBIT, EV_KEY) < 0 || ioctl(fd, UI_SET_PROPBIT, INPUT_PROP_DIRECT) < 0 ||
        ioctl(fd, UI_SET_KEYBIT, BTN_TOUCH) < 0 || ioctl(fd, UI_SET_KEYBIT, BTN_TOOL_FINGER) < 0 ||
        setup_abs(fd, ABS_X, max) < 0 || setup_abs(fd, ABS_Y, max) < 0 ||
        setup_abs(fd, ABS_MT_POSITION_X, max) < 0 || setup_abs(fd, ABS_MT_POSITION_Y, max) < 0 ||
        setup_abs(fd, ABS_MT_SLOT, DEFAULT_MAX_SLOTS - 1) < 0 ||
        setup_abs(fd, ABS_MT_TRACKING_ID, 65535) < 0 ||
        setup_abs(fd, ABS_MT_TOUCH_MAJOR, 255) < 0 || setup_abs(fd, ABS_MT_TOUCH_MINOR, 255) < 0 ||
        ioctl(fd, UI_DEV_SETUP, &setup) < 0 || ioctl(fd, UI_DEV_CREATE) < 0) {
        int error = errno;
        close(fd);
        return touch_error(error);
    }
    return fd;
}

static int wait_virtual_touch_node(int fd) {
    char sysname[64] = {0}, sysdir[128];
    if (ioctl(fd, UI_GET_SYSNAME(sizeof(sysname)), sysname) < 0) return -1;
    snprintf(sysdir, sizeof(sysdir), "/sys/class/input/%s", sysname);
    for (int i = 0; i < 75; ++i) {
        DIR *dir = opendir(sysdir);
        if (dir) {
            struct dirent *entry;
            while ((entry = readdir(dir)) != NULL) {
                if (strncmp(entry->d_name, "event", 5) != 0) continue;
                char path[sizeof(entry->d_name) + 16];
                snprintf(path, sizeof(path), "/dev/input/%s", entry->d_name);
                int ev = open(path, O_RDONLY | O_NONBLOCK | O_CLOEXEC);
                if (ev >= 0) {
                    close(ev);
                    closedir(dir);
                    return 0;
                }
            }
            closedir(dir);
        }
        usleep(20000);
    }
    return touch_error(ETIMEDOUT);
}

static int touch_ensure_device_locked(void) {
    if (g_device) return 0;
    touch_device *d = calloc(1, sizeof(*d));
    if (!d) return -1;
    d->fd = -1;
    if (touch_refresh_locked(d, -1) < 0) goto fail;
    d->axis_length = touch_relay_axis_length(&d->viewport);
    d->ids.next_id = 1;
    d->ids.rng = touch_seed();
    char name[UINPUT_MAX_NAME_SIZE];
    find_touch_device_name(name);
    d->fd = setup_touch_device(name, d->axis_length);
    if (d->fd < 0 || wait_virtual_touch_node(d->fd) < 0) goto fail;
    usleep(100000); // 保留原来的 InputReader 启动余量
    g_device = d;
    return 0;
fail: {
        int error = errno;
        close_touch_fd(d->fd);
        free(d);
        return touch_error(error);
    }
}

static void touch_destroy_locked(void) {
    touch_device *d = g_device;
    g_device = NULL;
    if (!d) return;
    close_touch_fd(d->fd);
    free(d);
}

static int touch_find_contact(const struct touch_ids *ids, int finger_id) {
    for (int i = 0; i < ids->count; ++i) {
        const int k = ids->order[i];
        if (ids->slots[k].finger_id == finger_id) return k;
    }
    return -1;
}

static int touch_take_tracking_id(struct touch_ids *ids) {
    for (;;) {
        int id = ids->next_id++;
        if (ids->next_id > 65535) ids->next_id = 1;
        int seen = 0;
        for (int i = 0; i < ids->count; ++i)
            if (ids->slots[ids->order[i]].tracking_id == id) seen = 1;
        if (!seen) return id;
    }
}

static int touch_allocate_contact(struct touch_ids *ids, int finger_id) {
    for (int i = 0; i < DEFAULT_MAX_SLOTS; ++i) {
        if (ids->slots[i].active) continue;
        int tracking = touch_take_tracking_id(ids);
        if (++touch_next_token == 0) ++touch_next_token;
        ids->slots[i] = (touch_contact){.active = 1, .finger_id = finger_id,
                                      .tracking_id = tracking, .token = touch_next_token};
        ids->order[ids->count++] = i;
        return i;
    }
    return touch_error(ENOSPC);
}

static void touch_packet_add(touch_packet *p, uint16_t type, uint16_t code, int value) {
    p->events[p->count++] = (struct input_event){.time = p->stamp, .type = type,
                                               .code = code, .value = value};
}

static void touch_packet_finish(touch_packet *p, int down) {
    touch_packet_add(p, EV_KEY, BTN_TOUCH, down);
    touch_packet_add(p, EV_KEY, BTN_TOOL_FINGER, down);
    touch_packet_add(p, EV_SYN, SYN_REPORT, 0);
}

static void touch_packet_release(touch_packet *p, int slot) {
    touch_packet_add(p, EV_ABS, ABS_MT_SLOT, slot);
    touch_packet_add(p, EV_ABS, ABS_MT_TRACKING_ID, -1);
}

static int touch_packet_write(int fd, const touch_packet *p) {
    const size_t bytes = p->count * sizeof(p->events[0]);
    ssize_t n;
    do { n = write(fd, p->events, bytes); } while (n < 0 && errno == EINTR);
    if (n < 0) return -1;
    return (size_t)n == bytes ? 0 : touch_error(EIO);
}

static int touch_commit_locked(touch_device *d, struct touch_ids *next, int created, int released) {
    touch_packet p = {0};
    gettimeofday(&p.stamp, NULL);
    for (int i = 0; i < next->count; ++i) {
        const int k = next->order[i];
        touch_contact *c = &next->slots[k];
        if (k == created || (touch_random_u32(&next->rng) & 15u) == 0)
            touch_random_size(c, &next->rng);
        touch_packet_add(&p, EV_ABS, ABS_MT_SLOT, k);
        if (k == created) touch_packet_add(&p, EV_ABS, ABS_MT_TRACKING_ID, c->tracking_id);
        touch_packet_add(&p, EV_ABS, ABS_MT_POSITION_X, c->x);
        touch_packet_add(&p, EV_ABS, ABS_MT_POSITION_Y, c->y);
        touch_packet_add(&p, EV_ABS, ABS_MT_TOUCH_MAJOR, c->major);
        touch_packet_add(&p, EV_ABS, ABS_MT_TOUCH_MINOR, c->minor);
    }
    if (next->count) {
        const touch_contact *primary = &next->slots[next->order[0]];
        touch_packet_add(&p, EV_ABS, ABS_X, primary->x);
        touch_packet_add(&p, EV_ABS, ABS_Y, primary->y);
    }
    if (released >= 0) {
        touch_packet_release(&p, released);
        memset(&next->slots[released], 0, sizeof(next->slots[released]));
        for (int i = 0; i < next->count; ++i) {
            if (next->order[i] != released) continue;
            --next->count;
            for (int j = i; j < next->count; ++j) next->order[j] = next->order[j + 1];
            break;
        }
    }
    touch_packet_finish(&p, next->count > 0);
    if (touch_packet_write(d->fd, &p) < 0) {
        // 短写可能已向内核提交部分事件：不重放旧帧、也不在不确定状态上继续写。
        int error = errno;
        touch_destroy_locked();
        return touch_error(error);
    }
    d->ids = *next;
    return 0;
}

static int touch_valid_finger(int slot) { return slot >= 0 && slot < DEFAULT_MAX_SLOTS; }
static int touch_valid_rotation(int rotation) { return rotation >= 0 && rotation <= 3; }

// 旧 C ABI 保持不变；轴范围从启动视口计算。独立 DOWN/Swipe 也可懒初始化。
int touch_init(int max_x, int max_y) {
    if (max_x < 1 || max_y < 1) return touch_error(EINVAL);
    pthread_mutex_lock(&touch_mutex);
    int rc = touch_ensure_device_locked();
    pthread_mutex_unlock(&touch_mutex);
    return rc;
}

// 分辨率或显示器变化时可由 C 调用方清空方向缓存；不影响已经开始的手势。
void touch_invalidate_viewport(void) {
    pthread_mutex_lock(&touch_mutex);
    if (g_device) g_device->cached_rotations = 0;
    pthread_mutex_unlock(&touch_mutex);
}

static int touch_begin_locked(int x, int y, int slot, int rotation, const int *end,
                              uint64_t *token) {
    if (touch_ensure_device_locked() < 0) return -1;
    touch_device *d = g_device;
    if (touch_refresh_locked(d, rotation) < 0) return -1;
    if (!touch_inside(&d->viewport, x, y) ||
        (end && !touch_inside(&d->viewport, end[0], end[1]))) return touch_error(ERANGE);
    if (touch_find_contact(&d->ids, slot) >= 0) return touch_error(EALREADY);
    struct touch_ids next = d->ids;
    int k = touch_allocate_contact(&next, slot);
    if (k < 0) return -1;
    map_touch_coordinates(&d->viewport, d->axis_length, &x, &y);
    next.slots[k].x = x;
    next.slots[k].y = y;
    if (touch_commit_locked(d, &next, k, -1) < 0) return -1;
    if (token) *token = next.slots[k].token;
    return 0;
}

int touch_down(int x, int y, int slot, int orientation) {
    if (!touch_valid_finger(slot) || !touch_valid_rotation(orientation)) return touch_error(EINVAL);
    pthread_mutex_lock(&touch_mutex);
    int rc = touch_begin_locked(x, y, slot, orientation, NULL, NULL);
    pthread_mutex_unlock(&touch_mutex);
    return rc;
}

static int touch_change(int x, int y, int slot, uint64_t token, int release) {
    pthread_mutex_lock(&touch_mutex);
    touch_device *d = g_device;
    int k = d ? touch_find_contact(&d->ids, slot) : -1;
    int rc;
    if (k < 0 || (token && d->ids.slots[k].token != token)) {
        rc = touch_error(token ? ECANCELED : ENOENT);
    } else {
        struct touch_ids next = d->ids;
        if (!release) {
            // 严格拒绝越界 DOWN；已经按住的 MOVE 仍可沿边拖动。
            map_touch_coordinates(&d->viewport, d->axis_length, &x, &y);
            next.slots[k].x = x;
            next.slots[k].y = y;
        }
        rc = touch_commit_locked(d, &next, -1, release ? k : -1);
    }
    pthread_mutex_unlock(&touch_mutex);
    return rc;
}

int touch_move(int x, int y, int slot, int orientation) {
    if (!touch_valid_finger(slot) || !touch_valid_rotation(orientation)) return touch_error(EINVAL);
    // 不因调用期间旋转或覆盖尺寸变化取消；沿用这个手势的快照。
    return touch_change(x, y, slot, 0, 0);
}

int touch_up(int slot) {
    if (!touch_valid_finger(slot)) return touch_error(EINVAL);
    return touch_change(0, 0, slot, 0, 1);
}

static int touch_wait_until(int64_t deadline) {
    struct timespec ts = {.tv_sec = (time_t)(deadline / INT64_C(1000000000)),
                          .tv_nsec = (long)(deadline % INT64_C(1000000000))};
    int rc;
    do { rc = clock_nanosleep(CLOCK_MONOTONIC, TIMER_ABSTIME, &ts, NULL); } while (rc == EINTR);
    return rc ? touch_error(rc) : 0;
}

static int touch_round_position(double x) {
    if (x <= INT_MIN) return INT_MIN;
    if (x >= INT_MAX) return INT_MAX;
    return (int)lround(x);
}

static int touch_run_swipe(int x1, int y1, int x2, int y2, int duration,
                           int slot, int orientation, int bezier) {
    if (duration < 0 || !touch_valid_finger(slot) || !touch_valid_rotation(orientation))
        return touch_error(EINVAL);
    uint64_t token;
    const int end[2] = {x2, y2};
    double curve_x = ((double)x1 + x2) / 2, curve_y = ((double)y1 + y2) / 2;
    pthread_mutex_lock(&touch_mutex);
    int rc = touch_begin_locked(x1, y1, slot, orientation, end, &token);
    if (!rc && bezier) {
        double dx = (double)x2 - x1, dy = (double)y2 - y1, len = hypot(dx, dy);
        if (len > 0) {
            if (!touch_curve_rng) touch_curve_rng = touch_seed();
            touch_curve_rng = touch_curve_rng * 1103515245u + 12345u;
            const double random = ((touch_curve_rng / 65536u) % 10000u) / 10000.0;
            const double offset = (random - 0.5) * fmin(len, 200.0) * 0.4 / len;
            curve_x -= offset * dy;
            curve_y += offset * dx;
        }
    }
    pthread_mutex_unlock(&touch_mutex);
    if (rc < 0) return rc;

    int64_t start = touch_now_ns();
    if (start < 0) goto fail;
    const int steps = duration >= 10 ? duration / 10 : 1;
    const int64_t total_ns = (int64_t)duration * INT64_C(1000000);
    for (int i = 1; i <= steps; ++i) {
        const int64_t deadline = start + (total_ns / steps) * i + ((total_ns % steps) * i) / steps;
        if (touch_wait_until(deadline) < 0) goto fail;
        int x = x2, y = y2;
        if (i != steps) {
            double t = (double)i / steps;
            if (bezier) {
                const double a = 1 - t;
                x = touch_round_position(a * a * x1 + 2 * t * a * curve_x + t * t * x2);
                y = touch_round_position(a * a * y1 + 2 * t * a * curve_y + t * t * y2);
            } else {
                x = touch_round_position((1 - t) * x1 + t * x2);
                y = touch_round_position((1 - t) * y1 + t * y2);
            }
        }
        if (touch_change(x, y, slot, token, 0) < 0) goto fail;
    }
    return touch_change(0, 0, slot, token, 1);

fail: {
        int error = errno;
        // 仅释放这次滑动持有的触点，不能误抬并行任务重新分配的同号手指。
        touch_change(0, 0, slot, token, 1);
        return touch_error(error);
    }
}

// duration 为毫秒；两种曲线共享同一个单调时钟和生命周期。
int touch_swipe(int x1, int y1, int x2, int y2, int duration, int slot, int orientation) {
    return touch_run_swipe(x1, y1, x2, y2, duration, slot, orientation, 0);
}

int touch_swipe_bezier(int x1, int y1, int x2, int y2, int duration, int slot, int orientation) {
    return touch_run_swipe(x1, y1, x2, y2, duration, slot, orientation, 1);
}

void touch_cleanup(void) {
    pthread_mutex_lock(&touch_mutex);
    if (g_device && g_device->ids.count) {
        touch_packet p = {0};
        gettimeofday(&p.stamp, NULL);
        for (int i = 0; i < DEFAULT_MAX_SLOTS; ++i)
            if (g_device->ids.slots[i].active) touch_packet_release(&p, i);
        touch_packet_finish(&p, 0);
        touch_packet_write(g_device->fd, &p);
    }
    touch_destroy_locked();
    pthread_mutex_unlock(&touch_mutex);
}
#endif
