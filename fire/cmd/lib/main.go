//go:build android

// ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.

// The one file that knows both Go and Java: it becomes libiter.so, and does nothing but carry words between app.iter.tunnel.Core and
// the tablet's half in Go.
package main

/*
#cgo LDFLAGS: -llog
#include <jni.h>
#include <stdlib.h>
#include <android/log.h>

static jint size(JNIEnv *e, jbyteArray a) { return a ? (*e)->GetArrayLength(e, a) : 0; }
static void get(JNIEnv *e, jbyteArray a, void *to, jint n) { (*e)->GetByteArrayRegion(e, a, 0, n, to); }
static jbyteArray made(JNIEnv *e, const void *from, jint n) {
	jbyteArray a = (*e)->NewByteArray(e, n);
	if (a) (*e)->SetByteArrayRegion(e, a, 0, n, from);
	return a;
}
static void line(const char *s) { __android_log_write(ANDROID_LOG_INFO, "Iter", s); }
*/
import "C"

import (
	"sync"
	"unsafe"

	"iter/fire/internal/tablet"
)

var (
	once sync.Once
	one  *tablet.Tablet
)

func words(env *C.JNIEnv, a C.jbyteArray) []byte {
	n := C.size(env, a)
	if n <= 0 {
		return nil
	}
	b := make([]byte, int(n))
	C.get(env, a, unsafe.Pointer(&b[0]), n)
	return b
}

// logcat is where a trial copy writes what it does.
type logcat struct{}

func (logcat) Write(b []byte) (int, error) {
	s := C.CString(string(b))
	C.line(s)
	C.free(unsafe.Pointer(s))
	return len(b), nil
}

//export Java_app_iter_tunnel_Core_start
func Java_app_iter_tunnel_Core_start(env *C.JNIEnv, _ C.jclass, dir C.jbyteArray, loud C.jboolean) {
	at := string(words(env, dir))
	once.Do(func() {
		if loud != 0 {
			tablet.Loud(logcat{})
		}
		one = tablet.New(at)
	})
}

//export Java_app_iter_tunnel_Core_give
func Java_app_iter_tunnel_Core_give(env *C.JNIEnv, _ C.jclass, x C.jbyteArray) {
	one.Give(words(env, x))
}

//export Java_app_iter_tunnel_Core_take
func Java_app_iter_tunnel_Core_take(env *C.JNIEnv, _ C.jclass) C.jbyteArray {
	b := one.Take()
	return C.made(env, unsafe.Pointer(&b[0]), C.jint(len(b)))
}

func main() {}
