#ifndef AGOV_IMAGE_MATCH_H
#define AGOV_IMAGE_MATCH_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

/*
 * ag_match —— 内联 C 版模板找图（对标 AutoGo 2.x 的 images 包做法：
 * 匹配在 images 包自带的 C 文件里完成，不链接 OpenCV、不经过 libagovkit）。

 * img     灰度图（w*h，行跨度 stride 字节）
 * tpl     灰度模板（tw*th，行跨度 tstride 字节）
 * mask    模板 alpha（tw*th，可为 NULL；NULL = 忽略透明通道，与旧实现一致）
 * scaled  0=单尺度（金字塔粗搜+精修） 1=多尺度（smin..smax 等比缩放）
 * out     [0]=命中中心 x, [1]=命中中心 y, [2]=置信(-1..1)
 *
 * 命中返回 1，未命中返回 0；out 在未命中时也写入最佳候选（score 可能低于阈值）。
 */
int ag_match(const uint8_t *img, int w, int h, int stride,
             const uint8_t *tpl, int tw, int th, int tstride,
             const uint8_t *mask,
             int scaled, float smin, float smax, int steps,
             float out[3]);

#ifdef __cplusplus
}
#endif

#endif
