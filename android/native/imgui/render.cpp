#include <android/log.h>
#include <EGL/egl.h>
#include <android/native_window.h>
#include <GLES3/gl3.h>
#include <unistd.h>
#include <sys/syscall.h>
#include <unordered_set>
#include <vector>
#include <cstring>
#include <cstdint>
#include "imgui.h"
#include "imgui_impl_opengl3.h"

// Core assertions may also originate in the APK host before a Go script attaches.
using AssertHandler = void (*)(const char*, const char*, int);
static AssertHandler scriptAssert;
extern "C" void agov_set_imgui_assert_handler(AssertHandler handler) { scriptAssert = handler; }
extern "C" void agovImguiAssertHandler(const char* expression, const char* file, int line) {
    if (scriptAssert) scriptAssert(expression, file, line);
    else __android_log_assert(expression, "agov-imgui", "%s:%d: %s", file, line, expression);
}

static EGLDisplay display = EGL_NO_DISPLAY;
static EGLContext context = EGL_NO_CONTEXT;
static EGLSurface surface = EGL_NO_SURFACE;
static ImGuiContext* gui;
static std::unordered_set<GLuint> textures;
static int width, height;
static bool renderer, first, nextSize;
static bool windowSurface;
static std::vector<unsigned char> previousDraw, nextDraw;
static uint64_t frameVersion, textureRevision, previousTextureRevision;
static bool previousStable,frameChanged;

// Exact draw-data comparison avoids hash collisions. Unknown external textures
// and arbitrary callbacks always force drawing/readback, never a guessed cache hit.
static bool sameDraw(ImDrawData* data) {
    nextDraw.clear(); bool stable=true;
    auto append=[&](const void* bytes,size_t size){
        if(!stable || size>2*1024*1024-nextDraw.size()){stable=false;return;}
        auto p=static_cast<const unsigned char*>(bytes);if(size)nextDraw.insert(nextDraw.end(),p,p+size);
    };
    append(&data->DisplayPos,sizeof(data->DisplayPos));append(&data->DisplaySize,sizeof(data->DisplaySize));
    append(&data->FramebufferScale,sizeof(data->FramebufferScale));append(&data->CmdListsCount,sizeof(data->CmdListsCount));
    for(int i=0;i<data->CmdListsCount;i++) {
        auto list=data->CmdLists[i];
        append(&list->VtxBuffer.Size,sizeof(int));append(list->VtxBuffer.Data,list->VtxBuffer.Size*sizeof(ImDrawVert));
        append(&list->IdxBuffer.Size,sizeof(int));append(list->IdxBuffer.Data,list->IdxBuffer.Size*sizeof(ImDrawIdx));
        append(&list->CmdBuffer.Size,sizeof(int));
        for(const auto& cmd:list->CmdBuffer) {
            if(cmd.UserCallback)stable=false;
            ImTextureID id=cmd.GetTexID();bool known=id<=UINT32_MAX&&textures.count(static_cast<GLuint>(id))!=0;
            if(data->Textures)for(auto tex:*data->Textures)if(tex->GetTexID()==id)known=true;
            if(!known && cmd.ElemCount)stable=false;
            append(&id,sizeof(id));append(&cmd.ClipRect,sizeof(cmd.ClipRect));
            append(&cmd.ElemCount,sizeof(cmd.ElemCount));append(&cmd.VtxOffset,sizeof(cmd.VtxOffset));append(&cmd.IdxOffset,sizeof(cmd.IdxOffset));
        }
    }
    bool equal=stable && previousStable && frameVersion && previousTextureRevision==textureRevision && previousDraw==nextDraw;
    previousStable=stable;
    previousDraw.swap(nextDraw);previousTextureRevision=textureRevision;
    return equal;
}
static void shutdown() {
    if (gui) {
        for (GLuint tex : textures) glDeleteTextures(1, &tex);
        textures.clear();
        if (renderer) ImGui_ImplOpenGL3_Shutdown();
        ImGui::DestroyContext(gui);
        gui = nullptr;
        renderer = false;
    }
    if (display != EGL_NO_DISPLAY) {
        eglMakeCurrent(display, EGL_NO_SURFACE, EGL_NO_SURFACE, EGL_NO_CONTEXT);
        if (surface != EGL_NO_SURFACE) eglDestroySurface(display, surface);
        if (context != EGL_NO_CONTEXT) eglDestroyContext(display, context);
        eglTerminate(display);
    }
    display = EGL_NO_DISPLAY;
    surface = EGL_NO_SURFACE;
    context = EGL_NO_CONTEXT;
    windowSurface = false;
    previousDraw.clear();nextDraw.clear();frameVersion=0;textureRevision=0;previousTextureRevision=0;
    previousStable=false;frameChanged=false;
}

