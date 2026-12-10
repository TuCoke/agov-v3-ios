#import "display_host.h"
#import "frontboard_scene.h"
#import "virtual_digitizer.h"
#import "preview.h"
#import "frame_pipe.h"
#import "control_pipe.h"
#import "text_input.h"
#import "keyboard_panel.h"
extern int AXBootstrap(void) __attribute__((weak_import));
#import <QuartzCore/QuartzCore.h>
#import <objc/message.h>
#include <dlfcn.h>
#include <mach/mach.h>
#include <string.h>
#include <math.h>

// CALayer's CPU renderer omits remote CALayerHost content. Ask the compositor
// to render just this presentation layer, never the main display (which also
// contains the preview and would recursively capture itself).
// ABI and layer identity follow WebKit's QuartzCoreSPI.h / WKWebViewIOS.mm:
// CARenderServerRenderLayerWithTransform(port, contextId, layer address, ...).
static CFTypeRef AGCreatePresentationSurface(CGSize pixels) CF_RETURNS_RETAINED;
static CFTypeRef AGCreatePresentationSurface(CGSize pixels) {
    if(!isfinite(pixels.width)||!isfinite(pixels.height)||pixels.width<1||pixels.height<1||
       pixels.width>8192||pixels.height>8192||pixels.width*pixels.height>33554432)return NULL;
    typedef CFTypeRef (*CreateSurface)(CFDictionaryRef);
    CreateSurface create=(CreateSurface)dlsym(RTLD_DEFAULT,"IOSurfaceCreate");
    if(!create)return NULL;
    size_t width=pixels.width,height=pixels.height;
    return create((__bridge CFDictionaryRef)@{
        @"IOSurfaceWidth":@(width),@"IOSurfaceHeight":@(height),
        @"IOSurfaceBytesPerElement":@4,@"IOSurfaceBytesPerRow":@(width*4),
        @"IOSurfaceAllocSize":@(width*height*4),@"IOSurfacePixelFormat":@((uint32_t)0x42475241)});
}
// A process-wide retained-surface budget, distinct from queued and VT buffers.
static NSUInteger AGRetainedSurfaceBytes;
@interface AGCaptureSurface : NSObject
@property(nonatomic,strong) id surface;
@property(nonatomic) NSUInteger bytes;
+ (instancetype)forPixels:(CGSize)pixels;
@end
@implementation AGCaptureSurface
+ (instancetype)forPixels:(CGSize)pixels {
    NSUInteger minimum=(NSUInteger)pixels.width*(NSUInteger)pixels.height*4;
    if(minimum>16u*1024*1024)return nil;
    @synchronized(self) {
        if(AGRetainedSurfaceBytes+minimum>64u*1024*1024)return nil;
        CFTypeRef raw=AGCreatePresentationSurface(pixels);if(!raw)return nil;
        size_t (*allocated)(CFTypeRef)=dlsym(RTLD_DEFAULT,"IOSurfaceGetAllocSize");
        NSUInteger bytes=allocated ? allocated(raw) : minimum;
        if(bytes>16u*1024*1024 || AGRetainedSurfaceBytes+bytes>64u*1024*1024){CFRelease(raw);return nil;}
        AGCaptureSurface *lease=[self new];lease.surface=CFBridgingRelease(raw);lease.bytes=bytes;
        AGRetainedSurfaceBytes+=bytes;return lease;
    }
}
- (void)dealloc { @synchronized(AGCaptureSurface.class){AGRetainedSurfaceBytes-=self.bytes;} }
@end
static UIImage *AGRemotePresentationImage(UIView *view, CGSize pixels,CFTypeRef reusableSurface) {
    if (!view.window || CGRectIsEmpty(view.bounds) || !isfinite(pixels.width) ||
        !isfinite(pixels.height) || pixels.width < 1 || pixels.height < 1 ||
        pixels.width > 8192 || pixels.height > 8192 || pixels.width*pixels.height > 33554432) return nil;
    CALayer *layer=view.layer;
    SEL contextSelector=NSSelectorFromString(@"context");
    if (![layer respondsToSelector:contextSelector]) return nil;
    id context=((id(*)(id,SEL))objc_msgSend)(layer,contextSelector);
    SEL identifierSelector=NSSelectorFromString(@"contextId");
    if (![context respondsToSelector:identifierSelector]) return nil;
    uint32_t identifier=((uint32_t(*)(id,SEL))objc_msgSend)(context,identifierSelector);
    if (!identifier) return nil;

    typedef CFTypeRef (*CreateSurface)(CFDictionaryRef);
    typedef void (*RenderLayer)(mach_port_t,uint32_t,uint64_t,CFTypeRef,int32_t,int32_t,const CATransform3D *);
    typedef CGImageRef (*CreateImage)(CFTypeRef);
    CreateSurface create=(CreateSurface)dlsym(RTLD_DEFAULT,"IOSurfaceCreate");
    RenderLayer render=(RenderLayer)dlsym(RTLD_DEFAULT,"CARenderServerRenderLayerWithTransform");
    CreateImage image=(CreateImage)dlsym(RTLD_DEFAULT,"UICreateCGImageFromIOSurface");
    if (!create || !render || !image) return nil;
    size_t width=(size_t)pixels.width,height=(size_t)pixels.height;
    CFTypeRef surface=reusableSurface ? CFRetain(reusableSurface) : AGCreatePresentationSurface(pixels);
    if (!surface) return nil;
    if(reusableSurface) {
        typedef int (*SurfaceLock)(CFTypeRef,uint32_t,uint32_t*);
        typedef void *(*SurfaceBase)(CFTypeRef);
        typedef size_t (*SurfaceSize)(CFTypeRef);
        SurfaceLock lock=(SurfaceLock)dlsym(RTLD_DEFAULT,"IOSurfaceLock"),unlock=(SurfaceLock)dlsym(RTLD_DEFAULT,"IOSurfaceUnlock");
        SurfaceBase base=(SurfaceBase)dlsym(RTLD_DEFAULT,"IOSurfaceGetBaseAddress");
        SurfaceSize size=(SurfaceSize)dlsym(RTLD_DEFAULT,"IOSurfaceGetAllocSize");
        BOOL cleared=NO;
        if(lock&&unlock&&base&&size&&!lock(surface,0,NULL)) {
            void *bytes=base(surface);size_t length=size(surface);
            BOOL valid=bytes && length>=width*height*4;
            if(valid)memset(bytes,0,length);
            int status=unlock(surface,0,NULL);
            cleared=valid&&!status;
        }
        if(!cleared){CFRelease(surface);surface=AGCreatePresentationSurface(pixels);if(!surface)return nil;}
    }
    [view layoutIfNeeded];
    [CATransaction flush];
    CATransform3D transform=CATransform3DMakeScale(width/view.bounds.size.width,height/view.bounds.size.height,1);
    transform=CATransform3DTranslate(transform,-view.bounds.origin.x,-view.bounds.origin.y,0);
    render(MACH_PORT_NULL,identifier,(uint64_t)(__bridge void *)layer,surface,0,0,&transform);
    CGImageRef frame=image(surface);
    UIImage *result=frame ? [UIImage imageWithCGImage:frame] : nil;
    if (frame) CGImageRelease(frame);
    CFRelease(surface);
    return result;
}

