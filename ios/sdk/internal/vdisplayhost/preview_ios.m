#import "preview.h"
#import "host.h"
#import <objc/message.h>
#include <math.h>

@interface AGDisplayPreview (NativeTouchObservation)
- (void)sendTouch:(UITouch *)touch action:(int)action;
- (void)cancelContact;
@end

// Observes the native view's touch stream without consuming its gesture.
@interface AGPreviewTouchObserver : UIGestureRecognizer
@property(nonatomic,assign) AGDisplayPreview *preview;
@end
@implementation AGPreviewTouchObserver
- (BOOL)canPreventGestureRecognizer:(UIGestureRecognizer *)other { return NO; }
- (BOOL)canBePreventedByGestureRecognizer:(UIGestureRecognizer *)other { return NO; }
- (void)touchesBegan:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
    [self.preview sendTouch:touches.anyObject action:0];
}
- (void)touchesMoved:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
    for (UITouch *touch in touches) [self.preview sendTouch:touch action:2];
}
- (void)touchesEnded:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
    for (UITouch *touch in touches) [self.preview sendTouch:touch action:1];
    self.state=UIGestureRecognizerStateFailed;
}
- (void)touchesCancelled:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
    [self.preview cancelContact];
    self.state=UIGestureRecognizerStateFailed;
}
@end

@implementation AGDisplayPreview {
    int _displayId;
    CGSize _pixels;
    CGPoint _requestedOrigin, _last;
    CGFloat _percent, _normalPercent;
    UIButton *_sizeButton, *_rotateButton, *_keyboardButton;
    BOOL _rotated;
    UILabel *_titleLabel;
    UIImageView *_picture;
    UITouch *_contact;
    UIView *_hostedView;
    AGPreviewTouchObserver *_hostedObserver;
}

- (instancetype)initWithDisplayId:(int)displayId sourcePixels:(CGSize)pixels {
    if (displayId <= 0 || !isfinite(pixels.width) || !isfinite(pixels.height) ||
        pixels.width < 1 || pixels.height < 1 || pixels.width > INT_MAX || pixels.height > INT_MAX) {
        return nil;
    }
    if ((self = [super initWithFrame:CGRectZero])) {
        _displayId = displayId;
        _pixels = pixels;
        _normalPercent = _percent = 50;
        self.clipsToBounds = YES;
        self.backgroundColor = UIColor.blackColor;
        _titleLabel = [[UILabel alloc] init];
        _titleLabel.backgroundColor = UIColor.systemBackgroundColor;
        _titleLabel.textColor = UIColor.labelColor;
        _titleLabel.text = [NSString stringWithFormat:@"Display %d", displayId];
        _titleLabel.adjustsFontSizeToFitWidth = YES;
        _titleLabel.userInteractionEnabled = YES;
        UIPanGestureRecognizer *drag = [[UIPanGestureRecognizer alloc] initWithTarget:self action:@selector(dragTitle:)];
        drag.maximumNumberOfTouches = 1;
        [_titleLabel addGestureRecognizer:drag];
#if !__has_feature(objc_arc)
        [drag release];
#endif
        _picture = [[UIImageView alloc] init];
        _picture.contentMode = UIViewContentModeScaleAspectFit;
        [self addSubview:_titleLabel];
        [self addSubview:_picture];
        _sizeButton=[UIButton buttonWithType:UIButtonTypeSystem];
        _rotateButton=[UIButton buttonWithType:UIButtonTypeSystem];
        [_sizeButton addTarget:self action:@selector(toggleSize) forControlEvents:UIControlEventTouchUpInside];
        [_rotateButton addTarget:self action:@selector(toggleRotation) forControlEvents:UIControlEventTouchUpInside];
        [_rotateButton setImage:[UIImage systemImageNamed:@"rotate.right"] forState:UIControlStateNormal];
        _rotateButton.accessibilityLabel=@"旋转预览";
        [self addSubview:_sizeButton];
        [self addSubview:_rotateButton];
        _keyboardButton=[UIButton buttonWithType:UIButtonTypeSystem];
        [_keyboardButton setImage:[UIImage systemImageNamed:@"keyboard"] forState:UIControlStateNormal];
        _keyboardButton.accessibilityLabel=@"副屏文字输入";
        _keyboardButton.accessibilityIdentifier=[NSString stringWithFormat:@"agov.preview.keyboard.%d",displayId];
        [_keyboardButton addTarget:self action:@selector(openKeyboard) forControlEvents:UIControlEventTouchUpInside];
        [self addSubview:_keyboardButton];
#if !__has_feature(objc_arc)
        [_titleLabel release];
        [_picture release];
#endif
    }
    return self;
}

