#import <Foundation/Foundation.h>

// v3 local control channel. Both endpoints are created together by the App.
typedef NSDictionary *(^AGHostRequest)(NSString *, NSDictionary *, NSError **);
@interface AGControlPipe : NSObject
// Takes ownership of a connected Unix stream.
- (instancetype)initWithConnectedFD:(int)fd;
+ (void)serveConnectedFD:(int)fd handler:(AGHostRequest)handler;
- (instancetype)initWithHandler:(AGHostRequest)handler;
@property(nonatomic,readonly) BOOL connected;
- (void)invalidate;
- (NSDictionary *)request:(NSString *)operation parameters:(NSDictionary *)parameters error:(NSError **)error;
@end
