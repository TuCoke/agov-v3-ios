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
    for (NSString *key in @[@"enabled",@"selected",@"clickable",@"editable",@"checked",@"password",@"scrollable"]) {
        if (!node[key] || CFGetTypeID((__bridge CFTypeRef)node[key]) != CFBooleanGetTypeID()) return NO;
    }
    NSMutableDictionary *click=[@{@"displayId":screen,@"token":snapshot[@"token"],
        @"x":@([node[@"x"] doubleValue]+[node[@"w"] doubleValue]/2),
        @"y":@([node[@"y"] doubleValue]+[node[@"h"] doubleValue]/2)} mutableCopy];
    if (![host request:@"node-click" parameters:click error:NULL]) return NO;
    if (@available(iOS 14.0,*)) { if (taps!=1) return NO; }
    if (![host request:@"launch" parameters:launch error:NULL]) return NO;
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