- (void)layoutSubviews {
    [super layoutSubviews];
    BOOL full=_percent>=100, minimized=_percent<10;
    CGFloat w=self.bounds.size.width, h=self.bounds.size.height;
    CGFloat bar=full ? 0 : MIN(32,h);
    _titleLabel.hidden=full;
    _rotateButton.hidden=full || minimized || _pixels.width<=_pixels.height;
    _keyboardButton.hidden=minimized || !_hostedView || !self.keyboardHandler;
    BOOL restore=full || minimized;
    _sizeButton.accessibilityLabel=restore ? @"还原预览" : @"放大预览";
    [_sizeButton setImage:[UIImage systemImageNamed:restore ? @"arrow.down.right.and.arrow.up.left" : @"arrow.up.left.and.arrow.down.right"] forState:UIControlStateNormal];
    CGFloat top=full ? self.safeAreaInsets.top : 0;
    NSInteger buttons=1+(!_rotateButton.hidden)+(!_keyboardButton.hidden);
    CGFloat buttonW=MIN(36,MAX(1,(w-self.safeAreaInsets.right)/buttons));
    CGFloat right=MAX(0,w-self.safeAreaInsets.right);
    _sizeButton.frame=CGRectMake(MAX(0,right-buttonW),top,buttonW,32);right-=buttonW;
    if (!_rotateButton.hidden) { _rotateButton.frame=CGRectMake(MAX(0,right-buttonW),top,buttonW,32);right-=buttonW; }
    if (!_keyboardButton.hidden) { _keyboardButton.frame=CGRectMake(MAX(0,right-buttonW),top,buttonW,32);right-=buttonW; }
    _titleLabel.frame=CGRectMake(2,0,MAX(0,right-4),bar);
    _picture.hidden=minimized;
    CGRect area=CGRectMake(0,bar,w,MAX(0,h-bar));
    _picture.bounds=(CGRect){CGPointZero,_rotated ? CGSizeMake(area.size.height,area.size.width) : area.size};
    _picture.center=CGPointMake(CGRectGetMidX(area),CGRectGetMidY(area));
    _picture.transform=_rotated ? CGAffineTransformMakeRotation(M_PI_2) : CGAffineTransformIdentity;
    if (_hostedView) {
        CGSize source=_hostedView.bounds.size;
        // Do not install a zero transform while an asynchronous remote view
        // is still waiting for its first layout. Keep source pixel geometry.
        if (source.width<=0 || source.height<=0) {
            CGFloat density=MAX(UIScreen.mainScreen.scale,1.0);
            source=CGSizeMake(_pixels.width/density,_pixels.height/density);
            _hostedView.bounds=(CGRect){CGPointZero,source};
            [_hostedView setNeedsLayout];
        }
        CGFloat factor=(source.width>0 && source.height>0) ?
            MIN(_picture.bounds.size.width/source.width,_picture.bounds.size.height/source.height) : 0;
        _hostedView.transform=CGAffineTransformMakeScale(factor,factor);
        _hostedView.center=CGPointMake(CGRectGetMidX(_picture.bounds),CGRectGetMidY(_picture.bounds));
    }

}

