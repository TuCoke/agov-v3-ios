#import "display_host.h"
#import "preview.h"
#import "frame_pipe.h"
#import "control_pipe.h"
#import <QuartzCore/QuartzCore.h>

@interface AGApplicationDisplay : NSObject
@property(nonatomic, copy) NSString *bundleID;
@property(nonatomic, copy) NSString *nodeToken;
@property(nonatomic) BOOL attached;
@property(nonatomic) CGSize pixels;
@property(nonatomic) CGFloat scale;
@property(nonatomic) uint64_t sequence;
@property(nonatomic) uint64_t generation;
@property(nonatomic, strong) UIViewController *content;
@property(nonatomic, weak) UIView<UIKeyInput> *textTarget;
@property(nonatomic, strong) AGDisplayPreview *preview;
@property(nonatomic, strong) NSMutableDictionary<NSNumber *, UIView *> *contacts;
@property(nonatomic, strong) NSMutableDictionary<NSNumber *, NSValue *> *lastPoints;
@end
@implementation AGApplicationDisplay
@end

@implementation AGApplicationDisplayHost {
    __weak UIView *_container;
    NSMutableDictionary<NSNumber *, AGApplicationDisplay *> *_displays;
    UIViewController *(^_factory)(NSString *);
    int _lastID;
    BOOL _remote;
    CADisplayLink *_refresh;
    NSCondition *_frameCapacity;
    dispatch_queue_t _media;
    AGFramePipe *_framePipe;
    AGControlPipe *_controlPipe;
    NSUInteger _pendingFrames, _pendingBytes;
}

- (instancetype)initWithContainer:(UIView *)container factory:(UIViewController *(^)(NSString *))factory {
    return [self initWithContainer:container factory:factory remoteMediaFD:-1];
}
- (instancetype)initWithContainer:(UIView *)container factory:(UIViewController *(^)(NSString *))factory remoteMediaFD:(int)fd {
    if ((self = [super init])) {
        _container = container;
        _factory = [factory copy];
        _displays = [NSMutableDictionary dictionary];
        _remote=fd>=0;
        _framePipe=_remote ? [[AGFramePipe alloc] initWithWriterFD:fd] : [AGFramePipe new];
        if (!_framePipe) return nil;
        if (!_remote) {
            __weak AGApplicationDisplayHost *weakHost=self;
            _controlPipe=[[AGControlPipe alloc] initWithHandler:^NSDictionary *(NSString *op,NSDictionary *params,NSError **error){
                return [weakHost localRequest:op parameters:params error:error];
            }];
            if (!_controlPipe) return nil;
        }
        _frameCapacity = [NSCondition new];
        _media = dispatch_queue_create("dev.gomaton.display.frames", DISPATCH_QUEUE_SERIAL);
    }
    return self;
}

- (UIImage *)render:(AGApplicationDisplay *)display {
    UIView *view = display.content.view;
    if (!view || (display.attached && !view.window) || CGRectIsEmpty(view.bounds)) return nil;
    [view layoutIfNeeded];
    UIGraphicsImageRendererFormat *format = [UIGraphicsImageRendererFormat defaultFormat];
    format.preferredRange = UIGraphicsImageRendererFormatRangeStandard;
    format.scale = display.scale;
    format.opaque = YES;
    UIGraphicsImageRenderer *renderer = [[UIGraphicsImageRenderer alloc] initWithSize:display.pixels format:format];
    return [renderer imageWithActions:^(UIGraphicsImageRendererContext *context) {
        CGContextScaleCTM(context.CGContext,display.pixels.width/view.bounds.size.width,display.pixels.height/view.bounds.size.height);
        [view.layer renderInContext:context.CGContext];
    }];
}

- (void)refreshVisibleDisplays {
    for (AGApplicationDisplay *display in _displays.allValues) {
        if (display.content && display.preview.window && !display.preview.hidden) {
            @autoreleasepool { [display.preview presentImage:[self render:display].CGImage]; }
        }
    }
}

