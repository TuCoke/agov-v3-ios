#ifndef AGOV_ENABLE_CLOUD17_POLICY
static inline int autogo_cloud17_prepare(void) { return 0; }
#else
#ifndef AUTOGO_CLOUD17_POLICY_H
#define AUTOGO_CLOUD17_POLICY_H
#include <sys/file.h>
#include <signal.h>
#include "cloud17_policy_payload.h"

/* This is a vendor-domain workaround, not an Android-wide root restriction.
 * Never change UID, current domain, enforcing mode, boot policy or system_server.
 * The separate policy editor only adds SF's FD/BLAST access to xu_daemon.
 */
static int cloud17_matches(const char *sdk, uid_t uid, uid_t euid, const char *context)
{
    return uid == 0 && euid == 0 && !strcmp(sdk, "37")
        && !strcmp(context, "u:r:xu_daemon:s0");
}

static int cloud17_number(const char *path, unsigned *value)
{
    FILE *f = fopen(path, "re");
    if (!f) return -1;
    int ok = fscanf(f, "%u", value) == 1;
    fclose(f);
    if (!ok) errno = EINVAL;
    return ok ? 0 : -1;
}

/* selinuxfs access transaction, using the kernel's class and permission indices
 * rather than hardcoded ABI numbers. No libselinux/JNI dependency in the wrapper.
 */
static int cloud17_access(const char *cls, const char *perm)
{
    char path[160], buf[512]; unsigned klass, bit, allowed;
    snprintf(path, sizeof(path), "/sys/fs/selinux/class/%s/index", cls);
    if (cloud17_number(path, &klass)) return -1;
    snprintf(path, sizeof(path), "/sys/fs/selinux/class/%s/perms/%s", cls, perm);
    if (cloud17_number(path, &bit)) return -1;
    if (!klass || !bit || bit > 32) { errno = EINVAL; return -1; }
    unsigned mask = 1U << (bit - 1);
    int fd = open("/sys/fs/selinux/access", O_RDWR | O_CLOEXEC);
    if (fd < 0) return -1;
    int len = snprintf(buf, sizeof(buf), "u:r:surfaceflinger:s0 u:r:xu_daemon:s0 %u %x", klass, mask);
    ssize_t w = write(fd, buf, (size_t) len);
    ssize_t n = w == len ? read(fd, buf, sizeof(buf) - 1) : -1;
    int saved = errno; close(fd); errno = saved;
    if (n <= 0) return -1;
    buf[n] = 0;
    if (sscanf(buf, "%x", &allowed) != 1) { errno = EINVAL; return -1; }
    return (allowed & mask) == mask;
}

static int cloud17_ready(void)
{
    int fd = cloud17_access("fd", "use");
    int rd = cloud17_access("unix_stream_socket", "read");
    int wr = cloud17_access("unix_stream_socket", "write");
    return fd < 0 || rd < 0 || wr < 0 ? -1 : fd && rd && wr;
}

static int cloud17_write_all(int fd, const unsigned char *data, size_t len)
{
    while (len) {
        ssize_t n = write(fd, data, len);
        if (n < 0 && errno == EINTR) continue;
        if (n <= 0) return -1;
        data += n; len -= (size_t) n;
    }
    return 0;
}

static int cloud17_save(const char *path, const unsigned char *data, size_t len, mode_t mode)
{
    int fd = open(path, O_WRONLY | O_CREAT | O_EXCL | O_NOFOLLOW | O_CLOEXEC, mode);
    if (fd < 0) return -1;
    int rc = cloud17_write_all(fd, data, len);
    if (!rc) rc = fsync(fd);
    int saved = errno; close(fd); errno = saved;
    return rc;
}

static unsigned char *cloud17_read(const char *path, size_t *length)
{
    const size_t max = 32U * 1024U * 1024U;
    int fd = open(path, O_RDONLY | O_NOFOLLOW | O_CLOEXEC);
    if (fd < 0) return NULL;
    size_t len = 0, cap = 1024 * 1024;
    unsigned char *buf = malloc(cap);
    if (!buf) { close(fd); return NULL; }
    for (;;) {
        if (len == cap) {
            if (cap == max) { errno = EFBIG; goto fail; }
            cap *= 2;
            unsigned char *next = realloc(buf, cap);
            if (!next) goto fail;
            buf = next;
        }
        ssize_t n = read(fd, buf + len, cap - len);
        if (n < 0 && errno == EINTR) continue;
        if (n < 0) goto fail;
        if (!n) break;
        len += (size_t)n;
    }
    close(fd);
    if (!len) { free(buf); errno = EINVAL; return NULL; }
    *length = len; return buf;
fail: {
    int saved = errno; free(buf); close(fd); errno = saved; return NULL;
}}

static int cloud17_editor(const char *tool, const char *before, const char *after)
{
    pid_t child = fork();
    if (child < 0) return -1;
    if (!child) {
        execl(tool, tool, "--load", before, "--save", after,
              "allow surfaceflinger xu_daemon fd use",
              "allow surfaceflinger xu_daemon unix_stream_socket { read write }", (char *)NULL);
        _exit(127);
    }
    int status;
    for (int i = 0; i < 200; ++i) {
        pid_t got = waitpid(child, &status, WNOHANG);
        if (got == child) {
            if (WIFEXITED(status) && WEXITSTATUS(status) == 0) return 0;
            errno = EIO; return -1;
        }
        if (got < 0 && errno != EINTR) return -1;
        usleep(100000);
    }
    kill(child, SIGKILL);
    while (waitpid(child, &status, 0) < 0 && errno == EINTR) {}
    errno = ETIMEDOUT; return -1;
}

