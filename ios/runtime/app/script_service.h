#import <Foundation/Foundation.h>

/// 启动代码推送服务：监听本机 TCP 端口，接收 PC 推送的 Go 源码并解释执行。
void AGScriptStartPushService(uint16_t port);
