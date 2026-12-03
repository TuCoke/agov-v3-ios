package com.autogov.utils;
import android.content.Context;
import android.os.*;
import android.graphics.PixelFormat;
import android.hardware.display.DisplayManager;
import android.opengl.GLSurfaceView;
import android.view.Display;
import android.view.Gravity;
import android.view.MotionEvent;
import android.view.WindowManager;
import javax.microedition.khronos.egl.EGLConfig;
import javax.microedition.khronos.opengles.GL10;

public final class PreviewRenderer {
 static volatile Object[] previewConfiguration = new Object[]{"Virtual display",new int[]{0,50,150,800,700,0}};
 static Object[] configuration(){return previewConfiguration;}
 private static android.view.WindowManager primaryWindows;
 static int[] viewport() {
  android.graphics.Point size = new android.graphics.Point();
  primaryWindows.getDefaultDisplay().getRealSize(size);
  android.graphics.Rect bounds = new android.graphics.Rect(0, 0, size.x, size.y);
  if (Build.VERSION.SDK_INT >= 30) {
   android.view.WindowMetrics metrics = primaryWindows.getMaximumWindowMetrics();
   android.graphics.Insets bars = metrics.getWindowInsets().getInsetsIgnoringVisibility(
       android.view.WindowInsets.Type.systemBars() | android.view.WindowInsets.Type.displayCutout());
   bounds.inset(bars.left, bars.top, bars.right, bars.bottom);
  }
  // A shell WindowContext can report zero insets even with visible system bars.
  android.content.res.Resources resources = android.content.res.Resources.getSystem();
  if (bounds.top == 0) bounds.top = systemDimension(resources, "status_bar_height");
  if (bounds.bottom == size.y) bounds.bottom -= systemDimension(resources, "navigation_bar_height");
  if (Build.VERSION.SDK_INT >= 29) {
   android.view.DisplayCutout cutout = primaryWindows.getDefaultDisplay().getCutout();
   if (cutout != null) bounds.top = Math.max(bounds.top, cutout.getSafeInsetTop());
  }
  return new int[]{bounds.left, bounds.top, bounds.right, bounds.bottom};
 }
 private static int systemDimension(android.content.res.Resources resources, String name) {
  int id = resources.getIdentifier(name, "dimen", "android");
  return id == 0 ? 0 : resources.getDimensionPixelSize(id);
 }
 // Rasterize once per title revision with the device fonts (including CJK).
 static byte[] titlePixels(String text) {
  android.graphics.Paint paint = new android.graphics.Paint(android.graphics.Paint.ANTI_ALIAS_FLAG);
  paint.setTextSize(32);
  paint.setColor(0xff343638);
  text = android.text.TextUtils.ellipsize(text, new android.text.TextPaint(paint), 2048,
      android.text.TextUtils.TruncateAt.END).toString();
  int width = Math.max(1, (int)Math.ceil(paint.measureText(text)) + 4);
  int height = 52;
  android.graphics.Bitmap bitmap = android.graphics.Bitmap.createBitmap(width, height, android.graphics.Bitmap.Config.ARGB_8888);
  try {
   new android.graphics.Canvas(bitmap).drawText(text, 2, (height-paint.ascent()-paint.descent())/2, paint);
   java.nio.ByteBuffer bytes = java.nio.ByteBuffer.allocate(8+bitmap.getByteCount()).order(java.nio.ByteOrder.LITTLE_ENDIAN);
   bytes.putInt(width).putInt(height);
   bitmap.copyPixelsToBuffer(bytes);
   return bytes.array();
  } finally { bitmap.recycle(); }
 }

