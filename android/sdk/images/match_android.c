//go:build android

// 内联 C 模板找图（对标 AutoGo 2.x 的 images 包：匹配在包内 C 文件里完成，
// 不链接 OpenCV、不经过 libagovkit 与 dex 桥）。
//
// 算法：金字塔粗搜 → 自上而下逐级精修；支持多尺度与 alpha 遮罩。
// 打分用零均值归一化互相关（ZNCC，等价 OpenCV TM_CCOEFF_NORMED）。
#include "match.h"

#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
    const uint8_t *p;
    int w, h, s;
} Img;

typedef struct {
    double score;
    int x, y;
} Cand;

#define MAX_LEVEL 3
#define TOP_K 8

static int clampi(int v, int lo, int hi) { return v < lo ? lo : (v > hi ? hi : v); }

// 2x2 均值降采样
static void down2(const Img *src, uint8_t *dst, int ow, int oh) {
    for (int y = 0; y < oh; y++) {
        int y0 = clampi(2 * y, 0, src->h - 1);
        int y1 = clampi(2 * y + 1, 0, src->h - 1);
        const uint8_t *r0 = src->p + (size_t)y0 * src->s;
        const uint8_t *r1 = src->p + (size_t)y1 * src->s;
        uint8_t *o = dst + (size_t)y * ow;
        for (int x = 0; x < ow; x++) {
            int x0 = clampi(2 * x, 0, src->w - 1);
            int x1 = clampi(2 * x + 1, 0, src->w - 1);
            o[x] = (uint8_t)((r0[x0] + r0[x1] + r1[x0] + r1[x1] + 2) >> 2);
        }
    }
}

// 双线性缩放（多尺度模板；mask 同步缩放）
static uint8_t *resize_bilinear(const uint8_t *src, int sw, int sh, int nw, int nh) {
    uint8_t *dst = (uint8_t *)malloc((size_t)nw * (size_t)nh);
    if (!dst) return NULL;
    for (int y = 0; y < nh; y++) {
        double fy = ((double)y + 0.5) * sh / nh - 0.5;
        int y0 = (int)floor(fy);
        double wy = fy - y0;
        int y1 = clampi(y0 + 1, 0, sh - 1);
        y0 = clampi(y0, 0, sh - 1);
        for (int x = 0; x < nw; x++) {
            double fx = ((double)x + 0.5) * sw / nw - 0.5;
            int x0 = (int)floor(fx);
            double wx = fx - x0;
            int x1 = clampi(x0 + 1, 0, sw - 1);
            x0 = clampi(x0, 0, sw - 1);
            double v00 = src[(size_t)y0 * sw + x0], v01 = src[(size_t)y0 * sw + x1];
            double v10 = src[(size_t)y1 * sw + x0], v11 = src[(size_t)y1 * sw + x1];
            double v = (v00 * (1 - wx) + v01 * wx) * (1 - wy) + (v10 * (1 - wx) + v11 * wx) * wy;
            dst[(size_t)y * nw + x] = (uint8_t)clampi((int)(v + 0.5), 0, 255);
        }
    }
    return dst;
}

// 模板加权统计：总权重、均值、加权平方和
static void tpl_stats(const uint8_t *T, const uint8_t *M, int tw, int th,
                      double *wsum, double *mean, double *tss) {
    double sw = 0, st = 0, st2 = 0;
    int n = tw * th;
    for (int i = 0; i < n; i++) {
        double w = M ? (double)M[i] : 1.0;
        double v = (double)T[i];
        sw += w;
        st += w * v;
        st2 += w * v * v;
    }
    if (sw <= 0) {
        *wsum = 0;
        *mean = 0;
        *tss = 0;
        return;
    }
    *wsum = sw;
    *mean = st / sw;
    *tss = st2 - st * st / sw;
}