// Reserve before allocating a pixel buffer. The UI thread must stay available
// to service control requests while the media consumer is busy.
- (BOOL)reserveFrameBytes:(NSUInteger)bytes {
    [_frameCapacity lock];
    while (_pendingFrames >= 8 || _pendingBytes + bytes > 128u*1024*1024) {
        if (NSThread.isMainThread) { [_frameCapacity unlock]; return NO; }
        [_frameCapacity wait];
    }
    ++_pendingFrames;
    _pendingBytes += bytes;
    [_frameCapacity unlock];
    return YES;
}

- (void)releaseFrameBytes:(NSUInteger)bytes {
    [_frameCapacity lock];
    --_pendingFrames;
    _pendingBytes -= bytes;
    [_frameCapacity broadcast];
    [_frameCapacity unlock];
}

- (BOOL)copyPixels:(AGApplicationDisplay *)display into:(void *)destination {
    UIImage * __attribute__((objc_precise_lifetime)) image = [self render:display];
    CGImageRef frame = image.CGImage;
    if (!frame) return NO;
    size_t width = CGImageGetWidth(frame), height = CGImageGetHeight(frame);
    if (width != display.pixels.width || height != display.pixels.height) return NO;
    CGColorSpaceRef rgb = CGColorSpaceCreateDeviceRGB();
    CGContextRef context = CGBitmapContextCreate(destination,width,height,8,width*4,rgb,
                                kCGImageAlphaNoneSkipLast | kCGBitmapByteOrder32Big);
    CGColorSpaceRelease(rgb);
    if (!context) return NO;
    CGContextDrawImage(context,CGRectMake(0,0,width,height),frame);
    CGContextRelease(context);
    uint8_t *pixels = destination;
    for (size_t i=3; i<width*height*4; i+=4) pixels[i]=255;
    return YES;
}
- (int)copyDisplay:(int)identifier generation:(uint64_t)generation width:(int)w height:(int)h into:(void *)pixels {
    AGApplicationDisplay *display=_displays[@(identifier)];
    if (!display || display.generation!=generation || display.pixels.width!=w || display.pixels.height!=h) return -5;
    return [self copyPixels:display into:pixels] ? 0 : -1;
}

- (NSDictionary *)capture:(AGApplicationDisplay *)display identifier:(int)identifier {
    size_t width=display.pixels.width,height=display.pixels.height;
    NSMutableData *bytes=[NSMutableData dataWithLength:width*height*4];
    if (![self copyPixels:display into:bytes.mutableBytes]) return nil;
    uint64_t sequence = ++display.sequence;
    dispatch_async(_media,^{
        [self releaseFrameBytes:bytes.length];
        AGFrameFields f={identifier,(uint32_t)width,(uint32_t)height,(uint32_t)width*4,sequence,0};
        [self->_framePipe send:f pixels:bytes];
    });
    return @{@"sequence":@(sequence), @"_connectionEpoch":@1};
}

// Detached display views have no system first responder. Keep editing focus
// per display and never use UIApplication's key window for text delivery.
static UIView<UIKeyInput> *editableView(UIView *view, UIView *root) {
    while (view) {
        if ([view isKindOfClass:UITextField.class] && ((UITextField *)view).enabled)
            return (UITextField *)view;
        if ([view isKindOfClass:UITextView.class] && ((UITextView *)view).editable)
            return (UITextView *)view;
        if (view==root) break;
        view=view.superview;
    }
    return nil;
}