@interface AGApplicationDisplay : NSObject
@property(nonatomic, copy) NSString *bundleID;
@property(nonatomic, copy) NSString *nodeToken;
@property(nonatomic,strong) NSMapTable<NSString *,UIView *> *nodeViews;
@property(nonatomic,strong) NSMapTable<UIView *,NSString *> *nodeKeys;
@property(nonatomic) BOOL attached;
@property(nonatomic) CGSize pixels;
@property(nonatomic) CGFloat scale;
@property(nonatomic) uint64_t sequence;
@property(nonatomic) uint64_t generation;
@property(nonatomic) BOOL preparingLaunch;
@property(nonatomic,strong) UIGraphicsImageRenderer *renderer;
@property(nonatomic) CGSize rendererPixels;
@property(nonatomic) CGFloat rendererScale;
@property(nonatomic) CFTimeInterval nextPreviewFrame;
@property(nonatomic) uint64_t previewFrames;
// This surface never backs a published preview image. Only synchronous copies
// borrow it, and their temporary CGImages die before the next main-thread call.
@property(nonatomic,strong) AGCaptureSurface *captureSurface;
@property(nonatomic) CGSize captureSurfacePixels;
@property(nonatomic) uint64_t captureSurfaceGeneration;
@property(nonatomic,weak) UIView *captureSurfaceView;
@property(nonatomic, strong) UIViewController *content;
@property(nonatomic, weak) UIView<UIKeyInput> *textTarget;
@property(nonatomic, strong) AGDisplayPreview *preview;
@property(nonatomic, strong) NSMutableDictionary<NSNumber *, UIView *> *contacts;
@property(nonatomic, strong) NSMutableDictionary<NSNumber *, NSValue *> *lastPoints;
@end
@implementation AGApplicationDisplay
@end

@implementation AGApplicationDisplayHost {
    __weak UIView *_container;
    NSMutableDictionary<NSNumber *, AGApplicationDisplay *> *_displays;
    UIViewController *(^_factory)(NSString *);
    int _lastID;
    BOOL _remote;
    CADisplayLink *_refresh;
    NSArray<AGApplicationDisplay *> *_previewOrder;
    NSUInteger _previewCursor;
    NSCondition *_frameCapacity;
    dispatch_queue_t _media;
    AGFramePipe *_framePipe;
    AGControlPipe *_controlPipe;
    NSUInteger _pendingFrames, _pendingBytes;
    BOOL _holdingIdleTimer, _previousIdleTimer;
    uint32_t _displaySleepAssertion;
    BOOL _hasDisplaySleepAssertion;
    AGDisplayTextInput *_textInput;
    AGDisplayKeyboardPanel *_keyboardPanel;
}

- (instancetype)initWithContainer:(UIView *)container factory:(UIViewController *(^)(NSString *))factory {
    return [self initWithContainer:container factory:factory remoteMediaFD:-1];
}
- (instancetype)initWithContainer:(UIView *)container factory:(UIViewController *(^)(NSString *))factory remoteMediaFD:(int)fd {
    if ((self = [super init])) {
        _container = container;
        _factory = [factory copy];
        _displays = [NSMutableDictionary dictionary];
        [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(discardCaptureSurfaces) name:UIApplicationDidReceiveMemoryWarningNotification object:nil];
        _remote=fd>=0;
        _framePipe=_remote ? [[AGFramePipe alloc] initWithWriterFD:fd] : [AGFramePipe new];
        if (!_framePipe) return nil;
        if (!_remote) {
            __weak AGApplicationDisplayHost *weakHost=self;
            _controlPipe=[[AGControlPipe alloc] initWithHandler:^NSDictionary *(NSString *op,NSDictionary *params,NSError **error){
                return [weakHost localRequest:op parameters:params error:error];
            }];
            if (!_controlPipe) return nil;
        }
        _frameCapacity = [NSCondition new];
        _media = dispatch_queue_create("dev.gomaton.display.frames", DISPATCH_QUEUE_SERIAL);
        __weak AGApplicationDisplayHost *weakSelf=self;
        _textInput=[[AGDisplayTextInput alloc] initWithSourceProvider:^NSDictionary *(int display){
            AGApplicationDisplayHost *host=weakSelf;
            return host ? [host textSourceForDisplay:display] : nil;
        }];
        _keyboardPanel=[[AGDisplayKeyboardPanel alloc] initWithContainer:container input:_textInput previews:^NSArray<UIView *> *{
            AGApplicationDisplayHost *host=weakSelf;
            NSMutableArray *views=[NSMutableArray new];
            if(host)for(AGApplicationDisplay *display in host->_displays.allValues) [views addObject:display.preview];
            return views;
        }];
    }
    return self;
}

- (NSDictionary *)textSourceForDisplay:(int)identifier {
    __block NSDictionary *source=nil;
    void (^lookup)(void)=^{
        AGApplicationDisplay *display=self->_displays[@(identifier)];
        if (![display.content isKindOfClass:AGFrontBoardScene.class]) return;
        NSMutableDictionary *value=[[(AGFrontBoardScene *)display.content sourceInfo] mutableCopy];
        if (![value[@"contextId"] unsignedIntValue] || [value[@"error"] length]) return;
        value[@"displayId"]=@(identifier);value[@"generation"]=@(display.generation);
        NSString *lease=[self->_keyboardPanel leaseForDisplay:identifier];
        if(lease)value[@"editorLease"]=lease;
        source=value;
    };
    if(NSThread.isMainThread)lookup();else dispatch_sync(dispatch_get_main_queue(),lookup);
    return source;
}

- (void)discardCaptureSurfaces {
    if(!NSThread.isMainThread){dispatch_async(dispatch_get_main_queue(),^{[self discardCaptureSurfaces];});return;}
    for(AGApplicationDisplay *d in _displays.allValues){d.captureSurface=nil;d.renderer=nil;}
}
- (void)dealloc { [NSNotificationCenter.defaultCenter removeObserver:self]; }

- (UIImage *)render:(AGApplicationDisplay *)display {
    // Remote compositor layers must be acquired from their scene context.
    // UIKit layer snapshots do not contain their pixels.
    if ([display.content isKindOfClass:AGFrontBoardScene.class])
        return AGRemotePresentationImage(display.content.view,display.pixels,NULL);
    UIView *view = display.content.view;
    if (!view || (display.attached && !view.window) || CGRectIsEmpty(view.bounds)) return nil;
    [view layoutIfNeeded];
    if (!display.renderer || !CGSizeEqualToSize(display.rendererPixels,display.pixels) || display.rendererScale!=display.scale) {
        UIGraphicsImageRendererFormat *format = [UIGraphicsImageRendererFormat defaultFormat];
        format.preferredRange = UIGraphicsImageRendererFormatRangeStandard;
        format.scale = display.scale;
        format.opaque = YES;
        display.renderer = [[UIGraphicsImageRenderer alloc] initWithSize:display.pixels format:format];
        display.rendererPixels=display.pixels;display.rendererScale=display.scale;
    }
    return [display.renderer imageWithActions:^(UIGraphicsImageRendererContext *context) {
        CGContextScaleCTM(context.CGContext,display.pixels.width/view.bounds.size.width,display.pixels.height/view.bounds.size.height);
        [view.layer renderInContext:context.CGContext];
    }];
}

- (void)refreshVisibleDisplays:(CADisplayLink *)clock {
    if(!_previewOrder)_previewOrder=_displays.allValues;
    NSUInteger count=_previewOrder.count;if(!count)return;
    CFTimeInterval now=clock.timestamp,interval=clock.targetTimestamp-clock.timestamp;
    if(now<=0)now=CACurrentMediaTime();if(interval<=0||interval>1)interval=1.0/60;
    NSUInteger budget=MAX(1,(NSUInteger)ceil(count*15.0*interval)),rendered=0;
    NSUInteger start=_previewCursor%count;
    for(NSUInteger scan=0;scan<count;scan++) {
        NSUInteger index=(start+scan)%count;
        AGApplicationDisplay *display=_previewOrder[index];
        if(!display.content||!display.preview.window||!display.preview.wantsFrame||now+0.001<display.nextPreviewFrame)continue;
        @autoreleasepool {
            UIImage *image=[self render:display];
            [display.preview presentImage:image.CGImage];
            if(image)display.previewFrames++;
        }
        display.nextPreviewFrame=display.nextPreviewFrame<=0 ? now+1.0/15 : MAX(display.nextPreviewFrame+1.0/15,now+1.0/60);
        _previewCursor=(index+1)%count;
        if(++rendered>=budget)break;
    }
}

