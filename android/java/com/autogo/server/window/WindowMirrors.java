package com.autogo.server.window;

import android.content.Context;
import android.hardware.display.DisplayManager;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.Looper;
import android.util.Log;
import android.view.Display;
import android.graphics.Point;
import java.io.BufferedReader;
import java.io.InputStreamReader;

import java.io.IOException;
import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.HashMap;
import java.util.IdentityHashMap;
import java.util.Iterator;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public final class WindowMirrors {
    private static final long DISPLAY_CHECK_INTERVAL_MS = 1000;
    private static final String TAG = "AutoGoWindowMirrors";
    private boolean displayListFailureLogged;
    private final DisplayManager displays;
    private volatile int generation;
    private int[] knownDisplayIds;
    private final Display source;
    private HandlerThread thread;
    private volatile Handler worker;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final IdentityHashMap<Object, Root> roots = new IdentityHashMap<>();
    private final Map<Integer, Target> targets = new HashMap();
    private final Map<Integer, MirrorDisplay> mirrorDisplays = new HashMap();
    private final Runnable checkDisplays = new Runnable() { // from class: com.autogo.server.window.WindowMirrors$$ExternalSyntheticLambda1
        @Override // java.lang.Runnable
        public final void run() {
            WindowMirrors.this.checkDisplayIds();
        }
    };
    private final Runnable refresh = new Runnable() { // from class: com.autogo.server.window.WindowMirrors$$ExternalSyntheticLambda2
        @Override // java.lang.Runnable
        public final void run() {
            WindowMirrors.this.readTopology();
        }
    };
    private final DisplayManager.DisplayListener listener = new DisplayManager.DisplayListener() { // from class: com.autogo.server.window.WindowMirrors.1
        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayAdded(int i) {
            WindowMirrors.this.schedule();
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayRemoved(int i) {
            WindowMirrors.this.schedule();
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayChanged(int i) {
            WindowMirrors.this.schedule();
        }
    };

    public WindowMirrors(Context context, Display display) {
        this.displays = (DisplayManager) context.getSystemService("display");
        this.source = display;
    }

    public void update(Object obj, int i, int i2, int i3, int i4, int i5, int i6, float f) {
        Root root = this.roots.get(obj);
        if (root == null) {
            root = new Root(obj);
            this.roots.put(obj, root);
        }
        root.layer = i;
        root.flags = i2;
        root.x = i3;
        root.y = i4;
        root.width = i5;
        root.height = i6;
        root.alpha = Math.max(0.0f, Math.min(1.0f, f));
        if (this.worker == null) {
            HandlerThread handlerThread = new HandlerThread("autogo-display-mirrors");
            this.thread = handlerThread;
            handlerThread.start();
            this.knownDisplayIds = null;
            this.displayListFailureLogged = false;
            this.worker = new Handler(this.thread.getLooper());
            this.displays.registerDisplayListener(this.listener, this.main);
            schedule();
            this.worker.postDelayed(this.checkDisplays, DISPLAY_CHECK_INTERVAL_MS);
        }
        reconcile();
    }

    public void remove(Object obj) {
        Root rootRemove = this.roots.remove(obj);
        if (rootRemove != null) {
            Iterator<Object> it = rootRemove.mirrors.values().iterator();
            while (it.hasNext()) {
                removeSurface(it.next());
            }
        }
        if (!this.roots.isEmpty() || this.worker == null) {
            return;
        }
        this.displays.unregisterDisplayListener(this.listener);
        Handler handler = this.worker;
        this.worker = null;
        this.generation++;
        handler.removeCallbacksAndMessages(null);
        this.thread.quitSafely();
        this.thread = null;
        this.targets.clear();
        Iterator<MirrorDisplay> it2 = this.mirrorDisplays.values().iterator();
        while (it2.hasNext()) {
            removeSurface(it2.next().surface);
        }
        this.mirrorDisplays.clear();
    }

    public void schedule() {
        Handler handler = this.worker;
        if (handler == null || handler.hasCallbacks(this.refresh)) {
            return;
        }
        handler.postDelayed(this.refresh, 80L);
    }

    public void checkDisplayIds() {
        Handler current = worker;
        if (current == null || Looper.myLooper() != current.getLooper()) return;
        try {
            Display[] list = displays.getDisplays();
            int[] ids = new int[list.length];
            for (int i = 0; i < ids.length; i++) ids[i] = list[i].getDisplayId();
            Arrays.sort(ids);
            if (!Arrays.equals(knownDisplayIds, ids)) { knownDisplayIds = ids; schedule(); }
            displayListFailureLogged = false;
        } catch (RuntimeException error) {
            if (!displayListFailureLogged) Log.w(TAG,"Display list unavailable",error);
            displayListFailureLogged = true;
        } finally {
            if (worker == current) current.postDelayed(checkDisplays, DISPLAY_CHECK_INTERVAL_MS);
        }
    }

    private void readTopology() {
        Handler current = worker;
        int epoch = generation;
        if (current == null) return;
        Process child = null;
        try {
            child = new ProcessBuilder("/system/bin/dumpsys","-t","2","display").redirectErrorStream(true).start();
            StringBuilder text = new StringBuilder();
            try (BufferedReader input = new BufferedReader(new InputStreamReader(child.getInputStream()))) {
                String line;
                while ((line=input.readLine()) != null) {
                    if (text.length()+line.length()>4*1024*1024) throw new IOException("Display dump too large");
                    text.append(line).append('\n');
                }
            }
            if (child.waitFor()!=0) throw new IOException("Display dump failed");
            List<Target> next=parseTargets(text.toString(),source.getDisplayId());
            main.post(()->{
                if (worker!=current || generation!=epoch) return;
                targets.clear();
                for (Target t: next) targets.put(t.stack,t);
                reconcile();
            });
        } catch (InterruptedException error) { Thread.currentThread().interrupt(); }
          catch (IOException | RuntimeException error) { Log.w(TAG,"Cannot read display topology",error); }
        finally { if (child!=null) child.destroy(); }
    }

    private void reconcile() {
        for (int stack: new ArrayList<>(mirrorDisplays.keySet())) {
            MirrorDisplay old=mirrorDisplays.get(stack);
            Target next=targets.get(stack);
            if (next==null || !old.id.equals(next.id)) dropTarget(stack);
        }
        Point dimensions = new Point();
        source.getRealSize(dimensions);
        if (dimensions.x<=0 || dimensions.y<=0) return;
        for (Target target: targets.values()) {
            try {
                Class<?> sc = Class.forName("android.view.SurfaceControl");
                MirrorDisplay parent=mirrorDisplays.get(target.stack);
                if (parent==null) {
                    Object builder=Class.forName("android.view.SurfaceControl$Builder").getConstructor().newInstance();
                    call(builder,"setName",new Class[]{String.class},"AGOV-DisplayMirror-"+target.stack);
                    call(builder,"setContainerLayer",new Class[0]);
                    parent=new MirrorDisplay(target.id,call(builder,"build",new Class[0]));
                    mirrorDisplays.put(target.stack,parent);
                }
                try (AutoCloseable tx=(AutoCloseable)Class.forName("android.view.SurfaceControl$Transaction").getConstructor().newInstance()) {
                    float scale=Math.min((float)target.width/dimensions.x,(float)target.height/dimensions.y);
                    call(tx,"setLayerStack",new Class[]{sc,int.class},parent.surface,target.stack);
                    call(tx,"setLayer",new Class[]{sc,int.class},parent.surface,Integer.MAX_VALUE);
                    call(tx,"setPosition",new Class[]{sc,float.class,float.class},parent.surface,
                            (target.width-dimensions.x*scale)/2,(target.height-dimensions.y*scale)/2);
                    call(tx,"setMatrix",new Class[]{sc,float.class,float.class,float.class,float.class},parent.surface,scale,0f,0f,scale);
                    call(tx,"show",new Class[]{sc},parent.surface);
                    for (Root root: roots.values()) {
                        Object mirror=root.mirrors.get(target.stack);
                        if ((root.flags & android.view.WindowManager.LayoutParams.FLAG_SECURE)!=0) {
                            if (mirror!=null) removeSurface(root.mirrors.remove(target.stack));
                            continue;
                        }
                        if (mirror==null) {
                            mirror=sc.getMethod("mirrorSurface",sc).invoke(null,root.surface);
                            if (mirror==null) throw new IllegalStateException("No mirror surface");
                            root.mirrors.put(target.stack,mirror);
                            call(tx,"reparent",new Class[]{sc,sc},mirror,parent.surface);
                        }
                        call(tx,"setLayer",new Class[]{sc,int.class},mirror,root.layer);
                        call(tx,"setPosition",new Class[]{sc,float.class,float.class},mirror,(float)root.x,(float)root.y);
                        call(tx,"setAlpha",new Class[]{sc,float.class},mirror,root.alpha);
                        call(tx,"setWindowCrop",new Class[]{sc,int.class,int.class},mirror,root.width,root.height);
                        call(tx,"show",new Class[]{sc},mirror);
                    }
                    call(tx,"apply",new Class[0]);
                }
            } catch (Exception error) {
                dropTarget(target.stack);
                Log.w(TAG,"Mirror unavailable for "+target.id,error);
            }
        }
    }

    private void dropTarget(int stack) {
        for (Root root: roots.values()) {
            Object surface=root.mirrors.remove(stack);
            if (surface!=null) removeSurface(surface);
        }
        MirrorDisplay old=mirrorDisplays.remove(stack);
        if(old!=null) removeSurface(old.surface);
    }

    private static final class MirrorDisplay {
        final String id;
        final Object surface;

        MirrorDisplay(String str, Object obj) {
            this.id = str;
            this.surface = obj;
        }
    }

    private static void removeSurface(Object surface) {
        try (AutoCloseable tx=(AutoCloseable)Class.forName("android.view.SurfaceControl$Transaction").getConstructor().newInstance()) {
            call(tx,"remove",new Class[]{Class.forName("android.view.SurfaceControl")},surface);
            call(tx,"apply",new Class[0]);
        } catch (Exception error) { Log.w(TAG,"Mirror removal failed",error); }
        finally { try { call(surface,"release",new Class[0]); } catch(Exception error) { Log.w(TAG,"Mirror release failed",error); } }
    }

    private static Object call(Object obj, String str, Class<?>[] clsArr, Object... objArr) throws Exception {
        Method method = obj.getClass().getMethod(str, clsArr);
        method.setAccessible(true);
        return method.invoke(obj, objArr);
    }

    private static final class Root {
        float alpha;
        int flags;
        int height;
        int layer;
        final Map<Integer, Object> mirrors = new HashMap();
        final Object surface;
        int width;
        int x;
        int y;

        Root(Object obj) {
            this.surface = obj;
        }
    }

    static final class Target {
        int height;
        boolean ownContent;
        boolean virtual;
        int width;
        String id = "";
        int stack = -1;
        int source = -1;

        Target() {
        }
    }

    private static boolean isMainCapture(String str) {
        String[] strArrSplit = str.split(",", 4);
        return strArrSplit.length >= 3 && "AutoGoScreenCapture".equalsIgnoreCase(strArrSplit[2]);
    }

    static List<Target> parseTargets(String str, int i) {
        ArrayList arrayList = new ArrayList();
        Pattern patternCompile = Pattern.compile("Rect\\((-?\\d+),\\s*(-?\\d+)\\s*-\\s*(-?\\d+),\\s*(-?\\d+)\\)");
        Target target = null;
        for (String str2 : str.split("\\n")) {
            String strTrim = str2.trim();
            if (strTrim.startsWith("DisplayDeviceInfo{") || (!strTrim.isEmpty() && !str2.startsWith(" "))) {
                if (target != null && target.virtual && !target.ownContent && target.source == i && target.stack >= 0 && target.stack != i && target.width > 0 && target.height > 0 && !target.id.toLowerCase(Locale.ROOT).contains("agov") && !target.id.toLowerCase(Locale.ROOT).contains("autogo") && !target.id.toLowerCase(Locale.ROOT).contains("ag-capture-") && !isMainCapture(target.id)) {
                    arrayList.add(target);
                }
                target = strTrim.startsWith("DisplayDeviceInfo{") ? new Target() : null;
                if (target != null) {
                    target.ownContent = strTrim.contains("FLAG_OWN_CONTENT_ONLY");
                }
            }
            if (target != null) {
                try {
                    if (strTrim.startsWith("mUniqueId=")) {
                        target.id = strTrim.substring(10);
                        target.virtual = target.id.startsWith("virtual:");
                    } else if (strTrim.startsWith("mCurrentLayerStack=")) {
                        target.stack = Integer.parseInt(strTrim.substring(19));
                    } else if (strTrim.startsWith("mDisplayIdToMirror=")) {
                        target.source = Integer.parseInt(strTrim.substring(19));
                    } else if (strTrim.startsWith("mCurrentLayerStackRect=")) {
                        Matcher matcher = patternCompile.matcher(strTrim);
                        if (matcher.find()) {
                            target.width = Integer.parseInt(matcher.group(3)) - Integer.parseInt(matcher.group(1));
                            target.height = Integer.parseInt(matcher.group(4)) - Integer.parseInt(matcher.group(2));
                        }
                    }
                } catch (NumberFormatException unused) {
                    target.ownContent = true;
                }
            }
        }
        if (target != null && target.virtual && !target.ownContent && target.source == i && target.stack >= 0 && target.stack != i && target.width > 0 && target.height > 0 && !target.id.toLowerCase(Locale.ROOT).contains("agov") && !target.id.toLowerCase(Locale.ROOT).contains("autogo") && !target.id.toLowerCase(Locale.ROOT).contains("ag-capture-") && !isMainCapture(target.id)) {
            arrayList.add(target);
        }
        return arrayList;
    }
}
