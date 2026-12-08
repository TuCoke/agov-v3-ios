//go:build ios

// iOS uiacc: serialize one foreground snapshot into the existing Go row format.
// Native snapshot/parser revision: 20261208-r2 reference AX timeout policy.
#include "axcore.h"
#include "axcore.inc"
#include "ax_snapshot.inc"
#import <stdlib.h>

static NSString *ax_decode_traits(uint64_t t) {
    if (t == 0) return @"None";
    NSMutableArray *parts = [NSMutableArray array];
    struct { uint64_t bit; const char *name; } table[] = {
        {0x1ULL,         "Button"},
        {0x2ULL,         "Link"},
        {0x4ULL,         "Image"},
        {0x8ULL,         "Selected"},
        {0x10ULL,        "PlaysSound"},
        {0x20ULL,        "KeyboardKey"},
        {0x40ULL,        "StaticText"},
        {0x80ULL,        "SummaryElement"},
        {0x100ULL,       "NotEnabled"},
        {0x200ULL,       "UpdatesFrequently"},
        {0x400ULL,       "SearchField"},
        {0x800ULL,       "StartsMediaSession"},
        {0x1000ULL,      "Adjustable"},
        {0x2000ULL,      "AllowsDirectInteraction"},
        {0x4000ULL,      "CausesPageTurn"},
        {0x8000ULL,      "TabBar"},
        {0x10000ULL,     "Header"},
        {0x20000ULL,     "WebContent"},
        {0x40000ULL,     "TextEntry"},
        {0x80000ULL,     "PickerElement"},
        {0x100000ULL,    "RadioButton"},
        {0x200000ULL,    "IsEditing"},
        {0x400000ULL,    "LaunchIcon"},
        {0x800000ULL,    "StatusBarElement"},
        {0x1000000ULL,   "Secure"},
        {0x2000000ULL,   "Toggle"},
        {0x4000000ULL,   "Menu"},
        {0x8000000ULL,   "MenuItem"},
        {0x10000000ULL,  "PopupButton"},
        {0x20000000ULL,  "DisclosureTriangle"},
        {0x40000000ULL,  "SwitchButton"},
        {0x80000000ULL,  "Tab"},
        {0x100000000ULL, "Backspace"},
        {0x200000000ULL, "SupportsZoom"},
    };
    uint64_t covered = 0;
    for (size_t i = 0; i < sizeof(table)/sizeof(table[0]); i++) {
        if (t & table[i].bit) {
            [parts addObject:@(table[i].name)];
            covered |= table[i].bit;
        }
    }
    uint64_t rest = t & ~covered;
    if (rest) [parts addObject:[NSString stringWithFormat:@"0x%llx", rest]];
    return [parts componentsJoinedByString:@"|"];
}

// ---------------------------------------------------------------------
// snapshot → 行集合
// ---------------------------------------------------------------------

