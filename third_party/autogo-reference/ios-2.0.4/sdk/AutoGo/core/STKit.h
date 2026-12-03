/**
 * STKit - Screen & Touch Kit
 *
 * iOS 私有 API 封装：截屏 + 触摸模拟
 * 需要 TrollStore 安装并配置完整 entitlements
 *
 * 坐标系：屏幕渲染像素坐标（与截图一致；Plus 机型如 1242x2208）
 * 截屏：CARenderServerRenderDisplay
 * 触摸：IOHIDEvent 系统级注入
 */

#import <Foundation/Foundation.h>
#import <UIKit/UIKit.h>

@interface STKit : NSObject


#pragma mark - 截屏

/** 截取当前屏幕，返回 UIImage（全分辨率） */
+ (UIImage *)captureScreen;

/**
 * 零拷贝截屏 — 返回 BGRA 像素数据指针
 *
 * 返回值直接指向内部 IOSurface 缓冲区，无任何内存拷贝。
 * 调用方必须在下次调用前完成数据读取（下次调用会覆盖内容）。
 *
 * @param outWidth  输出：像素宽度
 * @param outHeight 输出：像素高度
 * @param outBytesPerRow 输出：每行字节数（可能 > width*4，含对齐填充）
 * @return BGRA 像素数据指针，失败返回 NULL
 */
+ (void *)captureScreenRaw:(int *)outWidth
                    height:(int *)outHeight
               bytesPerRow:(int *)outBytesPerRow;


#pragma mark - 触摸（坐标均为截图同源的渲染像素，如 1242x2688）

/** 手指按下（默认 finger 0） */
+ (void)touchDownAtX:(double)pixelX y:(double)pixelY;
/** 手指移动（默认 finger 0） */
+ (void)touchMoveToX:(double)pixelX y:(double)pixelY;
/** 手指弹起（默认 finger 0） */
+ (void)touchUpAtX:(double)pixelX y:(double)pixelY;

/** 多指触摸 — fingerIndex 范围 0~9 */
+ (void)touchDownAtX:(double)pixelX y:(double)pixelY finger:(int)fingerIndex;
+ (void)touchMoveToX:(double)pixelX y:(double)pixelY finger:(int)fingerIndex;
+ (void)touchUpAtX:(double)pixelX y:(double)pixelY finger:(int)fingerIndex;



#pragma mark - 按键（HID Consumer Page）

/** 按键常量 - Usage Page */
extern const uint32_t STKeyPageConsumer;    // 0x0C

/** 按键常量 - Usage */
extern const uint32_t STKeyHome;            // 0x40  Home/Menu
extern const uint32_t STKeyPower;           // 0x30  锁屏/电源
extern const uint32_t STKeyVolumeUp;        // 0xE9  音量+
extern const uint32_t STKeyVolumeDown;      // 0xEA  音量-
extern const uint32_t STKeyMute;            // 0xE2  静音开关
extern const uint32_t STKeyPlayPause;       // 0xCD  播放/暂停
extern const uint32_t STKeyPlay;            // 0xB0  播放
extern const uint32_t STKeyPause;           // 0xB1  暂停
extern const uint32_t STKeyNextTrack;       // 0xB5  下一曲
extern const uint32_t STKeyPrevTrack;       // 0xB6  上一曲

/** 按键按下 */
+ (void)keyDownWithPage:(uint32_t)page usage:(uint32_t)usage;

/** 按键弹起 */
+ (void)keyUpWithPage:(uint32_t)page usage:(uint32_t)usage;

#pragma mark - 文本输入

/**
 * 输入文本（需要目标应用的输入框已获得焦点）
 * 通过 IOHIDEventCreateUnicodeEvent 直接输入，支持中英文、emoji 与长文本
 */
+ (void)inputText:(NSString *)text;

#pragma mark - 应用管理

/** 通过 bundleID 打开应用，返回是否成功 */
+ (BOOL)openApp:(NSString *)bundleID;

/** 通过 bundleID 关闭应用，返回是否成功 */
+ (BOOL)killApp:(NSString *)bundleID;

/** 获取当前前台应用的 bundleID，失败返回 nil */
+ (NSString *)frontmostAppBundleID;

