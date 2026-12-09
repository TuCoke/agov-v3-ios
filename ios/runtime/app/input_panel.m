#import "input_panel.h"
#import "jetsam_guard.h"
#import <QuartzCore/QuartzCore.h>
#import <objc/message.h>

typedef struct {
    float m11, m12, m13, m14, m15;
    float m21, m22, m23, m24, m25;
    float m31, m32, m33, m34, m35;
    float m41, m42, m43, m44, m45;
} AGCAColorMatrix;

@implementation AGInputPanel

- (instancetype)initWithFrame:(CGRect)frame {
    self = [super initWithFrame:frame];
    if (self) {
        // Non-zero view alpha keeps UIKit hit-testing active; colorMatrix zeroes rendered alpha.
        self.backgroundColor = [UIColor colorWithWhite:0.0 alpha:0.01];
        self.opaque = NO;
        self.userInteractionEnabled = YES;
        self.multipleTouchEnabled = YES;
        [self installTransparentColorMatrixFilter];
    }
    return self;
}

- (void)installTransparentColorMatrixFilter {
    Class filterClass = NSClassFromString(@"CAFilter");
    if (!filterClass) return;
    SEL withType = NSSelectorFromString(@"filterWithType:");
    if (![filterClass respondsToSelector:withType]) return;
    id filter = ((id (*)(id, SEL, id))objc_msgSend)(filterClass, withType, @"colorMatrix");
    if (!filter) return;
    AGCAColorMatrix zeroAlpha = {
        1, 0, 0, 0, 0,
        0, 1, 0, 0, 0,
        0, 0, 1, 0, 0,
        0, 0, 0, 0, 0,
    };
    NSValue *matrixVal = [NSValue valueWithBytes:&zeroAlpha objCType:@encode(AGCAColorMatrix)];
    @try {
        [filter setValue:matrixVal forKey:@"inputColorMatrix"];
        self.layer.filters = @[filter];
    } @catch (NSException *ignored) {
    }
}

@end

// Global 10-finger state machine with UP-failure circuit breaker.
static BOOL ag_contact_active[10];
static CGPoint ag_contact_pos[10];
static BOOL ag_contact_tripped = NO;
static NSLock *ag_contact_lock = nil;

static void ag_ensure_lock(void) {
    static dispatch_once_t onceToken;
    dispatch_once(&onceToken, ^{
        ag_contact_lock = [NSLock new];
    });
}

void AGInputPanelResetAllContacts(void) {
    ag_ensure_lock();
    [ag_contact_lock lock];
    for (int i = 0; i < 10; i++) {
        ag_contact_active[i] = NO;
        ag_contact_pos[i] = CGPointZero;
    }
    ag_contact_tripped = NO;
    [ag_contact_lock unlock];
}

BOOL AGInputPanelTouchDown(NSInteger finger, CGFloat x, CGFloat y) {
    if (finger < 0 || finger >= 10) return NO;
    AGResetIdleTimer();
    ag_ensure_lock();
    [ag_contact_lock lock];
    if (ag_contact_tripped) {
        for (int i = 0; i < 10; i++) ag_contact_active[i] = NO;
        ag_contact_tripped = NO;
    }
    ag_contact_active[finger] = YES;
    ag_contact_pos[finger] = CGPointMake(x, y);
    [ag_contact_lock unlock];
    return YES;
}

BOOL AGInputPanelTouchMove(NSInteger finger, CGFloat x, CGFloat y) {
    if (finger < 0 || finger >= 10) return NO;
    AGResetIdleTimer();
    ag_ensure_lock();
    [ag_contact_lock lock];
    BOOL ok = !ag_contact_tripped && ag_contact_active[finger];
    if (ok) {
        ag_contact_pos[finger] = CGPointMake(x, y);
    }
    [ag_contact_lock unlock];
    return ok;
}

BOOL AGInputPanelTouchUp(NSInteger finger) {
    if (finger < 0 || finger >= 10) return NO;
    AGResetIdleTimer();
    ag_ensure_lock();
    [ag_contact_lock lock];
    BOOL wasActive = ag_contact_active[finger];
    ag_contact_active[finger] = NO;
    ag_contact_pos[finger] = CGPointZero;
    if (!wasActive) {
        // Circuit breaker: clear any stale contacts on mismatched UP.
        ag_contact_tripped = YES;
        for (int i = 0; i < 10; i++) ag_contact_active[i] = NO;
    }
    [ag_contact_lock unlock];
    return wasActive;
}
