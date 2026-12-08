#import "text_input.h"
#import <objc/message.h>
#include <dlfcn.h>
#include <unistd.h>

extern int AXBootstrap(void) __attribute__((weak_import));
static NSError *TError(NSString *reason) {
    return [NSError errorWithDomain:@"dev.gomaton.text" code:1 userInfo:@{NSLocalizedDescriptionKey:reason}];
}
static id TGet(id target,NSString *selector) {
    SEL s=NSSelectorFromString(selector);
    return [target respondsToSelector:s] ? ((id(*)(id,SEL))objc_msgSend)(target,s) : nil;
}
static void TRefresh(id editor) {
    id ui=TGet(editor,@"uiElement");
    SEL clear=NSSelectorFromString(@"disableCache");
    if ([ui respondsToSelector:clear]) ((void(*)(id,SEL))objc_msgSend)(ui,clear);
}
static BOOL TValidSource(NSDictionary *source) {
    return [source[@"displayId"] intValue]>0 && [source[@"pid"] intValue]>1 &&
        [source[@"contextId"] unsignedIntValue]>0 && [source[@"generation"] unsignedLongLongValue]>0 &&
        [source[@"bundleId"] isKindOfClass:NSString.class] && [source[@"bundleId"] length] &&
        [source[@"sceneId"] isKindOfClass:NSString.class] && [source[@"sceneId"] length] && ![source[@"error"] length];
}
static BOOL TSameSource(NSDictionary *left,NSDictionary *right) {
    if (!TValidSource(left) || !TValidSource(right)) return NO;
    for (NSString *key in @[@"displayId",@"pid",@"contextId",@"generation",@"bundleId",@"sceneId"])
        if (![left[key] isEqual:right[key]]) return NO;
    if (left[@"editorLease"] && ![left[@"editorLease"] isEqual:right[@"editorLease"]]) return NO;
    return YES;
}
static BOOL TEditorValid(id editor,NSDictionary *source) {
    SEL pid=NSSelectorFromString(@"pid"),entry=NSSelectorFromString(@"hasTextEntry"),context=NSSelectorFromString(@"windowContextId");
    if (![editor respondsToSelector:pid] || ![editor respondsToSelector:entry] || ![editor respondsToSelector:context]) return NO;
    TRefresh(editor);
    SEL valid=NSSelectorFromString(@"isValid");
    if ([editor respondsToSelector:valid] && !((BOOL(*)(id,SEL))objc_msgSend)(editor,valid)) return NO;
    return ((int(*)(id,SEL))objc_msgSend)(editor,pid)==[source[@"pid"] intValue] &&
        ((BOOL(*)(id,SEL))objc_msgSend)(editor,entry) &&
        ((uint32_t(*)(id,SEL))objc_msgSend)(editor,context)==[source[@"contextId"] unsignedIntValue];
}
static NSRange TRange(id editor) {
    SEL s=NSSelectorFromString(@"selectedTextRange");
    return [editor respondsToSelector:s] ? ((NSRange(*)(id,SEL))objc_msgSend)(editor,s) : NSMakeRange(NSNotFound,0);
}
static NSString *TValue(id editor) {
    id value=TGet(editor,@"value");
    return [value isKindOfClass:NSString.class] ? value : nil;
}
static id TFocusedEditor(NSDictionary *source,NSError **error) {
    for (NSString *name in @[@"AXRuntime",@"AccessibilityUI",@"AccessibilityUIUtilities"])
        dlopen([NSString stringWithFormat:@"/System/Library/PrivateFrameworks/%@.framework/%@",name,name].UTF8String,RTLD_NOW|RTLD_GLOBAL);
    if (AXBootstrap) AXBootstrap();
    CFTypeRef (*create)(int)=dlsym(RTLD_DEFAULT,"_AXUIElementCreateAppElementWithPid");
    Class cls=NSClassFromString(@"AXElement");
    SEL wrap=NSSelectorFromString(@"elementWithAXUIElement:");
    if (!create || ![cls respondsToSelector:wrap]) { if(error)*error=TError(@"Remote AX text service is unavailable"); return nil; }
    CFTypeRef raw=create([source[@"pid"] intValue]);
    if (!raw) { if(error)*error=TError(@"Cannot create the target AX application"); return nil; }
    id application=((id(*)(id,SEL,CFTypeRef))objc_msgSend)(cls,wrap,raw);
    CFRelease(raw);
    TRefresh(application);
    id editor=TGet(application,@"firstResponderForFocus");
    if (!editor) editor=TGet(application,@"firstResponder");
    return editor;
}