// Reserve before allocating a pixel buffer. The UI thread must stay available
// to service control requests while the media consumer is busy.
- (BOOL)reserveFrameBytes:(NSUInteger)bytes {
    [_frameCapacity lock];
    while (_pendingFrames >= 8 || _pendingBytes + bytes > 128u*1024*1024) {
        if (NSThread.isMainThread) { [_frameCapacity unlock]; return NO; }
        [_frameCapacity wait];
    }
    ++_pendingFrames;
    _pendingBytes += bytes;
    [_frameCapacity unlock];
    return YES;
}

- (void)releaseFrameBytes:(NSUInteger)bytes {
    [_frameCapacity lock];
    --_pendingFrames;
    _pendingBytes -= bytes;
    [_frameCapacity broadcast];
    [_frameCapacity unlock];
}

static void AGResolveAppMetadata(NSString *bundle, NSString **outName, UIImage **outIcon) {
    NSString *name = nil;
    UIImage *icon = nil;
    if (bundle.length) {
        @try {
            Class proxyCls = NSClassFromString(@"LSApplicationProxy");
            SEL forId = sel_registerName("applicationProxyForIdentifier:");
            if (proxyCls && [proxyCls respondsToSelector:forId]) {
                id proxy = ((id(*)(id, SEL, id))objc_msgSend)(proxyCls, forId, bundle);
                SEL locSel = sel_registerName("localizedName");
                if (proxy && [proxy respondsToSelector:locSel]) {
                    id v = ((id(*)(id, SEL))objc_msgSend)(proxy, locSel);
                    if ([v isKindOfClass:NSString.class] && [v length]) name = v;
                }
            }
            SEL iconSel = sel_registerName("_applicationIconImageForBundleIdentifier:format:scale:");
            if ([UIImage respondsToSelector:iconSel]) {
                CGFloat sc = MAX(UIScreen.mainScreen.scale, 1.0);
                id img = ((id(*)(id, SEL, id, int, CGFloat))objc_msgSend)(UIImage.class, iconSel, bundle, 0, sc);
                if ([img isKindOfClass:UIImage.class]) icon = img;
            }
        } @catch (NSException *exception) {
            NSLog(@"[AGVDisplay] application metadata unavailable: %@", exception.reason ?: exception.name);
        }
    }
    if (outName) *outName = name;
    if (outIcon) *outIcon = icon;
}

- (BOOL)copyPixels:(AGApplicationDisplay *)display into:(void *)destination {
    return [self copyPixels:display into:destination bgra:NO];
}
- (UIImage *)remoteCopyImage:(AGApplicationDisplay *)display {
    UIView *view=display.content.view;
    if(!display.captureSurface || !CGSizeEqualToSize(display.captureSurfacePixels,display.pixels) ||
        display.captureSurfaceGeneration!=display.generation || display.captureSurfaceView!=view) {
        display.captureSurface=nil;display.captureSurface=[AGCaptureSurface forPixels:display.pixels];
        display.captureSurfacePixels=display.pixels;
        display.captureSurfaceGeneration=display.generation;display.captureSurfaceView=view;
    }
    return AGRemotePresentationImage(view,display.pixels,(__bridge CFTypeRef)display.captureSurface.surface);
}
- (BOOL)copyPixels:(AGApplicationDisplay *)display into:(void *)destination bgra:(BOOL)bgra {
    if ([display.content isKindOfClass:AGFrontBoardScene.class]) {
        if(!NSThread.isMainThread || !destination)return NO;
        @autoreleasepool {
            UIImage *image=[self remoteCopyImage:display];
            if(!image)return NO;
            size_t w=display.pixels.width,h=display.pixels.height;
            CGColorSpaceRef rgb=CGColorSpaceCreateDeviceRGB();
            CGBitmapInfo fmt=bgra ? kCGImageAlphaNoneSkipFirst|kCGBitmapByteOrder32Little : kCGImageAlphaNoneSkipLast|kCGBitmapByteOrder32Big;
            CGContextRef context=rgb ? CGBitmapContextCreate(destination,w,h,8,w*4,rgb,fmt) : NULL;
            if(rgb)CGColorSpaceRelease(rgb);
            if(!context)return NO;
            CGContextDrawImage(context,CGRectMake(0,0,w,h),image.CGImage);
            CGContextRelease(context);
            uint32_t *p32=(uint32_t *)destination;
            size_t count=w*h;
            for(size_t i=0;i<count;i++) p32[i]|=0xFF000000u;
            return YES;
        }
    }
    // A local opaque UIKit page can draw straight into the caller's storage.
    // Remote CALayerHost pixels still require the compositor path below.
    UIView *view=display.content.view;
    if (destination && ![display.content isKindOfClass:AGFrontBoardScene.class] && display.scale==1 &&
        view && (!display.attached || view.window) && !CGRectIsEmpty(view.bounds)) {
        size_t width=display.pixels.width,height=display.pixels.height;
        if (!width || !height) return NO;
        [view layoutIfNeeded];
        CGColorSpaceRef rgb=CGColorSpaceCreateDeviceRGB();
        CGBitmapInfo format=bgra ? (kCGImageAlphaNoneSkipFirst|kCGBitmapByteOrder32Little) : (kCGImageAlphaNoneSkipLast|kCGBitmapByteOrder32Big);
        CGContextRef context=rgb ? CGBitmapContextCreate(destination,width,height,8,width*4,rgb,format) : NULL;
        if(rgb)CGColorSpaceRelease(rgb);
        if(!context)return NO;
        // Match the opaque renderer's black background and UIKit coordinates.
        CGContextSetRGBFillColor(context,0,0,0,1);
        CGContextFillRect(context,CGRectMake(0,0,width,height));
        CGContextTranslateCTM(context,0,height);
        CGContextScaleCTM(context,width/view.bounds.size.width,-(CGFloat)height/view.bounds.size.height);
        [view.layer renderInContext:context];
        CGContextRelease(context);
        uint8_t *pixels=destination;
        for(size_t i=3;i<width*height*4;i+=4)pixels[i]=255;
        return YES;
    }
    UIImage * __attribute__((objc_precise_lifetime)) image = [self render:display];
    CGImageRef frame = image.CGImage;
    if (!frame) return NO;
    size_t width = CGImageGetWidth(frame), height = CGImageGetHeight(frame);
    if (width != display.pixels.width || height != display.pixels.height) return NO;
    CGColorSpaceRef rgb = CGColorSpaceCreateDeviceRGB();
    CGBitmapInfo format=bgra ? (kCGImageAlphaNoneSkipFirst|kCGBitmapByteOrder32Little) : (kCGImageAlphaNoneSkipLast|kCGBitmapByteOrder32Big);
    CGContextRef context = CGBitmapContextCreate(destination,width,height,8,width*4,rgb,format);
    CGColorSpaceRelease(rgb);
    if (!context) return NO;
    CGContextDrawImage(context,CGRectMake(0,0,width,height),frame);
    CGContextRelease(context);
    uint8_t *pixels = destination;
    for (size_t i=3; i<width*height*4; i+=4) pixels[i]=255;
    return YES;
}
- (int)copyDisplay:(int)identifier generation:(uint64_t)generation width:(int)w height:(int)h into:(void *)pixels {
    AGApplicationDisplay *display=_displays[@(identifier)];
    if (!display || display.generation!=generation || display.pixels.width!=w || display.pixels.height!=h) return -5;
    return [self copyPixels:display into:pixels] ? 0 : -1;
}
- (int)copyDisplayBGRA:(int)identifier generation:(uint64_t)generation width:(int)w height:(int)h into:(void *)pixels {
    AGApplicationDisplay *display=_displays[@(identifier)];
    if(!pixels || !display || display.generation!=generation || display.pixels.width!=w || display.pixels.height!=h)return -5;
    return [self copyPixels:display into:pixels bgra:YES] ? 0 : -1;
}
- (int)copyDisplayROI:(int)identifier generation:(uint64_t)generation width:(int)w height:(int)h x:(int)x y:(int)y regionWidth:(int)rw regionHeight:(int)rh into:(void *)pixels {
    AGApplicationDisplay *display=_displays[@(identifier)];
    if(!NSThread.isMainThread||!pixels||!display||display.generation!=generation||display.pixels.width!=w||display.pixels.height!=h)return -5;
    if(x<0||y<0||rw<=0||rh<=0||rw>w||rh>h||x>w-rw||y>h-rh)return -2;
    @autoreleasepool {
        UIView *view=display.content.view;
        if(!view || (display.attached&&!view.window) || CGRectIsEmpty(view.bounds))return -1;
        CGColorSpaceRef rgb=CGColorSpaceCreateDeviceRGB();
        CGContextRef c=rgb ? CGBitmapContextCreate(pixels,rw,rh,8,(size_t)rw*4,rgb,kCGImageAlphaNoneSkipLast|kCGBitmapByteOrder32Big) : NULL;
        if(rgb)CGColorSpaceRelease(rgb);if(!c)return -1;
        if(![display.content isKindOfClass:AGFrontBoardScene.class] && display.scale==1){
            [view layoutIfNeeded];CGContextSetRGBFillColor(c,0,0,0,1);CGContextFillRect(c,CGRectMake(0,0,rw,rh));
            CGContextTranslateCTM(c,-x,rh+y);CGContextScaleCTM(c,w/view.bounds.size.width,-h/view.bounds.size.height);
            [view.layer renderInContext:c];
        }else{
            UIImage *image=[display.content isKindOfClass:AGFrontBoardScene.class] ? [self remoteCopyImage:display] : [self render:display];
            if(!image || CGImageGetWidth(image.CGImage)!=(size_t)w || CGImageGetHeight(image.CGImage)!=(size_t)h){CGContextRelease(c);return -1;}
            CGContextTranslateCTM(c,-x,rh+y-h);CGContextDrawImage(c,CGRectMake(0,0,w,h),image.CGImage);
        }
        CGContextRelease(c);uint8_t *p=pixels;for(size_t i=3;i<(size_t)rw*rh*4;i+=4)p[i]=255;
        return 0;
    }
}

