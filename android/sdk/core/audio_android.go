package core

/*
#include <jni.h>

int agov_system_audio(jlong session);
static int audio_length(JNIEnv *env, jbyteArray array) { return (*env)->GetArrayLength(env, array); }
static void audio_copy(JNIEnv *env, jbyteArray array, int length, void *data) {
    (*env)->GetByteArrayRegion(env, array, 0, length, data);
}
*/
import "C"

import (
	"log"
	"unsafe"
)

// WriteAudioStream accepts borrowed native memory and delivers owned bytes.
func WriteAudioStream(data unsafe.Pointer, length int, pts int64, isConfig bool) {
	if data == nil || length <= 0 || length > 1<<30 {
		return
	}
	if fn := audioCallback(); fn != nil {
		fn(C.GoBytes(data, C.int(length)), pts, isConfig)
	}
}

// StartAudioEncoding blocks until stopped, replaced, or the platform encoder exits.
func StartAudioEncoding() {
	sessions.start(func(id uint64) {
		if C.agov_system_audio(C.jlong(id)) == 0 {
			log.Print("agov: system audio capture failed")
		}
	})
}

// StopAudioEncoding can be called from the packet callback.
func StopAudioEncoding() { sessions.stop() }

//export Java_com_autogov_utils_SystemAudio_active
func Java_com_autogov_utils_SystemAudio_active(env *C.JNIEnv, cls C.jclass, session C.jlong) C.jboolean {
	if sessions.active(uint64(session)) {
		return 1
	}
	return 0
}

//export Java_com_autogov_utils_SystemAudio_packet
func Java_com_autogov_utils_SystemAudio_packet(env *C.JNIEnv, cls C.jclass, session C.jlong, data C.jbyteArray, pts C.jlong, config C.jboolean) {
	if !sessions.active(uint64(session)) {
		return
	}
	fn := audioCallback()
	if fn == nil {
		return
	}
	n := int(C.audio_length(env, data))
	if n <= 0 {
		return
	}
	bytes := make([]byte, n)
	C.audio_copy(env, data, C.int(n), unsafe.Pointer(&bytes[0]))
	fn(bytes, int64(pts), config != 0)
}