@implementation AGDisplayTextInput {
    AGTextSourceProvider _provider;
    AGTextEditorProvider _editorProvider;
    dispatch_queue_t _queue;
    NSMutableDictionary<NSNumber *,NSDictionary *> *_editors;
}
- (instancetype)initWithSourceProvider:(AGTextSourceProvider)provider {
    return [self initWithSourceProvider:provider editorProvider:^id(NSDictionary *source,NSError **error){return TFocusedEditor(source,error);}];
}
- (instancetype)initWithSourceProvider:(AGTextSourceProvider)provider editorProvider:(AGTextEditorProvider)editor {
    if ((self=[super init])) {
        _provider=[provider copy]; _editorProvider=[editor copy];
        _queue=dispatch_queue_create("dev.gomaton.vdisplay.text",DISPATCH_QUEUE_SERIAL);
        _editors=[NSMutableDictionary new];
    }
    return self;
}
- (NSDictionary *)sourceForDisplay:(int)display { return _provider ? _provider(display) : nil; }
- (BOOL)current:(NSDictionary *)source { return TSameSource(source,[self sourceForDisplay:[source[@"displayId"] intValue]]); }
- (id)editor:(NSDictionary *)source allowRemembered:(BOOL)remember error:(NSError **)error {
    if (![self current:source]) { if(error)*error=TError(@"Display/application changed before text input"); return nil; }
    NSError *failure=nil;
    id editor=_editorProvider ? _editorProvider(source,&failure) : nil;
    NSNumber *key=source[@"displayId"];
    if (editor && !TEditorValid(editor,source)) {
        [_editors removeObjectForKey:key];
        if(error)*error=TError(@"Focused editor belongs to another scene or is no longer editable");
        return nil;
    }
    if (!TEditorValid(editor,source)) {
        NSDictionary *saved=remember ? _editors[key] : nil;
        editor=TSameSource(saved[@"source"],source) ? saved[@"editor"] : nil;
        // A remembered editor must still have the same value and selection.
        TRefresh(editor);
        NSString *value=TValue(editor);
        NSValue *range=saved[@"range"];
        if (!TEditorValid(editor,source) || !range || !NSEqualRanges(range.rangeValue,TRange(editor)) ||
            ![(value ?: NSNull.null) isEqual:saved[@"value"]]) editor=nil;
    }
    if (!editor) {
        [_editors removeObjectForKey:key];
        if(error)*error=failure ?: TError(@"Tap an editable field in this display first; its AX editor must belong to this scene");
        return nil;
    }
    if (![self current:source]) { if(error)*error=TError(@"Display changed while resolving the text editor"); return nil; }
    return editor;
}
- (void)remember:(id)editor source:(NSDictionary *)source {
    _editors[source[@"displayId"]]=@{@"editor":editor,@"source":[source copy],
        @"value":TValue(editor) ?: NSNull.null,@"range":[NSValue valueWithRange:TRange(editor)]};
}
- (void)prepareSource:(NSDictionary *)source completion:(void (^)(NSError *))completion {
    source=[source copy];
    dispatch_async(_queue,^{ @autoreleasepool {
        NSError *error=nil;
        @try { id editor=[self editor:source allowRemembered:NO error:&error]; if(editor)[self remember:editor source:source]; }
        @catch(NSException *e){error=TError(e.reason ?: @"AX editor preparation failed");}
        dispatch_async(dispatch_get_main_queue(),^{if(completion)completion(error);});
    }});
}
- (NSDictionary *)performText:(NSString *)text source:(NSDictionary *)source error:(NSError **)error {
    if (![text isKindOfClass:NSString.class] || !text.length || [text lengthOfBytesUsingEncoding:NSUTF8StringEncoding]>65536) {
        if(error)*error=TError(@"Text must contain 1..65536 UTF-8 bytes"); return nil;
    }
    @try {
        id editor=[self editor:source allowRemembered:YES error:error];
        if (!editor) return nil;
        SEL insert=NSSelectorFromString(@"insertText:");
        if (![editor respondsToSelector:insert]) { if(error)*error=TError(@"Target editor does not support insertText:"); return nil; }
        TRefresh(editor);
        NSString *before=TValue(editor);
        NSRange range=TRange(editor);
        NSString *expected=nil;
        if (before && range.location!=NSNotFound && range.location<=before.length && range.length<=before.length-range.location)
            expected=[before stringByReplacingCharactersInRange:range withString:text];
        if (![self current:source]) { if(error)*error=TError(@"Display changed before text insertion"); return nil; }
        ((void(*)(id,SEL,id))objc_msgSend)(editor,insert,text);
        // Never repeat insertion after an unconfirmed result: it could duplicate text.
        NSTimeInterval deadline=NSProcessInfo.processInfo.systemUptime+1.5;
        do {
            if (![self current:source]) { if(error)*error=TError(@"Display changed after submission; result unknown, not retried"); return nil; }
            if (!TEditorValid(editor,source)) break;
            NSString *after=TValue(editor);
            NSRange now=TRange(editor);
            BOOL valueChanged=before && after && ![before isEqual:after];
            BOOL rangeChanged=range.location!=NSNotFound && now.location!=NSNotFound && !NSEqualRanges(range,now);
            BOOL expectedRange=range.location!=NSNotFound && text.length<=NSUIntegerMax-range.location &&
                now.location==range.location+text.length && now.length==0;
            if ((valueChanged && expected && [after isEqual:expected]) || (rangeChanged && expectedRange)) {
                [self remember:editor source:source];
                return @{@"confirmed":@YES,@"displayId":source[@"displayId"],@"generation":source[@"generation"]};
            }
            usleep(25000);
        } while(NSProcessInfo.processInfo.systemUptime<deadline);
        [_editors removeObjectForKey:source[@"displayId"]];
        if(error)*error=TError(@"Target did not confirm a text/selection change; result unknown, not retried");
    } @catch(NSException *e) { if(error)*error=TError(e.reason ?: @"Remote text input failed"); }
    return nil;
}
- (NSDictionary *)insertText:(NSString *)text source:(NSDictionary *)source error:(NSError **)error {
    if (NSThread.isMainThread) { if(error)*error=TError(@"Remote text input must run off the UIKit thread"); return nil; }
    __block NSDictionary *result=nil; __block NSError *failure=nil;
    dispatch_sync(_queue,^{result=[self performText:text source:source error:&failure];});
    if(error)*error=failure;
    return result;
}
- (void)sendText:(NSString *)text source:(NSDictionary *)source completion:(void (^)(NSDictionary *,NSError *))completion {
    text=[text copy];source=[source copy];
    dispatch_async(_queue,^{ @autoreleasepool {
        NSError *error=nil;NSDictionary *result=[self performText:text source:source error:&error];
        dispatch_async(dispatch_get_main_queue(),^{if(completion)completion(result,error);});
    }});
}
- (void)forgetDisplay:(int)display { dispatch_async(_queue,^{[self->_editors removeObjectForKey:@(display)];}); }
@end
