//go:build ios && cgo

#import "runtime.h"
#import <ImageIO/ImageIO.h>
#import <mach/mach.h>
#import <TargetConditionals.h>
#include <pthread.h>
#include <stdatomic.h>
#include <time.h>
#include <notify.h>
#include <unistd.h>   // getuid/geteuid：截图失败时把运行身份带进错误信息

// 【IOSurface 在 iOS 上不是公开头文件】
//
// 真机编译实测：iPhoneOS SDK 里没有 <IOSurface/IOSurface.h>（它只在 macOS SDK 里，
// iOS 侧属于私有框架）。所以这里不 import 头文件，自己在本地声明类型与函数，
// 并且全部用 dlsym 解析，避免链接期依赖私有框架（AGSymbol 在 runtime_ios.m 里）。
//
// Resolve exported CFString constants rather than assuming their string values.
typedef struct __IOSurface *IOSurfaceRef;

typedef IOSurfaceRef (*AGIOSurfaceCreate)(CFDictionaryRef);
typedef int (*AGIOSurfaceLock)(IOSurfaceRef, uint32_t, uint32_t *);
typedef int (*AGIOSurfaceUnlock)(IOSurfaceRef, uint32_t, uint32_t *);
typedef size_t (*AGIOSurfaceGetBytesPerRow)(IOSurfaceRef);
typedef void *(*AGIOSurfaceGetBaseAddress)(IOSurfaceRef);

enum { AGIOSurfaceLockReadOnly = 1 };

static id AGSurfaceKey(const char *name) {
    CFStringRef *key=(CFStringRef *)AGSymbol(name);
    return key && *key ? (id)*key : nil;
}

typedef int (*RenderDisplay)(uint32_t, CFStringRef, IOSurfaceRef, uint32_t, uint32_t);
static BOOL AGRenderSucceeded(int result) {
    // This wrapper reports a boolean, not a kern_return_t. LCD success (1)
    // must not be replaced with an absent TVOut returning zero. Validate the
    // actual pixels separately in device acceptance, not just this return.
    return result!=0;
}
static pthread_mutex_t captureMutex = PTHREAD_MUTEX_INITIALIZER;
static IOSurfaceRef surface;
static size_t surfaceW, surfaceH;
static CGImageRef recentImage;
static int recentW,recentH,recentRotation;
static uint64_t recentAt,recentEpoch;
static _Atomic uint64_t captureEpoch=1,physicalCaptures,reusedCaptures;
extern void agovInvalidateFrameCache(int);
void AGInvalidateCaptureImage(void){atomic_fetch_add(&captureEpoch,1);}
void AGInvalidateAfterInput(void){AGInvalidateCaptureImage();agovInvalidateFrameCache(0);}
void AGMainCaptureStats(uint64_t *renders,uint64_t *hits){if(renders)*renders=atomic_load(&physicalCaptures);if(hits)*hits=atomic_load(&reusedCaptures);}
// Caller owns captureMutex. Keep immutable pixels, never the reusable surface.
static void rememberImage(CGImageRef image,int w,int h,int rotation,uint64_t epoch){
 if(recentImage)CGImageRelease(recentImage);
 recentImage=CGImageRetain(image);recentW=w;recentH=h;recentRotation=rotation;recentEpoch=epoch;
 recentAt=clock_gettime_nsec_np(CLOCK_UPTIME_RAW);atomic_fetch_add(&physicalCaptures,1);
}

// 只在第一次使用时解析一次；任一符号缺失就整体不可用，返回 NULL，不假装成功。
static AGIOSurfaceCreate surfaceCreate;
static AGIOSurfaceLock surfaceLock;
static AGIOSurfaceUnlock surfaceUnlock;
static AGIOSurfaceGetBytesPerRow surfaceBytesPerRow;
static AGIOSurfaceGetBaseAddress surfaceBaseAddress;

