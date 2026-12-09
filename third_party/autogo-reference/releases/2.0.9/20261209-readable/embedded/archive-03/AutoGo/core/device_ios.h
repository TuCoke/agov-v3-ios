#ifndef AUTOGO_DEVICE_IOS_H
#define AUTOGO_DEVICE_IOS_H
// 字符串由调用方 free；不可用时返回 NULL。
char *BridgeDeviceIMEI(void);
char *BridgeDeviceEthernetMAC(void);
int BridgeDeviceBrightnessMode(void);
int BridgeDeviceMusicVolume(void);
void BridgeDeviceSetMusicVolume(int percent);
char *BridgeDeviceNotificationsJSON(void);
#endif
