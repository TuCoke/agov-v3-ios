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
)

// RunAVC streams codec output until the caller cancels ctx.
func RunAVC(ctx context.Context, id, width, height, bitrate, fps int) error {
	if fps < 1 || fps > 120 || id < 0 || width <= 0 || height <= 0 || bitrate <= 0 || int(int32(id)) != id || int(int32(width)) != width || int(int32(height)) != height || int(int32(bitrate)) != bitrate {
		return errors.New("invalid AVC capture parameters")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	session := cgo.NewHandle(ctx)
	defer session.Delete()
	if C.agov_capture(C.jint(id), C.jint(width), C.jint(height), C.jint(bitrate), C.jint(fps), C.jlong(session)) == 0 {
		return errors.New("Android AVC capture failed")
	}
	return ctx.Err()
}

//export Java_dev_agov_platform_capture_AvcCapture_active
func Java_dev_agov_platform_capture_AvcCapture_active(env *C.JNIEnv, class C.jclass, session C.jlong) C.jboolean {
	if cgo.Handle(session).Value().(context.Context).Err() == nil {
		return 1
	}
	return 0
}