static int AGScreenSurfaceReady(void) {
    static int ready;
    static dispatch_once_t once;
    // 截图、视频与原始帧可以并发进入，符号表的初始化也必须串行发布。
    dispatch_once(&once, ^{
        surfaceCreate = (AGIOSurfaceCreate)AGSymbol("IOSurfaceCreate");
        surfaceLock = (AGIOSurfaceLock)AGSymbol("IOSurfaceLock");
        surfaceUnlock = (AGIOSurfaceUnlock)AGSymbol("IOSurfaceUnlock");
        surfaceBytesPerRow = (AGIOSurfaceGetBytesPerRow)AGSymbol("IOSurfaceGetBytesPerRow");
        surfaceBaseAddress = (AGIOSurfaceGetBaseAddress)AGSymbol("IOSurfaceGetBaseAddress");
        ready = (surfaceCreate && surfaceLock && surfaceUnlock && surfaceBytesPerRow && surfaceBaseAddress) ? 1 : 0;
        NSNotificationCenter *center=NSNotificationCenter.defaultCenter;
        for(NSString *name in @[UIApplicationWillResignActiveNotification,UIApplicationDidBecomeActiveNotification])
            [center addObserverForName:name object:nil queue:nil usingBlock:^(NSNotification *note){AGInvalidateCaptureImage();}];
        [center addObserverForName:UIApplicationDidReceiveMemoryWarningNotification object:nil queue:nil usingBlock:^(NSNotification *note){
            AGInvalidateCaptureImage();agovInvalidateFrameCache(-1);dispatch_async(dispatch_get_global_queue(QOS_CLASS_UTILITY,0),^{AGReleaseCaptureSurface();});
        }];
        static int screenToken;
        notify_register_dispatch("com.apple.springboard.hasBlankedScreen",&screenToken,dispatch_get_global_queue(QOS_CLASS_UTILITY,0),^(int token){AGInvalidateCaptureImage();});
    });
    return ready;
}

void AGReleaseCaptureSurface(void) {
    pthread_mutex_lock(&captureMutex);
    if (surface) { CFRelease(surface); surface = NULL; }
    surfaceW = surfaceH = 0;
    if(recentImage){CGImageRelease(recentImage);recentImage=NULL;}
    recentAt=0;AGInvalidateCaptureImage();
    pthread_mutex_unlock(&captureMutex);
}