// Route controls and scrolling inside this host's UIKit content only.
- (BOOL)touch:(NSDictionary *)p display:(AGApplicationDisplay *)display {
    UIView *root=display.content.view;
    NSNumber *finger=p[@"fingerId"];
    if (!root || !finger || finger.integerValue<0 || finger.integerValue>=10) return NO;
    if (!p[@"action"]) return NO;
    NSInteger action=[p[@"action"] integerValue];
    if ((action==0 || action==2) && (!p[@"x"] || !p[@"y"])) return NO;
    UIView *target=display.contacts[finger];
    CGPoint point=CGPointMake([p[@"x"] doubleValue],[p[@"y"] doubleValue]);
    if (display.attached) {
        if (!root.window) return NO;
        point.x=root.bounds.origin.x+point.x*root.bounds.size.width/display.pixels.width;
        point.y=root.bounds.origin.y+point.y*root.bounds.size.height/display.pixels.height;
    }
    CGPoint last=[display.lastPoints[finger] CGPointValue];
    if (action==0) {
        if (target || !CGRectContainsPoint(root.bounds,point)) return NO;
        target=[root hitTest:point withEvent:nil];
        while (target && ![target isKindOfClass:UIControl.class] && ![target isKindOfClass:UIScrollView.class])
            target=target==root ? nil : target.superview;
        if (!target) { display.textTarget=nil; return NO; }
        display.contacts[finger]=target;
    } else if (!target || (target!=root && ![target isDescendantOfView:root])) {
        [display.contacts removeObjectForKey:finger];
        [display.lastPoints removeObjectForKey:finger];
        return NO;
    }
    if (action==2 && [target isKindOfClass:UIScrollView.class]) {
        UIScrollView *scroll=(UIScrollView *)target;
        UIEdgeInsets insets=scroll.adjustedContentInset;
        CGPoint offset=scroll.contentOffset;
        offset.x=MAX(-insets.left,MIN(scroll.contentSize.width-scroll.bounds.size.width+insets.right,offset.x+last.x-point.x));
        offset.y=MAX(-insets.top,MIN(scroll.contentSize.height-scroll.bounds.size.height+insets.bottom,offset.y+last.y-point.y));
        [scroll setContentOffset:offset animated:NO];
    }
    if (action==0 || action==2) display.lastPoints[finger]=[NSValue valueWithCGPoint:point];
    else if (action==1 || action==3) {
        [display.contacts removeObjectForKey:finger];
        [display.lastPoints removeObjectForKey:finger];
        if (action==1) {
            UIView<UIKeyInput> *field=editableView(target,root);
            display.textTarget=field && CGRectContainsPoint(field.bounds,[field convertPoint:last fromView:root]) ? field:nil;
        }
        if (action==1 && [target isKindOfClass:UIControl.class] && [(UIControl *)target isEnabled] &&
            CGRectContainsPoint(target.bounds,[target convertPoint:last fromView:root])) {
            [(UIControl *)target sendActionsForControlEvents:UIControlEventTouchUpInside];
        }
    } else return NO;
    return YES;
}

