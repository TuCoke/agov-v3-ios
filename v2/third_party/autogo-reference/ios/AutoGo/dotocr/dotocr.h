#ifndef DOTOCR_H
#define DOTOCR_H

#ifdef __cplusplus
extern "C" {
#endif

void dotocr_setDict(const char* name, const char* dictStr);

char* dotocr_detect(const unsigned char* bitmapData,int width, int height,const char* threshold, float sim, int mode,const char* dictName,int startX, int startY);

void dotocr_findStr(const unsigned char* bitmapData, int width, int height,const char* threshold, float sim, const char* dictName,const char* targetStr, int startX, int startY,int* x, int* y);

#ifdef __cplusplus
}
#endif

#endif // DOTOCR_H