+ (NSString *)getAppListJSON:(BOOL)includeSystem;
+ (NSString *)getAppName:(NSString *)bundleID;
+ (NSString *)getAppVersion:(NSString *)bundleID;
+ (NSString *)getAppBundlePath:(NSString *)bundleID;
+ (NSString *)getAppDataPath:(NSString *)bundleID;
+ (BOOL)isAppInstalled:(NSString *)bundleID;
+ (NSData *)getAppIcon:(NSString *)bundleID;
+ (BOOL)uninstallApp:(NSString *)bundleID;
+ (BOOL)installApp:(NSString *)packagePath;

+ (BOOL)clearAppData:(NSString *)bundleID;

#pragma mark - Virtual displays

typedef void (^STVdisplayTouchBlock)(int displayId, int action, int x, int y);
typedef void (^STVdisplayFrameBlock)(const uint8_t *data, int width, int height, int stride,
                                   int displayId, uint64_t sequence, int kind);

/**
 * Sends an operation over an upgraded /tmp/autogo_overlay.sock ownership connection.
 * Supported operations: capabilities, create, list, launch, preview, destroy.
 * Parameters contain only operation fields; version and the positive request ID are assigned here.
 * Returns the response result object, or nil with a readable NSError on failure.
 * Calls are serialized and expire after 20 seconds, including queue time. Call off the main thread;
 * main-thread calls fail immediately. A failed in-flight operation is never retried automatically.
 * Closing or losing the connection causes the host to destroy all displays owned by this process.
 */
+ (NSDictionary *)vdisplayRequest:(NSString *)operation
                      parameters:(NSDictionary *)parameters
                           error:(NSError **)error;

/**
 * Registers an optional observer for host touch events (action: 0 down, 1 up, 2 move, 3 cancel).
 * Delivery is asynchronous and ordered, outside IPC locks. The callback may issue display requests.
 * Remote-hosted interaction may produce no observable events; registration does not enable injection.
 */
+ (void)vdisplaySetTouchCallback:(STVdisplayTouchBlock)callback;

/**
 * Registers an optional virtual-display lifecycle and requested-snapshot observer.
 * Subsequent requests opt in with frames:true; registration never enables automatic capture.
 * Pixel payloads are sent only for explicit capture-now requests (host fallback/reference).
 * kind 0 carries straight RGBA8 pixels, stride == width * 4. The borrowed buffer is valid only
 * during this callback; copy it before returning if it must be retained. Every received image
 * is delivered in FIFO order without coalescing or eviction while the connection remains live.
 * Sequence numbers are positive and increase per display/connection.
 * kind 1 invalidates a display; kind 2 clears it after capture failure. Both have NULL data and
 * zero dimensions/stride. Disconnect sends (NULL, 0, 0, 0, -1, connectionEpoch, 1).
 * Successful request results include _connectionEpoch; ignore resets from older epochs.
 * Delivery is ordered on a separate serial queue, outside IPC locks; callbacks may issue requests.
 * Disconnect discards pending images, allows an in-flight callback to finish, then delivers the
 * clear-all before any new connection's frames. Passing nil stops future callback selection.
 * The FIFO holds at most 8 events / 128 MiB of pixels, plus one executing callback. Before
 * reading the next pixel payload, the media reader waits for FIFO capacity; control replies and
 * touch events continue independently. A slow callback applies backpressure, never frame eviction.
 * Register before creating displays. Requests automatically obtain a single-use owner token and
 * attach a second AF_UNIX socket, validated by the host against the control peer's PID and UID.
 * The host must support unix-media/1; media failure closes ownership and triggers the same reset.
 * The existing 40-byte AGVF/1 header and callback ABI are unchanged.
 */
+ (void)vdisplaySetFrameCallback:(STVdisplayFrameBlock)callback;

#pragma mark - 屏幕锁定

/** 锁定屏幕 */
+ (void)lockScreen;

/** 解锁屏幕（设备无密码时有效） */
+ (void)unlockScreen;

/** 获取屏幕是否锁定 */
+ (BOOL)isScreenLocked;

/** 打开 URL（浏览器、App Store 等） */
+ (BOOL)openURL:(NSString *)urlString;

#pragma mark - 屏幕信息

/** 渲染像素尺寸（横竖屏感知），竖屏返回 {1242, 2688}，横屏返回 {2688, 1242} */
+ (CGSize)nativeSize;