// Project host view coordinates into the same pixel grid used by touch routing.
static void collectViewNodes(UIView *view, UIView *root, AGApplicationDisplay *display,
                             NSInteger index, NSMutableArray *nodes) {
    if (view.hidden || view.alpha <= 0.01 || nodes.count >= 4096) return;
    CGRect bounds = [view convertRect:view.bounds toView:root];
    if (!CGRectIntersectsRect(bounds, root.bounds)) return;
    CGFloat sx = display.pixels.width / root.bounds.size.width;
    CGFloat sy = display.pixels.height / root.bounds.size.height;
    UIControl *control = [view isKindOfClass:UIControl.class] ? (UIControl *)view : nil;
    UITextField *field = [view isKindOfClass:UITextField.class] ? (UITextField *)view : nil;
    UITextView *text = [view isKindOfClass:UITextView.class] ? (UITextView *)view : nil;
    BOOL secure = field.secureTextEntry || text.secureTextEntry;
    // Detached UIKit views can have a title/text before AX publishes a label or value.
    NSString *label = secure ? nil : view.accessibilityLabel;
    NSString *value = secure ? nil : view.accessibilityValue;
    if (!secure && !label.length) {
        if ([view isKindOfClass:UIButton.class]) label = [(UIButton *)view currentTitle];
        else if ([view isKindOfClass:UILabel.class]) label = [(UILabel *)view text];
    }
    if (!secure && !value.length) value = field ? field.text : text.text;
    CGRect local = view.frame;
    [nodes addObject:@{@"x":@((bounds.origin.x-root.bounds.origin.x)*sx),
                       @"y":@((bounds.origin.y-root.bounds.origin.y)*sy),
                       @"w":@(bounds.size.width*sx), @"h":@(bounds.size.height*sy),
                       @"bpx":@(local.origin.x*sx), @"bpy":@(local.origin.y*sy),
                       @"bpw":@(local.size.width*sx), @"bph":@(local.size.height*sy),
                       @"bundle":display.bundleID ?: @"", @"class2":NSStringFromClass(view.class),
                       @"id":view.accessibilityIdentifier ?: @"", @"label":label ?: @"",
                       @"value":value ?: @"",
                       @"enabled":[NSNumber numberWithBool:(!control || control.enabled)], @"selected":@(control.selected),
                       @"clickable":[NSNumber numberWithBool:(control && control.enabled)], @"editable":[NSNumber numberWithBool:(field || text.editable)],
                       @"checked":[NSNumber numberWithBool:([view isKindOfClass:UISwitch.class] && ((UISwitch *)view).on)],
                       @"password":@(secure), @"scrollable":@([view isKindOfClass:UIScrollView.class]),
                       @"indexInParent":@(index), @"childCount":@(view.subviews.count)}];
    if (secure) return;
    NSInteger childIndex=0;
    for (UIView *child in view.subviews) collectViewNodes(child,root,display,childIndex++,nodes);
}

