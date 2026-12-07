//go:build android

// 找色像素循环(C 实现;从原 color.go 的算法移植下沉,Go 侧只保留解析+抓帧的胶水)。
#include "agovkit.h"
#include <stdint.h>

static int iabs_(int v) { return v < 0 ? -v : v; }

// 像素 (索引 i) 是否命中任一候选色。
static int matchpx(const unsigned char* rgb, long i, const kit_spec* specs, int n, int base) {
    int R = rgb[i], G = rgb[i + 1], B = rgb[i + 2];
    for (int k = 0; k < n; k++) {
        const kit_spec* c = &specs[k];
        if (iabs_(R - c->r) <= c->dr + base &&
            iabs_(G - c->g) <= c->dg + base &&
            iabs_(B - c->b) <= c->db + base)
            return 1;
    }
    return 0;
}

static void clampr(int w, int h, int* x1, int* y1, int* x2, int* y2) {
    if (*x1 < 0) *x1 = 0;
    if (*y1 < 0) *y1 = 0;
    if (*x2 <= 0 || *x2 > w) *x2 = w;
    if (*y2 <= 0 || *y2 > h) *y2 = h;
}

int kit_cmp(const unsigned char* rgb, int w, int h, int x, int y, const kit_spec* specs, int n, int base) {
    if (x < 0 || y < 0 || x >= w || y >= h) return 0;
    return matchpx(rgb, (long)(y * w + x) * 3, specs, n, base);
}

// Read a leased NRGBA plane directly, retaining the old search order/tolerance.
int kit_scan_rgba(const unsigned char* rgba,int w,int h,int stride,int x1,int y1,int x2,int y2,
 const kit_spec* anchor,int nAnchor,int base,int dir,const int* dx,const int* dy,const int* off,const int* cnt,
 const kit_spec* rel,int nRel,int* out,int limit,int countOnly) {
 if(!rgba||w<=0||h<=0||stride<(int64_t)w*4||(!countOnly&&(!out||limit<=0)))return 0;
 clampr(w,h,&x1,&y1,&x2,&y2);int count=0;
 for(int row=0;row<y2-y1;row++){
  int y=(dir&2)?y2-1-row:y1+row;
  for(int col=0;col<x2-x1;col++){
   int x=(dir&1)?x2-1-col:x1+col;
   if(!matchpx(rgba,(long)y*stride+(long)x*4,anchor,nAnchor,base))continue;
   int matches=1;
   for(int r=0;r<nRel;r++){
    int64_t px=(int64_t)x+dx[r],py=(int64_t)y+dy[r];
    if(px<0||py<0||px>=w||py>=h||!matchpx(rgba,(long)py*stride+(long)px*4,rel+off[r],cnt[r],base)){matches=0;break;}
   }
   if(!matches)continue;
   if(!countOnly){out[count*2]=x;out[count*2+1]=y;}
   count++;if(!countOnly&&count==limit)return count;
  }
 }
 return count;
}

// 按 dir 遍历(0 左→右上→下 / 1 右→左上→下 / 2 左→右下→上 / 3 右→左下→上),命中即返回。
int kit_find(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
             const kit_spec* specs, int n, int base, int dir, int* ox, int* oy) {
    clampr(w, h, &x1, &y1, &x2, &y2);
    if(x1>=x2 || y1>=y2){*ox=-1;*oy=-1;return -1;}
    int ys = y1, ye = y2, ystep = 1, xs = x1, xe = x2, xstep = 1;
    if (dir == 2 || dir == 3) { ys = y2 - 1; ye = y1 - 1; ystep = -1; }
    if (dir == 1 || dir == 3) { xs = x2 - 1; xe = x1 - 1; xstep = -1; }
    for (int y = ys; y != ye; y += ystep) {
        long row = (long)y * w * 3;
        for (int x = xs; x != xe; x += xstep) {
            if (matchpx(rgb, row + (long)x * 3, specs, n, base)) { *ox = x; *oy = y; return 0; }
        }
    }
    *ox = -1; *oy = -1;
    return -1;
}

int kit_count(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
              const kit_spec* specs, int n, int base) {
    clampr(w, h, &x1, &y1, &x2, &y2);
    int cnt = 0;
    for (int y = y1; y < y2; y++) {
        long row = (long)y * w * 3;
        for (int x = x1; x < x2; x++)
            if (matchpx(rgb, row + (long)x * 3, specs, n, base)) cnt++;
    }
    return cnt;
}

// 一个锚点 (px,py) 是否满足所有相对偏移点命中(扁平参数)。
static int relok(const unsigned char* rgb, int w, int h, int px, int py, int base,
                 const int* relDx, const int* relDy, const int* relOff, const int* relCnt,
                 const kit_spec* relSpecs, int nRel) {
    for (int r = 0; r < nRel; r++) {
        int ax = px + relDx[r], ay = py + relDy[r];
        if (ax < 0 || ay < 0 || ax >= w || ay >= h ||
            !matchpx(rgb, (long)(ay * w + ax) * 3, relSpecs + relOff[r], relCnt[r], base))
            return 0;
    }
    return 1;
}

// 相对多点找色:找锚点色,且每个相对偏移点也命中各自颜色 → 返回首个锚点坐标。
int kit_find_multi(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
                   const kit_spec* anchor, int nAnchor, int base, int dir,
                   const int* relDx, const int* relDy, const int* relOff, const int* relCnt,
                   const kit_spec* relSpecs, int nRel, int* ox, int* oy) {
    clampr(w, h, &x1, &y1, &x2, &y2);
    if(x1>=x2 || y1>=y2){*ox=-1;*oy=-1;return -1;}
    int ys = y1, ye = y2, ystep = 1, xs = x1, xe = x2, xstep = 1;
    if (dir == 2 || dir == 3) { ys = y2 - 1; ye = y1 - 1; ystep = -1; }
    if (dir == 1 || dir == 3) { xs = x2 - 1; xe = x1 - 1; xstep = -1; }
    for (int py = ys; py != ye; py += ystep) {
        for (int px = xs; px != xe; px += xstep) {
            if (!matchpx(rgb, (long)(py * w + px) * 3, anchor, nAnchor, base)) continue;
            if (relok(rgb, w, h, px, py, base, relDx, relDy, relOff, relCnt, relSpecs, nRel)) {
                *ox = px; *oy = py; return 0;
            }
        }
    }
    *ox = -1; *oy = -1;
    return -1;
}

// 相对多点找色"找全部":光栅顺序填 outXY[2*i],返回命中数(不超过 maxOut)。
int kit_find_multi_all(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
                       const kit_spec* anchor, int nAnchor, int base, int dir,
                       const int* relDx, const int* relDy, const int* relOff, const int* relCnt,
                       const kit_spec* relSpecs, int nRel, int* outXY, int maxOut) {
    clampr(w, h, &x1, &y1, &x2, &y2);
    int cnt = 0;
    for (int row=0; row<y2-y1 && cnt<maxOut; row++) {
        int py=(dir & 2)? y2-1-row : y1+row;
        for (int col=0; col<x2-x1 && cnt<maxOut; col++) {
            int px=(dir & 1)? x2-1-col : x1+col;
            if (!matchpx(rgb, (long)(py * w + px) * 3, anchor, nAnchor, base)) continue;
            if (relok(rgb, w, h, px, py, base, relDx, relDy, relOff, relCnt, relSpecs, nRel)) {
                outXY[cnt * 2] = px; outXY[cnt * 2 + 1] = py; cnt++;
            }
        }
    }
    return cnt;
}
