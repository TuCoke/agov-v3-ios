import android.content.Context;
import android.graphics.PixelFormat;
import android.hardware.display.DisplayManager;
import android.view.*;
import android.os.Looper;

// A shell-owned test window on the requested secondary display.
public final class InputProbe {
 public static void main(String[] args) throws Exception {
    System.setOut(new java.io.PrintStream(new java.io.FileOutputStream(java.io.FileDescriptor.out),true));
    Looper.prepareMainLooper();
    Class<?> at=Class.forName("android.app.ActivityThread");
    Object thread=com.autogov.utils.ThemeCompatibility.startSystemThread(at);
    Context sys=(Context)at.getMethod("getSystemContext").invoke(thread);
    Context shell=sys.createPackageContext("com.android.shell",0);
    Display d=((DisplayManager)shell.getSystemService(Context.DISPLAY_SERVICE)).getDisplay(Integer.parseInt(args[0]));
    if(d==null || d.getDisplayId()==0) throw new IllegalArgumentException("expected secondary display");
    int type=WindowManager.LayoutParams.class.getField("TYPE_PRESENTATION").getInt(null);
    Context c=shell.createDisplayContext(d);
    if(android.os.Build.VERSION.SDK_INT>=30)c=c.createWindowContext(type,null);
    View v=new View(c) {
        @Override protected void onDraw(android.graphics.Canvas canvas) {
            canvas.drawColor(0xff252525);
            android.graphics.Paint p=new android.graphics.Paint();
            for (int x:new int[]{80,200}) {
                p.setColor(0xff008850);canvas.drawRect(x,80,x+16,96,p);
                p.setColor(0xfffcda18);canvas.drawRect(x+4,84,x+12,92,p);
                p.setColor(0xff440000);canvas.drawRect(x+8,88,x+12,92,p);
            }
        }
        // Confine the fixture clipboard to this View so the user's clipboard stays untouched.
        String text="virtual", clipboard="";
        boolean selected=false;
        @Override public void onInitializeAccessibilityNodeInfo(android.view.accessibility.AccessibilityNodeInfo n) {
            super.onInitializeAccessibilityNodeInfo(n);
            n.setSelected(selected);
            for(int a:new int[]{16384,32768,65536,4,8}) n.addAction(a);
            n.addAction(android.view.accessibility.AccessibilityNodeInfo.AccessibilityAction.ACTION_SHOW_ON_SCREEN);
        }
        @Override public boolean performAccessibilityAction(int action, android.os.Bundle args) {
            String kind;
            switch(action) {
            case android.view.accessibility.AccessibilityNodeInfo.ACTION_COPY: clipboard=text;kind="copy";break;
            case android.view.accessibility.AccessibilityNodeInfo.ACTION_CUT: clipboard=text;text="";kind="cut";break;
            case android.view.accessibility.AccessibilityNodeInfo.ACTION_PASTE: text=clipboard;kind="paste";break;
            case android.view.accessibility.AccessibilityNodeInfo.ACTION_SELECT: selected=true;kind="select";break;
            case android.view.accessibility.AccessibilityNodeInfo.ACTION_CLEAR_SELECTION: selected=false;kind="clear";break;
            default:
                if(action!=android.view.accessibility.AccessibilityNodeInfo.AccessibilityAction.ACTION_SHOW_ON_SCREEN.getId())
                    return super.performAccessibilityAction(action,args);
                kind="show";
            }
            System.out.println("node "+kind+" text="+text+" selected="+selected+" display="+getDisplay().getDisplayId());
            return true;
        }
    };
    v.setContentDescription("SDK secondary input probe");
    v.setImportantForAccessibility(View.IMPORTANT_FOR_ACCESSIBILITY_YES);
    v.setOnTouchListener((view,e)->{
        int i=e.getActionIndex();
        System.out.println(e.getActionMasked()+" "+e.getPointerId(i)+" "+e.getPointerCount()+" "+view.getDisplay().getDisplayId());
        if (e.getActionMasked()==MotionEvent.ACTION_UP) {
            System.out.println("end "+Math.round(e.getX())+" "+Math.round(e.getY()));
            if(e.getEventTime()-e.getDownTime()>=500) System.out.println("held");
        }
        return true;
    });
    v.setOnKeyListener((view,key,e)->{System.out.println("key "+key+" "+e.getAction());return true;});
    v.setFocusableInTouchMode(true);
    WindowManager wm=(WindowManager)c.getSystemService(Context.WINDOW_SERVICE);
    wm.addView(v,new WindowManager.LayoutParams(-1,-1,type,WindowManager.LayoutParams.FLAG_SHOW_WHEN_LOCKED,PixelFormat.OPAQUE));
    v.requestFocus();
    v.postDelayed(()->System.out.println("ready"),500);
    Looper.loop();
 }
}