- (NSDictionary *)capture:(AGApplicationDisplay *)display identifier:(int)identifier {
    size_t width=display.pixels.width,height=display.pixels.height;
    NSMutableData *bytes=[NSMutableData dataWithLength:width*height*4];
    if (![self copyPixels:display into:bytes.mutableBytes]) return nil;
    uint64_t sequence = ++display.sequence;
    dispatch_async(_media,^{
        AGFrameFields f={identifier,(uint32_t)width,(uint32_t)height,(uint32_t)width*4,sequence,0};
        [self->_framePipe send:f pixels:bytes];
        [self releaseFrameBytes:bytes.length];
    });
    return @{@"sequence":@(sequence), @"_connectionEpoch":@1};
}

// Detached display views have no system first responder. Keep editing focus
// per display and never use UIApplication's key window for text delivery.
static UIView<UIKeyInput> *editableView(UIView *view, UIView *root) {
    while (view) {
        if ([view isKindOfClass:UITextField.class] && ((UITextField *)view).enabled)
            return (UITextField *)view;
        if ([view isKindOfClass:UITextView.class] && ((UITextView *)view).editable)
            return (UITextView *)view;
        if (view==root) break;
        view=view.superview;
    }
    return nil;
}

// Route controls and scrolling inside this host's UIKit content only.
- (BOOL)touch:(NSDictionary *)p display:(AGApplicationDisplay *)display {
    UIView *root=display.content.view;
    NSNumber *finger=p[@"fingerId"];
    if (!root || !finger || finger.integerValue<0 || finger.integerValue>=10) return NO;
    if (!p[@"action"]) return NO;
    NSInteger action=[p[@"action"] integerValue];
    if ((action==0 || action==2) && (!p[@"x"] || !p[@"y"])) return NO;
    UIView *target=display.contacts[finger];
    CGPoint point=CGPointMake([p[@"x"] doubleValue],[p[@"y"] doubleValue]);
    if (display.attached) {
        if (!root.window) return NO;
        point.x=root.bounds.origin.x+point.x*root.bounds.size.width/display.pixels.width;
        point.y=root.bounds.origin.y+point.y*root.bounds.size.height/display.pixels.height;
    }
    CGPoint last=[display.lastPoints[finger] CGPointValue];
    if (action==0) {
        if (target || !CGRectContainsPoint(root.bounds,point)) return NO;
        target=[root hitTest:point withEvent:nil];
        while (target && ![target isKindOfClass:UIControl.class] && ![target isKindOfClass:UIScrollView.class])
            target=target==root ? nil : target.superview;
        if (!target) { display.textTarget=nil; return NO; }
        display.contacts[finger]=target;
    } else if (!target || (target!=root && ![target isDescendantOfView:root])) {
        [display.contacts removeObjectForKey:finger];
        [display.lastPoints removeObjectForKey:finger];
        return NO;
    }
    // Older clients omit the release coordinates. Preserve their last move.
    if (action==1 && (!p[@"x"] || !p[@"y"])) point=last;
    if ((action==2 || action==1) && [target isKindOfClass:UIScrollView.class]) {
        UIScrollView *scroll=(UIScrollView *)target;
        UIEdgeInsets insets=scroll.adjustedContentInset;
        CGPoint offset=scroll.contentOffset;
        offset.x=MAX(-insets.left,MIN(scroll.contentSize.width-scroll.bounds.size.width+insets.right,offset.x+last.x-point.x));
        offset.y=MAX(-insets.top,MIN(scroll.contentSize.height-scroll.bounds.size.height+insets.bottom,offset.y+last.y-point.y));
        [scroll setContentOffset:offset animated:NO];
    }
    if (action==0 || action==2) display.lastPoints[finger]=[NSValue valueWithCGPoint:point];
    else if (action==1 || action==3) {
        [display.contacts removeObjectForKey:finger];
        [display.lastPoints removeObjectForKey:finger];
        if (action==1) {
            UIView<UIKeyInput> *field=editableView(target,root);
            display.textTarget=field && CGRectContainsPoint(field.bounds,[field convertPoint:point fromView:root]) ? field:nil;
        }
        if (action==1 && [target isKindOfClass:UIControl.class] && [(UIControl *)target isEnabled] &&
            CGRectContainsPoint(target.bounds,[target convertPoint:point fromView:root])) {
            [(UIControl *)target sendActionsForControlEvents:UIControlEventTouchUpInside];
        }
    } else return NO;
    return YES;
}

