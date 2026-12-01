//go:build android && cgo

package imgui

/*
#cgo LDFLAGS: -ldl
#include <dlfcn.h>
#include <stdlib.h>
#include "widgets.h"
#define ENTRY(R,N,A) static R (*fn_##N) A;
ENTRY(int,init,(int,int))
ENTRY(void,close,(void))
ENTRY(void,start,(float))
ENTRY(void,finish,(void))
ENTRY(int,begin_v,(const char*,int*,int))
ENTRY(void,end,(void))
ENTRY(void,text,(const char*))
ENTRY(int,button_v,(const char*,float,float))
ENTRY(void,separator,(void))
ENTRY(void,same_line,(void))
ENTRY(void,next_size,(float,float))
ENTRY(int,check,(const char*,int*))
ENTRY(void,pointer,(float,float,int))
ENTRY(unsigned,texture,(const void*,int,int))
ENTRY(void,delete,(unsigned))
ENTRY(void,image,(unsigned,float,float))
ENTRY(int,pixels,(void*))
static void* lib;
static int open_renderer(int w,int h,const char* library) {
    if (!lib) {
        void* candidate=dlopen(library,RTLD_NOW|RTLD_LOCAL);
        if (!candidate) return 0;
        // All cimgui calls and the renderer must resolve to the same loaded ELF.
        extern void agov_window_font_scale(float);
        if (dlsym(candidate,"agov_window_font_scale") != (void*)agov_window_font_scale) {
            dlclose(candidate);
            return 0;
        }
#define LOAD(N) if (!(fn_##N=dlsym(candidate,"agov_ui_" #N))) { dlclose(candidate); return 0; }
        LOAD(init) LOAD(close) LOAD(start) LOAD(finish) LOAD(begin_v) LOAD(end)
        LOAD(text) LOAD(button_v) LOAD(separator) LOAD(same_line) LOAD(next_size) LOAD(check) LOAD(pointer) LOAD(texture) LOAD(delete) LOAD(image) LOAD(pixels)
        if (!agov_bind_widgets(candidate)) { dlclose(candidate); return 0; }
        lib=candidate;
    }
    return fn_init(w,h);
}
static void close_renderer(void){fn_close();}
static void start(float dt){fn_start(dt);}
static void finish(void){fn_finish();}
static int begin(const char* s,int* open,int flags){return fn_begin_v(s,open,flags);}
static void end(void){fn_end();}
static void text(const char* s){fn_text(s);}
static int button(const char* s,float w,float h){return fn_button_v(s,w,h);}
static void separator(void){fn_separator();}
static void same_line(void){fn_same_line();}
static void next_size(float w,float h){fn_next_size(w,h);}
static int check(const char* s,int* v){return fn_check(s,v);}
static void pointer(float x,float y,int down){fn_pointer(x,y,down);}
static unsigned texture(void* p,int w,int h){return fn_texture(p,w,h);}
static void delete_tex(unsigned id){fn_delete(id);}
static void image(unsigned id,float w,float h){fn_image(id,w,h);}
static int pixels(void* p){return fn_pixels(p);}
*/
