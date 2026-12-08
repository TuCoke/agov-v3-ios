#import <UIKit/UIKit.h>
#if __has_include("../../runtime/app/text_input.h")
#import "../../runtime/app/text_input.h"
#import "../../runtime/app/keyboard_panel.h"
#else
// The own CLI stages project sources one directory below this example.
#import "../../../runtime/app/text_input.h"
#import "../../../runtime/app/keyboard_panel.h"
#endif
#include <unistd.h>

@interface AGFakeEditor:NSObject
@property(nonatomic) int pid;
@property(nonatomic) uint32_t windowContextId;
@property(nonatomic) NSRange selectedTextRange;
@property(nonatomic,copy) NSString *value;
@property(nonatomic) int calls;
@property(nonatomic) BOOL ignore;
@property(nonatomic,copy) void (^afterInsert)(void);
- (BOOL)hasTextEntry;
- (BOOL)isValid;
- (void)insertText:(NSString *)text;
@end
@implementation AGFakeEditor
- (BOOL)hasTextEntry{return YES;}
- (BOOL)isValid{return YES;}
- (id)uiElement{return self;}
- (void)disableCache{}
- (void)insertText:(NSString *)text {self.calls++;if(!self.ignore){self.value=[self.value stringByReplacingCharactersInRange:self.selectedTextRange withString:text];self.selectedTextRange=NSMakeRange(self.selectedTextRange.location+text.length,0);}if(self.afterInsert)self.afterInsert();}
@end
static NSLock *lock;
static NSMutableDictionary *routes,*editors;
static AGDisplayKeyboardPanel *panel;
static AGDisplayTextInput *input;
static BOOL drift;
static NSDictionary *Source(int display){
 __block NSString *lease=nil;
 void(^read)(void)=^{lease=[[panel leaseForDisplay:display] copy];};
 if(NSThread.isMainThread)read();else dispatch_sync(dispatch_get_main_queue(),read);
 [lock lock];NSMutableDictionary *source=[routes[@(display)] mutableCopy];[lock unlock];
 if(lease)source[@"editorLease"]=lease;
 return source;
}
static NSDictionary *Route(int display,int pid,int context){return @{@"displayId":@(display),@"pid":@(pid),@"contextId":@(context),@"generation":@1,@"sceneId":[NSString stringWithFormat:@"scene-%d",display],@"bundleId":[NSString stringWithFormat:@"test.bundle.%d",display]};}
char *AGRunTextProbe(void){@autoreleasepool{
 if(NSThread.isMainThread)return strdup("{\"error\":\"probe requires script thread\"}");
 lock=[NSLock new];routes=[NSMutableDictionary new];editors=[NSMutableDictionary new];
 routes[@1]=Route(1,101,1001);routes[@2]=Route(2,102,1002);
 AGFakeEditor *a=[AGFakeEditor new];a.pid=101;a.windowContextId=1001;a.value=@"";a.selectedTextRange=NSMakeRange(0,0);
 AGFakeEditor *b=[AGFakeEditor new];b.pid=102;b.windowContextId=1002;b.value=@"";b.selectedTextRange=NSMakeRange(0,0);
 editors[@1]=a;editors[@2]=b;
 input=[[AGDisplayTextInput alloc]initWithSourceProvider:^NSDictionary *(int display){return Source(display);} editorProvider:^id(NSDictionary *source,NSError **error){if(drift){[lock lock];NSMutableDictionary *changed=[routes[@1] mutableCopy];changed[@"generation"]=@3;routes[@1]=changed;[lock unlock];drift=NO;}return editors[source[@"displayId"]];}];
 NSMutableDictionary *results=[NSMutableDictionary new];NSError *error=nil;
 NSDictionary *reply=[input insertText:@"杭州🙂" source:Source(1) error:&error];
 results[@"unicode"]=@(reply && [a.value isEqual:@"杭州🙂"] && a.calls==1 && b.calls==0);
 error=nil;reply=[input insertText:@"B" source:Source(2) error:&error];
 results[@"display-isolation"]=@(reply && [b.value isEqual:@"B"] && [a.value isEqual:@"杭州🙂"]);
 int calls=a.calls;a.windowContextId=9999;error=nil;
 reply=[input insertText:@"wrong-scene" source:Source(1) error:&error];
 results[@"wrong-scene-rejected"]=@(!reply && error && a.calls==calls);a.windowContextId=1001;
 NSDictionary *old=Source(1);[lock lock];NSMutableDictionary *changed=[routes[@1] mutableCopy];changed[@"generation"]=@2;routes[@1]=changed;[lock unlock];error=nil;
 reply=[input insertText:@"old-generation" source:old error:&error];
 results[@"old-generation-rejected"]=@(!reply && error && a.calls==calls);
 a.ignore=YES;error=nil;reply=[input insertText:@"uncertain" source:Source(1) error:&error];
 results[@"unconfirmed-not-retried"]=@(!reply && error && a.calls==calls+1);a.ignore=NO;
 calls=a.calls;drift=YES;error=nil;reply=[input insertText:@"drift" source:Source(1) error:&error];
 results[@"source-change-before-write"]=@(!reply && error && a.calls==calls);
 a.afterInsert=^{[lock lock];NSMutableDictionary *changed=[routes[@1] mutableCopy];changed[@"generation"]=@4;routes[@1]=changed;[lock unlock];};
 error=nil;reply=[input insertText:@"X" source:Source(1) error:&error];
 results[@"source-change-after-write"]=@(!reply && error && a.calls==calls+1);a.afterInsert=nil;
 NSMutableDictionary *leased=[Source(1) mutableCopy];leased[@"editorLease"]=@"expired";calls=a.calls;error=nil;
 reply=[input insertText:@"expired" source:leased error:&error];results[@"expired-keyboard-rejected"]=@(!reply && error && a.calls==calls);
 __block BOOL mainRejected=NO;
 dispatch_sync(dispatch_get_main_queue(),^{NSError *e=nil;NSDictionary *r=[input insertText:@"main" source:Source(1) error:&e];mainRejected=!r && e!=nil;});results[@"main-thread-does-not-block"]=@(mainRejected);
 [lock lock];[routes removeObjectForKey:@2];[lock unlock];calls=b.calls;error=nil;
 reply=[input insertText:@"destroyed" source:Route(2,102,1002) error:&error];results[@"destroyed-display-rejected"]=@(!reply && error && b.calls==calls);
 __block BOOL containerAvailable=NO;
 dispatch_sync(dispatch_get_main_queue(),^{
   for(UIWindow *window in UIApplication.sharedApplication.windows){if([NSStringFromClass(window.class) containsString:@"AGSystemOverlayWindow"] && window.rootViewController.view){
     containerAvailable=YES;panel=[[AGDisplayKeyboardPanel alloc]initWithContainer:window.rootViewController.view input:input previews:^NSArray<UIView *> *{return @[];}];[panel openDisplay:1];break;
   }}
 });
 __block NSDictionary *status=nil;
 for(int n=0;n<50;n++){dispatch_sync(dispatch_get_main_queue(),^{status=[[panel status] copy];});if([status[@"presented"] boolValue] && [status[@"firstResponder"] boolValue] && [status[@"keyboardVisible"] boolValue])break;usleep(100000);}
  __block BOOL sent=NO;
 dispatch_sync(dispatch_get_main_queue(),^{
   NSMutableArray *pending=[NSMutableArray new];
   for(UIWindow *window in UIApplication.sharedApplication.windows)if([NSStringFromClass(window.class) containsString:@"AGSystemOverlayWindow"] && window.rootViewController.view)[pending addObject:window.rootViewController.view];
   UITextView *field=nil;UIButton *button=nil;
   while(pending.count){UIView *view=pending.lastObject;[pending removeLastObject];[pending addObjectsFromArray:view.subviews];if([view.accessibilityIdentifier isEqual:@"agov.vdisplay.text.editor"])field=(UITextView *)view;if([view.accessibilityIdentifier isEqual:@"agov.vdisplay.text.send"])button=(UIButton *)view;}
   if(field && button && field.isFirstResponder){[field insertText:@"键盘🙂"];if(button.enabled){[button sendActionsForControlEvents:UIControlEventTouchUpInside];sent=YES;}}
 });
 for(int n=0;n<30;n++){dispatch_sync(dispatch_get_main_queue(),^{status=[[panel status] copy];});if(![status[@"busy"] boolValue])break;usleep(100000);}
 results[@"manual-composer-routed"]=@(sent && [a.value isEqual:@"杭州🙂X键盘🙂"] && [b.value isEqual:@"B"]);
 results[@"keyboard-status"]=status ?: @{};results[@"container-available"]=@(containerAvailable);
 int failures=0;for(NSString *key in results){if([results[key] isKindOfClass:NSNumber.class] && ![key isEqual:@"container-available"] && ![results[key] boolValue])failures++;}
 results[@"routing-failures"]=@(failures);
 NSData *json=[NSJSONSerialization dataWithJSONObject:results options:NSJSONWritingSortedKeys error:NULL];
 return strdup([[NSString alloc]initWithData:json encoding:NSUTF8StringEncoding].UTF8String);
}}
void AGCloseTextProbe(void){dispatch_sync(dispatch_get_main_queue(),^{[panel closeDisplay:0];panel=nil;});}
// Only return a point inside our own embedded keyboard in our overlay window.
int AGTextProbeKeyPoint(int *x,int *y){__block BOOL found=NO;dispatch_sync(dispatch_get_main_queue(),^{
 for(UIWindow *window in UIApplication.sharedApplication.windows){if(![NSStringFromClass(window.class) containsString:@"AGSystemOverlayWindow"])continue;
  NSMutableArray *pending=[NSMutableArray arrayWithObject:window.rootViewController.view];
  while(pending.count){UIView *view=pending.lastObject;[pending removeLastObject];[pending addObjectsFromArray:view.subviews];
   if([NSStringFromClass(view.class) isEqual:@"UIKeyboard"] && view.window && !view.hidden && !CGRectIsEmpty(view.bounds)){
    CGPoint point=[view convertPoint:CGPointMake(view.bounds.size.width*0.05,view.bounds.size.height*0.12) toView:nil];
    CGFloat scale=UIScreen.mainScreen.scale;*x=(int)round(point.x*scale);*y=(int)round(point.y*scale);found=YES;break;
   }
  }
 }
});return found;}
char *AGTextProbeComposerValue(void){__block NSString *value=nil;dispatch_sync(dispatch_get_main_queue(),^{
 for(UIWindow *window in UIApplication.sharedApplication.windows){if(![NSStringFromClass(window.class) containsString:@"AGSystemOverlayWindow"])continue;
  NSMutableArray *pending=[NSMutableArray arrayWithObject:window.rootViewController.view];
  while(pending.count){UIView *view=pending.lastObject;[pending removeLastObject];[pending addObjectsFromArray:view.subviews];
   if([view.accessibilityIdentifier isEqual:@"agov.vdisplay.text.editor"]){value=[[(UITextView *)view text] copy];break;}
  }
 }
});return strdup((value ?: @"").UTF8String);}
