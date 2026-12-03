#import "preview.h"
#import "host.h"
#include <math.h>

@implementation AGDisplayPreview {
    int _displayId;
    CGSize _pixels;
    CGPoint _requestedOrigin, _last;
    CGFloat _percent;
    UILabel *_titleLabel;
    UIImageView *_picture;
    UITouch *_contact;
}

- (instancetype)initWithDisplayId:(int)displayId sourcePixels:(CGSize)pixels {
    if (displayId <= 0 || !isfinite(pixels.width) || !isfinite(pixels.height) ||
        pixels.width < 1 || pixels.height < 1 || pixels.width > INT_MAX || pixels.height > INT_MAX) {
        return nil;
    }
    if ((self = [super initWithFrame:CGRectZero])) {
        _displayId = displayId;
        _pixels = pixels;
        _percent = 50;
        self.clipsToBounds = YES;
        self.backgroundColor = UIColor.blackColor;
        _titleLabel = [[UILabel alloc] init];
        _titleLabel.backgroundColor = UIColor.systemBackgroundColor;
        _titleLabel.textColor = UIColor.labelColor;
        _titleLabel.text = [NSString stringWithFormat:@"Display %d", displayId];
        _titleLabel.adjustsFontSizeToFitWidth = YES;
        _picture = [[UIImageView alloc] init];
        _picture.contentMode = UIViewContentModeScaleAspectFit;
        [self addSubview:_titleLabel];
        [self addSubview:_picture];
#if !__has_feature(objc_arc)
        [_titleLabel release];
        [_picture release];
#endif
    }
    return self;
}

- (void)layoutSubviews {
    [super layoutSubviews];
    CGFloat bar = MIN(28, self.bounds.size.height);
    _titleLabel.frame = CGRectMake(0,0,self.bounds.size.width,bar);
    _picture.frame = CGRectMake(0,bar,self.bounds.size.width,self.bounds.size.height-bar);
}

- (void)fitWithin:(UIView *)container {
    CGRect usable = UIEdgeInsetsInsetRect(container.bounds, container.safeAreaInsets);
    CGFloat scale = container.window.screen.scale;
    if (scale <= 0) scale = UIScreen.mainScreen.scale;
    CGFloat w = MIN(usable.size.width, _pixels.width / scale * _percent / 100);
    CGFloat h = MIN(usable.size.height, 28 + _pixels.height / scale * _percent / 100);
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
- (void)dealloc { [_touchHandler release]; [super dealloc]; }
#endif

- (void)cancelContact {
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
    [self removeFromSuperview];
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
            if (a <= 0) return NO;
            [self cancelContact];
            _percent = a;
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
    if (!_picture.image || scale <= 0) { [self cancelContact]; return; }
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