static int initRenderer(int w, int h, ANativeWindow* window) {
    display = eglGetDisplay(EGL_DEFAULT_DISPLAY);
    if (display == EGL_NO_DISPLAY || !eglInitialize(display,nullptr,nullptr)) { shutdown(); return 0; }
    const EGLint attrs[] = {EGL_SURFACE_TYPE,window ? EGL_WINDOW_BIT : EGL_PBUFFER_BIT,EGL_RENDERABLE_TYPE,0x40,
        EGL_RED_SIZE,8,EGL_GREEN_SIZE,8,EGL_BLUE_SIZE,8,EGL_ALPHA_SIZE,8,EGL_NONE};
    EGLConfig config;
    EGLint count = 0;
    if (!eglChooseConfig(display,attrs,&config,1,&count) || !count) { shutdown(); return 0; }
    const EGLint ctxAttrs[] = {EGL_CONTEXT_CLIENT_VERSION,3,EGL_NONE};
    const EGLint surfAttrs[] = {EGL_WIDTH,w,EGL_HEIGHT,h,EGL_NONE};
    context = eglCreateContext(display,config,EGL_NO_CONTEXT,ctxAttrs);
    surface = window ? eglCreateWindowSurface(display,config,window,nullptr)
                     : eglCreatePbufferSurface(display,config,surfAttrs);
    if (context == EGL_NO_CONTEXT || surface == EGL_NO_SURFACE ||
        !eglMakeCurrent(display,surface,surface,context)) { shutdown(); return 0; }
    gui = ImGui::CreateContext();
    ImGui::GetIO().IniFilename = nullptr;
    renderer = ImGui_ImplOpenGL3_Init("#version 300 es");
    if (!renderer) { shutdown(); return 0; }
    windowSurface = window != nullptr;
    width=w; height=h;
    first=true; nextSize=false;
    return 1;
}
extern "C" {
int agov_ui_init(int w,int h) {
    if (w <= 0 || h <= 0 || gui) return 0;
    return initRenderer(w,h,nullptr);
}
int agov_ui_init_window(ANativeWindow* window) {
    if (!window || gui) return 0;
    const int w = ANativeWindow_getWidth(window);
    const int h = ANativeWindow_getHeight(window);
    if (w <= 0 || h <= 0) return 0;
    return initRenderer(w,h,window);
}
int agov_ui_present_window() {
    if(!windowSurface)return 0;
    if(!frameChanged)return 1;
    if(eglSwapBuffers(display,surface)!=EGL_TRUE)return 0;
    frameChanged=false;return 1;
}
void agov_ui_close() { shutdown(); }
void agov_ui_start(float elapsed) {
    auto& io=ImGui::GetIO();
    io.DisplaySize=ImVec2(width,height);
    io.DeltaTime=elapsed;
    ImGui_ImplOpenGL3_NewFrame();
    ImGui::NewFrame();
    first=true; nextSize=false;
}
void agov_ui_finish() {
    frameChanged=false;
    ImGui::Render();
    auto data=ImGui::GetDrawData();
    if(data->Textures)for(auto texture:*data->Textures)if(texture->Status!=ImTextureStatus_OK){
        ++textureRevision;ImGui_ImplOpenGL3_UpdateTexture(texture);
    }
    if(sameDraw(data))return;
    glViewport(0,0,width,height);
    glClearColor(.08f,.09f,.11f,1.f);
    glClear(GL_COLOR_BUFFER_BIT);
    ImGui_ImplOpenGL3_RenderDrawData(ImGui::GetDrawData());
    ++frameVersion;
    frameChanged=true;
}
unsigned long long agov_ui_frame_version(){return frameVersion;}
int agov_ui_begin_v(const char* name, int* open, int flags) {
    if (first) {
        ImGui::SetNextWindowPos(ImVec2(12,12),ImGuiCond_FirstUseEver);
        if (!nextSize) ImGui::SetNextWindowSize(ImVec2(width-24,height-24),ImGuiCond_FirstUseEver);
        first=false;
    }
    nextSize=false;
    bool value=open && *open;
    const bool visible=ImGui::Begin(name,open ? &value : nullptr,flags);
    if (open) *open=value;
    return visible;
}
void agov_ui_end() { ImGui::End(); }
void agov_ui_text(const char* text) { ImGui::TextUnformatted(text); }
int agov_ui_button_v(const char* label,float w,float h) { return ImGui::Button(label,ImVec2(w,h)); }
void agov_ui_separator() { ImGui::Separator(); }
void agov_ui_same_line() { ImGui::SameLine(); }
void agov_ui_next_size(float w,float h) { ImGui::SetNextWindowSize(ImVec2(w,h)); nextSize=true; }
int agov_ui_check(const char* label,int* value) {
    bool checked=*value != 0;
    bool changed=ImGui::Checkbox(label,&checked);
    *value=checked;
    return changed;
}
void agov_ui_pointer(float x,float y,int down) {
    ImGui::GetIO().AddMousePosEvent(x,y);
    ImGui::GetIO().AddMouseButtonEvent(0,down != 0);
}
unsigned agov_ui_texture(const void* pixels,int w,int h) {
    if(!pixels||w<=0||h<=0)return 0;
    GLint maxSize;
    glGetIntegerv(GL_MAX_TEXTURE_SIZE,&maxSize);
    if (w > maxSize || h > maxSize) return 0;
    GLuint tex=0;
    glGenTextures(1,&tex);
    GLint oldTexture,oldAlignment,oldRowLength;
    glGetIntegerv(GL_TEXTURE_BINDING_2D,&oldTexture);glGetIntegerv(GL_UNPACK_ALIGNMENT,&oldAlignment);glGetIntegerv(GL_UNPACK_ROW_LENGTH,&oldRowLength);
    glBindTexture(GL_TEXTURE_2D,tex);glPixelStorei(GL_UNPACK_ALIGNMENT,1);glPixelStorei(GL_UNPACK_ROW_LENGTH,0);
    glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MIN_FILTER,GL_LINEAR);
    glTexParameteri(GL_TEXTURE_2D,GL_TEXTURE_MAG_FILTER,GL_LINEAR);
    glTexImage2D(GL_TEXTURE_2D,0,GL_RGBA,w,h,0,GL_RGBA,GL_UNSIGNED_BYTE,pixels);
    GLenum error=glGetError();glBindTexture(GL_TEXTURE_2D,oldTexture);glPixelStorei(GL_UNPACK_ALIGNMENT,oldAlignment);glPixelStorei(GL_UNPACK_ROW_LENGTH,oldRowLength);
    if (error!=GL_NO_ERROR) { glDeleteTextures(1,&tex); return 0; }
    textures.insert(tex);
    ++textureRevision;
    return tex;
}
void agov_ui_delete(unsigned id) { if (textures.erase(id)) {glDeleteTextures(1,&id);++textureRevision;} }
void agov_ui_image(unsigned id,float w,float h) {
    if (textures.count(id)) ImGui::Image(ImTextureRef(static_cast<ImTextureID>(id)),ImVec2(w,h));
}
int agov_ui_pixels(void* dest) {
    glReadPixels(0,0,width,height,GL_RGBA,GL_UNSIGNED_BYTE,dest);
    return glGetError()==GL_NO_ERROR;
}
}

#include "widgets.inc"

extern "C" void agov_window_font_scale(float scale) { ImGui::SetWindowFontScale(scale); }
