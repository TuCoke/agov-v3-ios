#ifndef AUTOGO_DOTOCR_H
#define AUTOGO_DOTOCR_H
#include <stddef.h>
#include <stdint.h>

typedef struct {
    int w, h, area, offset, id;
} DotGlyph;
typedef struct {
    uint8_t lr, lg, lb, hr, hg, hb;
} DotColor;
typedef struct {
    int x, y, id;
    float sim;
} DotHit;

/* All input buffers are borrowed only for the duration of this call. The caller frees hits. */
DotHit *dot_scan(const uint8_t *rgba, int w, int h, size_t stride, const DotColor *colors,
                 int ncolors, int automatic, float sim, const DotGlyph *gs, int ng,
                 const uint64_t *bits, size_t *count);
#endif
