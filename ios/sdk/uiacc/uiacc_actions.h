// Reused from the locally supplied AutoGo 2.0.9 core/uiacc_ax_ios.m registry and action implementation.
// Adaptation: parent JSON field maps to the existing v3 row format; public Go APIs are unchanged.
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
    row[@"handle"]=handle; row[@"parentIndex"]=@(parent);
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
static uint32_t aguiSnapshotContextId(NSDictionary *node) {
    if (![node isKindOfClass:NSDictionary.class]) return 0;
    NSDictionary *attrs = node[@"UIAccessibilitySnapshotKeyAttributes"];
    if ([attrs isKindOfClass:NSDictionary.class]) {
        id val = attrs[@(AXK_CONTEXT_ID)];
        if ([val respondsToSelector:@selector(unsignedIntValue)]) {
            uint32_t cid = [val unsignedIntValue];
            if (cid != 0) return cid;
        }
    }
    id ref = node[@"UIAccessibilitySnapshotKeyElement"];
    if (ref) {
        SEL ctxSel = sel_registerName("windowContextId");
        if ([ref respondsToSelector:ctxSel]) {
            uint32_t cid = ((uint32_t(*)(id, SEL))objc_msgSend)(ref, ctxSel);
            if (cid != 0) return cid;
        }
    }
    return 0;
}

static void aguiCollectContextMatches(NSDictionary *node, uint32_t targetContextId, NSUInteger depth,
                                      NSMutableArray *matched, BOOL *sawAnyContext) {
    if (depth > 3 || ![node isKindOfClass:NSDictionary.class]) return;
    uint32_t cid = aguiSnapshotContextId(node);
    if (cid != 0) {
        *sawAnyContext = YES;
        if (cid == targetContextId) {
            [matched addObject:node];
            return;
        }
    }
    NSArray *children = node[@"UIAccessibilitySnapshotKeyChildren"];
    if (![children isKindOfClass:NSArray.class]) return;
    for (NSDictionary *child in children) {
        aguiCollectContextMatches(child, targetContextId, depth + 1, matched, sawAnyContext);
    }
}

static NSDictionary *aguiFilterSnapshotForContext(NSDictionary *snapshot, uint32_t targetContextId) {
    if (!targetContextId || ![snapshot isKindOfClass:NSDictionary.class]) return snapshot;
    if (aguiSnapshotContextId(snapshot) == targetContextId) return snapshot;
    NSMutableArray *matched = [NSMutableArray array];
    BOOL sawAnyContext = NO;
    aguiCollectContextMatches(snapshot, targetContextId, 0, matched, &sawAnyContext);
    if (matched.count == 0) {
        // If no window in this snapshot exposes a contextId (single-scene app or OS),
        // keep the original snapshot; if other windows explicitly expose different
        // contextIds, return nil so secondary display never leaks primary-screen nodes.
        return sawAnyContext ? nil : snapshot;
    }
    if (matched.count == 1) return matched[0];
    NSMutableDictionary *filtered = [snapshot mutableCopy];
    filtered[@"UIAccessibilitySnapshotKeyChildren"] = matched;
    return filtered;
}

void AGUIAccForget(int display) {
    pthread_mutex_lock(&aguiLock);
    @try { [aguiDisplays removeObjectForKey:@(display)]; }
    @finally { pthread_mutex_unlock(&aguiLock); }
}
char *AGUIAccSweep(int display,int pid,int width,int height,double scale,char *err,size_t cap) {
    return AGUIAccSweepForContext(display,pid,0,width,height,scale,err,cap);
}
char *AGUIAccSweepForContext(int display,int pid,uint32_t contextId,int width,int height,double scale,char *err,size_t cap) {
    @autoreleasepool {
        pthread_mutex_lock(&aguiLock);
        @try {
            if (!aguiDisplays) aguiDisplays=[NSMutableDictionary dictionary];
            if (display<0 || pid<0 || pid==1 || (pid>0 && (width<=0 || height<=0 || !isfinite(scale) || scale<=0))) @throw [NSException exceptionWithName:@"AX" reason:@"invalid target" userInfo:nil];
            if (pid>1 && kill(pid,0)<0 && errno==ESRCH)
                @throw [NSException exceptionWithName:@"AX" reason:@"target process is no longer running" userInfo:nil];
            ax_load_frameworks(); ax_probe_screen();
            NSDictionary *snapshot=ag_ax_target_snapshot(pid);
            if (!snapshot) @throw [NSException exceptionWithName:@"AX" reason:[NSString stringWithFormat:@"snapshot unavailable (pid=%d copyStatus=%d); %@",pid,ag_ax_copy_status,ax_service_diagnostic()] userInfo:nil];
            if (display>0 && contextId!=0) {
                NSDictionary *scoped=aguiFilterSnapshotForContext(snapshot,contextId);
                if (!scoped) @throw [NSException exceptionWithName:@"AX" reason:[NSString stringWithFormat:@"no AX window matched secondary contextId=%u (pid=%d)",contextId,pid] userInfo:nil];
                snapshot=scoped;
            }
            NSDictionary *old=aguiDisplays[@(display)];
            NSMutableArray *rows=[NSMutableArray array];
            NSMapTable *ids=[NSMapTable strongToStrongObjectsMapTable];
            NSMutableDictionary *handles=[NSMutableDictionary dictionary];
            CGRect screen=pid==0?gScreenPt:CGRectMake(0,0,width/scale,height/scale);
            CGFloat sourceScale=pid==0?gScreenScale:scale;
            aguiRows(snapshot,CGRectZero,-1,-1,0,rows,old[@"ids"],ids,handles,sourceScale,screen);
            if(getenv("AGOV_AX_TRACE") && strcmp(getenv("AGOV_AX_TRACE"),"1")==0)
                NSLog(@"[AX trace] display=%d pid=%d rows=%lu",display,pid,(unsigned long)rows.count);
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
