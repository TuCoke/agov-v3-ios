//go:build android && android && cgo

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
static unsigned long long (*fn_frame_version)(void);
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
        fn_frame_version=dlsym(candidate,"agov_ui_frame_version");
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
static unsigned long long frame_version(void){return fn_frame_version?fn_frame_version():0;}
*/
import "C"

import (
	"os"
	"syscall"
	"unsafe"
)

func label(s string, fn func(*C.char)) {
	p := C.CString(s)
	defer C.free(unsafe.Pointer(p))
	fn(p)
}
func flag(v bool) C.int {
	if v {
		return 1
	}
	return 0
}
func init() {
	backend = renderBackend{
		init: func(w, h int) bool {
			const name = "libagov_script_imgui.so"
			path := os.Getenv("AGOV_IMGUI_LIB")
			if path == "" {
				path = name
			}
			ok := false
			label(path, func(p *C.char) { ok = C.open_renderer(C.int(w), C.int(h), p) != 0 })
			return ok
		},
		close:  func() { C.close_renderer() },
		thread: func() int64 { return int64(syscall.Gettid()) },
		start:  func(t float32) { C.start(C.float(t)) },
		finish: func() { C.finish() },
		begin: func(s string, open *bool, flags WindowFlags) bool {
			var value C.int
			var ptr *C.int
			if open != nil {
				value = flag(*open)
				ptr = &value
			}
			var visible bool
			label(s, func(p *C.char) { visible = C.begin(p, ptr, C.int(flags)) != 0 })
			if open != nil {
				*open = value != 0
			}
			return visible
		},
		end:  func() { C.end() },
		text: func(s string) { label(s, func(p *C.char) { C.text(p) }) },
		button: func(s string, v Vec2) bool {
			var clicked bool
			label(s, func(p *C.char) { clicked = C.button(p, C.float(v.X), C.float(v.Y)) != 0 })
			return clicked
		},
		separator: func() { C.separator() },
		sameLine:  func() { C.same_line() },
		nextSize:  func(v Vec2) { C.next_size(C.float(v.X), C.float(v.Y)) },
		check: func(s string, v *bool) bool {
			n := flag(*v)
			var b bool
			label(s, func(p *C.char) { b = C.check(p, &n) != 0 })
			*v = n != 0
			return b
		},
		pointer: func(x, y float32, d bool) { C.pointer(C.float(x), C.float(y), flag(d)) },
		texture: func(p []byte, w, h int) TextureID {
			return TextureID(C.texture(unsafe.Pointer(&p[0]), C.int(w), C.int(h)))
		},
		delete:       func(id TextureID) { C.delete_tex(C.uint(id)) },
		image:        func(id TextureID, v Vec2) { C.image(C.uint(id), C.float(v.X), C.float(v.Y)) },
		pixels:       func(p []byte) bool { return C.pixels(unsafe.Pointer(&p[0])) != 0 },
		frameVersion: func() uint64 { return uint64(C.frame_version()) },
	}
}
