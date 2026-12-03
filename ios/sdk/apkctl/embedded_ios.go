package apkctl

/*
#include <stdlib.h>
#include <dlfcn.h>
#include <stdint.h>
typedef void (*event_fn)(void *, size_t, void *, size_t);
extern void AGScriptGoEvent(void *,size_t,void *,size_t);
extern void AGScriptRequestedEvent(uint64_t,void *,size_t,void *,size_t);
typedef void (*request_event)(uint64_t,void *,size_t,void *,size_t);
static void registerEvents(void) {
    void (*install)(request_event) = dlsym(RTLD_MAIN_ONLY,"AGRegisterScriptEventsV2");
    if (install) install(AGScriptRequestedEvent);
}
static void acknowledge(uint64_t id,int status) {
    void (*ack)(uint64_t,int) = dlsym(RTLD_MAIN_ONLY,"AGScriptAcknowledgeEvent");
    if (ack) ack(id,status);
}
typedef int (*eval_fn)(const void *,size_t,const void *,size_t,void **,size_t *,event_fn);
static int embeddedEval(void *id,size_t n,void *src,size_t len,void **out,size_t *size) {
    eval_fn eval = (eval_fn)dlsym(RTLD_MAIN_ONLY,"AGScriptEval");
    if (!eval) return -1;
    return eval(id,n,src,len,out,size,AGScriptGoEvent);
}
*/
import "C"

import (
	"fmt"
	"os"
	"unsafe"
)

func embeddedEval(id, script string) (string, bool) {
	var result unsafe.Pointer
	var size C.size_t
	status := C.embeddedEval(unsafe.Pointer(unsafe.StringData(id)), C.size_t(len(id)),
		unsafe.Pointer(unsafe.StringData(script)), C.size_t(len(script)), &result, &size)
	if status < 0 {
		return "", false
	}
	defer C.free(result)
	var text string
	if size != 0 {
		text = string(unsafe.Slice((*byte)(result), int(size)))
	}
	if status != 0 {
		fmt.Fprintf(os.Stderr, "[appctl] Eval status %d: %s\n", status, text)
		return "", true
	}
	return text, true
}

//export AGScriptGoEvent
func AGScriptGoEvent(key unsafe.Pointer, n C.size_t, value unsafe.Pointer, length C.size_t) {
	AGScriptRequestedEvent(0, key, n, value, length)
}

func registerEmbeddedEvents() { C.registerEvents() }

//export AGScriptRequestedEvent
func AGScriptRequestedEvent(id C.uint64_t, key unsafe.Pointer, n C.size_t, value unsafe.Pointer, length C.size_t) {
	event := jsMessageEvent{
		ContextID: string(unsafe.Slice((*byte)(key), int(n))),
		Message:   string(unsafe.Slice((*byte)(value), int(length))),
	}
	go func() {
		var status C.int
		if err := runEventCallback(event); err != nil {
			status = statusInternalError
			fmt.Fprintln(os.Stderr, "[appctl]", err)
		}
		if id != 0 {
			C.acknowledge(id, status)
		}
	}()
}