// Project host view coordinates into the same pixel grid used by touch routing.
static void collectViewNodes(UIView *view, UIView *root, AGApplicationDisplay *display,
                             NSInteger index, NSInteger parent, NSMutableArray *nodes) {
    if (view.hidden || view.alpha <= 0.01 || nodes.count >= 4096) return;
    CGRect bounds = [view convertRect:view.bounds toView:root];
    if (!CGRectIntersectsRect(bounds, root.bounds)) return;
    CGFloat sx = display.pixels.width / root.bounds.size.width;
    CGFloat sy = display.pixels.height / root.bounds.size.height;
    UIControl *control = [view isKindOfClass:UIControl.class] ? (UIControl *)view : nil;
    UITextField *field = [view isKindOfClass:UITextField.class] ? (UITextField *)view : nil;
    UITextView *text = [view isKindOfClass:UITextView.class] ? (UITextView *)view : nil;
    BOOL secure = field.secureTextEntry || text.secureTextEntry;
    // Detached UIKit views can have a title/text before AX publishes a label or value.
    NSString *label = secure ? nil : view.accessibilityLabel;
    NSString *value = secure ? nil : view.accessibilityValue;
    if (!secure && !label.length) {
        if ([view isKindOfClass:UIButton.class]) label = [(UIButton *)view currentTitle];
        else if ([view isKindOfClass:UILabel.class]) label = [(UILabel *)view text];
    }
    if (!secure && !value.length) value = field ? field.text : text.text;
    CGRect local = view.frame;
    NSString *nodeKey=[display.nodeKeys objectForKey:view];
    if (!nodeKey) {
        nodeKey=NSUUID.UUID.UUIDString;
        [display.nodeKeys setObject:nodeKey forKey:view];
        [display.nodeViews setObject:view forKey:nodeKey];
    }
    NSInteger row=nodes.count;
    [nodes addObject:@{@"parentIndex":@(parent),@"nodeKey":nodeKey,@"visible":@YES,
                       @"multiLine":[NSNumber numberWithBool:text != nil],
                       @"toggle":@([view isKindOfClass:UISwitch.class]),@"x":@((bounds.origin.x-root.bounds.origin.x)*sx),
                       @"y":@((bounds.origin.y-root.bounds.origin.y)*sy),
                       @"w":@(bounds.size.width*sx), @"h":@(bounds.size.height*sy),
                       @"bpx":@(local.origin.x*sx), @"bpy":@(local.origin.y*sy),
                       @"bpw":@(local.size.width*sx), @"bph":@(local.size.height*sy),
                       @"bundle":display.bundleID ?: @"", @"class2":NSStringFromClass(view.class),
                       @"id":view.accessibilityIdentifier ?: @"", @"label":label ?: @"",
                       @"value":value ?: @"",
                       @"enabled":[NSNumber numberWithBool:(!control || control.enabled)], @"selected":@(control.selected),
                       @"clickable":[NSNumber numberWithBool:(control && control.enabled)], @"editable":[NSNumber numberWithBool:(field || text.editable)],
                       @"checked":[NSNumber numberWithBool:([view isKindOfClass:UISwitch.class] && ((UISwitch *)view).on)],
                       @"password":@(secure), @"scrollable":@([view isKindOfClass:UIScrollView.class]),
                       @"indexInParent":@(index), @"childCount":@(view.subviews.count)}];
    if (secure) return;
    NSInteger childIndex=0;
    for (UIView *child in view.subviews) collectViewNodes(child,root,display,childIndex++,row,nodes);
}

// Only route actions to an unambiguous control owned by this host window.
static NSArray<UIView *> *viewsWithID(UIView *root, NSString *identifier) {
    NSMutableArray *matches=[NSMutableArray array];
    NSMutableArray *pending=[NSMutableArray arrayWithObject:root];
    while (pending.count && matches.count<2) {
        UIView *view=pending.lastObject;
        [pending removeLastObject];
        if (view.hidden || view.alpha<=0.01) continue;
        if ([view.accessibilityIdentifier isEqual:identifier]) [matches addObject:view];
        [pending addObjectsFromArray:view.subviews];
    }
    return matches;
}

static BOOL applyNodeAction(UIView *v,UIView *root,NSDictionary *p) {
        NSString *action=p[@"action"];
        UITextField *field=[v isKindOfClass:UITextField.class] ? (UITextField *)v : nil;
        UITextView *text=[v isKindOfClass:UITextView.class] ? (UITextView *)v : nil;
        if ([action isEqual:@"valid"]) return YES;
        if ([action isEqual:@"focused"]) return v.accessibilityElementIsFocused;
        if ([action isEqual:@"setText"]) {
            if (!(field.enabled || text.editable) || ![p[@"text"] isKindOfClass:NSString.class]) return NO;
            if (field) {field.text=p[@"text"]; [field sendActionsForControlEvents:UIControlEventEditingChanged];}
            else {text.text=p[@"text"]; [NSNotificationCenter.defaultCenter postNotificationName:UITextViewTextDidChangeNotification object:text];}
        } else if ([action isEqual:@"selection"]) {
            id<UITextInput> input=(id<UITextInput>)(field ?: (UIView *)text);
            NSInteger start=[p[@"start"] integerValue], end=[p[@"end"] integerValue];
            if (!input || start<0 || end<start || end>[input offsetFromPosition:input.beginningOfDocument toPosition:input.endOfDocument]) return NO;
            UITextPosition *a=[input positionFromPosition:input.beginningOfDocument offset:start];
            UITextPosition *b=[input positionFromPosition:input.beginningOfDocument offset:end];
            if (!a || !b) return NO;
            input.selectedTextRange=[input textRangeFromPosition:a toPosition:b];
        } else if ([action isEqual:@"copy"] || [action isEqual:@"cut"] || [action isEqual:@"paste"]) {
            if ((!field && !text) || field.secureTextEntry || text.secureTextEntry) return NO;
            SEL sel=NSSelectorFromString([action stringByAppendingString:@":"]);
            if (![v canPerformAction:sel withSender:nil]) return NO;
            if ([action isEqual:@"copy"]) [v copy:nil]; else if ([action isEqual:@"cut"]) [v cut:nil]; else [v paste:nil];
        } else if ([action isEqual:@"scrollForward"] || [action isEqual:@"scrollBackward"] || [action isEqual:@"show"]) {
            UIView *ancestor=[action isEqual:@"show"] ? v.superview : v;
            while (ancestor && ![ancestor isKindOfClass:UIScrollView.class] && ancestor!=root) ancestor=ancestor.superview;
            if (![ancestor isKindOfClass:UIScrollView.class] || (ancestor!=root && ![ancestor isDescendantOfView:root])) return NO;
            UIScrollView *scroll=(UIScrollView *)ancestor;
            if ([action isEqual:@"show"]) [scroll scrollRectToVisible:[v convertRect:v.bounds toView:scroll] animated:NO];
            else {
                CGPoint p=scroll.contentOffset; UIEdgeInsets insets=scroll.adjustedContentInset;
                CGFloat y=MAX(-insets.top,MIN(scroll.contentSize.height+insets.bottom-scroll.bounds.size.height,
                    p.y+([action isEqual:@"scrollForward"]?1:-1)*scroll.bounds.size.height));
                if (y==p.y) return NO;
                [scroll setContentOffset:CGPointMake(p.x,y) animated:NO];
            }
        } else return NO;
    return YES;
}

