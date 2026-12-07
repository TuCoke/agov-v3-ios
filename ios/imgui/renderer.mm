#import <UIKit/UIKit.h>
#import <MetalKit/MetalKit.h>
#include "imgui.h"
#include "imgui_internal.h"
#include "imgui_impl_metal.h"
#include "cimgui_ios.h"
#include <chrono>

extern "C" void goRenderCallback(void *);
static void onMain(dispatch_block_t block) {
    if (NSThread.isMainThread) block(); else dispatch_sync(dispatch_get_main_queue(), block);
}

@interface AGImGuiView : MTKView <MTKViewDelegate, UIKeyInput>
@property(nonatomic,strong) id<MTLCommandQueue> queue;
@property(nonatomic,weak) UITouch *primaryTouch;
@end
@interface AGImGuiWindow : UIWindow
@end
@implementation AGImGuiWindow
- (BOOL)pointInside:(CGPoint)point withEvent:(UIEvent *)event {
    ImGuiContext *ctx=ImGui::GetCurrentContext();
    if (!ctx) return NO;
    for (ImGuiWindow *window : ctx->Windows) {
        if (window->WasActive && !window->Hidden && !(window->Flags & ImGuiWindowFlags_NoMouseInputs)
            && window->Rect().Contains(ImVec2(point.x,point.y))) return YES;
    }
    return NO;
}
@end
static UIWindow *overlay;
static __weak UIWindow *hostWindow;
static NSMutableArray<id<MTLTexture>> *frameTextures;
static AGImGuiView *view;
static NSMutableDictionary<NSNumber *, id<MTLTexture>> *textures;
static bool rendering, closeRequested;
static bool embeddedOverlay;
static dispatch_source_t overlayRenderTimer;
static std::chrono::steady_clock::time_point lastFrame;

static void shutdownRenderer() {
    if (!view) return;
    view.paused = YES;
    if (overlayRenderTimer) dispatch_source_cancel(overlayRenderTimer);
    overlayRenderTimer=nil;
    view.delegate = nil;
    [view resignFirstResponder];
    BOOL restoreKey=overlay.isKeyWindow;
    if (embeddedOverlay) [view removeFromSuperview];
    else overlay.hidden = YES;
    if (restoreKey) [hostWindow makeKeyWindow];
    ImGui_ImplMetal_Shutdown();
    ImGui::DestroyContext();
    textures = nil;
    frameTextures = nil;
    overlay = nil;
    view = nil;
    closeRequested = false;
    embeddedOverlay = false;
}

