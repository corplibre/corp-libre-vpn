//go:build android

#include <android/log.h>
#include "log.h"
void logline(const char *s) { __android_log_write(ANDROID_LOG_INFO, "LibreVpn/n3iwf", s); }