// 单点 ZNCC：窗口左上角 (x,y)
static double score_at(const Img *im, const uint8_t *T, const uint8_t *M, int tw, int th,
                       int x, int y, double tmean, double tss) {
    double sw = 0, si = 0, si2 = 0, sit = 0;
    for (int j = 0; j < th; j++) {
        const uint8_t *row = im->p + (size_t)(y + j) * im->s + x;
        const uint8_t *trow = T + (size_t)j * tw;
        const uint8_t *mrow = M ? (M + (size_t)j * tw) : NULL;
        if (mrow) {
            for (int i = 0; i < tw; i++) {
                double w = (double)mrow[i];
                double v = (double)row[i];
                sw += w;
                si += w * v;
                si2 += w * v * v;
                sit += w * v * (double)trow[i];
            }
        } else {
            for (int i = 0; i < tw; i++) {
                double v = (double)row[i];
                si += v;
                si2 += v * v;
                sit += v * (double)trow[i];
            }
            sw += tw;
        }
    }
    if (sw <= 0 || tss <= 1e-9) return -2;
    double var = si2 - si * si / sw;
    if (var <= 1e-9) return -2;
    double num = sit - si * tmean;
    double den = sqrt(var * tss);
    if (den <= 1e-12) return -2;
    double s = num / den;
    if (s > 1) s = 1;
    if (s < -1) s = -1;
    return s;
}

// 全图扫描一层，保留前 K 个候选（不做 NMS，由上层按分数挑选）
static void scan_level(const Img *im, const uint8_t *T, const uint8_t *M, int tw, int th,
                       double swsum, Cand *cands, int *ncand, int K, double tmean, double tss) {
    int spanx = im->w - tw;
    int spany = im->h - th;
    if (spanx < 0 || spany < 0) return;

    int useInteg = (M == NULL);
    double *S = NULL, *S2 = NULL;
    size_t W = 0;
    if (useInteg) {
        W = (size_t)im->w + 1;
        size_t H = (size_t)im->h + 1;
        S = (double *)calloc(W * H, sizeof(double));
        S2 = (double *)calloc(W * H, sizeof(double));
        if (!S || !S2) {
            free(S);
            free(S2);
            S = S2 = NULL;
            useInteg = 0;
        } else {
            for (int y = 0; y < im->h; y++) {
                double rs = 0, rs2 = 0;
                const uint8_t *row = im->p + (size_t)y * im->s;
                for (int x = 0; x < im->w; x++) {
                    double v = (double)row[x];
                    rs += v;
                    rs2 += v * v;
                    S[(size_t)(y + 1) * W + (x + 1)] = S[(size_t)y * W + (x + 1)] + rs;
                    S2[(size_t)(y + 1) * W + (x + 1)] = S2[(size_t)y * W + (x + 1)] + rs2;
                }
            }
        }
    }

    for (int y = 0; y <= spany; y++) {
        for (int x = 0; x <= spanx; x++) {
            double si = 0, si2 = 0, sit = 0;
            if (useInteg) {
                si = S[(size_t)(y + th) * W + (x + tw)] - S[(size_t)y * W + (x + tw)] -
                     S[(size_t)(y + th) * W + x] + S[(size_t)y * W + x];
                si2 = S2[(size_t)(y + th) * W + (x + tw)] - S2[(size_t)y * W + (x + tw)] -
                      S2[(size_t)(y + th) * W + x] + S2[(size_t)y * W + x];
                for (int j = 0; j < th; j++) {
                    const uint8_t *row = im->p + (size_t)(y + j) * im->s + x;
                    const uint8_t *trow = T + (size_t)j * tw;
                    double acc = 0;
                    for (int i = 0; i < tw; i++) acc += (double)row[i] * (double)trow[i];
                    sit += acc;
                }
            } else {
                for (int j = 0; j < th; j++) {
                    const uint8_t *row = im->p + (size_t)(y + j) * im->s + x;
                    const uint8_t *trow = T + (size_t)j * tw;
                    const uint8_t *mrow = M ? (M + (size_t)j * tw) : NULL;
                    if (mrow) {
                        for (int i = 0; i < tw; i++) {
                            double w = (double)mrow[i];
                            double v = (double)row[i];
                            si += w * v;
                            si2 += w * v * v;
                            sit += w * v * (double)trow[i];
                        }
                    } else {
                        for (int i = 0; i < tw; i++) {
                            double v = (double)row[i];
                            si += v;
                            si2 += v * v;
                            sit += v * (double)trow[i];
                        }
                    }
                }
            }
            double var = si2 - si * si / swsum;
            if (var <= 1e-9) continue;
            double num = sit - si * tmean;
            double den = sqrt(var * tss);
            if (den <= 1e-12) continue;
            double sc = num / den;
            if (sc > 1) sc = 1;
            if (sc < -1) sc = -1;

            if (*ncand < K) {
                cands[*ncand].score = sc;
                cands[*ncand].x = x;
                cands[*ncand].y = y;
                (*ncand)++;
            } else {
                int worst = 0;
                for (int i = 1; i < K; i++)
                    if (cands[i].score < cands[worst].score) worst = i;
                if (sc > cands[worst].score) {
                    cands[worst].score = sc;
                    cands[worst].x = x;
                    cands[worst].y = y;
                }
            }
        }
    }
    free(S);
    free(S2);
}