CGImageRef AGCopyScreenImage(int width, int height, NSString **error) {
    RenderDisplay render = AGSymbol("CARenderServerRenderDisplay");
    if (!render) { *error = @"屏幕渲染接口不可用"; return NULL; }
    if (!AGSurfaceKey("kIOSurfaceWidth") || !AGSurfaceKey("kIOSurfaceHeight") || !AGSurfaceKey("kIOSurfaceBytesPerElement") || !AGSurfaceKey("kIOSurfaceBytesPerRow") || !AGSurfaceKey("kIOSurfaceAllocSize") || !AGSurfaceKey("kIOSurfacePixelFormat")) { *error = @"IOSurface 属性接口不可用"; return NULL; }
    if (!AGScreenSurfaceReady()) { *error = @"IOSurface 接口不可用"; return NULL; }
    if (width <= 0 || height <= 0 || width > 8192 || height > 8192 || (uint64_t)width * height * 4 > 64 * 1024 * 1024) { *error = @"原生屏幕尺寸无效或超过内存限制"; return NULL; }
    pthread_mutex_lock(&captureMutex);
    int rotation=AGScreenRotation();uint64_t epoch=atomic_load(&captureEpoch);
    CGImageRef image = NULL;
    @try {
        uint64_t now=clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
        if(recentImage && recentW==width && recentH==height && recentRotation==rotation && recentEpoch==epoch && now-recentAt<15000000){atomic_fetch_add(&reusedCaptures,1);return CGImageRetain(recentImage);}
        if (!surface || surfaceW != width || surfaceH != height) {
            if (surface) { CFRelease(surface); surface = NULL; }
            size_t stride = ((size_t)width * 4 + 63) & ~(size_t)63;
            NSDictionary *attributes = @{
                AGSurfaceKey("kIOSurfaceWidth"): @(width),
                AGSurfaceKey("kIOSurfaceHeight"): @(height),
                AGSurfaceKey("kIOSurfaceBytesPerElement"): @4,
                AGSurfaceKey("kIOSurfaceBytesPerRow"): @(stride),
                AGSurfaceKey("kIOSurfaceAllocSize"): @(stride * height),
                AGSurfaceKey("kIOSurfacePixelFormat"): @((uint32_t)0x42475241)
            };
            surface = surfaceCreate((CFDictionaryRef)attributes); surfaceW = width; surfaceH = height;
        }
        if (!surface) { *error = @"IOSurface 分配失败"; return NULL; }
        // 使用构建目标对应的返回约定，不能把模拟器的成功布尔值当成真机错误码。
        int status=render(0,CFSTR("LCD"),surface,0,0);
        if(!AGRenderSucceeded(status)){
            // 真机失败时把排查要用的信息一次带出来（不改判定语义）：
            //   ① 换成 TVOut 再试一次，排除"显示名选错"
            //   ② 报 uid/euid —— AutoGo 有 persona 99 + uid 0 的启动路径，我们跑在 501
            //   ③ 两个返回值都带上，便于和 native-diagnostics 的八组结果对照
            int alt = render(0, CFSTR("TVOut"), surface, 0, 0);
            if (AGRenderSucceeded(alt)) {
                status = alt;
            } else {
                uid_t uid = getuid(), euid = geteuid();
                *error = [NSString stringWithFormat:
                          @"屏幕渲染失败: LCD=%d, TVOut=%d（uid=%d euid=%d）",
                          status, alt, (int)uid, (int)euid];
                return NULL;
            }
        }
        typedef CGImageRef (*CreateSurfaceImage)(IOSurfaceRef);
        CreateSurfaceImage createImage=(CreateSurfaceImage)AGSymbol("UICreateCGImageFromIOSurface");
        if(createImage){
            CGImageRef source=createImage(surface);
            if(source){CGColorSpaceRef color=CGColorSpaceCreateDeviceRGB();CGContextRef copy=CGBitmapContextCreate(NULL,width,height,8,0,color,kCGImageAlphaPremultipliedFirst|kCGBitmapByteOrder32Little);CGColorSpaceRelease(color);
                if(copy){CGContextDrawImage(copy,CGRectMake(0,0,width,height),source);image=CGBitmapContextCreateImage(copy);CGContextRelease(copy);}CGImageRelease(source);
                if(image){rememberImage(image,width,height,rotation,epoch);return image;}
            }
        }
        if (surfaceLock(surface, AGIOSurfaceLockReadOnly, NULL) != 0) { *error = @"无法锁定截图缓冲区"; return NULL; }
        size_t stride = surfaceBytesPerRow(surface);
        void *base = surfaceBaseAddress(surface);
        if (!base || stride < (size_t)width*4 || stride > (64*1024*1024)/(size_t)height) { surfaceUnlock(surface, AGIOSurfaceLockReadOnly, NULL); *error = @"截图缓冲区地址或行长度无效"; return NULL; }
        // 复制后再解锁，图片不会引用下一帧会复用的 surface 内存。
        NSData *copy = [[NSData alloc] initWithBytes:base length:stride * height];
        surfaceUnlock(surface, AGIOSurfaceLockReadOnly, NULL);
        CGDataProviderRef provider = CGDataProviderCreateWithCFData((CFDataRef)copy);
        CGColorSpaceRef color = CGColorSpaceCreateDeviceRGB();
        image = CGImageCreate(width, height, 8, 32, stride, color, kCGImageAlphaNoneSkipFirst | kCGBitmapByteOrder32Little, provider, NULL, false, kCGRenderingIntentDefault);
        CGColorSpaceRelease(color); CGDataProviderRelease(provider); [copy release];
        if (!image) *error = @"无法创建截图图像";
        else rememberImage(image,width,height,rotation,epoch);
    } @finally { pthread_mutex_unlock(&captureMutex); }
    return image;
}

