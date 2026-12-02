#import <UIKit/UIKit.h>
@interface AGNativeUI : NSObject
+ (void)createConsole:(int)cid;
+ (void)destroyConsole:(int)cid;
+ (void)showConsole:(int)cid;
+ (void)hideConsole:(int)cid;
+ (BOOL)isConsoleVisible:(int)cid;
+ (void)consoleLog:(int)cid text:(NSString *)text color:(UIColor *)color;
+ (void)consoleClear:(int)cid;
+ (void)setConsolePosition:(int)cid x:(CGFloat)x y:(CGFloat)y;
+ (void)setConsoleSize:(int)cid width:(CGFloat)w height:(CGFloat)h;
+ (void)setConsoleFontSize:(int)cid size:(CGFloat)size;
+ (void)setConsoleBgColor:(int)cid color:(UIColor *)color;
+ (void)createHud:(int)hid;
+ (void)destroyHud:(int)hid;
+ (void)showHud:(int)hid;
+ (void)hideHud:(int)hid;
+ (BOOL)isHudVisible:(int)hid;
+ (void)setHudPosition:(int)hid x1:(CGFloat)x1 y1:(CGFloat)y1 x2:(CGFloat)x2 y2:(CGFloat)y2;
+ (void)setHudBgColor:(int)hid color:(UIColor *)color;
+ (void)setHudFontSize:(int)hid size:(CGFloat)size;
+ (void)setHudText:(int)hid packed:(NSString *)packed;
@end