- (NSDictionary *)perform:(NSString *)op parameters:(NSDictionary *)p {
    NSNumber *key = p[@"displayId"];
    AGApplicationDisplay *display = key ? _displays[key] : nil;
    if ([op isEqual:@"capabilities"]) return @{@"ready":@(_framePipe.connected),@"manualTouch":@NO,@"_connectionEpoch":@1};
    if ([op isEqual:@"list"]) {
        NSMutableArray *items = [NSMutableArray array];
        for (NSNumber *identifier in [_displays.allKeys sortedArrayUsingSelector:@selector(compare:)]) {
            NSString *bundle = _displays[identifier].bundleID;
            [items addObject:@{@"displayId":identifier,@"topPackage":bundle ?: @""}];
        }
        return @{@"displays":items,@"_connectionEpoch":@1};
    }
    if ([op isEqual:@"create"]) {
        NSInteger w=[p[@"width"] integerValue], h=[p[@"height"] integerValue];
        if ((_remote && _displays.count>=16) || w<=0 || h<=0 || w>8192 || h>8192 || w*h>33554432 || _lastID==INT_MAX) return nil;
        key = @(++_lastID);
        display = [AGApplicationDisplay new];
        display.pixels = CGSizeMake(w,h);
        display.contacts=[NSMutableDictionary dictionary];
        display.lastPoints=[NSMutableDictionary dictionary];
        // Integral points make even odd source dimensions exactly representable.
        display.scale = 1;
        display.preview = [[AGDisplayPreview alloc] initWithDisplayId:key.intValue sourcePixels:display.pixels];
        if (!display.preview) return nil;
        if (_remote) {
            AGFramePipe *pipe=_framePipe;
            dispatch_queue_t queue=_media;
            display.preview.touchHandler=^(int displayId,int action,int x,int y) {
                dispatch_async(queue,^{ [pipe sendTouch:displayId action:action x:x y:y]; });
            };
        }
        display.content=[UIViewController new];
        display.content.view.frame=(CGRect){CGPointZero,display.pixels};
        display.content.view.backgroundColor=UIColor.blackColor;
        _displays[key]=display;
        return @{@"displayId":key,@"_connectionEpoch":@1};
    }
    if (!display) return nil;
    if ([op isEqual:@"launch"]) {
        NSString *bundle = p[@"bundleId"];
        if (![bundle isEqual:NSBundle.mainBundle.bundleIdentifier]) return nil;
        UIViewController *content = _factory(bundle);
        if (!content) return nil;
        [display.preview hidePreview];
        display.attached=content.viewIfLoaded.window!=nil;
        display.bundleID=bundle;
        display.textTarget=nil;
        [display.contacts removeAllObjects];
        [display.lastPoints removeAllObjects];
        uint64_t retiredSequence=++display.sequence;
        dispatch_async(_media,^{
            AGFrameFields reset={key.unsignedIntValue,0,0,0,retiredSequence,1};
            [self->_framePipe send:reset pixels:nil];
        });
        display.generation++;
        display.nodeToken=NSUUID.UUID.UUIDString;
        display.content = content;
        if (!display.attached) content.view.frame = (CGRect){CGPointZero,display.pixels};
        [content.view setNeedsLayout];
    } else if ([op isEqual:@"preview"]) {
        int command = [p[@"command"] intValue];
        if (![display.preview applyCommand:command a:[p[@"a"] intValue] b:[p[@"b"] intValue]
                                      text:p[@"text"] inContainer:_container]) return nil;
        if (command==1 && !_refresh) {
            _refresh=[CADisplayLink displayLinkWithTarget:self selector:@selector(refreshVisibleDisplays)];
            _refresh.preferredFramesPerSecond=15;
            [_refresh addToRunLoop:NSRunLoop.mainRunLoop forMode:NSRunLoopCommonModes];
        }
    } else if ([op isEqual:@"preview-image"]) {
        if (!display.attached || !display.content.viewIfLoaded.window) return nil;
        UIView *v=display.content.view;
        if (CGRectIsEmpty(v.bounds)) return nil;
        CGFloat ratio=MIN(1,640.0/MAX(display.pixels.width,display.pixels.height));
        CGSize size=CGSizeMake(MAX(1,round(display.pixels.width*ratio)),MAX(1,round(display.pixels.height*ratio)));
        UIGraphicsImageRendererFormat *fmt=[UIGraphicsImageRendererFormat defaultFormat]; fmt.scale=1; fmt.opaque=YES;
        UIImage *image=[[[UIGraphicsImageRenderer alloc] initWithSize:size format:fmt] imageWithActions:^(UIGraphicsImageRendererContext *c){
            CGContextScaleCTM(c.CGContext,size.width/v.bounds.size.width,size.height/v.bounds.size.height);
            [v.layer renderInContext:c.CGContext];
        }];
        NSData *jpeg=UIImageJPEGRepresentation(image,0.72);
        return jpeg ? @{@"jpeg":[jpeg base64EncodedStringWithOptions:0]} : nil;
    } else if ([op isEqual:@"nodes"] || [op isEqual:@"node-click"]) {
        UIView *root=display.content.view;
        if (!display.nodeToken || CGRectIsEmpty(root.bounds) || (display.attached && !root.window)) return nil;
        if ([op isEqual:@"nodes"]) {
            [root layoutIfNeeded];
            NSMutableArray *nodes=[NSMutableArray array];
            collectViewNodes(root,root,display,-1,nodes);
            return @{@"token":display.nodeToken,@"nodes":nodes,@"_connectionEpoch":@1};
        }
        // Verify identity and dispatch on the same main-thread request.
        if (![display.nodeToken isEqual:p[@"token"]] || !p[@"x"] || !p[@"y"]) return nil;
        NSMutableDictionary *event=[p mutableCopy];
        event[@"fingerId"]=@0; event[@"action"]=@0;
        if (![self touch:event display:display]) return nil;
        event[@"action"]=@1;
        if (![self touch:event display:display]) return nil;
    } else if ([op isEqual:@"touch"]) {
        if (![self touch:p display:display]) return nil;
    } else if ([op isEqual:@"input-text"]) {
        UIView<UIKeyInput> *field=display.textTarget;
        if ((display.attached && !display.content.viewIfLoaded.window) || !p[@"text"] || !field || ![field isDescendantOfView:display.content.view] ||
            editableView(field,display.content.view)!=field) return nil;
        [field insertText:p[@"text"]];
    } else if ([op isEqual:@"capture-target"]) {
        if (!display.content) return nil;
        BOOL live=display.generation && (!display.attached || display.content.viewIfLoaded.window);
        return @{@"contextId":live ? key : @0, @"sceneId":live ? key.stringValue : @"",
                 @"bundleId":display.bundleID ?: @"", @"generation":@(display.generation),
                 @"displayId":key,@"width":@(display.pixels.width),@"height":@(display.pixels.height),
                 @"scale":@(display.content.view.contentScaleFactor),@"_connectionEpoch":@1};
    } else if ([op isEqual:@"destroy"]) {
        [display.preview hidePreview];
        [_displays removeObjectForKey:key];
        uint64_t finalSequence=++display.sequence;
        dispatch_async(_media,^{ AGFrameFields f={key.unsignedIntValue,0,0,0,finalSequence,1}; [self->_framePipe send:f pixels:nil]; });
    } else return nil;
    BOOL visible = NO;
    for (AGApplicationDisplay *d in _displays.allValues) if (d.preview.superview) {visible=YES;break;}
    if (!visible) { [_refresh invalidate]; _refresh=nil; }
    return @{@"_connectionEpoch":@1};
}