@implementation AGImGuiView
- (BOOL)pointInside:(CGPoint)point withEvent:(UIEvent *)event {
    if (!embeddedOverlay) return [super pointInside:point withEvent:event];
    ImGuiContext *ctx=ImGui::GetCurrentContext();
    if (!ctx) return NO;
    for (ImGuiWindow *window : ctx->Windows) {
        if (window->WasActive && !window->Hidden && !(window->Flags & ImGuiWindowFlags_NoMouseInputs)
            && window->Rect().Contains(ImVec2(point.x,point.y))) return YES;
    }
    return NO;
}
- (BOOL)canBecomeFirstResponder { return YES; }
- (BOOL)hasText { return YES; }
- (void)insertText:(NSString *)text { ImGui::GetIO().AddInputCharactersUTF8(text.UTF8String); }
- (void)deleteBackward {
    ImGui::GetIO().AddKeyEvent(ImGuiKey_Backspace,true);
    ImGui::GetIO().AddKeyEvent(ImGuiKey_Backspace,false);
}
- (void)sendTouch:(UITouch *)touch down:(BOOL)down {
    CGPoint p=[touch locationInView:self];
    ImGuiIO &io=ImGui::GetIO();
    io.AddMouseSourceEvent(ImGuiMouseSource_TouchScreen);
    io.AddMousePosEvent(p.x,p.y);
    io.AddMouseButtonEvent(0,down);
}
- (void)touchesBegan:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
    if (!self.primaryTouch) { self.primaryTouch=touches.anyObject; [self sendTouch:self.primaryTouch down:YES]; }
}
- (void)touchesMoved:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
    if ([touches containsObject:self.primaryTouch]) [self sendTouch:self.primaryTouch down:YES];
}
- (void)touchesEnded:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event {
    if ([touches containsObject:self.primaryTouch]) { [self sendTouch:self.primaryTouch down:NO]; self.primaryTouch=nil; }
}
- (void)touchesCancelled:(NSSet<UITouch *> *)touches withEvent:(UIEvent *)event { [self touchesEnded:touches withEvent:event]; }
- (void)mtkView:(MTKView *)v drawableSizeWillChange:(CGSize)size {}
- (void)drawInMTKView:(MTKView *)v {
    MTLRenderPassDescriptor *pass=v.currentRenderPassDescriptor;
    id<CAMetalDrawable> drawable=v.currentDrawable;
    CGSize size=v.bounds.size;
    if (!pass || !drawable || size.width<=0 || size.height<=0) return;
    id<MTLCommandBuffer> buffer=[self.queue commandBuffer];
    id<MTLRenderCommandEncoder> encoder=[buffer renderCommandEncoderWithDescriptor:pass];
    if (!encoder) return;
    auto now=std::chrono::steady_clock::now();
    ImGuiIO &io=ImGui::GetIO();
    io.DisplaySize=ImVec2(size.width,size.height);
    io.DisplayFramebufferScale=ImVec2(v.drawableSize.width/size.width,v.drawableSize.height/size.height);
    io.DeltaTime=std::max(0.0001f,std::chrono::duration<float>(now-lastFrame).count());
    lastFrame=now;
    rendering=true;
    ImGui_ImplMetal_NewFrame(pass);
    ImGui::NewFrame();
    goRenderCallback(nullptr);
    ImGui::Render();
    ImGui_ImplMetal_RenderDrawData(ImGui::GetDrawData(),buffer,encoder);
    [encoder endEncoding];
    [buffer presentDrawable:drawable];
    [buffer commit];
    [frameTextures removeAllObjects];
    if (io.WantTextInput && !self.isFirstResponder) { [overlay makeKeyWindow]; [self becomeFirstResponder]; }
    else if (!io.WantTextInput && self.isFirstResponder) [self resignFirstResponder];
    rendering=false;
    if (closeRequested) shutdownRenderer();
}
@end