static int cloud17_secure(const struct stat *st, int directory)
{
    return st->st_uid == 0 && !(st->st_mode & 0077)
        && (directory ? S_ISDIR(st->st_mode) : S_ISREG(st->st_mode) && st->st_nlink == 1);
}

static int autogo_cloud17_prepare(void)
{
    char sdk[PROP_VALUE_MAX] = {0}, context[128] = {0};
    __system_property_get("ro.build.version.sdk", sdk);
    if (strcmp(sdk, "37") || getuid() || geteuid()) return 0;
    int ctx = open("/proc/self/attr/current", O_RDONLY | O_CLOEXEC);
    if (ctx < 0) return 0; /* No identified vendor domain: leave normal launch unchanged. */
    ssize_t n = read(ctx, context, sizeof(context) - 1); close(ctx);
    if (n <= 0) return 0;
    context[n] = 0; context[strcspn(context, "\r\n")] = 0;
    if (!cloud17_matches(sdk, getuid(), geteuid(), context)) return 0;
    int ready = cloud17_ready();
    if (ready == 1) return 0; /* Idempotent: no policy load or files on later starts. */
    if (ready < 0) goto fail_early;

    const char *root = "/data/local/.autogo-cloud17-policy";
    int dir = -1, lock = -1, rc = -1, saved = 0;
    char transaction[256] = {0}, tool[320] = {0}, before[320], after[320];
    unsigned char *original = NULL, *candidate = NULL, *current = NULL;
    size_t original_len = 0, candidate_len = 0, current_len = 0;
    struct stat st;
    if (mkdir(root, 0700) && errno != EEXIST) goto done;
    dir = open(root, O_RDONLY | O_DIRECTORY | O_NOFOLLOW | O_CLOEXEC);
    if (dir < 0 || fstat(dir, &st)) goto done;
    if (!cloud17_secure(&st, 1)) { errno = EPERM; goto done; }
    lock = openat(dir, "lock", O_RDWR | O_CREAT | O_NOFOLLOW | O_CLOEXEC, 0600);
    if (lock < 0 || fstat(lock, &st)) goto done;
    if (!cloud17_secure(&st, 0)) { errno = EPERM; goto done; }
    for (int i = 0; flock(lock, LOCK_EX | LOCK_NB); ++i) {
        if ((errno != EWOULDBLOCK && errno != EINTR) || i >= 100) goto done;
        usleep(100000);
    }
    ready = cloud17_ready();
    if (ready == 1) { rc = 0; goto done; }
    if (ready < 0) goto done;
    snprintf(transaction, sizeof(transaction), "%s/txn-XXXXXX", root);
    if (!mkdtemp(transaction)) { transaction[0] = 0; goto done; }
    snprintf(tool, sizeof(tool), "%s/magiskpolicy", transaction);
    snprintf(before, sizeof(before), "%s/before.policy", transaction);
    snprintf(after, sizeof(after), "%s/after.policy", transaction);
    original = cloud17_read("/sys/fs/selinux/policy", &original_len);
    if (!original || cloud17_save(before, original, original_len, 0600)) goto done;
    if (cloud17_save(tool, cloud17_policy_tool, sizeof(cloud17_policy_tool), 0700)) goto done;
    if (cloud17_editor(tool, before, after)) goto done;
    candidate = cloud17_read(after, &candidate_len);
    if (!candidate) goto done;
    current = cloud17_read("/sys/fs/selinux/policy", &current_len);
    if (!current) goto done;
    if (original_len != current_len || memcmp(original, current, original_len)) {
        errno = EAGAIN; goto done; /* Never overwrite a concurrent policy update. */
    }
    int load = open("/sys/fs/selinux/load", O_WRONLY | O_CLOEXEC);
    if (load < 0) goto done;
    ssize_t written;
    do { written = write(load, candidate, candidate_len); } while (written < 0 && errno == EINTR);
    saved = errno; close(load); errno = saved;
    if (written != (ssize_t)candidate_len) { if (written >= 0) errno = EIO; goto done; }
    if (cloud17_ready() != 1) { errno = EACCES; goto done; }
    fprintf(stderr, "AutoGo: Android 17 xu_daemon 图形 IPC 权限已补齐，保持 UID0/原域；策略备份：%s\n", before);
    rc = 0;
done:
    saved = errno;
    if (tool[0]) unlink(tool); /* Keep before/after for diagnosis; never persist editor. */
    free(original); free(candidate); free(current);
    if (lock >= 0) close(lock);
    if (dir >= 0) close(dir);
    if (rc == 0) return 0;
    fprintf(stderr, "AutoGo: xu_daemon 窗口兼容失败：%s；记录：%s（未切换 UID/域）\n", strerror(saved), transaction[0] ? transaction : root);
    return -1;
fail_early:
    fprintf(stderr, "AutoGo: 无法查询 xu_daemon 图形 IPC 权限：%s（未修改策略或切域）\n", strerror(errno));
    return -1;
}
#endif

#endif
