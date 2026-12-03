#import <UIKit/UIKit.h>
#import "host.h"

// The factory creates independent content owned by the embedding application.
@interface AGApplicationDisplayHost : NSObject <AGVirtualDisplayHost>
- (instancetype)initWithContainer:(UIView *)container
                          factory:(UIViewController *(^)(NSString *bundleID))factory;
- (instancetype)initWithContainer:(UIView *)container factory:(UIViewController *(^)(NSString *))factory
                    remoteMediaFD:(int)fd;
- (void)closeDisplays;
@end
