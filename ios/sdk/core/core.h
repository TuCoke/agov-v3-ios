#ifndef CORE_H
#define CORE_H

#include <stdint.h>
#include <stddef.h>

void *BridgeScreenshotRaw(int *outWidth, int *outHeight, int *outBytesPerRow, int *outRotation);

void BridgeTouchDownFinger(double pixelX, double pixelY, int finger);
void BridgeTouchMoveFinger(double pixelX, double pixelY, int finger);
void BridgeTouchUpFinger(double pixelX, double pixelY, int finger);

void BridgePressHome(void);
void BridgePressKey(uint32_t page, uint32_t usage);

void BridgeNativeSize(double *outW, double *outH);
double BridgeScreenScale(void);
int BridgeScreenOrientation(void);

int  BridgeOpenApp(const char *bundleID);

void BridgeShowToast(const char *message, float x, float y,int durationMs);

void  BridgeSetClipboard(const char *text);
char *BridgeGetClipboard(void);
void  BridgeInputText(const char *text);

void BridgeConsoleCreate(int cid);
void BridgeConsoleDestroy(int cid);
void BridgeConsoleShow(int cid);
void BridgeConsoleHide(int cid);
int  BridgeConsoleIsVisible(int cid);
void BridgeConsoleLog(int cid, const char *text, float r, float g, float b);
void BridgeConsoleClear(int cid);
void BridgeConsoleSetPosition(int cid, float x, float y);
void BridgeConsoleSetSize(int cid, float width, float height);
void BridgeConsoleSetFontSize(int cid, float size);
void BridgeConsoleSetBgColor(int cid, float r, float g, float b, float a);

char *BridgeDeviceModel(void);
char *BridgeSystemVersion(void);
char *BridgeSerialNumber(void);
int   BridgeBatteryLevel(void);
int   BridgeBatteryState(void);
int   BridgeIsScreenOn(void);
int   BridgeIsScreenLocked(void);
float BridgeScreenBrightness(void);
uint64_t BridgeTotalMemory(void);
uint64_t BridgeAvailableMemory(void);
void  BridgeKeepScreenOn(void);
void  BridgeWakeUp(void);
void  BridgeReboot(void);
int   BridgeVpnStatus(void);
int   BridgeSetVPNEnabled(int enabled);
int   BridgeSetWiFiEnabled(int enabled);
int   BridgeAlert(const char *title, const char *message, const char *btn1, const char *btn2);
char *BridgeInputAlert(const char *title, const char *message, const char *placeholder, const char *defaultText, const char *btn1, const char *btn2);

int   BridgeGetPidByName(const char *name);
int   BridgeGetMemoryUsageKB(int pid);
double BridgeGetCpuUsage(int pid);

int   BridgeKillApp(const char *bundleID);
char *BridgeFrontmostApp(void);
int   BridgeOpenURL(const char *url);
char *BridgeGetAppList(int includeSystem);
char *BridgeGetAppName(const char *bundleID);
char *BridgeGetAppVersion(const char *bundleID);
char *BridgeGetAppBundlePath(const char *bundleID);
char *BridgeGetAppDataPath(const char *bundleID);
int   BridgeIsAppInstalled(const char *bundleID);
void *BridgeGetAppIcon(const char *bundleID, int *outLen);
char *BridgeSelfBundleID(void);
int   BridgeUninstallApp(const char *bundleID);
int   BridgeInstallApp(const char *ipaPath);
int   BridgeClearAppData(const char *bundleID);

void BridgeHudCreate(int hid);
void BridgeHudDestroy(int hid);
void BridgeHudShow(int hid);
void BridgeHudHide(int hid);
int  BridgeHudIsVisible(int hid);
void BridgeHudSetPosition(int hid, float x1, float y1, float x2, float y2);
void BridgeHudSetBgColor(int hid, float r, float g, float b, float a);
void BridgeHudSetFontSize(int hid, float size);
void BridgeHudSetText(int hid, const char *packed);

// H264 video streaming
void BridgeH264SetCallback(void);
void BridgeH264SetEncoderParams(int resolution, int bitrate, int fps);
void BridgeH264StartEncoding(void);
void BridgeH264StopEncoding(void);

// Raw frame capture (RGBA push)
void BridgeRawFrameSetCallback(void);
void BridgeRawFrameStart(void);
void BridgeRawFrameStop(void);

int BridgeSpawnRootBinary(const char *path, const char *argsJSON);

#endif