/** 屏幕缩放比例，如 3.0 */
+ (CGFloat)screenScale;

/**
 * 当前屏幕方向
 * 0=竖屏(Portrait), 1=横屏左(LandscapeLeft), 2=倒竖屏, 3=横屏右(LandscapeRight)
 */
+ (int)screenOrientation;

#pragma mark - 设备信息

+ (NSString *)deviceModel;
+ (NSString *)systemVersion;
+ (NSString *)serialNumber;
+ (int)batteryLevel;
+ (int)batteryState;
+ (BOOL)isScreenOn;
+ (float)screenBrightness;
+ (uint64_t)totalMemory;
+ (uint64_t)availableMemory;
+ (void)keepScreenOn;
+ (void)rebootDevice;
+ (BOOL)vpnStatus;
+ (BOOL)setVPNEnabled:(BOOL)enabled;
+ (BOOL)setWiFiEnabled:(BOOL)enabled;
+ (int)showAlert:(NSString *)title message:(NSString *)message btn1:(NSString *)btn1 btn2:(NSString *)btn2;
+ (NSString *)showInputAlert:(NSString *)title message:(NSString *)message placeholder:(NSString *)placeholder defaultText:(NSString *)defaultText btn1:(NSString *)btn1 btn2:(NSString *)btn2;

#pragma mark - 剪贴板

/** 将文本写入系统剪贴板 */
+ (void)setClipboard:(NSString *)text;

/** 读取系统剪贴板文本内容，无内容返回 nil */
+ (NSString *)getClipboard;

#pragma mark - 系统级浮窗控制台 (桌面/其他 App 均可见)

+ (void)createConsole:(int)cid;
+ (void)destroyConsole:(int)cid;
+ (void)showConsole:(int)cid;
+ (void)hideConsole:(int)cid;
+ (BOOL)isConsoleVisible:(int)cid;
+ (void)consoleLog:(int)cid text:(NSString *)text color:(UIColor *)color;
+ (void)consoleClear:(int)cid;
/** x,y 为当前屏幕方向下的原生像素坐标；传负值保持默认自动位置 */
+ (void)setConsolePosition:(int)cid x:(CGFloat)x y:(CGFloat)y;
/** width,height 为原生像素尺寸；传非正值保持默认自动尺寸 */
+ (void)setConsoleSize:(int)cid width:(CGFloat)w height:(CGFloat)h;
+ (void)setConsoleFontSize:(int)cid size:(CGFloat)size;
+ (void)setConsoleBgColor:(int)cid color:(UIColor *)color;

#pragma mark - 系统级悬浮球

#pragma mark - 系统级 HUD

+ (void)createHud:(int)hid;
+ (void)destroyHud:(int)hid;
+ (void)showHud:(int)hid;
+ (void)hideHud:(int)hid;
+ (BOOL)isHudVisible:(int)hid;
/** x1,y1,x2,y2 为当前屏幕方向下的原生像素坐标 */
+ (void)setHudPosition:(int)hid x1:(CGFloat)x1 y1:(CGFloat)y1 x2:(CGFloat)x2 y2:(CGFloat)y2;
+ (void)setHudBgColor:(int)hid color:(UIColor *)color;
+ (void)setHudFontSize:(int)hid size:(CGFloat)size;
+ (void)setHudText:(int)hid packed:(NSString *)packed;

#pragma mark - 系统级 Toast (桌面/其他 App 均可见)

/**
 * 显示系统级 Toast（通过 CAContext + SBSAccessibilityWindowHostingController）
 * x,y 为当前屏幕方向下的原生像素坐标，表示 Toast 背景框左上角
 * x,y 传 -1 则自动居中/底部
 * durationMs 为显示时长，单位毫秒；传 -1 则使用默认 2000ms
 */
+ (void)showSystemToast:(NSString *)message x:(CGFloat)x y:(CGFloat)y durationMs:(NSInteger)durationMs;
+ (void)updateSystemToastText:(NSString *)message;
+ (void)dismissSystemToast;

#pragma mark - 后台保活

#pragma mark - Root 进程管理

/**
 * 以 root (uid=0) 身份启动可执行文件
 * 需要 entitlements: com.apple.private.persona-mgmt, persona.read, persona.write
 *
 * @param path 可执行文件的绝对路径
 * @param args 参数数组（不含 argv[0]），可为 nil
 * @return 成功返回子进程 PID，失败返回 -1
 */
