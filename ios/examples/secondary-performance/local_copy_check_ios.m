#import <UIKit/UIKit.h>
#import <objc/message.h>
#include <sys/socket.h>
#include <unistd.h>
#include <string.h>
@interface AGPerfPreviewClock : NSObject
@property(nonatomic) double timestamp;
@property(nonatomic) double targetTimestamp;
@end
@implementation AGPerfPreviewClock
@end
@interface AGPerfCounterPreview : NSObject
@property(nonatomic) int frames;
@end
@implementation AGPerfCounterPreview
- (id)window{return self;}
- (BOOL)wantsFrame{return YES;}
- (void)presentImage:(CGImageRef)image{if(image)self.frames++;}
@end
// Exercise the actual host methods against the retained old UIImage path.
int ag_perf_local_copy_check(void) {
    __block int result=0;
    void (^check)(void)=^{ @autoreleasepool {
        Class displayClass=NSClassFromString(@"AGApplicationDisplay"),hostClass=NSClassFromString(@"AGApplicationDisplayHost");
        if(!displayClass||!hostClass){result=1;return;}
        id host=[hostClass new],display=[displayClass new];
        UIViewController *controller=[UIViewController new];
        UIView *view=[[UIView alloc] initWithFrame:CGRectMake(0,0,96,64)];
        view.backgroundColor=UIColor.blackColor;
        for(int i=0;i<9;i++){
            CALayer *layer=[CALayer layer];
            layer.frame=CGRectMake(i*7,i*3,21,17);
            layer.backgroundColor=[UIColor colorWithRed:i/9.0 green:0.3 blue:0.7 alpha:(i+1)/10.0].CGColor;
            [view.layer addSublayer:layer];
        }
        controller.view=view;
        [display setValue:controller forKey:@"content"];
        [display setValue:@1 forKey:@"scale"];
        [display setValue:@3 forKey:@"generation"];
        [host setValue:[NSMutableDictionary dictionaryWithObject:display forKey:@7] forKey:@"displays"];
        for(int size=0;size<3&&!result;size++){
            int w=(int[]){96,192,53}[size],h=(int[]){64,128,87}[size];
            [display setValue:[NSValue valueWithCGSize:CGSizeMake(w,h)] forKey:@"pixels"];
            UIImage *image=((id(*)(id,SEL,id))objc_msgSend)(host,NSSelectorFromString(@"render:"),display);
            for(int bgra=0;bgra<2&&!result;bgra++){
                NSMutableData *old=[NSMutableData dataWithLength:w*h*4],*next=[NSMutableData dataWithLength:w*h*4];
                CGColorSpaceRef rgb=CGColorSpaceCreateDeviceRGB();
                CGBitmapInfo format=bgra ? kCGImageAlphaNoneSkipFirst|kCGBitmapByteOrder32Little : kCGImageAlphaNoneSkipLast|kCGBitmapByteOrder32Big;
                CGContextRef c=CGBitmapContextCreate(old.mutableBytes,w,h,8,w*4,rgb,format);
                if(!image||!c){result=2;if(c)CGContextRelease(c);CGColorSpaceRelease(rgb);break;}
                CGContextDrawImage(c,CGRectMake(0,0,w,h),image.CGImage);
                CGContextRelease(c);CGColorSpaceRelease(rgb);
                uint8_t *p=old.mutableBytes;for(int i=3;i<w*h*4;i+=4)p[i]=255;
                BOOL ok=((BOOL(*)(id,SEL,id,void*,BOOL))objc_msgSend)(host,NSSelectorFromString(@"copyPixels:into:bgra:"),display,next.mutableBytes,bgra);
                if(!ok||![old isEqualToData:next])result=10+size*2+bgra;
                if(!bgra && !result){
                    for(int region=0;region<3&&!result;region++){
                        int rw=13,rh=11,x=(int[]){0,w/3,w-rw}[region],y=(int[]){0,h/5,h-rh}[region];
                        NSMutableData *roi=[NSMutableData dataWithLength:rw*rh*4];
                        int status=((int(*)(id,SEL,int,uint64_t,int,int,int,int,int,int,void*))objc_msgSend)(host,NSSelectorFromString(@"copyDisplayROI:generation:width:height:x:y:regionWidth:regionHeight:into:"),7,3,w,h,x,y,rw,rh,roi.mutableBytes);
                        if(status){result=30+size*3+region;break;}
                        for(int row=0;row<rh;row++)if(memcmp((uint8_t*)old.bytes+((y+row)*w+x)*4,(uint8_t*)roi.bytes+row*rw*4,rw*4)){result=50+size*3+region;break;}
                    }
                }
            }
        }
#if !__has_feature(objc_arc)
        [host release];[display release];[controller release];[view release];
#endif
    }};
    if(NSThread.isMainThread)check();else dispatch_sync(dispatch_get_main_queue(),check);
    return result;
}

