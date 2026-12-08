#import <UIKit/UIKit.h>
#if __has_include("../../sdk/internal/vdisplayhost/host.h")
#import "../../sdk/internal/vdisplayhost/host.h"
#else
#import "../../../sdk/internal/vdisplayhost/host.h"
#endif
#include <stdlib.h>
static UIView *Find(NSString *identifier){NSMutableArray *pending=[NSMutableArray new];for(UIWindow *w in UIApplication.sharedApplication.windows)if([NSStringFromClass(w.class) containsString:@"AGSystemOverlayWindow"] && w.rootViewController.view)[pending addObject:w.rootViewController.view];while(pending.count){UIView *v=pending.lastObject;[pending removeLastObject];if([v.accessibilityIdentifier isEqual:identifier])return v;[pending addObjectsFromArray:v.subviews];}return nil;}
int AGOpenKeyboard(int display){__block BOOL sent=NO;dispatch_sync(dispatch_get_main_queue(),^{UIButton *button=(UIButton *)Find([NSString stringWithFormat:@"agov.preview.keyboard.%d",display]);if([button isKindOfClass:UIButton.class] && !button.hidden){[button sendActionsForControlEvents:UIControlEventTouchUpInside];sent=YES;}});return sent;}
char *AGKeyboardStatus(int display){char *error=NULL;char parameters[64];snprintf(parameters,sizeof(parameters),"{\"displayId\":%d}",display);char *result=BridgeVdisplayRequest("keyboard-status",parameters,&error);if(error)free(error);return result;}
int AGSendComposer(void){__block BOOL sent=NO;dispatch_sync(dispatch_get_main_queue(),^{UITextView *field=(UITextView *)Find(@"agov.vdisplay.text.editor");UIButton *button=(UIButton *)Find(@"agov.vdisplay.text.send");if([field isKindOfClass:UITextView.class] && field.isFirstResponder && [button isKindOfClass:UIButton.class]){[field insertText:@"测试"];if(button.enabled){[button sendActionsForControlEvents:UIControlEventTouchUpInside];sent=YES;}}});return sent;}
