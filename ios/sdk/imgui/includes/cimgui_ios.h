#ifndef CIMGUI_IOS_H
#define CIMGUI_IOS_H

#include <stdint.h>
#include <stdbool.h>

#ifdef __cplusplus
extern "C" {
#endif

int cimgui_ios_init(void);

typedef void (*cimgui_ios_render_callback)(void* user_data);
void cimgui_ios_run_with_callback(cimgui_ios_render_callback callback, void* user_data);

void cimgui_ios_shutdown(void);

float cimgui_ios_get_screen_scale(void);

typedef enum {
    CIMGUI_IOS_TEXTURE_RGBA  = 1,
    CIMGUI_IOS_TEXTURE_RGB   = 2,
    CIMGUI_IOS_TEXTURE_ALPHA = 3,
} CImGuiIOSTextureFormat;

// Texture functions use uint64_t because ImTextureID = ImU64
// and Metal textures are identified by pointer values on ARM64
uint64_t cimgui_ios_create_texture(const void* pixels, int width, int height, int format);
bool cimgui_ios_update_texture(uint64_t texture_id, const void* pixels, int w, int h, int fmt);
void cimgui_ios_delete_texture(uint64_t texture_id);

const char* cimgui_ios_get_last_error(void);

// Keyboard: Go sets a callback for text input via system alert
// current_text: the existing text in the input field (UTF-8)
typedef const char* (*cimgui_ios_text_input_fn)(const char* current_text);
void cimgui_ios_set_text_input_callback(cimgui_ios_text_input_fn fn);

#ifdef __cplusplus
}
#endif

#endif
