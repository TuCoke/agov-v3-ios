#import <UIKit/UIKit.h>
@class AGDisplayPreview;
BOOL AGPrepareVirtualDigitizer(NSError **error);
BOOL AGVirtualTouch(AGDisplayPreview *preview,int display,int action,int finger,int x,int y,NSError **error);
void AGCancelVirtualTouches(int display);