// 在 (cx,cy) 附近窗口精修
static double refine_level(const Img *im, const uint8_t *T, const uint8_t *M, int tw, int th,
                           int cx, int cy, int radius, double tmean, double tss, int *bx, int *by) {
    double best = -2;
    int x0 = clampi(cx - radius, 0, im->w - tw);
    int x1 = clampi(cx + radius, 0, im->w - tw);
    int y0 = clampi(cy - radius, 0, im->h - th);
    int y1 = clampi(cy + radius, 0, im->h - th);
    for (int y = y0; y <= y1; y++) {
        for (int x = x0; x <= x1; x++) {
            double s = score_at(im, T, M, tw, th, x, y, tmean, tss);
            if (s > best) {
                best = s;
                *bx = x;
                *by = y;
            }
        }
    }
    return best;
}

// 单尺度：金字塔粗搜 + 逐级精修
static double match_single(const uint8_t *img, int w, int h, int stride,
                           const uint8_t *tpl, int tw, int th, const uint8_t *mask,
                           int *ox, int *oy) {
    if (tw <= 2 || th <= 2 || tw > w || th > h) return -2;

    int L = 0;
    while (L < MAX_LEVEL && (tw >> (L + 1)) >= 12 && (th >> (L + 1)) >= 12) L++;

    uint8_t *imgBuf[MAX_LEVEL + 1] = {0};
    uint8_t *tplBuf[MAX_LEVEL + 1] = {0};
    uint8_t *mskBuf[MAX_LEVEL + 1] = {0};
    int iw[MAX_LEVEL + 1], ih[MAX_LEVEL + 1], twl[MAX_LEVEL + 1], thl[MAX_LEVEL + 1];
    double meanL[MAX_LEVEL + 1], tssL[MAX_LEVEL + 1], swL[MAX_LEVEL + 1];
    double result = -2;

    iw[0] = w;
    ih[0] = h;
    Img lvl0 = {img, w, h, stride};
    Img cur = lvl0;

    for (int l = 1; l <= L; l++) {
        int nw = (iw[l - 1] + 1) / 2, nh = (ih[l - 1] + 1) / 2;
        imgBuf[l] = (uint8_t *)malloc((size_t)nw * (size_t)nh);
        if (!imgBuf[l]) goto done;
        down2(&cur, imgBuf[l], nw, nh);
        iw[l] = nw;
        ih[l] = nh;
        Img next = {imgBuf[l], nw, nh, nw};
        cur = next;
    }

    // 模板金字塔
    twl[0] = tw;
    thl[0] = th;
    Img tcur = {tpl, tw, th, tw};
    for (int l = 1; l <= L; l++) {
        int nw = (twl[l - 1] + 1) / 2, nh = (thl[l - 1] + 1) / 2;
        if (nw < 4 || nh < 4) {
            L = l - 1;
            break;
        }
        tplBuf[l] = (uint8_t *)malloc((size_t)nw * (size_t)nh);
        if (!tplBuf[l]) goto done;
        down2(&tcur, tplBuf[l], nw, nh);
        twl[l] = nw;
        thl[l] = nh;
        if (mask) {
            mskBuf[l] = (uint8_t *)malloc((size_t)nw * (size_t)nh);
            if (!mskBuf[l]) goto done;
            Img mcur = {mask, twl[l - 1], thl[l - 1], twl[l - 1]};
            down2(&mcur, mskBuf[l], nw, nh);
        }
        Img next = {tplBuf[l], nw, nh, nw};
        tcur = next;
    }

    for (int l = 0; l <= L; l++) {
        const uint8_t *T = (l == 0) ? tpl : tplBuf[l];
        const uint8_t *M = (l == 0) ? mask : mskBuf[l];
        tpl_stats(T, M, twl[l], thl[l], &swL[l], &meanL[l], &tssL[l]);
    }

    // 粗搜
    Cand cands[TOP_K];
    int ncand = 0;
    Img coarse = {imgBuf[L] ? imgBuf[L] : img, iw[L], ih[L], iw[L]};
    if (L == 0) coarse = lvl0;
    const uint8_t *Tc = (L == 0) ? tpl : tplBuf[L];
    const uint8_t *Mc = (L == 0) ? mask : mskBuf[L];
    scan_level(&coarse, Tc, Mc, twl[L], thl[L], swL[L], cands, &ncand, TOP_K, meanL[L], tssL[L]);
    if (ncand == 0) goto done;

    // 逐级精修 + 汇总
    double best = -2;
    int bx = 0, by = 0;
    for (int i = 0; i < ncand; i++) {
        int cx = cands[i].x, cy = cands[i].y;
        double sc = cands[i].score;
        for (int l = L - 1; l >= 0; l--) {
            int px = cx * 2, py = cy * 2;
            int tx = 0, ty = 0;
            Img plane = (l == 0) ? lvl0 : (Img){imgBuf[l], iw[l], ih[l], iw[l]};
            const uint8_t *T = (l == 0) ? tpl : tplBuf[l];
            const uint8_t *M = (l == 0) ? mask : mskBuf[l];
            double s = refine_level(&plane, T, M, twl[l], thl[l], px, py, 3,
                                    meanL[l], tssL[l], &tx, &ty);
            if (s > -2) {
                sc = s;
                cx = tx;
                cy = ty;
            }
        }
        if (sc > best) {
            best = sc;
            bx = cx;
            by = cy;
        }
    }

    *ox = bx + tw / 2;
    *oy = by + th / 2;
    result = best;

done:
    for (int l = 1; l <= L; l++) {
        free(imgBuf[l]);
        free(tplBuf[l]);
        free(mskBuf[l]);
    }
    return result;
}

