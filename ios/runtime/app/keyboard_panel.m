#import "keyboard_panel.h"
#import "text_input.h"
#import <objc/message.h>

static id KGet(id object,NSString *name) {
    SEL s=NSSelectorFromString(name);
    return [object respondsToSelector:s] ? ((id(*)(id,SEL))objc_msgSend)(object,s) : nil;
}
static void KVoid(id object,NSString *name) {
    SEL s=NSSelectorFromString(name);
    if([object respondsToSelector:s])((void(*)(id,SEL))objc_msgSend)(object,s);
}

@interface AGDisplayKeyboardPanel () <UITextViewDelegate>
@end
@implementation AGDisplayKeyboardPanel {
    __weak UIView *_container;
    AGDisplayTextInput *_input;
    NSArray<UIView *> *(^_previews)(void);
    NSDictionary *_source;
    UIView *_panel;
    UILabel *_label;
    UITextView *_editor;
    UIButton *_send;
    NSMapTable<UIView *,NSNumber *> *_alphas;
    CGRect _keyboard;
    NSUInteger _epoch;
    BOOL _busy;
    NSString *_lastError;
    UIView *_manualKeyboard;
    id _keyboardImpl,_previousDelegate;
}
- (instancetype)initWithContainer:(UIView *)container input:(AGDisplayTextInput *)input previews:(NSArray<UIView *> *(^)(void))previews {
    if ((self=[super init])) {
        _container=container;_input=input;_previews=[previews copy];
        _alphas=[NSMapTable weakToStrongObjectsMapTable];
        [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(keyboardChanged:) name:UIKeyboardWillChangeFrameNotification object:nil];
        [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(keyboardHidden:) name:UIKeyboardWillHideNotification object:nil];
        [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(editorChanged:) name:UITextViewTextDidChangeNotification object:nil];
    }
    return self;
}
- (NSString *)leaseForDisplay:(int)display {
    return [_source[@"displayId"] intValue]==display ? _source[@"editorLease"] : nil;
}
- (void)restorePreviews {
    for (UIView *view in _alphas.keyEnumerator) view.alpha=[[_alphas objectForKey:view] doubleValue];
    [_alphas removeAllObjects];
}
- (void)layout {
    UIView *container=_container;
    if (!_panel || !container) return;
    if (_manualKeyboard) _keyboard=_manualKeyboard.frame;
    [self restorePreviews];
    CGRect bounds=UIEdgeInsetsInsetRect(container.bounds,container.safeAreaInsets);
    BOOL keyboardVisible=!CGRectIsEmpty(_keyboard) && !CGRectIsNull(_keyboard) && CGRectIntersectsRect(container.bounds,_keyboard);
    CGFloat bottom=keyboardVisible ? CGRectGetMinY(_keyboard) : CGRectGetMaxY(bounds);
    CGFloat height=MIN(124,MAX(0,bottom-CGRectGetMinY(bounds)));
    _panel.frame=CGRectMake(CGRectGetMinX(bounds)+8,MAX(CGRectGetMinY(bounds),bottom-height),MAX(0,bounds.size.width-16),height);
    CGFloat width=_panel.bounds.size.width;
    _label.frame=CGRectMake(8,4,MAX(0,width-16),22);
    _editor.frame=CGRectMake(8,28,MAX(0,width-16),MAX(0,height-66));
    _send.frame=CGRectMake(MAX(8,width-168),MAX(28,height-34),80,30);
    UIView *close=[_panel viewWithTag:2];close.frame=CGRectMake(MAX(8,width-84),MAX(28,height-34),76,30);
    // Our transparent system overlay sits above the keyboard. Remove its opaque
    // previews from the keyboard area so native keys remain visible and hittable.
    for (UIView *view in (_previews ? _previews() : @[])) {
        if (view.hidden || !view.superview || view.alpha<=0) continue;
        CGRect frame=[view convertRect:view.bounds toView:container];
        if ((keyboardVisible && CGRectIntersectsRect(frame,_keyboard)) ||
            (!CGRectIsEmpty(_panel.frame) && CGRectIntersectsRect(frame,_panel.frame))) {
            [_alphas setObject:@(view.alpha) forKey:view];view.alpha=0;
        }
    }
    [container bringSubviewToFront:_panel];
}
- (void)embedKeyboardIfNeeded {
    if (!_source || !_editor.isFirstResponder || !_panel.superview || _manualKeyboard ||
        (!CGRectIsEmpty(_keyboard) && CGRectIntersectsRect(_container.bounds,_keyboard))) return;
    @try {
        Class cls=NSClassFromString(@"UIKeyboard");
        id impl=KGet(NSClassFromString(@"UIKeyboardImpl"),@"sharedInstance");
        SEL set=NSSelectorFromString(@"setDelegate:force:");
        if (!cls || ![cls isSubclassOfClass:UIView.class] || ![impl respondsToSelector:set] ||
            ![cls instancesRespondToSelector:NSSelectorFromString(@"activate")]) {
            _lastError=@"当前系统未提供可嵌入的原生键盘；可使用脚本输入";_label.text=_lastError;return;
        }
        CGSize size=CGSizeZero;SEL preferred=NSSelectorFromString(@"defaultSize");
        if([cls respondsToSelector:preferred])size=((CGSize(*)(id,SEL))objc_msgSend)(cls,preferred);
        CGFloat available=MAX(0,_container.bounds.size.height-_container.safeAreaInsets.top-124);
        CGFloat height=MIN(available,size.height>100 ? size.height : 300);
        if(height<100)return;
        CGRect frame=CGRectMake(0,_container.bounds.size.height-height,_container.bounds.size.width,height);
        UIView *keyboard=[[cls alloc] initWithFrame:frame];
        if(!keyboard)return;
        _keyboardImpl=impl;_previousDelegate=KGet(impl,@"delegate");
        ((void(*)(id,SEL,id,BOOL))objc_msgSend)(impl,set,_editor,YES);
        _manualKeyboard=keyboard;
        keyboard.backgroundColor=UIColor.secondarySystemBackgroundColor;
        keyboard.autoresizingMask=UIViewAutoresizingFlexibleWidth|UIViewAutoresizingFlexibleTopMargin;
        // A standalone overlay has no normal UIWindowScene keyboard presenter.
        // Host UIKit's own manual keyboard in this process; never reparent a
        // keyboard or window belonging to another application.
        KVoid(keyboard,@"manualKeyboardWillBeOrderedIn");
        [_container addSubview:keyboard];KVoid(keyboard,@"activate");
        KVoid(keyboard,@"manualKeyboardWasOrderedIn");
        [_container bringSubviewToFront:keyboard];[self layout];
    } @catch(NSException *exception) {
        [self removeEmbeddedKeyboard];
        _lastError=[NSString stringWithFormat:@"原生键盘初始化失败：%@",exception.reason ?: exception.name];
        _label.text=_lastError;
    }
}
- (void)openDisplay:(int)display {
    NSAssert(NSThread.isMainThread,@"Keyboard UI belongs to UIKit");
    if (display<=0) return;
    if ([_source[@"displayId"] intValue]==display) { [self closeDisplay:0];return; }
    [self closeDisplay:0];_lastError=nil;
    NSDictionary *source=[_input sourceForDisplay:display];
    if (!source) { _lastError=@"副屏没有有效来源";NSLog(@"[副屏输入] %@",_lastError);return; }
    NSMutableDictionary *route=[source mutableCopy];route[@"editorLease"]=NSUUID.UUID.UUIDString;
    _source=[route copy];
    NSUInteger epoch=++_epoch;
    __weak AGDisplayKeyboardPanel *weakSelf=self;
    [_input prepareSource:_source completion:^(NSError *error) {
        AGDisplayKeyboardPanel *self=weakSelf;
        if (!self || epoch!=self->_epoch) return;
        if (error) {
            self->_lastError=error.localizedDescription;self->_source=nil;
            NSLog(@"[副屏输入] %@",error.localizedDescription);
            UILabel *notice=[[UILabel alloc] initWithFrame:CGRectMake(12,MAX(12,self->_container.bounds.size.height-150),MAX(0,self->_container.bounds.size.width-24),100)];
            notice.text=@"请先点击副屏中的输入框，再点标题栏键盘按钮。具体错误见 IDE 日志。";
            notice.numberOfLines=0;notice.textAlignment=NSTextAlignmentCenter;
            notice.backgroundColor=[UIColor colorWithWhite:0 alpha:0.85];notice.textColor=UIColor.whiteColor;
            [self->_container addSubview:notice];
            dispatch_after(dispatch_time(DISPATCH_TIME_NOW,3*NSEC_PER_SEC),dispatch_get_main_queue(),^{[notice removeFromSuperview];});
            return;
        }
        UIView *container=self->_container;
        if (!container.window) { [self closeDisplay:0];return; }
        self->_panel=[[UIView alloc] init];self->_panel.backgroundColor=UIColor.secondarySystemBackgroundColor;
        self->_panel.layer.cornerRadius=10;
        self->_panel.accessibilityIdentifier=@"agov.vdisplay.text.panel";
        self->_label=[UILabel new];self->_label.font=[UIFont systemFontOfSize:12];
        self->_label.text=[NSString stringWithFormat:@"副屏 %d · %@",display,source[@"bundleId"]];
        self->_label.adjustsFontSizeToFitWidth=YES;
        self->_editor=[UITextView new];self->_editor.font=[UIFont systemFontOfSize:17];
        self->_editor.backgroundColor=UIColor.systemBackgroundColor;
        self->_editor.accessibilityIdentifier=@"agov.vdisplay.text.editor";
        self->_editor.accessibilityLabel=@"输入要发送到选定副屏的文字";
        self->_editor.delegate=self;
        self->_send=[UIButton buttonWithType:UIButtonTypeSystem];
        self->_send.enabled=NO;
        [self->_send setTitle:@"发送文本" forState:UIControlStateNormal];
        [self->_send addTarget:self action:@selector(send) forControlEvents:UIControlEventTouchUpInside];
        self->_send.accessibilityIdentifier=@"agov.vdisplay.text.send";
        UIButton *close=[UIButton buttonWithType:UIButtonTypeSystem];close.tag=2;
        [close setTitle:@"收起" forState:UIControlStateNormal];
        [close addTarget:self action:@selector(close) forControlEvents:UIControlEventTouchUpInside];
        [self->_panel addSubview:self->_label];[self->_panel addSubview:self->_editor];
        [self->_panel addSubview:self->_send];[self->_panel addSubview:close];
        [container addSubview:self->_panel];[self layout];
        if (![self->_editor becomeFirstResponder]) {
            self->_lastError=@"UIKit 未接受键盘焦点；可改用脚本 ime.InputText";
            self->_label.text=self->_lastError;
        }
        dispatch_after(dispatch_time(DISPATCH_TIME_NOW,300*NSEC_PER_MSEC),dispatch_get_main_queue(),^{
            AGDisplayKeyboardPanel *live=weakSelf;
            if(live && live->_epoch==epoch)[live embedKeyboardIfNeeded];
        });
    }];
}
- (void)textViewDidChange:(UITextView *)textView { _send.enabled=!_busy && textView.text.length>0; }
- (void)editorChanged:(NSNotification *)notification {
    if(notification.object==_editor)[self textViewDidChange:_editor];
}
- (void)send {
    if (_busy || !_source || !_editor.text.length) return;
    if (_editor.markedTextRange) { _label.text=@"请先确认中文候选词，再发送";return; }
    _busy=YES;_send.enabled=NO;
    NSString *text=[_editor.text copy];NSDictionary *source=_source;NSUInteger epoch=_epoch;
    __weak AGDisplayKeyboardPanel *weakSelf=self;
    [_input sendText:text source:source completion:^(NSDictionary *result,NSError *error) {
        AGDisplayKeyboardPanel *self=weakSelf;
        if (!self || epoch!=self->_epoch) return;
        self->_busy=NO;
        if (result) {
            self->_editor.text=@"";self->_label.text=@"目标已确认文字/选区变化";
        } else {
            self->_lastError=error.localizedDescription ?: @"结果未知，未自动重发";
            self->_label.text=self->_lastError;
            // A second tap would otherwise repeat a possibly delivered input.
            self->_editor.editable=NO;
            [self->_editor resignFirstResponder];
            [self removeEmbeddedKeyboard];self->_keyboard=CGRectZero;[self layout];
        }
        self->_send.enabled=result && self->_editor.text.length>0;
    }];
}
- (void)keyboardChanged:(NSNotification *)notification {
    if (!_source || !_panel) return;
    if(_manualKeyboard){[self layout];return;}
    CGRect screen=[notification.userInfo[UIKeyboardFrameEndUserInfoKey] CGRectValue];
    _keyboard=[_container convertRect:screen fromView:nil];[self layout];
}
- (void)keyboardHidden:(NSNotification *)notification { if(!_manualKeyboard)_keyboard=CGRectZero;[self layout]; }
- (void)close { [self closeDisplay:0]; }
- (void)removeEmbeddedKeyboard {
    if(_manualKeyboard) {
        KVoid(_manualKeyboard,@"manualKeyboardWillBeOrderedOut");KVoid(_manualKeyboard,@"deactivate");
        KVoid(_manualKeyboard,@"manualKeyboardWasOrderedOut");[_manualKeyboard removeFromSuperview];
        SEL set=NSSelectorFromString(@"setDelegate:force:");
        if(_keyboardImpl && KGet(_keyboardImpl,@"delegate")==_editor && [_keyboardImpl respondsToSelector:set])
            ((void(*)(id,SEL,id,BOOL))objc_msgSend)(_keyboardImpl,set,_previousDelegate,YES);
        _manualKeyboard=nil;_keyboardImpl=nil;_previousDelegate=nil;
    }
}
- (void)closeDisplay:(int)display {
    if (display && [_source[@"displayId"] intValue]!=display) return;
    _epoch++;_source=nil;_busy=NO;
    [self removeEmbeddedKeyboard];
    [_editor resignFirstResponder];[_panel removeFromSuperview];
    _editor=nil;_panel=nil;_label=nil;_send=nil;_keyboard=CGRectZero;
    [self restorePreviews];
}
- (NSDictionary *)status {
    return @{@"displayId":_source[@"displayId"] ?: @0,@"presented":@(_panel.superview!=nil),
        @"firstResponder":@(_editor.isFirstResponder),@"keyboardVisible":@(!CGRectIsEmpty(_keyboard) && !CGRectIsNull(_keyboard) && CGRectIntersectsRect(_container.bounds,_keyboard)),
        @"keyboardMode":_manualKeyboard ? @"embedded" : @"automatic",
        @"busy":@(_busy),@"error":_lastError ?: @""};
}
- (void)dealloc { [NSNotificationCenter.defaultCenter removeObserver:self]; }
@end
