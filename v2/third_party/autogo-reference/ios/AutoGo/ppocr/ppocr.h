#ifndef PPOCR_H
#define PPOCR_H

#ifdef __cplusplus
extern "C" {
#endif

void* ppocr_new(int version);
int ppocr_load(void* handle, int use_fp16);
void ppocr_set_target_size(void* handle, int size);
void ppocr_set_threshold(void* handle, float boxScore, float binary);
char* ppocr_ocr(void* handle, const unsigned char* bitmapData, int width, int height, const char* color);
void ppocr_close(void* handle);

#ifdef __cplusplus
}
#endif

#endif // PPOCR_H