int cimgui_ios_init(void) {
    __block int status=0;
    onMain(^{
        if (view) {status=closeRequested ? 0 : 1; return;}
        UIApplication *app=UIApplication.sharedApplication;
        UIWindowScene *scene=nil;
        for (UIScene *candidate in app.connectedScenes)
            if ([candidate isKindOfClass:UIWindowScene.class] && candidate.activationState==UISceneActivationStateForegroundActive) {
                scene=(UIWindowScene *)candidate; break;
            }
        UIWindow *host=nil;
        for (UIWindow *window in scene.windows) if (window.isKeyWindow) {host=window; break;}
        if (!host) host=scene.windows.firstObject;
        // An independent overlay owns a registered window without an active
        // application scene. Inactive placeholder scenes must not hide it.
        if (!host && (!app.connectedScenes.count || getenv("AGOV_OVERLAY_HOST")) && [app.delegate respondsToSelector:@selector(window)]) {
            UIWindow *candidate=app.delegate.window;
            if (candidate && !candidate.hidden && !CGRectIsEmpty(candidate.bounds)) host=candidate;
        }
        if (!host) { NSLog(@"[imgui] no host window; state=%ld scenes=%lu overlay=%d",(long)app.applicationState,(unsigned long)app.connectedScenes.count,getenv("AGOV_OVERLAY_HOST")!=NULL); return; }
        id<MTLDevice> device=MTLCreateSystemDefaultDevice();
        id<MTLCommandQueue> queue=[device newCommandQueue];
        if (!queue) { NSLog(@"[imgui] Metal device/command queue unavailable"); return; }
        ImGui::CreateContext();
        if (!ImGui_ImplMetal_Init(device)) { ImGui::DestroyContext(); return; }
        ImGuiIO &io=ImGui::GetIO();
        io.ConfigFlags |= ImGuiConfigFlags_IsTouchScreen;
        io.ConfigNavCursorVisibleAuto=false;
        io.ConfigNavCursorVisibleAlways=false;
        io.IniFilename=nullptr;
        for (NSString *font in @[@"/System/Library/Fonts/LanguageSupport/PingFang.ttc",@"/System/Library/Fonts/Core/Helvetica.ttc"]) {
            if ([[NSFileManager defaultManager] fileExistsAtPath:font] && io.Fonts->AddFontFromFileTTF(font.fileSystemRepresentation)) break;
        }
        hostWindow=host;
        // The plugin's existing window is registered with SpringBoard. A new
        // ordinary UIWindow is not, and never becomes a visible render target.
        embeddedOverlay=getenv("AGOV_OVERLAY_HOST")!=NULL;
        if (embeddedOverlay) overlay=host;
        else {
            overlay=host.windowScene ? [[AGImGuiWindow alloc] initWithWindowScene:host.windowScene] : [[AGImGuiWindow alloc] initWithFrame:host.bounds];
            overlay.frame=host.bounds;
            overlay.windowLevel=UIWindowLevelAlert;
            overlay.backgroundColor=UIColor.clearColor;
        }
        view=[[AGImGuiView alloc] initWithFrame:overlay.bounds device:device];
        view.opaque=NO;
        view.backgroundColor=UIColor.clearColor;
        view.clearColor=MTLClearColorMake(0,0,0,0);
        view.queue=queue;
        view.delegate=view;
        view.autoresizingMask=UIViewAutoresizingFlexibleWidth|UIViewAutoresizingFlexibleHeight;
        if (embeddedOverlay) {
            [host.rootViewController.view addSubview:view];
            view.paused=YES;
            // UIKit classifies the independent plugin as a background app;
            // its application-scene display link is suspended. Drive only
            // this explicitly registered overlay, and cancel on Close.
            overlayRenderTimer=dispatch_source_create(DISPATCH_SOURCE_TYPE_TIMER,0,0,dispatch_get_main_queue());
            dispatch_source_set_timer(overlayRenderTimer,dispatch_time(DISPATCH_TIME_NOW,0),NSEC_PER_SEC/30,NSEC_PER_MSEC*2);
            dispatch_source_set_event_handler(overlayRenderTimer,^{ if(view) [view draw]; });
            dispatch_resume(overlayRenderTimer);
        } else {
            UIViewController *vc=[UIViewController new];
            vc.view=view;
            overlay.rootViewController=vc;
        }
        textures=[NSMutableDictionary new];
        frameTextures=[NSMutableArray new];
        lastFrame=std::chrono::steady_clock::now();
        overlay.hidden=NO;
        status=1;
    });
    return status;
}
void cimgui_ios_shutdown(void) { onMain(^{ if (rendering) closeRequested=true; else shutdownRenderer(); }); }

uint64_t cimgui_ios_create_texture(const void *pixels,int w,int h,int format) {
    if (!pixels || w<=0 || h<=0 || format!=CIMGUI_IOS_TEXTURE_RGBA) return 0;
    __block uint64_t result=0;
    onMain(^{
        MTLTextureDescriptor *desc=[MTLTextureDescriptor texture2DDescriptorWithPixelFormat:MTLPixelFormatRGBA8Unorm width:w height:h mipmapped:NO];
        id<MTLTexture> texture=[view.device newTextureWithDescriptor:desc];
        if (!texture) return;
        [texture replaceRegion:MTLRegionMake2D(0,0,w,h) mipmapLevel:0 withBytes:pixels bytesPerRow:(size_t)w*4];
        result=(uint64_t)(__bridge void *)texture;
        textures[@(result)]=texture;
    });
    return result;
}
void cimgui_ios_delete_texture(uint64_t texture) { onMain(^{
    id<MTLTexture> item=textures[@(texture)];
    if (rendering && item) [frameTextures addObject:item];
    [textures removeObjectForKey:@(texture)];
}); }
extern "C" void igSetWindowFontScale(float scale) { ImGui::SetWindowFontScale(scale); }
extern "C" void igDrawRect(float x1,float y1,float x2,float y2,ImU32 color,float thickness) {
    ImGui::GetForegroundDrawList()->AddRect(ImVec2(x1,y1),ImVec2(x2,y2),color,0,0,thickness);
}
