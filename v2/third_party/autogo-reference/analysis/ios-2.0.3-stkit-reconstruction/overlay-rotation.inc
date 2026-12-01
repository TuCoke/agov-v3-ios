// Internal overlay operations recovered from STKit.o. Called on the main queue.
#import <QuartzCore/QuartzCore.h>

@protocol STRecoveredOverlayEntry
- (id)ctrl;
- (uint32_t)ctxId;
- (CATextLayer *)text;
@end

// The HUD, console and toast producers own these registries and lifecycle functions.
extern NSDictionary *STRecoveredHuds;
extern NSDictionary *STRecoveredConsoles;
extern CALayer *STRecoveredToastRoot;
extern CATextLayer *STRecoveredToastText;
extern void STRecoveredHudHide(id entry);
extern void STRecoveredHudBuildLayers(id entry);
extern void STRecoveredHudShow(id entry);
extern void STRecoveredConsoleHide(id entry);
extern void STRecoveredConsoleBuildLayers(id entry);
extern void STRecoveredConsoleRebuildText(id entry);
extern void STRecoveredConsoleShow(id entry);
extern void STRecoveredToastLayout(NSString *text);

void STRecoveredApplyOverlayRotation(CALayer *layer, CGFloat *outWidth, CGFloat *outHeight) {
    CGFloat w = STRecoveredBaseSize.width / STRecoveredScale;
    CGFloat h = STRecoveredBaseSize.height / STRecoveredScale;
    CGFloat angle = 0;
    switch (STRecoveredRotation) {
        case 1: angle = -M_PI_2; break;
        case 2: angle = M_PI; break;
        case 3: angle = M_PI_2; break;
    }
    BOOL sideways = STRecoveredRotation == 1 || STRecoveredRotation == 3;
    CGSize bounds = sideways ? CGSizeMake(h, w) : CGSizeMake(w, h);
    [CATransaction begin];
    [CATransaction setDisableActions:YES];
    layer.bounds = CGRectMake(0, 0, bounds.width, bounds.height);
    layer.position = CGPointMake(w * 0.5, h * 0.5);
    layer.transform = CATransform3DMakeRotation(angle, 0, 0, 1);
    [CATransaction commit];
    if (outWidth) *outWidth = bounds.width;
    if (outHeight) *outHeight = bounds.height;
}

static void STRecoveredUpdateAllOverlayRotations(void) {
    for (id key in STRecoveredHuds) {
        id<STRecoveredOverlayEntry> hud = STRecoveredHuds[key];
        if (!hud.ctrl || !hud.ctxId) continue;
        id text = hud.text.string;
        STRecoveredHudHide(hud);
        STRecoveredHudBuildLayers(hud);
        if (text && hud.text) {
            [CATransaction begin];
            [CATransaction setDisableActions:YES];
            hud.text.string = text;
            [CATransaction commit];
        }
        STRecoveredHudShow(hud);
    }
    for (id key in STRecoveredConsoles) {
        id<STRecoveredOverlayEntry> console = STRecoveredConsoles[key];
        if (!console.ctrl || !console.ctxId) continue;
        STRecoveredConsoleHide(console);
        STRecoveredConsoleBuildLayers(console);
        STRecoveredConsoleRebuildText(console);
        STRecoveredConsoleShow(console);
    }
    if (STRecoveredToastRoot && STRecoveredToastText) {
        id text = STRecoveredToastText.string;
        if ([text isKindOfClass:NSAttributedString.class]) text = [text string];
        if (text) STRecoveredToastLayout(text);
    }
}
