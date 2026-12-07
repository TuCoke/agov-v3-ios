//go:build android

#include "_cgo_export.h"
static int query(int id, int *info, char *uid, int cap) { return goTouchDisplayQuery(id,info,uid,cap); }
static int bind_port(const char *port, const char *uid, int add) { return goTouchDisplayBind((char *)port,(char *)uid,add); }
static int device_display(const char *port) { return goTouchDeviceDisplay((char *)port); }
#define AUTOGO_TOUCH_DISPLAY_QUERY query
#define AUTOGO_TOUCH_DISPLAY_BIND bind_port
#define AUTOGO_TOUCH_DEVICE_DISPLAY device_display
#include "touch.h"
