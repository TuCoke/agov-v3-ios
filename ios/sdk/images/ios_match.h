#ifndef AUTOGO_IMAGE_MATCH_H
#define AUTOGO_IMAGE_MATCH_H
#include <stdint.h>
int ag_match_scores(const uint8_t *image, int w, int h, int stride, const uint8_t *templ, int tw, int th,
             int ts, int gray, int mask, float *scores);
#endif