 private static volatile byte[] latestFrame;
 private static byte[] consumed;
 static byte[] frame() {
  byte[] next=latestFrame;
  if(next==consumed)return null;
  consumed=next;
  return next;
 }
 static void pointer(int action,int x,int y) {
  System.out.println("pointer "+action+" "+x+" "+y);
 }
 private static native void initialize(String library);
 private static native void draw(int left,int top,int width,int height);
 private static native void mouse(int action,float x,float y);
 private static GLSurfaceView view;
 private static WindowManager.LayoutParams layout;
 private static volatile int left,top;
 private static void windowBounds(int x,int y,int width,int height) {
  view.post(()->{
   layout.x=x; layout.y=y; layout.width=width; layout.height=height;
   primaryWindows.updateViewLayout(view,layout);
  });
 }
 private static void readFrames() {
  try(java.io.DataInputStream in=new java.io.DataInputStream(new java.io.BufferedInputStream(System.in))) {
   int revision=0;
   for(;;) {
    int length=in.readInt();
    if(length==-2) {
     final boolean visible=in.readBoolean();
     view.post(()->{
      if(visible) layout.flags &= ~WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE;
      else layout.flags |= WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE;
      primaryWindows.updateViewLayout(view,layout);
      view.setVisibility(visible?android.view.View.VISIBLE:android.view.View.INVISIBLE);
     });
    } else if(length==-1) {
     int n=in.readInt();
     if(n<0 || n>65536)throw new java.io.IOException("invalid title");
     byte[] title=new byte[n];in.readFully(title);
     int[] config={++revision,in.readInt(),in.readInt(),in.readInt(),in.readInt(),in.readInt()};
     previewConfiguration=new Object[]{new String(title,java.nio.charset.StandardCharsets.UTF_8),config};
    } else {
     if(length<12 || length>32*1024*1024)throw new java.io.IOException("invalid frame");
     byte[] data=new byte[length];in.readFully(data);latestFrame=data;
    }
   }
  } catch(java.io.EOFException end){System.exit(0);}
    catch(Exception err){err.printStackTrace();System.exit(1);}
 }
 public static void main(String[] args)throws Exception {
  Looper.prepareMainLooper();
  Context shell=Utils.ctx();
  Class.forName("com.genymobile.scrcpy.Workarounds").getMethod("apply").invoke(null);
  Context pkg=shell.createPackageContext("com.android.shell",0);
  Display display=((DisplayManager)pkg.getSystemService(Context.DISPLAY_SERVICE)).getDisplay(Display.DEFAULT_DISPLAY);
  if(display==null) throw new IllegalStateException("Primary display unavailable");
  Context context=pkg.createDisplayContext(display);
  int type=WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY;
  if(Build.VERSION.SDK_INT>=30) context=context.createWindowContext(type,null);
  primaryWindows=(WindowManager)context.getSystemService(Context.WINDOW_SERVICE);
  String lib=args[0]+"/libimgui.so";
  System.load(lib); System.load(args[1]);
  view=new GLSurfaceView(context);
  view.setEGLConfigChooser(8,8,8,8,0,0);
  view.getHolder().setFormat(PixelFormat.TRANSLUCENT);
  view.setZOrderOnTop(true);
  view.setRenderer(new GLSurfaceView.Renderer(){
   private int surfaceWidth, surfaceHeight;
   public void onSurfaceCreated(GL10 gl,EGLConfig config){consumed=null;initialize(lib);}
   public void onSurfaceChanged(GL10 gl,int w,int h){surfaceWidth=w;surfaceHeight=h;}
   public void onDrawFrame(GL10 gl){draw(left,top,surfaceWidth,surfaceHeight);}
  });
  view.getViewTreeObserver().addOnGlobalLayoutListener(()->{
   int[] pos=new int[2]; view.getLocationOnScreen(pos);left=pos[0];top=pos[1];
  });
  view.setOnTouchListener((v,event)->{
   int a=event.getActionMasked();
   if(a==MotionEvent.ACTION_DOWN || a==MotionEvent.ACTION_UP || a==MotionEvent.ACTION_CANCEL || a==MotionEvent.ACTION_MOVE){
    float x=event.getRawX(), y=event.getRawY();
    view.queueEvent(()->mouse(a,x,y));
   }
   return true;
  });
  layout=new WindowManager.LayoutParams(1,1,type,WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE |
      WindowManager.LayoutParams.FLAG_NOT_TOUCH_MODAL | WindowManager.LayoutParams.FLAG_LAYOUT_IN_SCREEN,
      PixelFormat.TRANSLUCENT);
  if(Build.VERSION.SDK_INT>=30) layout.setFitInsetsTypes(0);
  layout.gravity=Gravity.TOP|Gravity.LEFT; layout.packageName=pkg.getPackageName();
  layout.setTitle("AGOV Primary Preview");
  primaryWindows.addView(view,layout);
  view.post(()->{if(view.getDisplay()==null || view.getDisplay().getDisplayId()!=Display.DEFAULT_DISPLAY)
   throw new IllegalStateException("Preview attached to unexpected display");});
  new Thread(PreviewRenderer::readFrames,"preview-frames").start();
  Looper.loop();
 }
}
