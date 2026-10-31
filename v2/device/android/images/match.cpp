// OpenCV 模板匹配(C++,经 cgo extern "C" 调用)。输入灰度缓冲。
#include <opencv2/core.hpp>
#include <opencv2/imgproc.hpp>
#include <algorithm>

extern "C" {

// 金字塔:降采样(因子 f)粗搜 + 全分辨率小窗精修。裸用全分辨率在弱 CPU 上慢,
// 金字塔把耗时降到几十 ms。返回命中中心 *ox,*oy(原图像素)与置信 *oscore(-1..1)。
int cv_match_pyramid(
    const unsigned char* img, int iw, int ih,
    const unsigned char* tpl, int tw, int th,
    int f, int* ox, int* oy, double* oscore) {

    if (f < 1) f = 1;
    cv::Mat mImg(ih, iw, CV_8UC1, (void*)img);
    cv::Mat mTpl(th, tw, CV_8UC1, (void*)tpl);

    cv::Mat cImg, cTpl;
    cv::resize(mImg, cImg, cv::Size(iw / f, ih / f), 0, 0, cv::INTER_AREA);
    cv::resize(mTpl, cTpl, cv::Size(tw / f, th / f), 0, 0, cv::INTER_AREA);
    cv::Mat r1; cv::matchTemplate(cImg, cTpl, r1, cv::TM_CCOEFF_NORMED);
    double mn, mx; cv::Point mnl, mxl; cv::minMaxLoc(r1, &mn, &mx, &mnl, &mxl);

    int cx = mxl.x * f, cy = mxl.y * f, pad = f * 2;
    // 【必须保证精修窗口 >= 模板】粗搜点落在右/下边缘时，旧代码把 rw 夹成 iw-rx0，
    // 可能比模板还小，随后 matchTemplate(sub, tpl) 触发 OpenCV 断言 —— release 下就是
    // SIGSEGV，整个 agent 崩掉（实测：限定区域找图，跑到第 20 多轮必崩，rc=139）。
    // 正确做法：窗口不够就把起点往回挪，而不是把尺寸硬压小；实在放不下就整图匹配。
    int rx0 = cx - pad, ry0 = cy - pad;
    if (rx0 < 0) rx0 = 0;
    if (ry0 < 0) ry0 = 0;
    if (rx0 + tw > iw) rx0 = iw - tw;
    if (ry0 + th > ih) ry0 = ih - th;
    if (rx0 < 0) rx0 = 0;
    if (ry0 < 0) ry0 = 0;
    int rw = tw + 2 * pad, rh = th + 2 * pad;
    if (rx0 + rw > iw) rw = iw - rx0;
    if (ry0 + rh > ih) rh = ih - ry0;
    if (rw < tw || rh < th) { rx0 = 0; ry0 = 0; rw = iw; rh = ih; }
    if (rw < tw || rh < th) { *ox = 0; *oy = 0; *oscore = -1.0; return 0; }
    cv::Mat sub = mImg(cv::Rect(rx0, ry0, rw, rh));
    cv::Mat r2; cv::matchTemplate(sub, mTpl, r2, cv::TM_CCOEFF_NORMED);
    double mn2, mx2; cv::Point mnl2, mxl2; cv::minMaxLoc(r2, &mn2, &mx2, &mnl2, &mxl2);

    *ox = rx0 + mxl2.x + tw / 2;
    *oy = ry0 + mxl2.y + th / 2;
    *oscore = mx2;
    return 1;
}

// 多尺度(金字塔加速):先把整屏降采样 f 倍,在降采样图上按 steps 档模板尺度粗搜,
// 取最佳(尺度+位置),再回全分辨率、用最佳尺度模板在附近小窗精修。
// 跨分辨率/图标大小不一时用它——比纯多尺度全分辨率快得多。
int cv_match_scaled(
    const unsigned char* img, int iw, int ih,
    const unsigned char* tpl, int tw, int th,
    double smin, double smax, int steps, int f,
    int* ox, int* oy, double* oscore) {

    if (f < 1) f = 1;
    if (steps < 1) steps = 1;
    cv::Mat mImg(ih, iw, CV_8UC1, (void*)img);
    cv::Mat mTpl(th, tw, CV_8UC1, (void*)tpl);
    cv::Mat cImg;
    cv::resize(mImg, cImg, cv::Size(iw / f, ih / f), 0, 0, cv::INTER_AREA);

    double best = -2.0, bscale = 1.0;
    int bx = 0, by = 0;
    for (int i = 0; i < steps; i++) {
        double s = (steps == 1) ? 1.0 : (smin + (smax - smin) * (double)i / (double)(steps - 1));
        int rw = (int)(tw * s / f + 0.5), rh = (int)(th * s / f + 0.5);
        if (rw < 6 || rh < 6 || rw > cImg.cols || rh > cImg.rows) continue;
        cv::Mat ct; cv::resize(mTpl, ct, cv::Size(rw, rh), 0, 0, cv::INTER_AREA);
        cv::Mat r; cv::matchTemplate(cImg, ct, r, cv::TM_CCOEFF_NORMED);
        double mn, mx; cv::Point mnl, mxl; cv::minMaxLoc(r, &mn, &mx, &mnl, &mxl);
        if (mx > best) { best = mx; bx = mxl.x; by = mxl.y; bscale = s; }
    }
    // 精修:全分辨率、最佳尺度模板、粗搜点附近小窗
    int rtw = (int)(tw * bscale + 0.5), rth = (int)(th * bscale + 0.5);
    if (rtw < 8) rtw = 8; if (rth < 8) rth = 8;
    if (rtw > iw) rtw = iw; if (rth > ih) rth = ih;
    cv::Mat rt; cv::resize(mTpl, rt, cv::Size(rtw, rth), 0, 0, cv::INTER_AREA);
    int cx = bx * f, cy = by * f, pad = f * 3;
    int rx0 = std::max(0, cx - pad), ry0 = std::max(0, cy - pad);
    int rw2 = std::min(iw, cx + pad + rtw) - rx0;
    int rh2 = std::min(ih, cy + pad + rth) - ry0;
    if (rw2 >= rtw && rh2 >= rth && rx0 + rw2 <= iw && ry0 + rh2 <= ih) {
        cv::Mat sub = mImg(cv::Rect(rx0, ry0, rw2, rh2));
        cv::Mat r2; cv::matchTemplate(sub, rt, r2, cv::TM_CCOEFF_NORMED);
        double mn2, mx2; cv::Point mnl2, mxl2; cv::minMaxLoc(r2, &mn2, &mx2, &mnl2, &mxl2);
        *ox = rx0 + mxl2.x + rtw / 2; *oy = ry0 + mxl2.y + rth / 2; *oscore = mx2;
    } else {
        *ox = cx + rtw / 2; *oy = cy + rth / 2; *oscore = best;
    }
    return 1;
}

// 多尺度:模板在 [smin,smax] 缩放 steps 档全图匹配,取最佳。跨分辨率鲁棒但慢。
int cv_match_multiscale(
    const unsigned char* img, int iw, int ih,
    const unsigned char* tpl, int tw, int th,
    double smin, double smax, int steps,
    int* ox, int* oy, double* oscore) {

    if (steps < 1) steps = 1;
    cv::Mat mImg(ih, iw, CV_8UC1, (void*)img);
    cv::Mat mTpl(th, tw, CV_8UC1, (void*)tpl);
    double best = -2.0; int bx = 0, by = 0;
    for (int i = 0; i < steps; i++) {
        double s = (steps == 1) ? 1.0 : (smin + (smax - smin) * (double)i / (double)(steps - 1));
        int rw = (int)(tw * s + 0.5), rh = (int)(th * s + 0.5);
        if (rw < 8 || rh < 8 || rw > iw || rh > ih) continue;
        cv::Mat tr;
        if (s == 1.0) tr = mTpl; else cv::resize(mTpl, tr, cv::Size(rw, rh), 0, 0, cv::INTER_AREA);
        cv::Mat res; cv::matchTemplate(mImg, tr, res, cv::TM_CCOEFF_NORMED);
        double mn, mx; cv::Point mnl, mxl; cv::minMaxLoc(res, &mn, &mx, &mnl, &mxl);
        if (mx > best) { best = mx; bx = mxl.x + rw / 2; by = mxl.y + rh / 2; }
    }
    *ox = bx; *oy = by; *oscore = best;
    return best > -2.0 ? 1 : 0;
}

} // extern "C"