int ag_perf_surface_budget_check(void) {
    __block int result=0;
    void (^check)(void)=^{
        Class cls=NSClassFromString(@"AGCaptureSurface");
        if(!cls){result=1;return;}
        id (^acquire)(void)=^id{return ((id(*)(id,SEL,CGSize))objc_msgSend)(cls,NSSelectorFromString(@"forPixels:"),CGSizeMake(1024,1024));};
        @autoreleasepool {
            NSMutableArray *leases=[NSMutableArray new];NSUInteger total=0;
            for(int i=0;i<40;i++){
                id item=acquire();if(!item)break;
                total+=[[item valueForKey:@"bytes"] unsignedLongLongValue];[leases addObject:item];
            }
            if(!leases.count||leases.count>16||total>64u*1024*1024||acquire())result=2;
            id large=((id(*)(id,SEL,CGSize))objc_msgSend)(cls,NSSelectorFromString(@"forPixels:"),CGSizeMake(4096,4096));
            if(large)result=3;
#if !__has_feature(objc_arc)
            [leases release];
#endif
        }
        @autoreleasepool {if(!acquire())result=4;}
    };
    if(NSThread.isMainThread)check();else dispatch_sync(dispatch_get_main_queue(),check);
    return result;
}

int ag_perf_media_timeout_check(void) {
    int pair[2];if(socketpair(AF_UNIX,SOCK_STREAM,0,pair))return 1;
    int bytes=4096;setsockopt(pair[0],SOL_SOCKET,SO_SNDBUF,&bytes,sizeof(bytes));
    id writer=((id(*)(id,SEL,int))objc_msgSend)([NSClassFromString(@"AGFramePipe") alloc],@selector(initWithWriterFD:),pair[0]);
    if(!writer){close(pair[0]);close(pair[1]);return 2;}
    // Watchdog closes the peer if the timeout implementation regresses.
    __block int peer=pair[1];
    NSObject *guard=[NSObject new];
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW,5*NSEC_PER_SEC),dispatch_get_global_queue(QOS_CLASS_DEFAULT,0),^{@synchronized(guard){if(peer>=0){close(peer);peer=-1;}}});
    double started=NSProcessInfo.processInfo.systemUptime;
    for(int i=0;i<100000 && [[writer valueForKey:@"connected"] boolValue];i++)
        ((void(*)(id,SEL,int,int,int,int))objc_msgSend)(writer,NSSelectorFromString(@"sendTouch:action:x:y:"),1,0,20,20);
    double elapsed=NSProcessInfo.processInfo.systemUptime-started;
    BOOL disconnected=![[writer valueForKey:@"connected"] boolValue];
    @synchronized(guard){if(peer>=0){close(peer);peer=-1;}}
#if !__has_feature(objc_arc)
    [writer release];[guard release];