void AGDrawImage(CGContextRef context, CGImageRef image, int width, int height, int rotation) {
    CGContextSaveGState(context);
    // 以自然方向原始帧为基准，截图和视频共用相同的方向变换。
    switch (rotation) {
        case 1: CGContextTranslateCTM(context, width, 0); CGContextRotateCTM(context, M_PI_2); CGContextDrawImage(context, CGRectMake(0, 0, height, width), image); break;
        case 2: CGContextTranslateCTM(context, width, height); CGContextRotateCTM(context, M_PI); CGContextDrawImage(context, CGRectMake(0, 0, width, height), image); break;
        case 3: CGContextTranslateCTM(context, 0, height); CGContextRotateCTM(context, -M_PI_2); CGContextDrawImage(context, CGRectMake(0, 0, height, width), image); break;
        default: CGContextDrawImage(context, CGRectMake(0, 0, width, height), image);
    }
    CGContextRestoreGState(context);
}

ag_ios_result AGCapture(NSDictionary *args) {
    ag_ios_result display = AGDevice(@"device.display", @{});
    if (display.code) return display;
    NSDictionary *info = [NSJSONSerialization JSONObjectWithData:[NSData dataWithBytes:display.data length:display.length] options:0 error:NULL]; free(display.data);
    int nativeW = [info[@"width"] intValue], nativeH = [info[@"height"] intValue];
    int rotation = [args[@"autoRotation"] boolValue] ? [info[@"rotation"] intValue] : [args[@"rotation"] intValue], maximum = [args[@"maxSize"] intValue];
    AGInvalidateCaptureImage();
    NSString *error = nil; CGImageRef source = AGCopyScreenImage(nativeW, nativeH, &error);
    if (!source) return AGError(3, error);
    int w = rotation % 2 ? nativeH : nativeW, h = rotation % 2 ? nativeW : nativeH;
    if (maximum > 0 && MAX(w, h) > maximum) { double factor = (double)maximum / MAX(w, h); w = MAX(1, (int)(w * factor)); h = MAX(1, (int)(h * factor)); }
    CGColorSpaceRef color = CGColorSpaceCreateDeviceRGB();
    CGContextRef context = CGBitmapContextCreate(NULL, w, h, 8, 0, color, kCGImageAlphaPremultipliedFirst | kCGBitmapByteOrder32Little); CGColorSpaceRelease(color);
    if (!context) { CGImageRelease(source); return AGError(3, @"截图缩放缓冲区分配失败"); }
    AGDrawImage(context, source, w, h, rotation); CGImageRelease(source);
    CGImageRef image = CGBitmapContextCreateImage(context); CGContextRelease(context);
    if (!image) return AGError(3, @"截图转换失败");
    NSMutableData *encoded = [NSMutableData data]; BOOL jpeg = [args[@"jpeg"] boolValue];
    CGImageDestinationRef destination = CGImageDestinationCreateWithData((CFMutableDataRef)encoded, jpeg ? CFSTR("public.jpeg") : CFSTR("public.png"), 1, NULL);
    if (!destination) { CGImageRelease(image); return AGError(3, @"图片编码器不可用"); }
    NSDictionary *options = @{(id)kCGImageDestinationLossyCompressionQuality: args[@"quality"] ?: @0.85};
    CGImageDestinationAddImage(destination, image, (CFDictionaryRef)options);
    BOOL ok = CGImageDestinationFinalize(destination); CFRelease(destination); CGImageRelease(image);
    if (!ok) return AGError(3, @"图片编码失败");
    ag_ios_result result = AGData(encoded); result.width = w; result.height = h; return result;
}

