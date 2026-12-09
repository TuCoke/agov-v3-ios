//go:build ios

// iOS uiacc: serialize one foreground snapshot into the existing Go row format.
// One batch AX snapshot per target; walk only its local dictionaries and element references.
// Keep this compilation unit updated with included AX sources to invalidate CGO objects.
#include "uiacc_ax_ios.h"
#include "uiacc_axcore.inc"
#include "uiacc_ax_snapshot.inc"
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


    if (!isfinite(thisFrame.origin.x) || !isfinite(thisFrame.origin.y) ||
        !isfinite(thisFrame.size.width) || !isfinite(thisFrame.size.height) ||
        fabs(thisFrame.origin.x) > 1e7 || fabs(thisFrame.origin.y) > 1e7 ||
        thisFrame.size.width > 1e7 || thisFrame.size.height > 1e7 ||
        CGRectIsEmpty(thisFrame)) thisFrame = CGRectZero;

    if (outFrame) *outFrame = thisFrame;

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


#import <UIKit/UIKit.h>
// A display owns one current AX snapshot. Stable AX identities reuse monotonically
// allocated handles; removed nodes are dropped, and a handle is never reassigned.
static NSMutableDictionary *aguiDisplays;
static uint64_t aguiNextHandle;
static pthread_mutex_t aguiLock = PTHREAD_MUTEX_INITIALIZER;
// Serialize single-node edits without holding the snapshot registry lock while AX waits.
static pthread_mutex_t aguiActionLock = PTHREAD_MUTEX_INITIALIZER;
static id aguiObject(id o, NSString *name) { return ag_ax_object(o, NSSelectorFromString(name)); }
static id aguiWrap(id ref) {
    Class c = NSClassFromString(@"AXElement"); SEL sel = NSSelectorFromString(@"elementWithAXUIElement:");
    if (!ref || ![c respondsToSelector:sel]) return nil;
    return ((id(*)(id,SEL,CFTypeRef))objc_msgSend)(c,sel,(__bridge CFTypeRef)ref);
}
static BOOL aguiBool(id o, NSString *name) {
    SEL sel=NSSelectorFromString(name); const char *type=ag_ax_method(o,sel,0).methodReturnType;
    return type && (type[0]=='B'||type[0]=='c') && ((BOOL(*)(id,SEL))objc_msgSend)(o,sel);
}
static void aguiRows(NSDictionary *snapshot, CGRect parentFrame, int parent, int sibling, NSUInteger depth,
                    NSMutableArray *rows, NSMapTable *oldIDs, NSMapTable *newIDs,
                    NSMutableDictionary *handles, CGFloat scale, CGRect screen) {
    if (depth>=256 || rows.count>=20000 || ![snapshot isKindOfClass:NSDictionary.class]) return;
    id ref=snapshot[@"UIAccessibilitySnapshotKeyElement"];
    // AX snapshots may repeat the same element (for example the dictation key).
    // Keep one tree occurrence per identity; never return a node as its own sibling.
    if (ref && [newIDs objectForKey:ref]) return;
    NSArray *children=snapshot[@"UIAccessibilitySnapshotKeyChildren"];
    if (![children isKindOfClass:NSArray.class]) children=@[];
    CGRect frame=CGRectZero;
    NSDictionary *attrs=snapshot[@"UIAccessibilitySnapshotKeyAttributes"];
    if (![attrs isKindOfClass:NSDictionary.class]) attrs=@{};
    NSMutableDictionary *row=[ax_row_from_attrs(attrs,parentFrame,sibling,0,scale,screen,&frame) mutableCopy];
    if (!row) return;
    NSNumber *handle=ref?[oldIDs objectForKey:ref]:nil;
    if (!handle) handle=@(++aguiNextHandle);
    // Retain the reference already present in the batch snapshot. No wrapper,
    // attribute query, parent/children query or focus query is issued per node.
    if (ref) {
        [newIDs setObject:handle forKey:ref]; handles[handle]=@{@"ref":ref,@"password":row[@"password"]};
    }
    row[@"handle"]=handle; row[@"parent"]=@(parent);
    NSUInteger index=rows.count; [rows addObject:row];
    int kept=0;
    for (NSDictionary *child in children) {
        NSUInteger count=rows.count;
        aguiRows(child,frame,(int)index,kept,depth+1,rows,oldIDs,newIDs,handles,scale,screen);
        if (rows.count>count) ++kept;
        if (rows.count>=20000) break;
    }
    row[@"childCount"]=@(kept);
}
void AGUIAccForget(int display) {
    pthread_mutex_lock(&aguiLock);
    @try { [aguiDisplays removeObjectForKey:@(display)]; }
    @finally { pthread_mutex_unlock(&aguiLock); }
}
char *AGUIAccSweep(int display,int pid,int width,int height,double scale,char *err,size_t cap) {
    @autoreleasepool {
        pthread_mutex_lock(&aguiLock);
        @try {
            if (!aguiDisplays) aguiDisplays=[NSMutableDictionary dictionary];
            if (display<0 || pid<0 || pid==1 || (pid>0 && (width<=0 || height<=0 || !isfinite(scale) || scale<=0))) @throw [NSException exceptionWithName:@"AX" reason:@"invalid target" userInfo:nil];
            ax_load_frameworks(); ax_probe_screen();
            NSDictionary *snapshot=ag_ax_target_snapshot(pid);
            if (!snapshot) @throw [NSException exceptionWithName:@"AX" reason:@"snapshot unavailable" userInfo:nil];
            NSDictionary *old=aguiDisplays[@(display)];
            NSMutableArray *rows=[NSMutableArray array];
            NSMapTable *ids=[NSMapTable strongToStrongObjectsMapTable];
            NSMutableDictionary *handles=[NSMutableDictionary dictionary];
            CGRect screen=pid==0?gScreenPt:CGRectMake(0,0,width/scale,height/scale);
            CGFloat sourceScale=pid==0?gScreenScale:scale;
            aguiRows(snapshot,CGRectZero,-1,-1,0,rows,old[@"ids"],ids,handles,sourceScale,screen);
            NSError *error=nil; NSData *data=[NSJSONSerialization dataWithJSONObject:rows options:0 error:&error];
            if (!data) @throw [NSException exceptionWithName:@"AX" reason:error.localizedDescription userInfo:nil];
            char *result=malloc(data.length+1); if(!result) @throw [NSException exceptionWithName:@"AX" reason:@"allocation failed" userInfo:nil];
            memcpy(result,data.bytes,data.length);result[data.length]=0;
            aguiDisplays[@(display)]=@{@"ids":ids,@"handles":handles};
            return result;
        } @catch(NSException *e) {
            [aguiDisplays removeObjectForKey:@(display)];
            if(err&&cap)snprintf(err,cap,"%s",e.reason.UTF8String?:"AX failure");return NULL;
        } @finally { pthread_mutex_unlock(&aguiLock); }
    }
}
static void aguiUncache(id e) {
    id ui=aguiObject(e,@"uiElement");SEL s=NSSelectorFromString(@"disableCache");
    if([ui respondsToSelector:s])((void(*)(id,SEL))objc_msgSend)(ui,s);
}
static BOOL aguiSame(id a,id b) { id x=aguiObject(a,@"uiElement"),y=aguiObject(b,@"uiElement");return x&&y&&[x isEqual:y]; }
static BOOL aguiFocused(id e) {
    if(![e respondsToSelector:NSSelectorFromString(@"pid")])return NO;
    int pid=((int(*)(id,SEL))objc_msgSend)(e,NSSelectorFromString(@"pid"));
    CFTypeRef (*create)(int)=dlsym(RTLD_DEFAULT,"_AXUIElementCreateAppElementWithPid");
    CFTypeRef ref=create?create(pid):NULL;if(!ref)return NO;
    id app=aguiWrap((__bridge id)ref);CFRelease(ref);
    return aguiSame(e,aguiObject(app,@"firstResponderForFocus"));
}
int AGUIAccAction(int display,uint64_t handle,int op,const char *utf8,int start,int end) {
    @autoreleasepool {
        pthread_mutex_lock(&aguiActionLock);
        @try {
            NSDictionary *record;
            pthread_mutex_lock(&aguiLock);
            @try { record=aguiDisplays[@(display)][@"handles"][@(handle)]; }
            @finally { pthread_mutex_unlock(&aguiLock); }
            // Wrap only the single matched node, on demand. ARC retains its
            // snapshot reference even if the collector publishes a newer tree.
            id e=aguiWrap(record[@"ref"]);
            if(!e)return 0;aguiUncache(e);
            if(op==0)return 1;
            if(op==20 || op==21) {
                SEL supports=NSSelectorFromString(@"supportsAction:");
                SEL perform=NSSelectorFromString(@"performAction:");
                NSMethodSignature *ss=ag_ax_method(e,supports,1),*ps=ag_ax_method(e,perform,1);
                const char *sr=ss.methodReturnType,*pr=ps.methodReturnType;
                const char *sa=[ss getArgumentTypeAtIndex:2],*pa=[ps getArgumentTypeAtIndex:2];
                if(!sr||!pr||!sa||!pa||(sr[0]!='B'&&sr[0]!='c')||(pr[0]!='B'&&pr[0]!='c')||sa[0]!='i'||pa[0]!='i')return 0;
                int action=op==20?2006:2007;
                if(!((BOOL(*)(id,SEL,int))objc_msgSend)(e,supports,action))return 0;
                return ((BOOL(*)(id,SEL,int))objc_msgSend)(e,perform,action);
            }
            if(op==101)return aguiBool(e,@"assistiveTechFocused");
            if(op==1||op==2||op==3)return aguiBool(e,op==1?@"press":op==2?@"longPress":@"scrollToVisible");
            if(!aguiBool(e,@"hasTextEntry")||[record[@"password"] boolValue])return 0;
            id value=aguiObject(e,@"value");if(![value isKindOfClass:NSString.class])return 0;
            NSString *text=utf8?[NSString stringWithUTF8String:utf8]:@"";if(!text)return 0;
            NSString *expected = nil;
            if(op==12 || op==13 || op==14) {
                SEL rangeSel=NSSelectorFromString(@"selectedTextRange");
                if(![e respondsToSelector:rangeSel])return 0;
                NSRange range=((NSRange(*)(id,SEL))objc_msgSend)(e,rangeSel);
                if(range.location==NSNotFound || range.location>[value length] || range.length>[value length]-range.location)return 0;
                if((op==13 || op==14) && !aguiFocused(e))return 0;
                if(op==12 || op==13) {
                    if(!range.length)return 0;
                    NSString *selected=[value substringWithRange:range];
                    UIPasteboard.generalPasteboard.string=selected;
                    if(![UIPasteboard.generalPasteboard.string isEqual:selected])return 0;
                    if(op==12)return 1;
                }
                if(!aguiFocused(e))return 0;
                NSString *insert=op==13?@"":UIPasteboard.generalPasteboard.string;
                if(!insert)return 0;
                expected=[value stringByReplacingCharactersInRange:range withString:insert];
                SEL setter=NSSelectorFromString(op==13?@"deleteText":@"insertText:");if(![e respondsToSelector:setter])return 0;
                if(op==13)((void(*)(id,SEL))objc_msgSend)(e,setter);
                else ((void(*)(id,SEL,id))objc_msgSend)(e,setter,insert);
            } else if(op==10) {
                SEL setter=NSSelectorFromString(@"setValue:");if(![e respondsToSelector:setter])return 0;
                ((void(*)(id,SEL,id))objc_msgSend)(e,setter,text);
            } else if(op==11) {
                if(start<0||end<start||(NSUInteger)end>[value length])return 0;
                SEL setter=NSSelectorFromString(@"setSelectedTextRange:");if(![e respondsToSelector:setter])return 0;
                ((void(*)(id,SEL,NSRange))objc_msgSend)(e,setter,NSMakeRange((NSUInteger)start,(NSUInteger)(end-start)));
            } else return 0;
            // Never retry a partially applied edit or fall back to a global keyboard.
            NSTimeInterval deadline=NSProcessInfo.processInfo.systemUptime+0.5;
            do {
                aguiUncache(e);
                if(op==10 && [aguiObject(e,@"value") isEqual:text])return 1;
                if(op==10 && !text.length && aguiFocused(e)) {
                    id operations=aguiObject(e,@"textOperations");
                    if([operations isKindOfClass:NSArray.class] && [e respondsToSelector:NSSelectorFromString(@"selectedTextRange")]) {
                        NSRange range=((NSRange(*)(id,SEL))objc_msgSend)(e,NSSelectorFromString(@"selectedTextRange"));
                        BOOL hasText=NO;
                        for(id name in operations) if([name isKindOfClass:NSString.class] &&
                            ([name isEqual:@"AXTextOperationActionSelectAll"] || [name isEqual:@"AXTextOperationActionSelect"] ||
                             [name isEqual:@"AXTextOperationActionCopy"] || [name isEqual:@"AXTextOperationActionCut"]))hasText=YES;
                        if(!hasText && NSEqualRanges(range,NSMakeRange(0,0)))return 1;
                    }
                }
                if(expected && [aguiObject(e,@"value") isEqual:expected])return 1;
                if(op==11 && [e respondsToSelector:NSSelectorFromString(@"selectedTextRange")]) {
                    NSRange range=((NSRange(*)(id,SEL))objc_msgSend)(e,NSSelectorFromString(@"selectedTextRange"));
                    if(NSEqualRanges(range,NSMakeRange((NSUInteger)start,(NSUInteger)(end-start))))return 1;
                }
                usleep(10000);
            } while(NSProcessInfo.processInfo.systemUptime<deadline);
            return 0;
        } @catch(__unused NSException *e) { return 0; }
        @finally { pthread_mutex_unlock(&aguiActionLock); }
    }
}
