#import <Foundation/Foundation.h>

// A per-launch UIKit initialization endpoint; never replaces the system service.
@interface AGApplicationSupportServer : NSObject
@property(nonatomic,readonly,copy) NSString *machName;
@property(nonatomic,readonly) pid_t clientPID;
- (NSDictionary *)diagnostics;
+ (instancetype)startForBundle:(NSString *)bundle sceneID:(NSString *)sceneID
                 configuration:(id)configuration error:(NSError **)error;
- (void)invalidate;
@end
