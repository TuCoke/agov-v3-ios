#ifndef AUTOGO_MEDIA_IOS_H
#define AUTOGO_MEDIA_IOS_H
// 返回值和 outError 均由调用方 free；成功时 outError 为 NULL。
char *BridgeMediaScanFile(const char *path, char **outError);
int BridgeMediaPlayMP3(const char *path, char **outError);
int BridgeMediaSendSMS(const char *number, const char *message, char **outError);
#endif