#endif
    return disconnected && elapsed>=2.5 && elapsed<4.5 ? 0 : 3;
}
extern void *agov_avc_create(int,int,int);
extern int agov_avc_frame(void*,const uint8_t*,size_t,int,int,int64_t,int);
extern void agov_avc_abort(void*);
int ag_perf_encoder_abort_check(void){
    uint8_t pixels[64*96*4];memset(pixels,255,sizeof(pixels));
    for(int i=0;i<20;i++){
        void *session=agov_avc_create(64,96,100000);if(!session)return 1;
        int status=agov_avc_frame(session,pixels,64*4,64,96,0,1);
        agov_avc_abort(session);if(status)return 2;
    }
    return 0;
}
int ag_perf_preview_schedule_check(void){
 __block int result=0;
 void (^check)(void)=^{@autoreleasepool{
  id host=[NSClassFromString(@"AGApplicationDisplayHost") new];
  NSMutableDictionary *displays=[NSMutableDictionary dictionary];
  NSMutableArray *previews=[NSMutableArray array];
  for(int i=0;i<5;i++){
   id display=[NSClassFromString(@"AGApplicationDisplay") new];UIViewController *content=[UIViewController new];
   UIView *sourceView=[[UIView alloc] initWithFrame:CGRectMake(0,0,32,48)];content.view=sourceView;
   [display setValue:content forKey:@"content"];[display setValue:@1 forKey:@"scale"];[display setValue:[NSValue valueWithCGSize:CGSizeMake(32,48)] forKey:@"pixels"];
   AGPerfCounterPreview *preview=[AGPerfCounterPreview new];[display setValue:preview forKey:@"preview"];displays[@(i+1)]=display;[previews addObject:preview];
#if !__has_feature(objc_arc)
   [display release];[sourceView release];[content release];[preview release];
#endif
  }
  [host setValue:displays forKey:@"displays"];AGPerfPreviewClock *clock=[AGPerfPreviewClock new];int previous=0;
  for(int tick=0;tick<60;tick++){
   clock.timestamp=10+tick/60.0;clock.targetTimestamp=clock.timestamp+1.0/60;
   ((void(*)(id,SEL,id))objc_msgSend)(host,NSSelectorFromString(@"refreshVisibleDisplays:"),clock);
   int total=0;for(AGPerfCounterPreview *p in previews)total+=p.frames;
   if(total-previous>2){result=1;break;}previous=total;
  }
  for(AGPerfCounterPreview *p in previews)if(p.frames!=15){NSLog(@"[PREVIEW-SCHEDULE-FAIL] got=%d expected=15",p.frames);result=2;}
#if !__has_feature(objc_arc)
  [clock release];[host release];
#endif
 }};
 if(NSThread.isMainThread)check();else dispatch_sync(dispatch_get_main_queue(),check);return result;
}
extern CGImageRef AGCopyScreenImage(int,int,NSString**);
extern void AGInvalidateCaptureImage(void);
extern void AGReleaseCaptureSurface(void);
extern void AGMainCaptureStats(uint64_t*,uint64_t*);
int ag_perf_main_cache_check(void){
 __block int result=0;
 void (^check)(void)=^{@autoreleasepool{
  CGSize size=UIScreen.mainScreen.nativeBounds.size;NSString *failure=nil;uint64_t r0=0,h0=0,r1=0,h1=0;
  AGReleaseCaptureSurface();AGMainCaptureStats(&r0,&h0);
  CGImageRef a=AGCopyScreenImage(size.width,size.height,&failure);
  CGImageRef b=AGCopyScreenImage(size.width,size.height,&failure);
  if(!a||!b){result=1;if(a)CGImageRelease(a);if(b)CGImageRelease(b);return;}
  if(a!=b)result=2;
  CFDataRef before=CGDataProviderCopyData(CGImageGetDataProvider(a));
  AGInvalidateCaptureImage();CGImageRef c=AGCopyScreenImage(size.width,size.height,&failure);
  if(!c||c==a)result=3;
  AGReleaseCaptureSurface();
  CFDataRef after=CGDataProviderCopyData(CGImageGetDataProvider(a));
  if(!before||!after||!CFEqual(before,after))result=4;
  AGMainCaptureStats(&r1,&h1);if(r1-r0!=2||h1-h0!=1)result=5;
  if(before)CFRelease(before);if(after)CFRelease(after);CGImageRelease(a);CGImageRelease(b);if(c)CGImageRelease(c);
 }};
 if(NSThread.isMainThread)check();else dispatch_sync(dispatch_get_main_queue(),check);return result;
}