+ (pid_t)spawnAsRoot:(NSString *)path;
+ (pid_t)spawnAsRoot:(NSString *)path arguments:(NSArray<NSString *> *)args;

/**
 * 以 root 身份启动并自动守护（死亡后重启）
 * 在后台线程每 interval 秒检查一次，进程死亡自动重启
 *
 * @param path 可执行文件路径
 * @param args 参数数组，可为 nil
 * @param interval 检查间隔（秒），建议 10~30
 * @return 首次启动的 PID，失败返回 -1
 */
+ (pid_t)spawnAsRootWithWatchdog:(NSString *)path
                       arguments:(NSArray<NSString *> *)args
                        interval:(NSTimeInterval)interval;

/** 终止由 spawnAsRoot 启动的守护进程 */
+ (void)killWatchdogForPath:(NSString *)path;

/** 获取当前进程的 uid */
+ (uid_t)currentUID;

/** 检查当前进程是否以 root 运行 */
+ (BOOL)isRunningAsRoot;

#pragma mark - H264 视频流

typedef void (^STH264DataBlock)(const uint8_t *data, int length);

/**
 * 注册 H264 编码数据回调
 * 每帧数据为 [BinaryTypeVideoStream:1][Annex B…]：首字节 0x00 与 Go/WebSocket 二进制协议一致，
 * 其后为 Annex B（0x00000001 start code，关键帧前含 SPS/PPS），与 Android 端对桌面暴露的格式一致
 */
+ (void)h264SetCallback:(STH264DataBlock)callback;

/**
 * 设置编码器参数（需在 startEncoding 之前调用）
 * @param resolution 最大分辨率（长边像素，如 720 表示 720p）
 * @param bitrate    码率（bps，如 6000000 表示 6Mbps）
 * @param fps        帧率（如 30）
 */
+ (void)h264SetEncoderParamsWithResolution:(int)resolution bitrate:(int)bitrate framerate:(int)fps;

/**
 * 启动 H264 编码（阻塞式，在当前线程循环运行直到 stopEncoding 被调用）
 * 内部使用 CARenderServerGetDirtyFrameCount 检测屏幕变化，未变化时不编码不发送
 */
+ (void)h264StartEncoding;

/**
 * 停止 H264 编码（线程安全，可从任意线程调用以打断 startEncoding 的阻塞）
 */
+ (void)h264StopEncoding;

#pragma mark - 同步按需截图服务

// Releases the demand surface and advances the cache invalidation epoch.
+ (void)rawFrameStop;

// Metadata only; no render or GPU readback. geometry[4]: width, height, stride, rotation.
// counters[7]: LCD dirty count, cleanup epoch, demand renders, background renders,
// background active, dirty-function available, virtual demand renders.
// LCD dirty count is not a scene token.
+ (BOOL)mainCaptureState:(int *)geometry counters:(uint64_t *)counters;

// Direct capture borrows the caller's byte buffer only until this method returns.
// Status: 0 success, -1 unavailable, -2 stale geometry, -3 insufficient capacity,
// -4 render/readback failure, -5 rotation changed during capture. No implicit retries.
+ (BOOL)mainCaptureGeometry:(int *)geometry;
+ (int)mainCaptureInto:(uint8_t *)destination
                         capacity:(size_t)capacity
                         expected:(const int *)expected
                         geometry:(int *)geometry
                         counters:(uint64_t *)counters
                     milliseconds:(double *)milliseconds;

// Source-context capture with a synchronously borrowed output buffer.
// The host supplies the original scene context. No host screenshot is requested here.
// counters[2]: render attempt sequence, IOSurface seed. milliseconds[7]: wait,
// prepare, render, readback lock, BGRA/straight-RGBA conversion, unlock, native total.
// Status: 0 success, -1 unavailable, -2 invalid geometry, -3 short buffer, -4 render/readback failure.
+ (int)virtualCaptureInto:(uint8_t *)destination capacity:(size_t)capacity
                           contextID:(uint32_t)contextID width:(int)width height:(int)height
                               scale:(double)scale counters:(uint64_t *)counters milliseconds:(double *)milliseconds;

@end