// 从 AX 属性字典（键为 AXK_*）构造一个 row。
// 仅转换快照中已有的值，不向系统补查。
static NSDictionary *ax_row_from_attrs(NSDictionary *attrs,
                                       CGRect parentFrame,
                                       int    idxInParent,
                                       int    childCount,
                                       CGFloat scale,
                                       CGRect screenPt,
                                       CGRect *outFrame) {
    if (![attrs isKindOfClass:[NSDictionary class]]) return nil;

    NSString *label  = ax_stringify(attrs[@(AXK_LABEL)]);
    NSString *value  = ax_stringify(attrs[@(AXK_VALUE)]);
    NSString *role   = ax_stringify(attrs[@(AXK_ROLE)]);
    NSString *ident  = ax_stringify(attrs[@(AXK_IDENT)]);
    NSString *bundle = ax_stringify(attrs[@(AXK_BUNDLE)]);
    NSString *class2 = ax_stringify(attrs[@(AXK_CLASS2)]);
    CGRect   thisFrame = ax_parse_frame_value(attrs[@(AXK_FRAME)]);
    id traitAttr = attrs[@(AXK_TRAITS)], enabledAttr = attrs[@(AXK_ENABLED)];
    uint64_t traits = [traitAttr isKindOfClass:NSNumber.class] ? [traitAttr unsignedLongLongValue] : 0;
    BOOL enabled = [enabledAttr isKindOfClass:NSNumber.class] && [enabledAttr boolValue];

    if (outFrame) *outFrame = thisFrame;

    // AX application/window containers can have no frame while their children
    // have valid geometry. Keep the structural row so aguiRows still descends
    // into that subtree, as the reference implementation does. Visibility is
    // a row property below, not a condition for discarding descendants.
    if (!isfinite(thisFrame.origin.x) || !isfinite(thisFrame.origin.y) ||
        !isfinite(thisFrame.size.width) || !isfinite(thisFrame.size.height) ||
        fabs(thisFrame.origin.x) > 1e7 || fabs(thisFrame.origin.y) > 1e7 ||
        thisFrame.size.width > 1e7 || thisFrame.size.height > 1e7 ||
        CGRectIsEmpty(thisFrame)) thisFrame=CGRectZero;

    BOOL isButton = ax_is_button(traits, role, class2);
    BOOL isSelected   = (traits & 0x8ULL)     != 0;
    BOOL isNotEnabled = (traits & 0x100ULL)   != 0;
    BOOL isHeader     = (traits & 0x10000ULL) != 0;
    BOOL isAdjustable = (traits & 0x1000ULL)  != 0;
    BOOL isTextEntry  = (traits & 0x40000ULL) != 0;
    BOOL isStatusBar  = (traits & 0x800000ULL)!= 0;
    BOOL isSecure     = (traits & 0x1000000ULL)!= 0;
    BOOL isToggle     = (traits & 0x2000000ULL)!= 0;

    // scrollable：iOS 没有 AX flag，改用 class 名后缀推断。
    NSString *roleL = role ? role : @"";
    NSString *clL   = class2 ? class2 : @"";
    BOOL (^endsWithAny)(NSString *) = ^BOOL(NSString *s) {
        return [s hasSuffix:@"ScrollView"]     ||
               [s hasSuffix:@"TableView"]      ||
               [s hasSuffix:@"CollectionView"] ||
               [s hasSuffix:@"WebView"];
    };
    BOOL isScrollable = endsWithAny(roleL) || endsWithAny(clL);

    // checked：iOS 16+ UISwitch 不再设老 Toggle trait，改成 bit53。
    BOOL isSwitchLike =
        isToggle ||
        ((traits & 0x20000000000000ULL) != 0) ||
        ([roleL rangeOfString:@"Switch"].location != NSNotFound) ||
        ([clL   rangeOfString:@"Switch"].location != NSNotFound);
    BOOL isChecked = NO;
    if (isSwitchLike && value.length) {
        isChecked = [value isEqualToString:@"1"] ||
                    [value caseInsensitiveCompare:@"on"] == NSOrderedSame;
    }

    CGRect bp = CGRectZero;
    if (parentFrame.size.width > 0 || parentFrame.size.height > 0) {
        bp = CGRectMake(thisFrame.origin.x - parentFrame.origin.x,
                        thisFrame.origin.y - parentFrame.origin.y,
                        thisFrame.size.width,
                        thisFrame.size.height);
    }

    // 坐标在这里就乘 scale 转成渲染像素，Go 侧拿到即可直接用。
    float x  = thisFrame.origin.x    * scale;
    float y  = thisFrame.origin.y    * scale;
    float w  = thisFrame.size.width  * scale;
    float h  = thisFrame.size.height * scale;
    float bx = bp.origin.x    * scale;
    float by = bp.origin.y    * scale;
    float bw = bp.size.width  * scale;
    float bh = bp.size.height * scale;

    return @{
        @"x":      @(x),
        @"y":      @(y),
        @"w":      @(w),
        @"h":      @(h),
        @"bpx":    @(bx),
        @"bpy":    @(by),
        @"bpw":    @(bw),
        @"bph":    @(bh),
        @"role":   role   ?: @"",
        @"class2": class2 ?: @"",
        @"bundle": bundle ?: @"",
        @"id":     ident  ?: @"",
        @"label":  isSecure ? @"" : (label ?: @""),
        @"value":  isSecure ? @"" : (value ?: @""),
        @"traits":        @(traits),
        @"traitsStr":     ax_decode_traits(traits),
        @"enabled":       BB(enabled && !isNotEnabled),
        @"button":        BB(isButton),
        @"selected":      BB(isSelected),
        @"disabled":      BB(isNotEnabled),
        @"header":        BB(isHeader),
        @"adjustable":    BB(isAdjustable),
        @"textEntry":     BB(isTextEntry),
        @"statusBar":     BB(isStatusBar),
        @"toggle":        BB(isToggle),
        @"scrollable":    BB(isScrollable),
        @"checked":       BB(isChecked),
        @"password":      BB(isSecure),
        @"editable":      BB(isTextEntry),
        @"clickable":     BB(isButton),
        @"childCount":    @(childCount),
        @"visible": BB(!CGRectIsEmpty(thisFrame) && CGRectIntersectsRect(thisFrame, screenPt)),
        @"checkable": BB(isSwitchLike || ((traits & 0x100000ULL) != 0)),
        @"multiline": BB([roleL hasSuffix:@"TextView"] || [clL hasSuffix:@"TextView"]),
        @"indexInParent": @(idxInParent),
    };
}

