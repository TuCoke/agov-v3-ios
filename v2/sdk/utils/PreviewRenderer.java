package com.autogov.utils;
import android.content.Context;
import android.os.*;
import java.lang.reflect.*;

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
 private static native int render(String library);
 private static void readFrames() {
  try(java.io.DataInputStream in=new java.io.DataInputStream(new java.io.BufferedInputStream(System.in))) {
   int revision=0;
   for(;;) {
    int length=in.readInt();
    if(length==-1) {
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
  Class<?> helper=Class.forName("com.autogo.server.imgui.ImGuiTouchHelper");
  Field wm=helper.getDeclaredField("windowManager");wm.setAccessible(true);
  primaryWindows=(android.view.WindowManager)shell.createPackageContext("com.android.shell",0).getSystemService(Context.WINDOW_SERVICE);
  wm.set(null,primaryWindows);
  String lib=args[0]+"/libimgui.so";
  System.load(lib);System.load(args[0]+"/libpreview.so");
  new Thread(PreviewRenderer::readFrames,"preview-frames").start();
  new Thread(()->System.exit(render(lib)),"preview-imgui").start();
  Looper.loop();
 }
}
