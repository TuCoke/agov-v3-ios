package bridge

/*
#include <jni.h>
int agov_capture(jint, jint, jint, jint, jint, jlong);
*/
import "C"
import (
	"context"
	"errors"
	"runtime/cgo"
	"unsafe"
)

type avcSession struct {
	ctx      context.Context
	onPacket func([]byte) error
	err      error // accessed by the synchronous encoder loop and its caller after JNI returns
}

// RunAVC streams codec output until the caller cancels ctx.
func RunAVC(ctx context.Context, id, width, height, bitrate, fps int, onPacket func([]byte) error) error {
	if ctx == nil || onPacket == nil {
		return errors.New("AVC capture requires a context and a packet callback")
	}
	if fps < 1 || fps > 120 || id < 0 || width <= 0 || height <= 0 || bitrate <= 0 || int(int32(id)) != id || int(int32(width)) != width || int(int32(height)) != height || int(int32(bitrate)) != bitrate {
		return errors.New("invalid AVC capture parameters")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	state := &avcSession{ctx: ctx, onPacket: onPacket}
	session := cgo.NewHandle(state)
	defer session.Delete()
	ok := C.agov_capture(C.jint(id), C.jint(width), C.jint(height), C.jint(bitrate), C.jint(fps), C.jlong(session))
	if state.err != nil {
		return state.err
	}
	if ok == 0 {
		return errors.New("Android AVC capture failed")
	}
	return ctx.Err()
}

//export Java_dev_agov_platform_capture_AvcCapture_active
func Java_dev_agov_platform_capture_AvcCapture_active(env *C.JNIEnv, class C.jclass, session C.jlong) C.jboolean {
	state := cgo.Handle(session).Value().(*avcSession)
	if state.err == nil && state.ctx.Err() == nil {
		return 1
	}
	return 0
}

//export agovDeliverAVCPacket
func agovDeliverAVCPacket(session C.jlong, address unsafe.Pointer, length C.jint) {
	state := cgo.Handle(session).Value().(*avcSession)
	if state.err == nil && state.ctx.Err() == nil {
		state.err = state.onPacket(C.GoBytes(address, length))
	}
}
