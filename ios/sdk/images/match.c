//go:build ios || android

#include "ios_match.h"
#include <float.h>
#include <limits.h>
#include <math.h>
#include <pthread.h>
#include <stdlib.h>
#include <string.h>
enum { WORKERS = 4 };
typedef struct {
    int w, h, tw, th, nx, ny, cn, n, fw, fh, bw, bh, cols, tiles;
    uint8_t *src[4], *tpl[4], *mask;
    double mean[4], centered_sum[4], norm, inv;
    float *scores;
} Matcher;
static int imin(int a, int b) { return a < b ? a : b; }
static int gray8(const uint8_t *p) {
    return (p[0] * 3735 + p[1] * 19235 + p[2] * 9798 + 16384) >> 15;
}
static int pre(uint8_t v, uint8_t a) { return ((unsigned)v * 257 * a / 255) >> 8; }
// The arm64 reference vector divider uses two reciprocal refinements and a
// multiply; its odd final scalar uses division. At sim=1 the last ULP matters.
#ifdef __aarch64__
#include <arm_neon.h>
#endif
static inline float mask_ratio(float a, float b, size_t pos, size_t len) {
#ifdef __aarch64__
    if ((pos | 1u) < len) {
        float32x2_t d = vdup_n_f32(b), z = vrecpe_f32(d);
        z = vmul_f32(z, vrecps_f32(d, z));
        z = vmul_f32(z, vrecps_f32(d, z));
        return a * vget_lane_f32(z, 0);
    }
#endif
    return a / b;
}
#define F(x) sm_##x
#define T float
#define Z sm_complex_t
#define MASKED 0
#include "match_dft.h"
#include "match_engine.h"
#undef F
#undef T
#undef Z
#undef MASKED
#define F(x) dm_##x
#define T double
#define Z dm_complex_t
#define MASKED 1
#include "match_dft.h"
#include "match_engine.h"
#undef F
#undef T
#undef Z
#undef MASKED

// The tile shape is part of the numerical contract for equal matches, not
// merely a tuning parameter: it determines the rounding of the correlation.
static int tile_size(int t, int results) {
    int bw = (int)fmin(results, fmax(nearbyint(t * 4.5), 256. - t + 1.));
    for (int n = bw + t - 1; n < INT_MAX; n++) {
        int m = n;
        while (!(m % 2))
            m /= 2;
        while (!(m % 3))
            m /= 3;
        while (!(m % 5))
            m /= 5;
        if (m == 1)
            return n;
    }
    return 0;
}
int ag_match_scores(const uint8_t *src, int w, int h, int ss, const uint8_t *tpl, int tw, int th, int ts,
             int gray, int key, float *out) {
    if (w < tw || h < th || tw < 1 || th < 1)
        return 0;
    Matcher m = {.w = w,
                 .h = h,
                 .tw = tw,
                 .th = th,
                 .nx = w - tw + 1,
                 .ny = h - th + 1,
                 .cn = gray ? 1 : 4,
                 .scores = out};
    size_t sn = (size_t)w * h, tn = (size_t)tw * th;
    if ((size_t)h > SIZE_MAX / (size_t)w || sn > SIZE_MAX / m.cn || tn > INT_MAX / 5)
        return 0;
    uint8_t *s = malloc(sn * m.cn), *t = malloc(tn * (m.cn + 1));
    int ok = 0;
    if (!s || !t)
        goto done;
    m.mask = t + tn * m.cn;
    for (int c = 0; c < m.cn; c++) {
        m.src[c] = s + c * sn;
        m.tpl[c] = t + c * tn;
    }
    for (int y = 0; y < h; y++) {
        const uint8_t *p = src + (size_t)y * ss;
        size_t at = (size_t)y * w;
        if (gray) {
            for (int x = 0; x < w; x++)
                s[at + x] = gray8(p + 4 * x);
        } else {
            for (int x = 0; x < w; x++)
                for (int c = 0; c < 4; c++)
                    m.src[c][at + x] = p[4 * x + c];
        }
    }
    double sums[4] = {0}, squares[4] = {0};
    for (int y = 0; y < th; y++)
        for (int x = 0; x < tw; x++) {
            const uint8_t *p = tpl + (size_t)y * ts + 4 * x;
            int i = y * tw + x;
            int use = !key || pre(p[0], p[3]) != pre(tpl[0], tpl[3]) ||
                      pre(p[1], p[3]) != pre(tpl[1], tpl[3]) ||
                      pre(p[2], p[3]) != pre(tpl[2], tpl[3]);
            m.mask[i] = use;
            m.n += use;
            for (int c = 0; c < m.cn; c++) {
                int z = gray ? gray8(p) : p[c];
                m.tpl[c][i] = z;
                if (use) {
                    sums[c] += z;
                    squares[c] += z * z;
                }
            }
        }
    if (!m.n)
        goto done;
    m.inv = 1. / m.n;
    double norm2 = 0;
    for (int c = 0; c < m.cn; c++) {
        m.mean[c] = key ? sums[c] / m.n : sums[c] * m.inv;
        if (key) {
            for (size_t i = 0; i < tn; i++)
                if (m.mask[i]) {
                    float z = m.tpl[c][i] - (float)m.mean[c];
                    m.centered_sum[c] += z;
                    norm2 += (double)z * z;
                }
        } else {
            double sd = sqrt(fmax(0., squares[c] * m.inv - m.mean[c] * m.mean[c]));
            norm2 += sd * sd;
        }
    }
    if (key && norm2 == 0)
        goto done;
    if (!key && norm2 < DBL_EPSILON) {
        for (size_t i = 0; i < (size_t)m.nx * m.ny; i++)
            out[i] = 1;
        ok = 1;
        goto done;
    }
    m.norm = key ? sqrt(norm2) : sqrt(norm2) / sqrt(m.inv);
    m.fw = tile_size(tw, m.nx);
    if (!m.fw)
        goto done;
    if (m.fw < 2)
        m.fw = 2;
    m.fh = tile_size(th, m.ny);
    if (!m.fh || (int64_t)m.fw * m.fh > INT_MAX / 16 || (size_t)m.fw * m.fh > SIZE_MAX / 128)
        goto done;
    m.bw = imin(m.nx, m.fw - tw + 1);
    m.bh = imin(m.ny, m.fh - th + 1);
    m.cols = (m.nx - 1) / m.bw + 1;
    m.tiles = m.cols * ((m.ny - 1) / m.bh + 1);
    ok = key ? dm_run(&m) : sm_run(&m);
done:
    free(s);
    free(t);
    return ok;
}