#if TARGET_OS_SIMULATOR
// 内部 ABI 只在模拟器中核实过，不将诊断用的内部调用带到未核实的真机环境。
static NSDictionary *AGRenderFailureDetail(CFStringRef name,IOSurfaceRef candidate) {
    // 实测外层函数把内部非零结果统一转换成 1。以下 ABI 来自该外层实际调用点：
    // 原三个参数 + 五个寄存器参数 + 三个栈参数；额外参数均为零，不改变渲染路线。
    typedef uintptr_t (*RenderDetailed)(uint32_t,CFStringRef,IOSurfaceRef,uintptr_t,uintptr_t,uintptr_t,uintptr_t,uintptr_t,uintptr_t,uintptr_t,uint32_t);
    void *entry=AGSymbol("CARenderServerRenderDisplay_");Dl_info detailed={0},publicEntry={0};
    void *wrapper=AGSymbol("CARenderServerRenderDisplay");
    if(!wrapper || !dladdr(wrapper,&publicEntry))return @{@"available":@NO};
#if defined(__arm64__) && !__has_feature(ptrauth_calls)
    // 模拟器的内部函数有调试符号但没有导出。仅匹配外层实际 BL 目标及完整符号名，
    // 不使用固定地址、字节补丁或猜测的相邻函数；系统布局变化时直接报告不可用。
    if(!entry){
        uint32_t instructions[16]={0};vm_size_t count=0;
        if(vm_read_overwrite(mach_task_self(),(vm_address_t)wrapper,sizeof(instructions),(vm_address_t)instructions,&count)==KERN_SUCCESS){
            for(vm_size_t i=0;i<count/4;i++){
                uint32_t instruction=instructions[i];if(instruction==0xd65f03c0)break;
                if((instruction&0xfc000000)!=0x94000000)continue;
                int32_t immediate=(int32_t)(instruction<<6);
                uintptr_t target=(uintptr_t)wrapper+i*4+(int64_t)(immediate>>6)*4;Dl_info candidateInfo={0};
                if(dladdr((void *)target,&candidateInfo) && candidateInfo.dli_fbase==publicEntry.dli_fbase && candidateInfo.dli_sname && strcmp(candidateInfo.dli_sname,"CARenderServerRenderDisplay_")==0){entry=(void *)target;break;}
            }
        }
    }
#endif
    if(!entry || !dladdr(entry,&detailed) || detailed.dli_fbase!=publicEntry.dli_fbase)
        return @{@"available":@NO};
    uintptr_t raw=((RenderDetailed)entry)(0,name,candidate,0,0,0,0,0,0,0,0);
    NSMutableDictionary *report=[NSMutableDictionary dictionaryWithDictionary:@{@"available":@YES,@"rawHex":[NSString stringWithFormat:@"%llx",(unsigned long long)raw]}];
    // 尚不假定内部返回值的对象类型。只通过自己的 task 安全读取，能解码的 C 字符串才展示。
    if(raw>4096){
        char bytes[512]={0};vm_size_t count=0;
        if(vm_read_overwrite(mach_task_self(),(vm_address_t)raw,sizeof(bytes),(vm_address_t)bytes,&count)==KERN_SUCCESS){
            size_t length=strnlen(bytes,count);
            if(length>0 && length<count){NSString *message=[[[NSString alloc] initWithBytes:bytes length:length encoding:NSUTF8StringEncoding] autorelease];if(message.length)report[@"message"]=message;}
        }
    }
    return report;
}
#endif