- (void)closeDisplays {
    NSCAssert(NSThread.isMainThread,@"Close displays on the UIKit thread");
    for (NSNumber *identifier in _displays.allKeys) {
        [self perform:@"destroy" parameters:@{@"displayId":identifier}];
    }
    [_refresh invalidate];
    _refresh=nil;
}
- (NSDictionary *)request:(NSString *)op parameters:(NSDictionary *)p error:(NSError **)error {
    if (_remote || NSThread.isMainThread) return [self localRequest:op parameters:p error:error];
    return [_controlPipe request:op parameters:p error:error];
}

- (NSDictionary *)localRequest:(NSString *)op parameters:(NSDictionary *)p error:(NSError **)error {
    for (NSString *key in @[@"displayId",@"width",@"height",@"command",@"a",@"b",@"action",@"fingerId",@"x",@"y"]) {
        if (p[key] && ![p[key] isKindOfClass:NSNumber.class]) return nil;
    }
    for (NSString *key in @[@"text",@"bundleId",@"token"]) {
        if (p[key] && ![p[key] isKindOfClass:NSString.class]) return nil;
    }
    __block NSDictionary *result;
    if ([op isEqual:@"capture-now"]) {
        NSNumber *identifier = p[@"displayId"];
        __block AGApplicationDisplay *display;
        void (^lookup)(void)=^{ if (identifier) display=self->_displays[identifier]; };
        if (NSThread.isMainThread) lookup(); else dispatch_sync(dispatch_get_main_queue(),lookup);
        NSUInteger size=(NSUInteger)display.pixels.width * (NSUInteger)display.pixels.height * 4;
        if (_framePipe.connected && display && [self reserveFrameBytes:size]) {
            void (^capture)(void)=^{
                if (self->_displays[identifier]==display)
                    result=[self capture:display identifier:identifier.intValue];
            };
            if (NSThread.isMainThread) capture(); else dispatch_sync(dispatch_get_main_queue(),capture);
            if (!result) [self releaseFrameBytes:size];
        }
    } else {
        void (^work)(void)=^{result=[self perform:op parameters:p];};
        if (NSThread.isMainThread) work(); else dispatch_sync(dispatch_get_main_queue(),work);
    }
    if (!result && error) {
        NSString *message=[NSString stringWithFormat:@"Application display host could not perform %@ for display %@ (bundle %@)",
                           op,p[@"displayId"] ?: @"-",p[@"bundleId"] ?: @"-"];
        *error=[NSError errorWithDomain:@"dev.gomaton.display" code:1 userInfo:@{NSLocalizedDescriptionKey:message}];
    }
    return result;
}
@end
