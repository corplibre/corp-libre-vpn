//go:build ios

#include <syslog.h>
#include "log.h"
void logline(const char *s) { syslog(LOG_NOTICE, "LibreVpn/n3iwf %s", s); }
