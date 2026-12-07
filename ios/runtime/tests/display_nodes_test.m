#import "../app/display_host.h"

// Invoke on the main thread of a UIKit test host with a bundle identifier.
BOOL AGTestDisplayNodeRouting(void) {
    __block NSUInteger taps=0;
    UIView *container=[UIView new];
    AGApplicationDisplayHost *host=[[AGApplicationDisplayHost alloc] initWithContainer:container factory:^UIViewController *(NSString *bundle) {
        UIViewController *page=[UIViewController new];
        UIButton *button=[UIButton buttonWithType:UIButtonTypeSystem];
        button.frame=CGRectMake(20,40,100,50);
        button.accessibilityIdentifier=@"counter";
        if (@available(iOS 14.0,*)) {
            [button addAction:[UIAction actionWithHandler:^(UIAction *action){ taps++; }] forControlEvents:UIControlEventTouchUpInside];
        }
        [page.view addSubview:button];
        return page;
    }];
    NSNumber *screen=[host request:@"create" parameters:@{@"width":@320,@"height":@480} error:NULL][@"displayId"];
    NSString *bundle=NSBundle.mainBundle.bundleIdentifier;
    if (!screen || !bundle) return NO;
    NSDictionary *launch=@{@"displayId":screen,@"bundleId":bundle};
    if (![host request:@"launch" parameters:launch error:NULL]) return NO;
    NSDictionary *snapshot=[host request:@"nodes" parameters:@{@"displayId":screen} error:NULL];
    NSArray *matches=[snapshot[@"nodes"] filteredArrayUsingPredicate:[NSPredicate predicateWithFormat:@"id == %@",@"counter"]];
    if (matches.count!=1 || !snapshot[@"token"]) return NO;
    NSDictionary *node=matches.firstObject;
    NSDictionary *valid=@{@"displayId":screen,@"token":snapshot[@"token"],
                          @"nodeKey":node[@"nodeKey"],@"action":@"valid"};
    if (![host request:@"node-action" parameters:valid error:NULL]) return NO;
    NSError *foreignError=nil;
    if ([host request:@"launch" parameters:@{@"displayId":screen,@"bundleId":@"com.tencent.xin"} error:&foreignError] ||
        ![foreignError.localizedDescription containsString:@"com.tencent.xin"]) return NO;
    NSDictionary *afterRejection=[host request:@"nodes" parameters:@{@"displayId":screen} error:NULL];
    if (![afterRejection[@"token"] isEqual:snapshot[@"token"]]) return NO;
    for (NSString *key in @[@"visible",@"multiLine",@"toggle",@"enabled",@"selected",@"clickable",@"editable",@"checked",@"password",@"scrollable"]) {
        if (!node[key] || CFGetTypeID((__bridge CFTypeRef)node[key]) != CFBooleanGetTypeID()) return NO;
    }
    NSMutableDictionary *click=[@{@"displayId":screen,@"token":snapshot[@"token"],
        @"x":@([node[@"x"] doubleValue]+[node[@"w"] doubleValue]/2),
        @"y":@([node[@"y"] doubleValue]+[node[@"h"] doubleValue]/2)} mutableCopy];
    if (![host request:@"node-click" parameters:click error:NULL]) return NO;
    if (@available(iOS 14.0,*)) { if (taps!=1) return NO; }
    NSDictionary *down=@{@"displayId":screen,@"fingerId":@1,@"action":@0,@"x":@60,@"y":@65};
    NSDictionary *upOutside=@{@"displayId":screen,@"fingerId":@1,@"action":@1,@"x":@200,@"y":@65};
    if (![host request:@"touch" parameters:down error:NULL] ||
        ![host request:@"touch" parameters:upOutside error:NULL]) return NO;
    if (@available(iOS 14.0,*)) { if (taps!=1) return NO; }
    NSDictionary *preview=[host request:@"preview-image" parameters:@{@"displayId":screen} error:NULL];
    if (![preview[@"displayId"] isEqual:screen] || ![preview[@"token"] isEqual:snapshot[@"token"]]) return NO;
    NSString *jpeg=preview[@"jpeg"];
    NSData *bytes=jpeg ? [[NSData alloc] initWithBase64EncodedString:jpeg options:0] : nil;
    UIImage *thumbnail=bytes ? [UIImage imageWithData:bytes] : nil;
    if (!thumbnail || thumbnail.size.width!=320 || thumbnail.size.height!=480) return NO;
    if (![host request:@"preview" parameters:@{@"displayId":screen,@"command":@1} error:NULL]) return NO;
    UIView *panel=container.subviews.lastObject;
    if (!panel || panel.hidden || ![[host request:@"launch" parameters:launch error:NULL][@"sourceReused"] boolValue]) return NO;
    if (panel.superview!=container || panel.hidden) return NO;
    NSMutableDictionary *oldTouch=[down mutableCopy];
    oldTouch[@"token"]=preview[@"token"];
    if ([host request:@"touch" parameters:oldTouch error:NULL]) return NO;
    if ([host request:@"node-click" parameters:click error:NULL]) return NO;
    if (@available(iOS 14.0,*)) { if (taps!=1) return NO; }
    NSString *fresh=[host request:@"nodes" parameters:@{@"displayId":screen} error:NULL][@"token"];
    if (!fresh || [fresh isEqual:click[@"token"]]) return NO;
    click[@"token"]=fresh;
    if (![host request:@"node-click" parameters:click error:NULL]) return NO;
    [host closeDisplays];
    if (@available(iOS 14.0,*)) { return taps==2; }
    return YES;
}
