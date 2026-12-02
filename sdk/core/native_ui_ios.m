#import "native_ui.h"

static NSMutableDictionary *overlays;

// All window and text state is confined to the main thread.
static void onMain(dispatch_block_t work) {
    if (NSThread.isMainThread) work();
    else dispatch_sync(dispatch_get_main_queue(), work);
}

static UIWindow *windowFor(NSString *key, BOOL create) {
    UIWindow *window = overlays[key];
    if (window || !create) return window;
    UIWindowScene *scene = nil;
    for (UIScene *candidate in UIApplication.sharedApplication.connectedScenes) {
        if ([candidate isKindOfClass:UIWindowScene.class] && candidate.activationState == UISceneActivationStateForegroundActive) {
            scene = (UIWindowScene *)candidate;
            break;
        }
    }
    window = scene ? [[UIWindow alloc] initWithWindowScene:scene] : [[UIWindow alloc] initWithFrame:CGRectZero];
    window.frame = CGRectMake(12, 48, 240, 120);
    window.windowLevel = UIWindowLevelAlert + 1;
    window.userInteractionEnabled = NO;
    window.backgroundColor = UIColor.clearColor;
    window.rootViewController = [[[UIViewController alloc] init] autorelease];
    UITextView *text = [[[UITextView alloc] initWithFrame:window.bounds] autorelease];
    text.tag = 1;
    text.autoresizingMask = UIViewAutoresizingFlexibleWidth | UIViewAutoresizingFlexibleHeight;
    text.backgroundColor = [UIColor colorWithWhite:0 alpha:0.65];
    text.textColor = UIColor.whiteColor;
    text.font = [UIFont systemFontOfSize:14];
    [window.rootViewController.view addSubview:text];
    if (!overlays) overlays = [NSMutableDictionary new];
    overlays[key] = window;
    [window release];
    return window;
}

static NSString *overlayKey(BOOL hud, int identifier) {
    return [NSString stringWithFormat:@"%@-%d",hud ? @"hud" : @"console",identifier];
}
static void edit(BOOL hud,int identifier,void (^work)(UIWindow *, UITextView *)) {
    onMain(^{
        UIWindow *window=windowFor(overlayKey(hud,identifier),NO);
        if (window) work(window,(UITextView *)[window.rootViewController.view viewWithTag:1]);
    });
}
static void destroy(BOOL hud,int identifier) {
    onMain(^{
        NSString *key=overlayKey(hud,identifier);
        [windowFor(key,NO) setHidden:YES];
        [overlays removeObjectForKey:key];
    });
}
static BOOL visible(BOOL hud,int identifier) {
    __block BOOL result=NO;
    edit(hud,identifier,^(UIWindow *w,UITextView *v){result=!w.hidden;});
    return result;
}

@implementation AGNativeUI
+ (void)createConsole:(int)i { onMain(^{ windowFor(overlayKey(NO,i),YES); }); }
+ (void)createHud:(int)i { onMain(^{ windowFor(overlayKey(YES,i),YES); }); }
+ (void)destroyConsole:(int)i { destroy(NO,i); }
+ (void)destroyHud:(int)i { destroy(YES,i); }
+ (void)showConsole:(int)i { edit(NO,i,^(UIWindow *w,UITextView *v){w.hidden=NO;}); }
+ (void)showHud:(int)i { edit(YES,i,^(UIWindow *w,UITextView *v){w.hidden=NO;}); }
+ (void)hideConsole:(int)i { edit(NO,i,^(UIWindow *w,UITextView *v){w.hidden=YES;}); }
+ (void)hideHud:(int)i { edit(YES,i,^(UIWindow *w,UITextView *v){w.hidden=YES;}); }
+ (BOOL)isConsoleVisible:(int)i { return visible(NO,i); }
+ (BOOL)isHudVisible:(int)i { return visible(YES,i); }
+ (void)setConsolePosition:(int)i x:(CGFloat)x y:(CGFloat)y {
    edit(NO,i,^(UIWindow *w,UITextView *v){CGRect f=w.frame; f.origin=CGPointMake(x,y); w.frame=f;});
}
+ (void)setConsoleSize:(int)i width:(CGFloat)b height:(CGFloat)h {
    edit(NO,i,^(UIWindow *w,UITextView *v){CGRect f=w.frame; f.size=CGSizeMake(b,h); w.frame=f;});
}
+ (void)setHudPosition:(int)i x1:(CGFloat)x y1:(CGFloat)y x2:(CGFloat)b y2:(CGFloat)t {
    edit(YES,i,^(UIWindow *w,UITextView *v){w.frame=CGRectMake(x,y,MAX(0,b-x),MAX(0,t-y));});
}
+ (void)setConsoleFontSize:(int)i size:(CGFloat)s {edit(NO,i,^(UIWindow *w,UITextView *v){v.font=[UIFont systemFontOfSize:s];});}
+ (void)setHudFontSize:(int)i size:(CGFloat)s {edit(YES,i,^(UIWindow *w,UITextView *v){v.font=[UIFont systemFontOfSize:s];});}
+ (void)setConsoleBgColor:(int)i color:(UIColor *)c {edit(NO,i,^(UIWindow *w,UITextView *v){v.backgroundColor=c;});}
+ (void)setHudBgColor:(int)i color:(UIColor *)c {edit(YES,i,^(UIWindow *w,UITextView *v){v.backgroundColor=c;});}
+ (void)consoleClear:(int)i {edit(NO,i,^(UIWindow *w,UITextView *v){v.text=@"";});}
+ (void)consoleLog:(int)i text:(NSString *)text color:(UIColor *)color {
    edit(NO,i,^(UIWindow *w,UITextView *v){
        NSDictionary *attributes=@{NSForegroundColorAttributeName:color,NSFontAttributeName:v.font ?: [UIFont systemFontOfSize:14]};
        [v.textStorage appendAttributedString:[[[NSAttributedString alloc] initWithString:[text stringByAppendingString:@"\n"] attributes:attributes] autorelease]];
        [v scrollRangeToVisible:NSMakeRange(v.textStorage.length,0)];
    });
}
+ (void)setHudText:(int)i packed:(NSString *)packed {
    edit(YES,i,^(UIWindow *w,UITextView *v){
        UIFont *font=v.font ?: [UIFont systemFontOfSize:14];
        NSMutableAttributedString *result=[[[NSMutableAttributedString alloc] initWithString:@""] autorelease];
        for (NSString *row in [packed componentsSeparatedByString:@"\x1e"]) {
            NSRange sep=[row rangeOfString:@"\x1f"];
            if (sep.location==NSNotFound) continue;
            NSString *hex=[[row substringToIndex:sep.location] stringByTrimmingCharactersInSet:[NSCharacterSet characterSetWithCharactersInString:@"#"]];
            unsigned rgb=0xffffff;
            [[NSScanner scannerWithString:hex] scanHexInt:&rgb];
            CGFloat alpha=1;
            if (hex.length==8) {alpha=(rgb&255)/255.; rgb>>=8;}
            UIColor *c=[UIColor colorWithRed:((rgb>>16)&255)/255. green:((rgb>>8)&255)/255. blue:(rgb&255)/255. alpha:alpha];
            NSString *value=[row substringFromIndex:NSMaxRange(sep)];
            if(result.length) value=[@"\n" stringByAppendingString:value];
            [result appendAttributedString:[[[NSAttributedString alloc] initWithString:value attributes:@{NSForegroundColorAttributeName:c,NSFontAttributeName:font}] autorelease]];
        }
        v.attributedText=result;
    });
}
@end
