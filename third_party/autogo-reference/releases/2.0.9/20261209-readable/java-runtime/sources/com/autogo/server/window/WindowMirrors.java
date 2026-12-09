package com.autogo.server.window;

import android.content.Context;
import android.hardware.display.DisplayManager;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.Looper;
import android.util.Log;
import android.view.Display;
import com.ags.BuildConfig;
import com.autogo.server.ScreenShot.ScreenShot;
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

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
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
            this.f$0.checkDisplayIds();
        }
    };
    private final Runnable refresh = new Runnable() { // from class: com.autogo.server.window.WindowMirrors$$ExternalSyntheticLambda2
        @Override // java.lang.Runnable
        public final void run() throws IOException {
            this.f$0.readTopology();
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
        int[] iArr;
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
            if (this.worker == handler) {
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
        /*
            r8 = this;
            android.os.Handler r0 = r8.worker
            if (r0 == 0) goto Lb0
            android.os.Looper r1 = android.os.Looper.myLooper()
            android.os.Looper r2 = r0.getLooper()
            if (r1 == r2) goto L10
            goto Lb0
        L10:
            int r1 = r8.generation
            java.lang.ProcessBuilder r2 = new java.lang.ProcessBuilder     // Catch: java.lang.Exception -> La8
            r3 = 4
            java.lang.String[] r3 = new java.lang.String[r3]     // Catch: java.lang.Exception -> La8
            java.lang.String r4 = "dumpsys"
            r5 = 0
            r3[r5] = r4     // Catch: java.lang.Exception -> La8
            java.lang.String r4 = "-t"
            r5 = 1
            r3[r5] = r4     // Catch: java.lang.Exception -> La8
            java.lang.String r4 = "2"
            r6 = 2
            r3[r6] = r4     // Catch: java.lang.Exception -> La8
            java.lang.String r4 = "display"
            r6 = 3
            r3[r6] = r4     // Catch: java.lang.Exception -> La8
            r2.<init>(r3)     // Catch: java.lang.Exception -> La8
            java.lang.ProcessBuilder r2 = r2.redirectErrorStream(r5)     // Catch: java.lang.Exception -> La8
            java.lang.Process r2 = r2.start()     // Catch: java.lang.Exception -> La8
            java.lang.StringBuilder r3 = new java.lang.StringBuilder     // Catch: java.lang.Exception -> La8
            r3.<init>()     // Catch: java.lang.Exception -> La8
            java.io.BufferedReader r4 = new java.io.BufferedReader     // Catch: java.lang.Exception -> La8
            java.io.InputStreamReader r5 = new java.io.InputStreamReader     // Catch: java.lang.Exception -> La8
            java.io.InputStream r6 = r2.getInputStream()     // Catch: java.lang.Exception -> La8
            r5.<init>(r6)     // Catch: java.lang.Exception -> La8
            r4.<init>(r5)     // Catch: java.lang.Exception -> La8
        L49:
            java.lang.String r5 = r4.readLine()     // Catch: java.lang.Throwable -> L9e
            if (r5 == 0) goto L6c
            int r6 = r3.length()     // Catch: java.lang.Throwable -> L9e
            r7 = 2097152(0x200000, float:2.938736E-39)
            if (r6 > r7) goto L61
            java.lang.StringBuilder r5 = r3.append(r5)     // Catch: java.lang.Throwable -> L9e
            r6 = 10
            r5.append(r6)     // Catch: java.lang.Throwable -> L9e
            goto L49
        L61:
            r2.destroy()     // Catch: java.lang.Throwable -> L9e
            java.lang.IllegalStateException r0 = new java.lang.IllegalStateException     // Catch: java.lang.Throwable -> L9e
            java.lang.String r1 = "Display dump too large"
            r0.<init>(r1)     // Catch: java.lang.Throwable -> L9e
            throw r0     // Catch: java.lang.Throwable -> L9e
        L6c:
            r4.close()     // Catch: java.lang.Exception -> La8
            int r2 = r2.waitFor()     // Catch: java.lang.Exception -> La8
            if (r2 != 0) goto L96
            java.lang.String r2 = "Display Devices:"
            int r2 = r3.indexOf(r2)     // Catch: java.lang.Exception -> La8
            if (r2 < 0) goto L96
            java.lang.String r2 = r3.toString()     // Catch: java.lang.Exception -> La8
            android.view.Display r3 = r8.source     // Catch: java.lang.Exception -> La8
            int r3 = r3.getDisplayId()     // Catch: java.lang.Exception -> La8
            java.util.List r2 = parseTargets(r2, r3)     // Catch: java.lang.Exception -> La8
            android.os.Handler r3 = r8.main     // Catch: java.lang.Exception -> La8
            com.autogo.server.window.WindowMirrors$$ExternalSyntheticLambda0 r4 = new com.autogo.server.window.WindowMirrors$$ExternalSyntheticLambda0     // Catch: java.lang.Exception -> La8
            r4.<init>()     // Catch: java.lang.Exception -> La8
            r3.post(r4)     // Catch: java.lang.Exception -> La8
            goto Lb0
        L96:
            java.lang.IllegalStateException r0 = new java.lang.IllegalStateException     // Catch: java.lang.Exception -> La8
            java.lang.String r1 = "Could not read display topology"
            r0.<init>(r1)     // Catch: java.lang.Exception -> La8
            throw r0     // Catch: java.lang.Exception -> La8
        L9e:
            r0 = move-exception
            r4.close()     // Catch: java.lang.Throwable -> La3
            goto La7
        La3:
            r1 = move-exception
            r0.addSuppressed(r1)     // Catch: java.lang.Exception -> La8
        La7:
            throw r0     // Catch: java.lang.Exception -> La8
        La8:
            r0 = move-exception
            java.lang.String r1 = "AutoGoWindowMirrors"
            java.lang.String r2 = "Capture mirror topology unavailable; local window is unaffected"
            android.util.Log.w(r1, r2, r0)
        Lb0:
            return
        */
        throw new UnsupportedOperationException("Method not decompiled: com.autogo.server.window.WindowMirrors.readTopology():void");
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
        /*
            Method dump skipped, instructions count: 980
            To view this dump add '--comments-level debug' option
        */
        throw new UnsupportedOperationException("Method not decompiled: com.autogo.server.window.WindowMirrors.reconcile():void");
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