- (NSDictionary *)perform:(NSString *)op parameters:(NSDictionary *)p error:(NSError **)error {
    NSNumber *key = p[@"displayId"];
    AGApplicationDisplay *display = key ? _displays[key] : nil;
    if ([op isEqual:@"capabilities"]) return @{@"ready":@(_framePipe.connected),@"manualTouch":@NO,@"_connectionEpoch":@1};
    if ([op isEqual:@"list"]) {
        NSMutableArray *items = [NSMutableArray array];
        for (NSNumber *identifier in [_displays.allKeys sortedArrayUsingSelector:@selector(compare:)]) {
            NSString *bundle = _displays[identifier].bundleID;
            [items addObject:@{@"displayId":identifier,@"topPackage":bundle ?: @""}];
        }
        return @{@"displays":items,@"_connectionEpoch":@1};
    }
    if ([op isEqual:@"create"]) {
        NSInteger w=[p[@"width"] integerValue], h=[p[@"height"] integerValue];
        if ((_remote && _displays.count>=16) || w<=0 || h<=0 || w>8192 || h>8192 || w*h>33554432 || _lastID==INT_MAX) return nil;
        key = @(++_lastID);
        display = [AGApplicationDisplay new];
        display.pixels = CGSizeMake(w,h);
        display.contacts=[NSMutableDictionary dictionary];
        display.lastPoints=[NSMutableDictionary dictionary];
        // Integral points make even odd source dimensions exactly representable.
        display.scale = 1;
        display.preview = [[AGDisplayPreview alloc] initWithDisplayId:key.intValue sourcePixels:display.pixels];
        if (!display.preview) return nil;
        display.preview.scriptCancelHandler=^{ AGCancelVirtualTouches(key.intValue); };
        if (!_remote) {
            __weak AGApplicationDisplayHost *host=self;
            display.preview.keyboardHandler=^(int identifier){
                AGApplicationDisplayHost *live=host;
                if(live)[live->_keyboardPanel openDisplay:identifier];
            };
        }
        if (_remote) {
            AGFramePipe *pipe=_framePipe;
            dispatch_queue_t queue=_media;
            display.preview.touchHandler=^(int displayId,int action,int x,int y) {
                dispatch_async(queue,^{ [pipe sendTouch:displayId action:action x:x y:y]; });
            };
        } else {
            __weak AGApplicationDisplayHost *weakHost=self;
            __weak AGApplicationDisplay *weakDisplay=display;
            display.preview.touchHandler=^(int identifier,int action,int x,int y) {
                AGApplicationDisplay *source=weakDisplay;
                if (!source) return;
                [weakHost touch:@{@"fingerId":@0,@"action":@(action),@"x":@(x),@"y":@(y)} display:source];
                AGDeliverPreviewTouch(identifier,action,x,y);
            };
        }
        display.content=[UIViewController new];
        display.content.view.frame=(CGRect){CGPointZero,display.pixels};
        display.content.view.backgroundColor=UIColor.blackColor;
        _displays[key]=display;
        _previewOrder=nil;
        return @{@"displayId":key,@"_connectionEpoch":@1};
    }
    if ([op isEqual:@"primary-node-action"]) {
        NSString *identifier=p[@"identifier"];
        UIWindow *window=_container.window;
        if (!window || !window.isKeyWindow || ![p[@"bundle"] isEqual:NSBundle.mainBundle.bundleIdentifier] ||
            ![identifier isKindOfClass:NSString.class] || !identifier.length) return nil;
        NSArray *matches=viewsWithID(window,identifier);
        if (matches.count!=1 || !applyNodeAction(matches.firstObject,window,p)) return nil;
        return @{};
    }
    if (!display) return nil;
    if ([op isEqual:@"launch"]) {
        NSString *bundle = p[@"bundleId"];
        BOOL external=![bundle isEqual:NSBundle.mainBundle.bundleIdentifier];
        if (external && _remote) {
            if (error) *error=[NSError errorWithDomain:@"dev.gomaton.display" code:3 userInfo:@{
                NSLocalizedDescriptionKey:@"External scene presentation requires the local host"}];
            return nil;
        }
        if (external && [display.bundleID isEqual:bundle] &&
            [display.content isKindOfClass:AGFrontBoardScene.class]) {
            NSDictionary *source=[(AGFrontBoardScene *)display.content sourceInfo];
            if ([source[@"contextId"] unsignedIntValue] || [source[@"pending"] boolValue]) {
                // Repeated LaunchApp must preserve the live scene, preview,
                // node token and gesture generation, even after it is attached.
                NSLog(@"[副屏复用] display=%@ pid=%@ context=%@ generation=%llu",key,source[@"pid"] ?: @0,source[@"contextId"] ?: @0,(unsigned long long)display.generation);
                return @{@"sourceReused":@YES,@"source":source,@"generation":@(display.generation),@"_connectionEpoch":@1};
            }
            if (![source[@"error"] length]) {
                if (error) *error=[NSError errorWithDomain:@"dev.gomaton.display" code:4 userInfo:@{
                    NSLocalizedDescriptionKey:@"Existing scene lost its render context; destroy the old display before a new cold launch"}];
                return nil;
            }
            // Only another explicit LaunchApp may retry a failed transaction.
            // Detach the failed owned scene before creating a fresh generation.
            AGCancelVirtualTouches(key.intValue);
            [_keyboardPanel closeDisplay:key.intValue];
            [_textInput forgetDisplay:key.intValue];
            [(AGFrontBoardScene *)display.content disconnect];
            [display.preview setHostedView:nil];
            [display.preview hidePreview];
            display.preparingLaunch=NO;
            display.attached=NO;
            display.bundleID=nil;
        }
        if (external) {
            for (NSNumber *otherID in _displays) {
                AGApplicationDisplay *other=_displays[otherID];
                if (other!=display && [other.bundleID isEqual:bundle] &&
                    [other.content isKindOfClass:AGFrontBoardScene.class]) {
                    if (error) *error=[NSError errorWithDomain:@"dev.gomaton.display" code:5 userInfo:@{
                        NSLocalizedDescriptionKey:[NSString stringWithFormat:@"Application is already owned by display %@; reuse that display instead of creating another scene",otherID]}];
                    return nil;
                }
            }
        }
        // A detached page belongs to this display. Reopening it should keep
        // its navigation and control state. An attached page is supplied by
        // the host, which may have switched its currently shared controller.
        UIViewController *content = (!display.attached && [display.bundleID isEqual:bundle])
            ? display.content : (external ?
                [AGFrontBoardScene connectBundle:bundle size:display.pixels error:error] : _factory(bundle));
        if (!content) return nil;
        BOOL reused = display.generation && content == display.content;
        if (reused) [display.preview presentThumbnail:nil];
        else [display.preview hidePreview];
        display.attached=content.viewIfLoaded.window!=nil;
        display.bundleID=bundle;
        display.scale=external ? MAX(UIScreen.mainScreen.scale,1.0) : 1;
        display.textTarget=nil;
        [display.contacts removeAllObjects];
        [display.lastPoints removeAllObjects];
        uint64_t retiredSequence=++display.sequence;
        dispatch_async(_media,^{
            AGFrameFields reset={key.unsignedIntValue,0,0,0,retiredSequence,1};
            [self->_framePipe send:reset pixels:nil];
        });
        [_keyboardPanel closeDisplay:key.intValue];
        [_textInput forgetDisplay:key.intValue];
        display.generation++;
        display.captureSurface=nil;
        display.renderer=nil;
        display.nodeToken=NSUUID.UUID.UUIDString;
        display.nodeViews=[NSMapTable strongToWeakObjectsMapTable];
        display.nodeKeys=[NSMapTable weakToStrongObjectsMapTable];
        if (display.content != content && [display.content isKindOfClass:AGFrontBoardScene.class])
            [(AGFrontBoardScene *)display.content disconnect];
        display.content = content;
        [display.preview setHostedView:external ? content.view : nil];
        {
            NSString *appName = nil;
            UIImage *appIcon = nil;
            AGResolveAppMetadata(bundle, &appName, &appIcon);
            [display.preview setApplicationName:appName icon:appIcon];
        }
        if (external) {
            NSError *digitizerError=nil;
            if (!AGPrepareVirtualDigitizer(&digitizerError))
                NSLog(@"[digitizer] preparation: %@",digitizerError.localizedDescription);
            // Native remote views receive physical UIKit touches themselves.
            // Callbacks observe them without reinjecting into the local view tree.
            display.preview.touchHandler=^(int identifier,int action,int x,int y) {
                AGDeliverPreviewTouch(identifier,action,x,y);
            };
        } else {
            __weak AGApplicationDisplayHost *host=self;
            __weak AGApplicationDisplay *source=display;
            display.preview.touchHandler=^(int identifier,int action,int x,int y) {
                if (source) [host touch:@{@"fingerId":@0,@"action":@(action),@"x":@(x),@"y":@(y)} display:source];
                AGDeliverPreviewTouch(identifier,action,x,y);
            };
        }
        if (!display.attached && !external) content.view.frame = (CGRect){CGPointZero,display.pixels};
        [content.view setNeedsLayout];
        if (external) {
            __weak AGFrontBoardScene *scene=(AGFrontBoardScene *)content;
            for (NSNumber *delay in @[@0.5,@2,@5]) {
                dispatch_after(dispatch_time(DISPATCH_TIME_NOW,(int64_t)(delay.doubleValue*NSEC_PER_SEC)),dispatch_get_main_queue(),^{
                    AGFrontBoardScene *live=scene;
                    if (live) NSLog(@"[FrontBoard] display=%@ source=%@",key,[live sourceInfo]);
                });
            }
            return @{@"sourceReused":@(reused), @"source":[(AGFrontBoardScene *)content sourceInfo],
                @"generation":@(display.generation), @"_connectionEpoch":@1};
        }
        return @{@"sourceReused":@(reused), @"_connectionEpoch":@1};
    } else if ([op isEqual:@"launch-prepare"] || [op isEqual:@"launch-finish"]) {
        if (![display.content isKindOfClass:AGFrontBoardScene.class] ||
            ![display.bundleID isEqual:p[@"bundleId"]] || !p[@"generation"] ||
            display.generation!=[p[@"generation"] unsignedLongLongValue]) return nil;
        if ([op isEqual:@"launch-prepare"]) {
            if (!display.preview.superview || display.preview.hidden) {
                if (![display.preview applyCommand:1 a:0 b:0 text:nil inContainer:_container]) return nil;
                display.preparingLaunch=YES;
            }
            [display.content.view layoutIfNeeded];
            [CATransaction flush];
        } else {
            if ([p[@"text"] length]) {
                [(AGFrontBoardScene *)display.content abortLaunch:p[@"text"]];
                [display.preview setHostedView:nil];
            }
            if (display.preparingLaunch) [display.preview hidePreview];
            display.preparingLaunch=NO;
        }
    } else if ([op isEqual:@"preview"]) {
        int command = [p[@"command"] intValue];
        if(command==2 || (command==4 && [p[@"a"] intValue]<10)) {
            [_keyboardPanel closeDisplay:key.intValue];[_textInput forgetDisplay:key.intValue];
        }
        if (![display.preview applyCommand:command a:[p[@"a"] intValue] b:[p[@"b"] intValue]
                                      text:p[@"text"] inContainer:_container]) return nil;
        if(command==1)display.nextPreviewFrame=0;
        if (command==1 && !_refresh && ![display.content isKindOfClass:AGFrontBoardScene.class]) {
            _refresh=[CADisplayLink displayLinkWithTarget:self selector:@selector(refreshVisibleDisplays:)];
            _refresh.preferredFramesPerSecond=60;
            [_refresh addToRunLoop:NSRunLoop.mainRunLoop forMode:NSRunLoopCommonModes];
        }
    } else if ([op isEqual:@"keyboard-open"]) {
        if (![display.content isKindOfClass:AGFrontBoardScene.class]) return nil;
        [_keyboardPanel openDisplay:key.intValue];
        return @{@"submitted":@YES};
    } else if ([op isEqual:@"keyboard-status"]) {
        return [_keyboardPanel status];
    } else if ([op isEqual:@"keyboard-close"]) {
        [_keyboardPanel closeDisplay:key.intValue];return @{};
    } else if ([op isEqual:@"preview-image"]) {
        if (!display.generation || (display.attached && !display.content.viewIfLoaded.window)) return nil;
        UIView *v=display.content.view;
        if (CGRectIsEmpty(v.bounds)) return nil;
        CGFloat ratio=MIN(1,640.0/MAX(display.pixels.width,display.pixels.height));
        CGSize size=CGSizeMake(MAX(1,round(display.pixels.width*ratio)),MAX(1,round(display.pixels.height*ratio)));
        UIGraphicsImageRendererFormat *fmt=[UIGraphicsImageRendererFormat defaultFormat]; fmt.scale=1; fmt.opaque=YES;
        UIImage *image=[[[UIGraphicsImageRenderer alloc] initWithSize:size format:fmt] imageWithActions:^(UIGraphicsImageRendererContext *c){
            CGContextScaleCTM(c.CGContext,size.width/v.bounds.size.width,size.height/v.bounds.size.height);
            [v.layer renderInContext:c.CGContext];
        }];
        NSData *jpeg=UIImageJPEGRepresentation(image,0.72);
        return jpeg ? @{@"displayId":key, @"token":display.nodeToken, @"jpeg":[jpeg base64EncodedStringWithOptions:0]} : nil;
    } else if ([op isEqual:@"node-action"]) {
        UIView *root=display.content.view;
        UIView *v=[display.nodeViews objectForKey:p[@"nodeKey"]];
        if (![display.nodeToken isEqual:p[@"token"]] || !v || (v!=root && ![v isDescendantOfView:root]) ||
            (display.attached && !root.window)) return nil;
        if (!applyNodeAction(v,root,p)) return nil;
    } else if ([op isEqual:@"nodes"] || [op isEqual:@"node-click"]) {
        if ([op isEqual:@"nodes"] && [display.content isKindOfClass:AGFrontBoardScene.class]) {
            // Remote app nodes must come from its PID-bound AX snapshot. The
            // local preview contains only hosting views, not the app's tree.
            if (error) *error=[NSError errorWithDomain:@"dev.gomaton.display" code:6 userInfo:@{
                NSLocalizedDescriptionKey:@"External app nodes require a live remote AX source; preview container nodes are not app nodes"}];
            return nil;
        }
        UIView *root=display.content.view;
        if (!display.nodeToken || CGRectIsEmpty(root.bounds) || (display.attached && !root.window)) return nil;
        if ([op isEqual:@"nodes"]) {
            [root layoutIfNeeded];
            NSMutableArray *nodes=[NSMutableArray array];
            collectViewNodes(root,root,display,-1,-1,nodes);
            return @{@"token":display.nodeToken,@"nodes":nodes,@"_connectionEpoch":@1};
        }
        // Verify identity and dispatch on the same main-thread request.
        if (![display.nodeToken isEqual:p[@"token"]] || !p[@"x"] || !p[@"y"]) return nil;
        if ([display.content isKindOfClass:AGFrontBoardScene.class]) {
            if (![[[(AGFrontBoardScene *)display.content sourceInfo] objectForKey:@"contextId"] unsignedIntValue]) return nil;
            int x=[p[@"x"] intValue],y=[p[@"y"] intValue];
            if (!AGVirtualTouch(display.preview,key.intValue,0,0,x,y,error)) return nil;
            if (!AGVirtualTouch(display.preview,key.intValue,1,0,x,y,error)) return nil;
            return @{@"submitted":@YES,@"_connectionEpoch":@1};
        }
        NSMutableDictionary *event=[p mutableCopy];
        event[@"fingerId"]=@0; event[@"action"]=@0;
        if (![self touch:event display:display]) return nil;
        event[@"action"]=@1;
        if (![self touch:event display:display]) return nil;
    } else if ([op isEqual:@"touch"]) {
        if ([display.content isKindOfClass:AGFrontBoardScene.class]) {
            if ([p[@"action"] intValue]==0) [_keyboardPanel closeDisplay:0];
            if (![[[(AGFrontBoardScene *)display.content sourceInfo] objectForKey:@"contextId"] unsignedIntValue]) return nil;
            if (!AGVirtualTouch(display.preview,key.intValue,[p[@"action"] intValue],
                [p[@"fingerId"] intValue],[p[@"x"] intValue],[p[@"y"] intValue],error)) return nil;
            return @{@"submitted":@YES,@"_connectionEpoch":@1};
        }
        if (p[@"token"] && ![display.nodeToken isEqual:p[@"token"]]) return nil;
        if (![self touch:p display:display]) return nil;
    } else if ([op isEqual:@"input-text"]) {
        UIView<UIKeyInput> *field=display.textTarget;
        if ((display.attached && !display.content.viewIfLoaded.window) || !p[@"text"] || !field || ![field isDescendantOfView:display.content.view] ||
            editableView(field,display.content.view)!=field) return nil;
        [field insertText:p[@"text"]];
    } else if ([op isEqual:@"preview-stats"]) {
        return @{@"frames":@(display.previewFrames)};
    } else if ([op isEqual:@"capture-target"]) {
        if (!display.content) return nil;
        if ([display.content isKindOfClass:AGFrontBoardScene.class]) {
            NSMutableDictionary *source=[[(AGFrontBoardScene *)display.content sourceInfo] mutableCopy];
            [source addEntriesFromDictionary:@{@"displayId":key, @"generation":@(display.generation), @"nodeToken":display.nodeToken ?: @"",
                @"width":@(display.pixels.width),@"height":@(display.pixels.height),
                @"scale":@(display.scale),@"_connectionEpoch":@1}];
            return source;
        }
        BOOL live=display.generation &&
            (!display.attached || display.content.viewIfLoaded.window);
        return @{@"contextId":live ? key : @0, @"sceneId":live ? key.stringValue : @"",
                 @"bundleId":display.bundleID ?: @"", @"generation":@(display.generation),
                 @"displayId":key,@"width":@(display.pixels.width),@"height":@(display.pixels.height),
                 @"scale":@(display.content.view.contentScaleFactor),@"_connectionEpoch":@1};
    } else if ([op isEqual:@"destroy"]) {
        [_keyboardPanel closeDisplay:key.intValue];[_textInput forgetDisplay:key.intValue];
        [display.preview hidePreview];
        [display.preview removeFromSuperview];
        [display.preview setHostedView:nil];
        if ([display.content isKindOfClass:AGFrontBoardScene.class])
            [(AGFrontBoardScene *)display.content disconnect];
        [_displays removeObjectForKey:key];
        _previewOrder=nil;
        uint64_t finalSequence=++display.sequence;
        dispatch_async(_media,^{ AGFrameFields f={key.unsignedIntValue,0,0,0,finalSequence,1}; [self->_framePipe send:f pixels:nil]; });
    } else return nil;
    BOOL visible = NO, shown=NO;
    for (AGApplicationDisplay *d in _displays.allValues) {
        visible=visible || d.preview.wantsFrame;
        shown=shown || (d.preview.superview && !d.preview.hidden);
    }
    if (shown && !_holdingIdleTimer) {
        _previousIdleTimer=UIApplication.sharedApplication.idleTimerDisabled;
        UIApplication.sharedApplication.idleTimerDisabled=YES;
        _holdingIdleTimer=YES;
        if (getenv("AGOV_OVERLAY_HOST")) {
            int (*create)(CFStringRef,uint32_t,CFStringRef,uint32_t *)=dlsym(RTLD_DEFAULT,"IOPMAssertionCreateWithName");
            int status=create ? create(CFSTR("PreventUserIdleDisplaySleep"),255,CFSTR("AGOV visible virtual display"),&_displaySleepAssertion) : -1;
            _hasDisplaySleepAssertion=status==0;
            NSLog(@"[overlay-host] display idle assertion status=0x%x",status);
        }
    } else if (!shown && _holdingIdleTimer) {
        UIApplication.sharedApplication.idleTimerDisabled=_previousIdleTimer;
        _holdingIdleTimer=NO;
        if (_hasDisplaySleepAssertion) {
            int (*release)(uint32_t)=dlsym(RTLD_DEFAULT,"IOPMAssertionRelease");
            if (release) release(_displaySleepAssertion);
            _hasDisplaySleepAssertion=NO;
        }
    }
    if (!visible) { [_refresh invalidate]; _refresh=nil; }
    return @{@"_connectionEpoch":@1};
}

