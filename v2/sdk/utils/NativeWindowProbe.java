package com.autogov.launcher;
import android.content.Context;
import android.os.*;
import java.lang.reflect.*;
import java.util.concurrent.*;
public final class NativeWindowProbe {
 static volatile Object[] previewConfiguration = new Object[]{"Virtual display",new int[]{1,50,150,600,500,0}};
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
 static Field frameField;
 static Object screen, screens;
 static Method command;
 static String handle,id;
 static byte[] last;
 static volatile boolean rendered;
 static final ExecutorService input=Executors.newSingleThreadExecutor();
 public static void main(String[] args) {
  try {
   if(args.length==6)previewConfiguration=new Object[]{args[0],new int[]{2,Integer.parseInt(args[1]),Integer.parseInt(args[2]),Integer.parseInt(args[3]),Integer.parseInt(args[4]),Integer.parseInt(args[5])}};
   Looper.prepareMainLooper();
   Class<?> utils=Class.forName("com.autogov.utils.Utils");
   Method context=utils.getDeclaredMethod("ctx");context.setAccessible(true);
   Context shell=(Context)context.invoke(null);
   Method injector=utils.getDeclaredMethod("initInjector");injector.setAccessible(true);injector.invoke(null);
   Class<?> type=Class.forName("com.autogov.utils.VirtualScreens");
   Constructor<?> create=type.getDeclaredConstructor();create.setAccessible(true);screens=create.newInstance();
   command=utils.getDeclaredMethod("virtualCommand",type,String.class);command.setAccessible(true);
   String result=call("vdisplay.create 720 1280 320");
   if(!result.startsWith("ok "))throw new IllegalStateException(result);
   handle=result.split(" ")[1];id=result.split(" ")[2];
   Method get=type.getDeclaredMethod("get",int.class);get.setAccessible(true);screen=get.invoke(screens,Integer.parseInt(handle));
   frameField=screen.getClass().getDeclaredField("frame");frameField.setAccessible(true);
   String component="com.android.browser/.BrowserActivity";
   if(args.length!=6 || args[0].trim().isEmpty()) {
    String pkg=android.content.ComponentName.unflattenFromString(component).getPackageName();
    android.content.pm.PackageManager pm=shell.getPackageManager();
    String label=pkg;
    try {
     CharSequence name=pm.getApplicationLabel(pm.getApplicationInfo(pkg,0));
     if(name!=null && name.length()>0)label=name.toString();
    } catch(android.content.pm.PackageManager.NameNotFoundException ignored) {}
    previewConfiguration=new Object[]{label,previewConfiguration[1]};
   }
   String launch=call("vdisplay.launch "+handle+" "+component);
   System.out.println("AGOV_DISPLAY="+id+" LAUNCH="+launch);
   if(!launch.equals("ok"))throw new IllegalStateException(launch);
   Class.forName("com.genymobile.scrcpy.Workarounds").getMethod("apply").invoke(null);
   Class<?> touchHelper=Class.forName("com.autogo.server.imgui.ImGuiTouchHelper");
   Field windowManagerField=touchHelper.getDeclaredField("windowManager");
   windowManagerField.setAccessible(true);
   primaryWindows=(android.view.WindowManager)shell.createPackageContext("com.android.shell",0).getSystemService(Context.WINDOW_SERVICE);
   windowManagerField.set(null, primaryWindows);
   System.load("/data/local/tmp/libimgui.so");
   System.load("/data/local/tmp/agov-imgui-preview/libagov-native-probe.so");
   new Thread(()->{int code=render("/data/local/tmp/libimgui.so");System.out.println("AGOV_RENDER_EXIT="+code);System.exit(code);},"agov-native-render").start();
   Looper.loop();
  } catch(Throwable error) {error.printStackTrace();System.exit(1);}
 }
 static String call(String value)throws Exception{return (String)command.invoke(null,screens,value);}
 static byte[] frame(){
  try {
   byte[] next=(byte[])frameField.get(screen);
   if(next==last)return null;
   last=next;
   if(!rendered){rendered=true;System.out.println("AGOV_FIRST_FRAME display="+id);}
   return next;
  }catch(Exception e){return null;}
 }
 static void tap(int x,int y){
  input.execute(()->{
   try{
    String result = call("vdisplay.tap "+handle+" "+x+" "+y);
    if ("1".equals(System.getenv("AGOV_PREVIEW_ROOT_INPUT")) &&
        (result.startsWith("err no_uiautomation ") || result.equals("err touch injection denied and no accessible click on display "+id))) {
     result = authorizedDisplayTap(x, y);
    }
    System.out.println("AGOV_TAP display="+id+" "+x+","+y+" "+result);
   }catch(Exception e){e.printStackTrace();}
  });
 }
 private static String authorizedDisplayTap(int x, int y) throws Exception {
  Method displayId = screen.getClass().getDeclaredMethod("id");
  displayId.setAccessible(true);
  int target = (Integer)displayId.invoke(screen);
  if (target <= 0 || target != Integer.parseInt(id)) return "err preview display unavailable";
  java.lang.Process child = new ProcessBuilder("su", "-c",
      "/system/bin/input -d "+target+" tap "+x+" "+y).redirectErrorStream(true).start();
  try {
   if (!child.waitFor(3, TimeUnit.SECONDS)) return "err display tap timed out";
   try (java.io.BufferedReader output = new java.io.BufferedReader(new java.io.InputStreamReader(child.getInputStream()))) {
    String message = output.readLine();
    return child.exitValue() == 0 && message == null ? "ok (display input)" : "err display tap "+child.exitValue()+" "+message;
   }
  } finally {
   child.destroy();
  }
 }
 private static native int render(String path);
}

