// Included with T=float or double and distinct F() prefixes.
typedef struct {
    T re, im;
} Z;
typedef struct {
    int n, pow2, n5, n3;
    int *perm;
    Z *wave;
} F(Plan);
#include "match_butterflies.h"
static void F(drop)(F(Plan) * p) {
    free(p->perm);
    free(p->wave);
}
static int F(plan)(F(Plan) * p, int n) {
    int m = n, p2 = 1;
    p->n = n;
    while (!(m & 1)) {
        m /= 2;
        p2 *= 2;
    }
    p->pow2 = p2;
    while (m % 5 == 0) {
        m /= 5;
        p->n5++;
    }
    while (m % 3 == 0) {
        m /= 3;
        p->n3++;
    }
    if (m != 1)
        return 0;
    p->perm = malloc((size_t)n * sizeof(int));
    p->wave = calloc(n, sizeof(Z));
    if (!p->perm || !p->wave)
        return 0;
    for (int i = 0; i < n; i++) {
        int rem = i, scale = n, at = 0;
        for (int b = p2; b > 1; b >>= 1) {
            scale /= 2;
            at += scale * (rem & 1);
            rem >>= 1;
        }
        for (int k = 0; k < p->n5; k++) {
            scale /= 5;
            at += scale * (rem % 5);
            rem /= 5;
        }
        for (int k = 0; k < p->n3; k++) {
            scale /= 3;
            at += scale * (rem % 3);
            rem /= 3;
        }
        p->perm[i] = at;
    }
    p->wave[0] = (Z){1, 0};
    if (!(n & 1))
        p->wave[n / 2] = (Z){-1, 0};
    double phase = -6.28318530717958647692 / n, b = sin(phase),
           a = p2 == n ? cos(phase) : sqrt(1 - b * b);
    double re = a, im = b;
    for (int i = 1; i < (n + 1) / 2; i++) {
        p->wave[i] = (Z){(T)re, (T)im};
        p->wave[n - i] = (Z){(T)re, (T)-im};
        double r = re * a - im * b;
        im = re * b + im * a;
        re = r;
    }
    return 1;
}
static void F(complex)(const F(Plan) * p, const Z *src, Z *dst, int half, int inverse) {
    int step = half ? 2 : 1, n = p->n / step, p2 = p->pow2 / step, span = 1;
    for (int i = 0; i < n; i++) {
        Z z = src[p->perm[step * i]];
        dst[i] = (Z){z.re, inverse ? -z.im : z.im};
    }
    while (span * 4 <= p2) {
        span *= 4;
        F(rad4)(dst, n, span, p->n / span, p->wave);
    }
    if (span < p2) {
        span *= 2;
        F(rad2)(dst, n, span, p->n / span, p->wave);
    }
    for (int j = 0; j < p->n5; j++) {
        span *= 5;
        F(rad5)(dst, n, span, p->n / span, p->wave);
    }
    for (int j = 0; j < p->n3; j++) {
        span *= 3;
        F(rad3)(dst, n, span, p->n / span, p->wave);
    }
    if (inverse)
        for (int i = 0; i < n; i++)
            dst[i].im = -dst[i].im;
}
// A row is stored as an explicit complex half-spectrum. End columns are
// reconstructed from their positive vertical frequencies on inverse transform.
static void F(row_fwd)(const F(Plan) * p, const T *src, Z *out, Z *a, Z *b) {
    int n = p->n, h = n / 2;
    if (n == 1) {
        out[0] = (Z){src[0], 0};
        return;
    }
    if (n == 2) {
        out[0] = (Z){src[0] + src[1], 0};
        out[1] = (Z){src[0] - src[1], 0};
        return;
    }
    if (n & 1) {
        for (int i = 0; i < n; i++)
            a[i] = (Z){src[i], 0};
        F(complex)(p, a, b, 0, 0);
        memcpy(out, b, (h + 1) * sizeof(Z));
        return;
    }
    for (int i = 0; i < h; i++)
        a[i] = (Z){src[2 * i], src[2 * i + 1]};
    F(complex)(p, a, b, 1, 0);
    out[0] = (Z){b[0].re + b[0].im, 0};
    out[h] = (Z){b[0].re - b[0].im, 0};
    for (int k = 1; 2 * k < h; k++) {
        Z u = b[k], v = b[h - k], w = p->wave[k];
        T r2 = (T).5 * (u.im + v.im), i2 = (T).5 * (v.re - u.re);
        T r1 = (T).5 * (u.re + v.re), i1 = (T).5 * (u.im - v.im);
        T zr = r2 * w.re - i2 * w.im, zi = r2 * w.im + i2 * w.re;
        out[k] = (Z){r1 + zr, i1 + zi};
        out[h - k] = (Z){r1 - zr, zi - i1};
    }
    if (!(h & 1))
        out[h / 2] = (Z){b[h / 2].re, -b[h / 2].im};
}
static void F(row_inv)(const F(Plan) * p, const Z *src, T *out, Z *a, Z *b, T scale) {
    int n = p->n, h = n / 2;
    if (n == 1) {
        out[0] = src[0].re * scale;
        return;
    }
    if (n == 2) {
        out[0] = (src[0].re + src[1].re) * scale;
        out[1] = (src[0].re - src[1].re) * scale;
        return;
    }
    if (n & 1) {
        a[0] = (Z){src[0].re, 0};
        for (int i = 1; i <= h; i++) {
            a[i] = (Z){src[i].re, -src[i].im};
            a[n - i] = src[i];
        }
        F(complex)(p, a, b, 0, 0);
        for (int i = 0; i < n; i++)
            out[i] = b[i].re * scale;
        return;
    }
    a[0] = (Z){src[0].re + src[h].re, src[h].re - src[0].re};
    for (int k = 1; 2 * k < h; k++) {
        Z u = src[k], v = src[h - k], w = p->wave[k];
        T r1 = u.re + v.re, i1 = u.im - v.im, r2 = u.re - v.re, i2 = u.im + v.im;
        T zr = r2 * w.re + i2 * w.im, zi = i2 * w.re - r2 * w.im;
        a[k] = (Z){r1 - zi, -i1 - zr};
        a[h - k] = (Z){r1 + zi, i1 - zr};
    }
    if (!(h & 1))
        a[h / 2] = (Z){2 * src[h / 2].re, 2 * src[h / 2].im};
    F(complex)(p, a, b, 1, 0);
    for (int i = 0; i < h; i++) {
        out[2 * i] = b[i].re * scale;
        out[2 * i + 1] = b[i].im * (-scale);
    }
}
static void F(fft2)(const F(Plan) * px, const F(Plan) * py, T *real, Z *freq, Z *a, Z *b, int inv,
                    int nz) {
    int w = px->n, h = py->n, pitch = w / 2 + 1;
    if (!inv) {
        for (int j = 0; j < nz; j++)
            F(row_fwd)(px, real + (size_t)j * w, freq + (size_t)j * pitch, a, b);
        memset(freq + (size_t)nz * pitch, 0, (size_t)(h - nz) * pitch * sizeof(Z));
    }
    for (int x = 0; x < pitch; x++) {
        int special = x == 0 || (!(w & 1) && x == w / 2);
        for (int y = 0; y < h; y++) {
            if (inv && special && y > h / 2) {
                Z z = freq[(size_t)(h - y) * pitch + x];
                a[y] = (Z){z.re, -z.im};
            } else {
                a[y] = freq[(size_t)y * pitch + x];
                if (inv && special && (y == 0 || (!(h & 1) && y == h / 2)))
                    a[y].im = 0;
            }
        }
        F(complex)(py, a, b, 0, inv);
        for (int y = 0; y < h; y++)
            freq[(size_t)y * pitch + x] = b[y];
    }
    if (inv) {
        T scale = (T)(1. / ((double)w * h));
        for (int j = 0; j < nz; j++)
            F(row_inv)(px, freq + (size_t)j * pitch, real + (size_t)j * w, a, b, scale);
    }
}
static void F(product)(Z *out, const Z *a, const Z *b, size_t count) {
    for (size_t i = 0; i < count; i++) {
        double ar = a[i].re, ai = a[i].im, br = b[i].re, bi = -b[i].im;
        out[i] = (Z){(T)(ar * br - ai * bi), (T)(ar * bi + ai * br)};
    }
}
