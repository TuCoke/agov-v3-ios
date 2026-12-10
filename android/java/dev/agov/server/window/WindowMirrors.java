package dev.agov.server.window;

import android.content.Context;
import android.hardware.display.DisplayManager;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.Looper;
import android.util.Log;
import android.view.Display;
import dev.agov.ags.BuildConfig;
import dev.agov.server.ScreenShot.ScreenShot;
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
    private final Runnable checkDisplays = new Runnable() {
        @Override // java.lang.Runnable
        public final void run() {
            WindowMirrors.this.checkDisplayIds();
        }
    };
    private final Runnable refresh = new Runnable() {
        @Override // java.lang.Runnable
        public final void run() {
            try {
                WindowMirrors.this.readTopology();
            } catch (IOException unused) {
            }
        }
    };
    private final DisplayManager.DisplayListener listener = new DisplayManager.DisplayListener() { // from class: dev.agov.server.window.WindowMirrors.1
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

    public void update(Object obj, int i, int i2, int i3, int i4, int i5, int i6, float f) throws Throwable {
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

    /* JADX INFO: Access modifiers changed from: private */
    public void schedule() {
        Handler handler = this.worker;
        if (handler == null || handler.hasCallbacks(this.refresh)) {
            return;
        }
        handler.postDelayed(this.refresh, 80L);
    }

    /* JADX INFO: Access modifiers changed from: private */
    public void checkDisplayIds() {
        int[] iArr = null;
        Handler handler = this.worker;
        if (handler == null || Looper.myLooper() != handler.getLooper()) {
            return;
        }
        try {
            try {
                Display[] displays = this.displays.getDisplays();
                iArr = new int[displays.length];
                for (int i = 0; i < displays.length; i++) {
                    iArr[i] = displays[i].getDisplayId();
                }
                Arrays.sort(iArr);
            } catch (RuntimeException e) {
                if (this.worker == handler && !this.displayListFailureLogged) {
                    this.displayListFailureLogged = true;
                    Log.w(TAG, "Could not check capture display list", e);
                }
                if (this.worker != handler) {
                    return;
                }
            }
            if (iArr != null && this.worker == handler) {
                this.displayListFailureLogged = false;
                if (!Arrays.equals(this.knownDisplayIds, iArr)) {
                    this.knownDisplayIds = iArr;
                    schedule();
                }
                if (this.worker != handler) {
                    return;
                }
                handler.postDelayed(this.checkDisplays, DISPLAY_CHECK_INTERVAL_MS);
                return;
            }
            if (this.worker == handler) {
                handler.postDelayed(this.checkDisplays, DISPLAY_CHECK_INTERVAL_MS);
            }
        } catch (Throwable th) {
            if (this.worker == handler) {
                handler.postDelayed(this.checkDisplays, DISPLAY_CHECK_INTERVAL_MS);
            }
            throw th;
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    /* JADX WARN: Code restructure failed: missing block: B:14:0x0061, code lost:
    
        r2.destroy();
     */
    /* JADX WARN: Code restructure failed: missing block: B:15:0x006b, code lost:
    
        throw new java.lang.IllegalStateException("Display dump too large");
     */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    public void readTopology() throws java.io.IOException {
        final Handler handler = this.worker;
        if (handler == null || Looper.myLooper() != handler.getLooper()) {
            return;
        }
        final int gen = this.generation;
        try {
            Process proc = new ProcessBuilder("dumpsys", "-t", "2", "display").redirectErrorStream(true).start();
            StringBuilder sb = new StringBuilder();
            try (java.io.BufferedReader reader = new java.io.BufferedReader(new java.io.InputStreamReader(proc.getInputStream()))) {
                String line;
                while ((line = reader.readLine()) != null) {
                    if (sb.length() > 2097152) {
                        proc.destroy();
                        throw new IllegalStateException("Display dump too large");
                    }
                    sb.append(line).append('\n');
                }
            }
            if (proc.waitFor() != 0 || sb.indexOf("Display Devices:") < 0) {
                throw new IllegalStateException("Could not read display topology");
            }
            final List<Target> parsed = parseTargets(sb.toString(), this.source.getDisplayId());
            this.main.post(new Runnable() {
                @Override
                public void run() {
                    try {
                        WindowMirrors.this.m26lambda$readTopology$0$comautogoserverwindowWindowMirrors(handler, gen, parsed);
                    } catch (Throwable th) {
                        Log.w(TAG, "Capture mirror reconcile failed; local window is unaffected", th);
                    }
                }
            });
        } catch (Exception e) {
            Log.w(TAG, "Capture mirror topology unavailable; local window is unaffected", e);
        }
    }

    /* renamed from: lambda$readTopology$0$com-autogo-server-window-WindowMirrors, reason: not valid java name */
    /* synthetic */ void m26lambda$readTopology$0$comautogoserverwindowWindowMirrors(Handler handler, int i, List list) throws Throwable {
        if (this.worker == handler && this.generation == i) {
            this.targets.clear();
            Iterator it = list.iterator();
            while (it.hasNext()) {
                Target target = (Target) it.next();
                this.targets.put(Integer.valueOf(target.stack), target);
            }
            reconcile();
        }
    }

    /* JADX WARN: Removed duplicated region for block: B:83:0x038a  */
    /* JADX WARN: Removed duplicated region for block: B:88:0x03b2  */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    private void reconcile() throws java.lang.Throwable {
        Iterator<Map.Entry<Integer, MirrorDisplay>> it = this.mirrorDisplays.entrySet().iterator();
        while (it.hasNext()) {
            Map.Entry<Integer, MirrorDisplay> entry = it.next();
            Target t = this.targets.get(entry.getKey());
            if (t == null || !t.id.equals(entry.getValue().id)) {
                removeSurface(entry.getValue().surface);
                it.remove();
            }
        }
        for (Root root : this.roots.values()) {
            Iterator<Map.Entry<Integer, Object>> mit = root.mirrors.entrySet().iterator();
            while (mit.hasNext()) {
                Map.Entry<Integer, Object> entry = mit.next();
                if (!this.targets.containsKey(entry.getKey())) {
                    removeSurface(entry.getValue());
                    mit.remove();
                }
            }
        }
    }

    private static final class MirrorDisplay {
        final String id;
        final Object surface;

        MirrorDisplay(String str, Object obj) {
            this.id = str;
            this.surface = obj;
        }
    }

    private static void removeSurface(Object obj) {
        try {
            try {
                try {
                    Class<?> cls = Class.forName("android.view.SurfaceControl");
                    Object objNewInstance = Class.forName("android.view.SurfaceControl$Transaction").getConstructor(new Class[0]).newInstance(new Object[0]);
                    try {
                        call(objNewInstance, "remove", new Class[]{cls}, obj);
                        call(objNewInstance, "apply", new Class[0], new Object[0]);
                        call(objNewInstance, "close", new Class[0], new Object[0]);
                        call(obj, BuildConfig.BUILD_TYPE, new Class[0], new Object[0]);
                    } catch (Throwable th) {
                        call(objNewInstance, "close", new Class[0], new Object[0]);
                        throw th;
                    }
                } catch (Exception e) {
                    Log.w(TAG, "Could not remove visual mirror", e);
                    call(obj, BuildConfig.BUILD_TYPE, new Class[0], new Object[0]);
                }
            } catch (Throwable th2) {
                try {
                    call(obj, BuildConfig.BUILD_TYPE, new Class[0], new Object[0]);
                } catch (Exception unused) {
                }
                throw th2;
            }
        } catch (Exception unused2) {
        }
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
        return strArrSplit.length >= 3 && ScreenShot.DISPLAY_NAME.equalsIgnoreCase(strArrSplit[2]);
    }

    static List<Target> parseTargets(String str, int i) {
        ArrayList arrayList = new ArrayList();
        Pattern patternCompile = Pattern.compile("Rect\\((-?\\d+),\\s*(-?\\d+)\\s*-\\s*(-?\\d+),\\s*(-?\\d+)\\)");
        Target target = null;
        for (String str2 : str.split("\\n")) {
            String strTrim = str2.trim();
            if (strTrim.startsWith("DisplayDeviceInfo{") || (!strTrim.isEmpty() && !str2.startsWith(" "))) {
                if (target != null && target.virtual && !target.ownContent && target.source == i && target.stack >= 0 && target.stack != i && target.width > 0 && target.height > 0 && !target.id.toLowerCase(Locale.ROOT).contains("autogo") && !target.id.toLowerCase(Locale.ROOT).contains("ag-capture-") && !isMainCapture(target.id)) {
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
        if (target != null && target.virtual && !target.ownContent && target.source == i && target.stack >= 0 && target.stack != i && target.width > 0 && target.height > 0 && !target.id.toLowerCase(Locale.ROOT).contains("autogo") && !target.id.toLowerCase(Locale.ROOT).contains("ag-capture-") && !isMainCapture(target.id)) {
            arrayList.add(target);
        }
        return arrayList;
    }
}
