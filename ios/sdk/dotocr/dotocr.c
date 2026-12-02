//go:build ios || android

#include "dotocr.h"
#include <float.h>
#include <limits.h>
#include <math.h>
#include <stdlib.h>

/* The integer coefficients and strict > comparison match the legacy gray/Otsu path. */
static inline uint8_t gray(const uint8_t *p) {
    return (uint8_t)((9798 * p[0] + 19235 * p[1] + 3735 * p[2] + 16384) >> 15);
}

static int otsu(const uint8_t *p, int w, int h, size_t stride) {
    int hist[256] = {0}, split = 0;
    for (int y = 0; y < h; y++)
        for (int x = 0; x < w; x++)
            hist[gray(p + y * stride + 4 * (size_t)x)]++;
    double scale = 1.0 / ((double)w * h), mean = 0, mu = 0, q = 0, best = 0;
    for (int i = 0; i < 256; i++)
        mean += (double)i * hist[i];
    mean *= scale;
    for (int i = 0; i < 256; i++) {
        double pr = hist[i] * scale;
        mu *= q;
        q += pr;
        double q2 = 1 - q;
        if (q < FLT_EPSILON || q2 < FLT_EPSILON || q > 1 - FLT_EPSILON || q2 > 1 - FLT_EPSILON)
            continue;
        mu = (mu + i * pr) / q;
        double d = mu - (mean - q * mu) / q2;
        double variance = q * q2 * d * d;
        if (variance > best) {
            best = variance;
            split = i;
        }
    }
    return split;
}

static inline int included(const uint8_t *p, const DotColor *c) {
    return p[0] >= c->lr && p[0] <= c->hr && p[1] >= c->lg && p[1] <= c->hg && p[2] >= c->lb &&
           p[2] <= c->hb;
}

/* A zero sentinel word after each row makes unaligned 64-bit windows safe, including at the right
 * edge. */
static inline int mismatch(const uint64_t *img, size_t pitch, const uint64_t *tpl, int x, int w,
                           int h, int maxerr, int maxmiss) {
    int shift = x & 63, words = (w + 63) / 64, err = 0, miss = 0;
    uint64_t tail = (w & 63) ? (UINT64_C(1) << (w & 63)) - 1 : UINT64_MAX;
    img += x / 64;
    for (int y = 0; y < h; y++, img += pitch) {
        for (int i = 0; i < words; i++) {
            uint64_t a = img[i] >> shift;
            if (shift)
                a |= img[i + 1] << (64 - shift);
            uint64_t b = *tpl++, diff = (a ^ b) & (i == words - 1 ? tail : UINT64_MAX);
            if (!diff)
                continue;
            if (!maxerr)
                return -1;
            err += __builtin_popcountll(diff);
            miss += __builtin_popcountll(diff & b);
            if (err > maxerr || miss > maxmiss)
                return -1;
        }
    }
    return err;
}

typedef struct {
    int total, missed;
} Limits;

DotHit *dot_scan(const uint8_t *p, int w, int h, size_t stride, const DotColor *cs, int nc,
                 int automatic, float sim, const DotGlyph *gs, int ng, const uint64_t *bits,
                 size_t *count) {
    *count = 0;
    if (!p || !gs || !bits || ng < 1 || w <= 0 || h <= 0 || w > INT_MAX - 64 || h == INT_MAX ||
        (int64_t)w * h > INT_MAX || (uint64_t)(w + 1) * (h + 1) > SIZE_MAX / sizeof(int))
        return NULL;
    if (!(sim > 0 && sim <= 1))
        sim = 1;
    int exact = sim > 0.95f, cut = automatic ? otsu(p, w, h, stride) : 0;
    size_t pitch = (w + 63) / 64 + 1, iw = (size_t)w + 1, n = 0, cap = 0;
    int *integral = calloc(iw * (h + 1), sizeof(*integral));
    uint64_t *rows = calloc(pitch * h, sizeof(*rows));
    Limits *limits = calloc((size_t)ng, sizeof(*limits));
    DotHit *hits = NULL;
    if (!integral || !rows || !limits)
        goto fail;
    for (int y = 0; y < h; y++) {
        int sum = 0, *ii = integral + (y + 1) * iw;
        const int *above = ii - iw;
        const uint8_t *px = p + y * stride;
        uint64_t *row = rows + y * pitch;
        for (int x = 0; x < w; x++, px += 4) {
            int on = 0;
            if (automatic)
                on = gray(px) > cut;
            else
                for (int k = 0; k < nc; k++)
                    if (included(px, cs + k)) {
                        on = 1;
                        break;
                    }
            sum += on;
            if (on)
                row[x >> 6] |= UINT64_C(1) << (x & 63);
            ii[x + 1] = above[x + 1] + sum;
        }
    }
    for (int i = 0; i < ng; i++)
        if (!exact) {
            limits[i].total = (int)ceilf((1.0f - sim) * gs[i].w * gs[i].h);
            limits[i].missed = (int)ceilf((1.0f - sim) * gs[i].area);
        }
    for (int i = 0, j; i < ng; i = j) {
        int tw = gs[i].w, th = gs[i].h;
        j = i + 1;
        while (j < ng && gs[j].w == tw && gs[j].h == th)
            j++;
        if (tw > w || th > h)
            continue;
        for (int y = 0; y <= h - th; y++) {
            const int *top = integral + y * iw, *bottom = top + th * iw;
            for (int x = 0; x <= w - tw; x++) {
                int pts = (bottom[x + tw] - top[x + tw]) - (bottom[x] - top[x]);
                if (!pts)
                    continue;
                int best = -1, errors = INT_MAX;
                float score = 0;
                for (int k = i; k < j; k++) {
                    const DotGlyph *g = gs + k;
                    if (abs(pts - g->area) > limits[k].missed)
                        continue;
                    int e = mismatch(rows + y * pitch, pitch, bits + g->offset, x, tw, th,
                                     limits[k].total, limits[k].missed);
                    if (e < 0)
                        continue;
                    float s = 1.0f - (float)e / (tw * th);
                    if (s + 0.000001f < sim)
                        continue;
                    if (best < 0 || s > score + 0.000001f ||
                        (fabsf(s - score) <= 0.000001f &&
                         (e < errors || (e == errors && g->area > gs[best].area)))) {
                        best = k;
                        errors = e;
                        score = s;
                    }
                }
                if (best < 0)
                    continue;
                if (n == cap) {
                    if (cap >= SIZE_MAX / 2 / sizeof(*hits))
                        goto fail;
                    size_t next = cap ? cap * 2 : 128;
                    DotHit *more = realloc(hits, next * sizeof(*more));
                    if (!more)
                        goto fail;
                    hits = more;
                    cap = next;
                }
                hits[n++] = (DotHit){x, y, gs[best].id, score};
            }
        }
    }
    *count = n;
    free(rows);
    free(integral);
    free(limits);
    return hits;
fail:
    free(rows);
    free(integral);
    free(limits);
    free(hits);
    return NULL;
}
