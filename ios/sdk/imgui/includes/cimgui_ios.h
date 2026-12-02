#ifndef CIMGUI_IOS_H
#define CIMGUI_IOS_H

#include <stdint.h>
#include <stdbool.h>

#ifdef __cplusplus
extern "C" {
#endif

int cimgui_ios_init(void);

void cimgui_ios_shutdown(void);



typedef enum {
    CIMGUI_IOS_TEXTURE_RGBA = 1,
} CImGuiIOSTextureFormat;

// Texture functions use uint64_t because ImTextureID = ImU64
// and Metal textures are identified by pointer values on ARM64
uint64_t cimgui_ios_create_texture(const void* pixels, int width, int height, int format);
void cimgui_ios_delete_texture(uint64_t texture_id);

#ifdef __cplusplus
}
#endif

#endif