int AXBootstrap(void) {
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        ax_initialize_node_services();
        ax_probe_screen();
    });
    return NSClassFromString(@"AXElement") ? 0 : -1;
}

// Private inspector diagnostics: structure and geometry only, no node text.
char *AXDescribeSnapshotJSON(void) {
 @autoreleasepool {NSMutableDictionary *out=[NSMutableDictionary dictionary];
  @try {out[@"bootstrap"]=@(AXBootstrap());out[@"springboardPID"]=@(ag_ax_live_springboard_pid());out[@"uid"]=@(getuid());out[@"messagingTimeoutAvailable"]=@(dlsym(RTLD_DEFAULT,"AXUIElementSetMessagingTimeout")!=NULL);Class cls=NSClassFromString(@"AXElement");
   out[@"primaryAvailable"]=@([cls respondsToSelector:sel_registerName("primaryApp")]);
   id root=ag_ax_object(cls,sel_registerName("primaryApp"));id ui=ag_ax_object(root,sel_registerName("uiElement"));
   out[@"rootClass"]=root?NSStringFromClass([root class]):@"nil";out[@"uiClass"]=ui?NSStringFromClass([ui class]):@"nil";
   NSDictionary *cache=ag_ax_read_cache(ui,@[@(AXK_SNAPSHOT)]);out[@"cacheKeys"]=[[cache allKeys] valueForKey:@"description"] ?: @[];
   NSDictionary *snapshot=cache[@(AXK_SNAPSHOT)];
   if([snapshot isKindOfClass:NSDictionary.class]) {NSMutableArray *keys=[NSMutableArray array];
    for(id key in snapshot){id value=snapshot[key];NSMutableDictionary *item=[@{@"key":[key description],@"class":NSStringFromClass([value class])} mutableCopy];
     if([value isKindOfClass:NSDictionary.class]) {item[@"keys"]=[[value allKeys] valueForKey:@"description"];id frame=value[@(AXK_FRAME)];if(frame){item[@"frameClass"]=NSStringFromClass([frame class]);item[@"frameDescription"]=[frame description];item[@"parsedFrame"]=NSStringFromCGRect(ax_parse_frame_value(frame));}}
     if([value isKindOfClass:NSArray.class])item[@"count"]=@([value count]);[keys addObject:item];}
    out[@"snapshot"]=keys;
   }
  }@catch(NSException *e){out[@"error"]=e.reason ?: e.name;}
  NSData *data=[NSJSONSerialization dataWithJSONObject:out options:0 error:NULL];return data?strndup(data.bytes,data.length):NULL;
 }
}

// Compatibility for the private inspector; use the same native registry and
// walker as public SDK queries rather than maintaining a second implementation.
char *AXSweepNodesJSON(char *err, size_t errcap) {
    return AGUIAccSweep(0,0,0,0,0,err,errcap);
}
// Native node identities and actions are shared with the batch snapshot registry.
#include "uiacc_actions.h"