- (BOOL)normalizedScreenPoint:(CGPoint)source result:(CGPoint *)result {
    UIWindow *window=self.window;
    SEL overlayReady=NSSelectorFromString(@"agovPreviewInputReady");
    BOOL registered=[window respondsToSelector:overlayReady] &&
        ((BOOL(*)(id,SEL))objc_msgSend)(window,overlayReady);
    if (!_hostedView || !window || window.hidden || (!window.isKeyWindow && !registered) || self.hidden || _percent<10 ||
        !isfinite(source.x) || !isfinite(source.y) || source.x<0 || source.y<0 ||
        source.x>=_pixels.width || source.y>=_pixels.height) return NO;
    CGPoint local=CGPointMake(source.x/_pixels.width*_hostedView.bounds.size.width,
                             source.y/_pixels.height*_hostedView.bounds.size.height);
    CGPoint point=[_hostedView convertPoint:local toView:window];
    UIView *hit=[window hitTest:point withEvent:nil];
    if (hit!=_hostedView && ![hit isDescendantOfView:_hostedView]) return NO;
    CGPoint screen=[window convertPoint:point toCoordinateSpace:window.screen.coordinateSpace];
    CGRect bounds=window.screen.bounds;
    if (!CGRectContainsPoint(bounds,screen)) return NO;
    if (result) *result=CGPointMake((screen.x-bounds.origin.x)/bounds.size.width,
                                   (screen.y-bounds.origin.y)/bounds.size.height);
    return YES;
}
- (void)setHostedView:(UIView *)view {
    [self cancelContact];
    _hostedObserver.preview=nil;
    if (_hostedObserver) [_hostedView removeGestureRecognizer:_hostedObserver];
    _hostedObserver=nil;
    [_hostedView removeFromSuperview];
    _hostedView=view;
    _picture.userInteractionEnabled=view!=nil;
    if (view) {
        [_picture addSubview:view];
        _hostedObserver=[[AGPreviewTouchObserver alloc] initWithTarget:nil action:NULL];
        _hostedObserver.preview=self;
        _hostedObserver.cancelsTouchesInView=NO;
        _hostedObserver.delaysTouchesBegan=NO;
        _hostedObserver.delaysTouchesEnded=NO;
        [view addGestureRecognizer:_hostedObserver];
#if !__has_feature(objc_arc)
        [_hostedObserver release];
#endif
    }
    [self setNeedsLayout];
}
- (BOOL)wantsFrame { return !_hostedView && self.superview && !self.hidden && _percent>=10; }
- (void)dragTitle:(UIPanGestureRecognizer *)drag {
    UIView *container = self.superview;
    if (!container || _percent >= 100) return;
    if (drag.state == UIGestureRecognizerStateBegan) {
        [container bringSubviewToFront:self];
    } else if (drag.state != UIGestureRecognizerStateChanged && drag.state != UIGestureRecognizerStateEnded) {
        return;
    }
    CGPoint delta = [drag translationInView:container];
    CGFloat scale = container.window.screen.scale ?: UIScreen.mainScreen.scale;
    _requestedOrigin = CGPointMake((self.frame.origin.x + delta.x) * scale,
                                   (self.frame.origin.y + delta.y) * scale);
    [self fitWithin:container];
    [drag setTranslation:CGPointZero inView:container];
}
- (void)toggleSize { [self applyCommand:4 a:(_percent>=100 || _percent<10 ? (int)_normalPercent : 100) b:0 text:nil inContainer:self.superview]; }
- (void)openKeyboard { [self cancelContact]; if(self.keyboardHandler)self.keyboardHandler(_displayId); }
- (void)toggleRotation {
    [self cancelContact];
    _rotated=!_rotated;
    [self fitWithin:self.superview];
    [self setNeedsLayout];
}
- (void)fitWithin:(UIView *)container {
    if (!container) return;
    if (_percent>=100) { self.frame=container.bounds; return; }
    CGRect usable=UIEdgeInsetsInsetRect(container.bounds, container.safeAreaInsets);
    CGFloat scale=container.window.screen.scale ?: UIScreen.mainScreen.scale;
    CGFloat sourceW=_rotated ? _pixels.height : _pixels.width;
    CGFloat sourceH=_rotated ? _pixels.width : _pixels.height;
    CGFloat w=MIN(usable.size.width,_percent<10 ? 120 : MAX(96,sourceW/scale*_percent/100));
    CGFloat h=MIN(usable.size.height,_percent<10 ? 32 : 32+sourceH/scale*_percent/100);
    CGFloat x = MAX(CGRectGetMinX(usable), MIN(_requestedOrigin.x/scale, CGRectGetMaxX(usable)-w));
    CGFloat y = MAX(CGRectGetMinY(usable), MIN(_requestedOrigin.y/scale, CGRectGetMaxY(usable)-h));
    CGRect frame = CGRectMake(x,y,MAX(0,w),MAX(0,h));
    if (CGRectEqualToRect(self.frame,frame)) return;
    self.frame = frame;
    [self setNeedsLayout];
    [self layoutIfNeeded];
}