// 仅供诊断：沿用样本的同一渲染接口，比较四项原始属性与现有显式行宽属性。
// 使用独立 surface，不替换生产采集资源，也不采用其他截图通道。
NSDictionary *AGCaptureProbe(NSArray *displayNames,int width,int height) {
    RenderDisplay render=AGSymbol("CARenderServerRenderDisplay");
    if(!render || !AGScreenSurfaceReady())return @{@"ok":@NO,@"error":@"截图符号不完整"};
    if(width<=0 || height<=0 || width>8192 || height>8192 || (uint64_t)width*height*4>64*1024*1024)return @{@"ok":@NO,@"error":@"屏幕尺寸无效"};
    NSMutableArray *attempts=[NSMutableArray array];
    for(NSString *name in displayNames){
      if(![name isKindOfClass:NSString.class] || !name.length)continue;
      for(int explicitStride=0;explicitStride<=1;explicitStride++){
        size_t stride=((size_t)width*4+63)&~(size_t)63;
        NSMutableDictionary *attrs=[NSMutableDictionary dictionaryWithDictionary:@{
            @"IOSurfaceWidth":@(width),@"IOSurfaceHeight":@(height),
            @"IOSurfaceBytesPerElement":@4,@"IOSurfacePixelFormat":@((uint32_t)0x42475241)}];
        if(explicitStride){attrs[@"IOSurfaceBytesPerRow"]=@(stride);attrs[@"IOSurfaceAllocSize"]=@(stride*height);}
        IOSurfaceRef candidate=surfaceCreate((CFDictionaryRef)attrs);
        NSMutableDictionary *item=[NSMutableDictionary dictionaryWithDictionary:@{@"display":name,@"attributes":attrs,@"mode":explicitStride ? @"explicit_stride" : @"sample_four_attributes"}];
        if(!candidate){item[@"ok"]=@NO;item[@"error"]=@"IOSurfaceCreate 失败";}
        else{
            int status=render(0,(CFStringRef)name,candidate,0,0);
            BOOL rendered=AGRenderSucceeded(status);
            item[@"renderStatus"]=@(status);item[@"ok"]=@(rendered);item[@"actualBytesPerRow"]=@(surfaceBytesPerRow(candidate));
            if(surfaceLock(candidate,AGIOSurfaceLockReadOnly,NULL)==0){
                const uint8_t *base=surfaceBaseAddress(candidate);size_t stride=surfaceBytesPerRow(candidate);
                uint64_t changed=0;uint8_t lo=255,hi=0;
                if(base && stride>=(size_t)width*4){
                    for(int y=0;y<height;y+=4)for(int x=0;x<width;x+=4){
                        const uint8_t *p=base+(size_t)y*stride+x*4;
                        if(p[0]||p[1]||p[2])changed++;
                        for(int c=0;c<3;c++){lo=MIN(lo,p[c]);hi=MAX(hi,p[c]);}
                    }
                }
                item[@"sampleNonzeroRGB"]=@(changed);item[@"sampleRGBRange"]=@(hi-lo);
                surfaceUnlock(candidate,AGIOSurfaceLockReadOnly,NULL);
            }
            item[@"surfaceTypeID"]=@(CFGetTypeID(candidate));
            CFTypeID (*expectedType)(void)=(CFTypeID(*)(void))AGSymbol("IOSurfaceGetTypeID");
            if(expectedType)item[@"expectedSurfaceTypeID"]=@(expectedType());
            // 记录分配后的真实属性，避免只凭传入字典判断缓冲区是否符合系统要求。
            for(NSString *property in @[@"IOSurfaceGetWidth",@"IOSurfaceGetHeight",@"IOSurfaceGetAllocSize"]){
                size_t (*getter)(IOSurfaceRef)=(size_t(*)(IOSurfaceRef))AGSymbol(property.UTF8String);
                if(getter)item[property]=@(getter(candidate));
            }
            uint32_t (*format)(IOSurfaceRef)=(uint32_t(*)(IOSurfaceRef))AGSymbol("IOSurfaceGetPixelFormat");
            if(format)item[@"actualPixelFormat"]=@(format(candidate));
#if TARGET_OS_SIMULATOR
            if(!rendered)item[@"internalDetail"]=AGRenderFailureDetail((CFStringRef)name,candidate);
#endif
            CFRelease(candidate);
        }
        [attempts addObject:item];
      }
    }
    return @{@"attempts":attempts,@"width":@(width),@"height":@(height),@"simulatorBooleanResult":@(TARGET_OS_SIMULATOR),@"note":@"返回约定依构建目标解释；渲染调用通过不等同于图像内容和业务结果已验证"};
}
