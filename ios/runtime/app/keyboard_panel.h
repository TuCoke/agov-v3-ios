#import <UIKit/UIKit.h>
@class AGDisplayTextInput;
@interface AGDisplayKeyboardPanel : NSObject
- (instancetype)initWithContainer:(UIView *)container input:(AGDisplayTextInput *)input previews:(NSArray<UIView *> *(^)(void))previews;
- (void)openDisplay:(int)display;
- (void)closeDisplay:(int)display; // zero closes any active editor
- (NSString *)leaseForDisplay:(int)display;
- (NSDictionary *)status;
@end
