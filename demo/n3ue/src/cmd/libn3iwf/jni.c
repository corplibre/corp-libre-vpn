//go:build android

#include <jni.h>
#include <stdlib.h>
#include "_cgo_export.h"

#define F(name) Java_info_rex_libre_vpn_n3iwf_N3iwf_##name

JNIEXPORT jstring JNICALL F(start)(JNIEnv *env, jclass c, jstring config, jstring dir, jstring name, jint attempt)
{
	const char *a = (*env)->GetStringUTFChars(env, config, 0);
	const char *b = (*env)->GetStringUTFChars(env, dir, 0);
	const char *d = (*env)->GetStringUTFChars(env, name, 0);
	char *result = n3Start((char *)a, (char *)b, (char *)d, attempt);
	(*env)->ReleaseStringUTFChars(env, config, a);
	(*env)->ReleaseStringUTFChars(env, dir, b);
	(*env)->ReleaseStringUTFChars(env, name, d);
	jstring s = (*env)->NewStringUTF(env, result);
	free(result);
	return s;
}

JNIEXPORT void JNICALL F(cancel)(JNIEnv *env, jclass c, jint attempt) { n3Cancel(attempt); }
JNIEXPORT jint JNICALL F(stage)(JNIEnv *env, jclass c) { return n3Stage(); }
JNIEXPORT jint JNICALL F(socket)(JNIEnv *env, jclass c, jint index) { return n3Socket(index); }
JNIEXPORT void JNICALL F(attach)(JNIEnv *env, jclass c, jint fd) { n3Attach(fd); }
JNIEXPORT void JNICALL F(stop)(JNIEnv *env, jclass c, jint session) { n3Stop(session); }
JNIEXPORT jint JNICALL F(await)(JNIEnv *env, jclass c, jint session) { return n3Wait(session); }
JNIEXPORT jlong JNICALL F(traffic)(JNIEnv *env, jclass c, jint sent) { return n3Traffic(sent); }
