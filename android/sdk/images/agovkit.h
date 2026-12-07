/* SDK inline image algorithm declarations. Current color implementations are
 * compiled from this source tree and do not require libagovkit. */
#ifndef AGOVKIT_H
#define AGOVKIT_H

#ifdef __cplusplus
extern "C" {
#endif

/* 一个颜色候选:基色 rgb + 每通道偏色 dr/dg/db。 */
typedef struct { int r, g, b, dr, dg, db; } kit_spec;
int kit_scan_rgba(const unsigned char*,int,int,int,int,int,int,int,
 const kit_spec*,int,int,int,const int*,const int*,const int*,const int*,const kit_spec*,int,int*,int,int);

/* rgb 为紧凑 RGB(w*h*3,行主序,左上原点);base = round((1-sim)*255) 每通道附加容差。 */
int kit_cmp(const unsigned char* rgb, int w, int h, int x, int y, const kit_spec* specs, int n, int base);
int kit_find(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
             const kit_spec* specs, int n, int base, int dir, int* ox, int* oy);
int kit_count(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
              const kit_spec* specs, int n, int base);
/* 相对多点找色(扁平参数,避免 cgo 嵌套指针):
 * anchor[nAnchor] = 锚点候选色;rel 的第 r 个偏移点 = (relDx[r], relDy[r]),
 * 其候选色 = relSpecs[relOff[r] .. relOff[r]+relCnt[r]);nRel 个偏移点。
 * kit_find_multi 找首个命中锚点;kit_find_multi_all 填 outXY[2*i],返回命中数(≤maxOut)。 */
int kit_find_multi(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
                   const kit_spec* anchor, int nAnchor, int base, int dir,
                   const int* relDx, const int* relDy, const int* relOff, const int* relCnt,
                   const kit_spec* relSpecs, int nRel, int* ox, int* oy);
int kit_find_multi_all(const unsigned char* rgb, int w, int h, int x1, int y1, int x2, int y2,
                       const kit_spec* anchor, int nAnchor, int base, int dir,
                       const int* relDx, const int* relDy, const int* relOff, const int* relCnt,
                       const kit_spec* relSpecs, int nRel, int* outXY, int maxOut);

/* 模板找图(灰度缓冲;实现在 match.cpp)。返回 0 命中,-1 未达阈值。 */
int cv_match_pyramid(const unsigned char* img, int iw, int ih,
                     const unsigned char* tpl, int tw, int th,
                     int f, int* ox, int* oy, double* oscore);
int cv_match_scaled(const unsigned char* img, int iw, int ih,
                    const unsigned char* tpl, int tw, int th,
                    double smin, double smax, int steps, int f,
                    int* ox, int* oy, double* oscore);
int cv_match_multiscale(const unsigned char* img, int iw, int ih,
                        const unsigned char* tpl, int tw, int th,
                        double smin, double smax, int steps,
                        int* ox, int* oy, double* oscore);

/* /dev/input 注入(实现在 inject.c;归一化 0..1 坐标)。桥不可用时的兜底注入。 */
int  inj_open(const char* dev, int mx, int my);
int  inj_probe(void);
int  inj_down(double nx, double ny);
int  inj_move(double nx, double ny);
int  inj_up(void);
void inj_close(void);

#ifdef __cplusplus
}
#endif
#endif