int ag_match(const uint8_t *img, int w, int h, int stride,
             const uint8_t *tpl, int tw, int th, int tstride,
             const uint8_t *mask,
             int scaled, float smin, float smax, int steps,
             float out[3]) {
    if (!img || !tpl || !out || w <= 0 || h <= 0 || tw <= 0 || th <= 0) return 0;
    out[0] = -1;
    out[1] = -1;
    out[2] = -2;

    // 行跨度不是紧排时先拷成紧排
    uint8_t *tc = NULL;
    const uint8_t *T = tpl;
    if (tstride != tw) {
        tc = (uint8_t *)malloc((size_t)tw * (size_t)th);
        if (!tc) return 0;
        for (int j = 0; j < th; j++)
            memcpy(tc + (size_t)j * tw, tpl + (size_t)j * tstride, tw);
        T = tc;
    }

    double best = -2;
    int bx = 0, by = 0, bw = tw, bh = th;

    if (!scaled) {
        int ox, oy;
        double s = match_single(img, w, h, stride, T, tw, th, mask, &ox, &oy);
        if (s > -2) {
            best = s;
            bx = ox;
            by = oy;
        }
    } else {
        if (steps < 1) steps = 1;
        if (smin <= 0) smin = 0.5f;
        if (smax < smin) smax = smin;
        for (int i = 0; i < steps; i++) {
            double sc = (steps == 1) ? smin : (double)smin + (double)(smax - smin) * i / (steps - 1);
            int nw = (int)lround(tw * sc), nh = (int)lround(th * sc);
            if (nw < 4 || nh < 4 || nw > w || nh > h) continue;
            uint8_t *rt = resize_bilinear(T, tw, th, nw, nh);
            if (!rt) continue;
            uint8_t *rm = NULL;
            if (mask) rm = resize_bilinear(mask, tw, th, nw, nh);
            int ox, oy;
            double s = match_single(img, w, h, stride, rt, nw, nh, rm, &ox, &oy);
            free(rt);
            free(rm);
            if (s > best) {
                best = s;
                bx = ox;
                by = oy;
                bw = nw;
                bh = nh;
            }
        }
    }

    free(tc);
    if (best <= -2) return 0;
    (void)bw;
    (void)bh;
    out[0] = (float)bx;
    out[1] = (float)by;
    out[2] = (float)best;
    return 1;
}