- (void)closeDisplays {
    NSCAssert(NSThread.isMainThread,@"Close displays on the UIKit thread");
    for (NSNumber *identifier in _displays.allKeys) {
        [self perform:@"destroy" parameters:@{@"displayId":identifier} error:NULL];
    }
    [_refresh invalidate];
    _refresh=nil;
}
- (NSDictionary *)request:(NSString *)op parameters:(NSDictionary *)p error:(NSError **)error {
    if (_remote || NSThread.isMainThread) return [self localRequest:op parameters:p error:error];
    return [_controlPipe request:op parameters:p error:error];
}

- (NSDictionary *)localRequest:(NSString *)op parameters:(NSDictionary *)p error:(NSError **)error {
    for (NSString *key in @[@"displayId",@"width",@"height",@"command",@"a",@"b",@"fingerId",@"x",@"y",@"generation"]) {
        if (p[key] && ![p[key] isKindOfClass:NSNumber.class]) return nil;
    }
    BOOL nodeAction = [op isEqual:@"node-action"] || [op isEqual:@"primary-node-action"];
    if (p[@"action"] && ![p[@"action"] isKindOfClass:(nodeAction ? NSString.class : NSNumber.class)]) return nil;
    for (NSString *key in @[@"text",@"bundleId",@"token"]) {
        if (p[key] && ![p[key] isKindOfClass:NSString.class]) return nil;
    }
    __block NSDictionary *result;
    __block NSError *reason=nil;
    // Enable AX services before a newly launched external process initializes
    // its UI. Late initialization can leave that process without an AX tree.
    // This request normally originates on the script/transport thread; do not
    // run the bounded helper startup on UIKit's main thread.
    if ([op isEqual:@"launch"] && [p[@"bundleId"] length] &&
        ![p[@"bundleId"] isEqual:NSBundle.mainBundle.bundleIdentifier] &&
        !NSThread.isMainThread && AXBootstrap) AXBootstrap();
    __block BOOL externalText=NO;
    if ([op isEqual:@"input-text"]) {
        void (^lookup)(void)=^{ externalText=[self->_displays[p[@"displayId"]].content isKindOfClass:AGFrontBoardScene.class]; };
        if(NSThread.isMainThread)lookup();else dispatch_sync(dispatch_get_main_queue(),lookup);
    }
    if (externalText) {
        NSDictionary *source=[self textSourceForDisplay:[p[@"displayId"] intValue]];
        result=[_textInput insertText:p[@"text"] source:source error:&reason];
    } else if ([op isEqual:@"capture-now"]) {
        NSNumber *identifier = p[@"displayId"];
        __block AGApplicationDisplay *display;
        void (^lookup)(void)=^{ if (identifier) display=self->_displays[identifier]; };
        if (NSThread.isMainThread) lookup(); else dispatch_sync(dispatch_get_main_queue(),lookup);
        NSUInteger size=(NSUInteger)display.pixels.width * (NSUInteger)display.pixels.height * 4;
        if (_framePipe.connected && display && [self reserveFrameBytes:size]) {
            void (^capture)(void)=^{
                if (self->_displays[identifier]==display)
                    result=[self capture:display identifier:identifier.intValue];
            };
            if (NSThread.isMainThread) capture(); else dispatch_sync(dispatch_get_main_queue(),capture);
            if (!result) [self releaseFrameBytes:size];
        }
    } else {
        void (^work)(void)=^{result=[self perform:op parameters:p error:&reason];};
        if (NSThread.isMainThread) work(); else dispatch_sync(dispatch_get_main_queue(),work);
    }
    if (!result && error) {
        NSString *message=[NSString stringWithFormat:@"Application display host could not perform %@ for display %@ (bundle %@)",
                           op,p[@"displayId"] ?: @"-",p[@"bundleId"] ?: @"-"];
        *error=reason ?: [NSError errorWithDomain:@"dev.gomaton.display" code:1 userInfo:@{NSLocalizedDescriptionKey:message}];
    }
    return result;
}
@end
