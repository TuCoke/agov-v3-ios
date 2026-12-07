//go:build ios

// iOS uiacc: serialize one foreground snapshot into the existing Go row format.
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

    if (!isfinite(thisFrame.origin.x) || !isfinite(thisFrame.origin.y) ||
        !isfinite(thisFrame.size.width) || !isfinite(thisFrame.size.height) ||
        fabs(thisFrame.origin.x) > 1e7 || fabs(thisFrame.origin.y) > 1e7 ||
        thisFrame.size.width > 1e7 || thisFrame.size.height > 1e7 ||
        CGRectIsEmpty(thisFrame) || !CGRectIntersectsRect(thisFrame, screenPt)) return nil;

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
        @"indexInParent": @(idxInParent),
    };
}

static void ax_append_rows(NSDictionary *snapshot, CGRect parentFrame, int sibling, NSInteger parentRow, NSUInteger depth,
                           NSUInteger *visited, NSMutableArray *rows) {
    if (depth >= 256 || *visited >= 20000 || ![snapshot isKindOfClass:NSDictionary.class]) return;
    (*visited)++;
    id children = snapshot[@"UIAccessibilitySnapshotKeyChildren"];
    if (![children isKindOfClass:NSArray.class]) children = @[];
    CGRect frame = CGRectZero;
    NSDictionary *row = ax_row_from_attrs(snapshot[@"UIAccessibilitySnapshotKeyAttributes"],
        parentFrame, sibling, (int)[children count], gScreenScale, gScreenPt, &frame);
    NSInteger currentRow=-1;
    if (row) {
        NSMutableDictionary *record=[row mutableCopy];
        record[@"parentIndex"]=@(parentRow);
        currentRow=rows.count;
        [rows addObject:record];
    }
    int index = 0;
    for (NSDictionary *child in children) {
        ax_append_rows(child, frame, index++, currentRow, depth + 1, visited, rows);
        if (*visited >= 20000) break;
    }
}

int AXBootstrap(void) {
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        ax_initialize_node_services();
        ax_probe_screen();
    });
    return NSClassFromString(@"AXElement") ? 0 : -1;
}

// Select the remote render context explicitly. Never fall back to primaryApp:
// that would return main-screen nodes with secondary-screen coordinates.
char *AXSweepContextNodesJSON(unsigned int context, double scale, int width, int height, char *err, size_t errcap) {
    @autoreleasepool {
        if(AXBootstrap()!=0){if(err && errcap)snprintf(err,errcap,"AX framework unavailable");return NULL;}
        CGRect previousScreen=gScreenPt;CGFloat previousScale=gScreenScale;
        @try {
            if (!context || (scale!=2 && scale!=3) || width<=0 || height<=0)
                @throw [NSException exceptionWithName:@"AXSource" reason:@"Invalid secondary AX source" userInfo:nil];
            Class cls=NSClassFromString(@"AXUIElement");SEL query=sel_registerName("uiApplicationForContext:");
            NSMethodSignature *signature=ag_ax_method(cls,query,1);
            if (!signature || signature.methodReturnType[0]!='@' || [signature getArgumentTypeAtIndex:2][0]!='I')
                @throw [NSException exceptionWithName:@"AXSource" reason:@"Context-specific AX query unavailable" userInfo:nil];
            id ui=((id(*)(id,SEL,unsigned int))objc_msgSend)(cls,query,context);
            id snapshot=ag_ax_read_cache(ui,@[@(AXK_SNAPSHOT)])[@(AXK_SNAPSHOT)];
            if (![snapshot isKindOfClass:NSDictionary.class])
                @throw [NSException exceptionWithName:@"AXSource" reason:@"Remote context AX snapshot unavailable" userInfo:nil];
            gScreenPt=CGRectMake(0,0,width/scale,height/scale);gScreenScale=scale;
            NSMutableArray *rows=[NSMutableArray array];NSUInteger visited=0;
            ax_append_rows(snapshot,CGRectZero,-1,-1,0,&visited,rows);
            NSData *data=[NSJSONSerialization dataWithJSONObject:rows options:0 error:NULL];
            return data ? strndup(data.bytes,data.length) : NULL;
        } @catch(NSException *exception) {
            if(err && errcap)snprintf(err,errcap,"%s",exception.reason.UTF8String ?: "Context AX failed");
            return NULL;
        } @finally {gScreenPt=previousScreen;gScreenScale=previousScale;}
    }
}

char *AXSweepNodesJSON(char *err, size_t errcap) {
    @autoreleasepool {
        @try {
            if (AXBootstrap() != 0) {
                if (err && errcap) snprintf(err, errcap, "AX framework unavailable");
                return NULL;
            }
            NSDictionary *snapshot = ag_ax_primary_snapshot();
            if (!snapshot) {
                if (err && errcap) snprintf(err, errcap, "iOS foreground AX snapshot unavailable");
                return NULL;
            }
            NSMutableArray *rows = [NSMutableArray array];
            NSUInteger visited = 0;
            ax_append_rows(snapshot, CGRectZero, -1, -1, 0, &visited, rows);
            NSError *error = nil;
            NSData *data = [NSJSONSerialization dataWithJSONObject:rows options:0 error:&error];
            if (!data) {
                if (err && errcap) snprintf(err, errcap, "%s", error.localizedDescription.UTF8String ?: "AX JSON encoding failed");
                return NULL;
            }
            char *result = malloc(data.length + 1);
            if (!result) {
                if (err && errcap) snprintf(err, errcap, "AX JSON allocation failed");
                return NULL;
            }
            memcpy(result, data.bytes, data.length);
            result[data.length] = '\0';
            return result;
        } @catch (NSException *exception) {
            if (err && errcap) snprintf(err, errcap, "%s", exception.reason.UTF8String ?: "AX snapshot failed");
            return NULL;
        }
    }
}