- (void)emitTouch:(int)action {
    if (self.touchHandler) self.touchHandler(_displayId,action,(int)_last.x,(int)_last.y);
    else AGDeliverPreviewTouch(_displayId,action,(int)_last.x,(int)_last.y);
}
#if !__has_feature(objc_arc)
- (void)dealloc {
    _hostedObserver.preview=nil;
    [_scriptCancelHandler release];
    [_touchHandler release];
    [_keyboardHandler release];
    [super dealloc];
}
#endif

- (void)cancelContact {
    if (self.scriptCancelHandler) self.scriptCancelHandler();
    if (!_contact) return;
    _contact = nil;
    [self emitTouch:3];
}

- (void)willMoveToSuperview:(UIView *)view {
    if (self.superview != view) [self cancelContact];
    [super willMoveToSuperview:view];
}

- (void)hidePreview {
    [self cancelContact];
    self.hidden = YES;
    _picture.image = nil;
    // Remote scenes need their hosting window even while the chrome is hidden.
    // Detaching it discards the local render context used by background capture.
    if (!_hostedView) [self removeFromSuperview];
}

- (BOOL)applyCommand:(int)command a:(int)a b:(int)b text:(NSString *)text inContainer:(UIView *)container {
    if (!NSThread.isMainThread) return NO;
    switch (command) {
        case 1:
            if (!container || [container isDescendantOfView:self]) return NO;
            [container addSubview:self];
            self.hidden = NO;
            break;
        case 2: [self hidePreview]; return YES;
        case 3: _titleLabel.text = text; return YES;
        case 4:

            [self cancelContact];
            _percent = a;
            if (a>=10 && a<100) _normalPercent=a;
            if (a<10) _picture.image=nil;
            if (a>=100) [self.superview bringSubviewToFront:self];
            [self setNeedsLayout];
            break;
        case 5:
            [self cancelContact];
            _requestedOrigin = CGPointMake(a,b);
            break;
        default: return NO;
    }
    if (self.superview) [self fitWithin:self.superview];
    return YES;
}

- (void)presentThumbnail:(UIImage *)image {
    if (!self.superview || self.hidden) return;
    if (!image) [self cancelContact];
    _picture.image=image;
}
- (void)presentImage:(CGImageRef)frame {
    if (!NSThread.isMainThread || !self.superview || self.hidden) return;
    if (!frame) { [self cancelContact]; _picture.image = nil; return; }
    CGSize size = CGSizeMake(CGImageGetWidth(frame),CGImageGetHeight(frame));
    if (!CGSizeEqualToSize(_pixels,size)) {
        [self cancelContact]; _pixels = size;
    }
    [self fitWithin:self.superview];
    _picture.image = [UIImage imageWithCGImage:frame];
}

- (void)sendTouch:(UITouch *)touch action:(int)action {
    CGSize size = _picture.bounds.size;
    CGFloat scale = MIN(size.width/_pixels.width,size.height/_pixels.height);
    if (_percent<10 || (!_picture.image && !_hostedView) || scale <= 0) { [self cancelContact]; return; }
    CGPoint p = [touch locationInView:_picture];
    CGFloat x = (p.x-(size.width-_pixels.width*scale)/2)/scale;
    CGFloat y = (p.y-(size.height-_pixels.height*scale)/2)/scale;
    if (action == 0) {
        if (_contact || x<0 || y<0 || x>=_pixels.width || y>=_pixels.height) return;
        _contact = touch;
    }
    if (_contact != touch) return;
    _last = CGPointMake(MAX(0,MIN(_pixels.width-1,floor(x))),MAX(0,MIN(_pixels.height-1,floor(y))));
    if (action == 1) _contact = nil;
    [self emitTouch:action];
}
- (void)touchesBegan:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event { [self sendTouch:touches.anyObject action:0]; }
- (void)touchesMoved:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event { if (_contact && [touches containsObject:_contact]) [self sendTouch:_contact action:2]; }
- (void)touchesEnded:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event { if (_contact && [touches containsObject:_contact]) [self sendTouch:_contact action:1]; }
- (void)touchesCancelled:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event { [self cancelContact]; }
@end
