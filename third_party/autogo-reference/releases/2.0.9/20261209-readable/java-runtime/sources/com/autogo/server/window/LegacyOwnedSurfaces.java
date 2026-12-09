package com.autogo.server.window;

import android.graphics.Bitmap;
import android.graphics.Rect;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.os.ParcelFileDescriptor;
import android.os.Process;
import android.view.View;
import android.view.WindowManager;
import android.view.accessibility.AccessibilityWindowInfo;
import com.autogo.server.window.LegacyOwnedSurfaces;
import java.io.ByteArrayOutputStream;
import java.io.FileDescriptor;
import java.io.IOException;
import java.lang.reflect.Field;
import java.lang.reflect.InvocationHandler;
import java.lang.reflect.Method;
import java.lang.reflect.Proxy;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.HashSet;
import java.util.IdentityHashMap;
import java.util.Iterator;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.UUID;
import java.util.concurrent.Callable;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.ThreadFactory;
import java.util.concurrent.TimeUnit;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class LegacyOwnedSurfaces {
    private static Object delegate;
    private static long frames;
    private static int next;
    private static int rawNext;
    private static long remounts;
    private static boolean reordering;
    private static long retries;
    private static Class<?> sc;
    private static long scans;
    private static Object session;
    private static long shifts;
    private static Class<?> ss;
    private static final Object LOCK = new Object();
    private static final String PREFIX = "AGO-" + Process.myPid() + "-" + UUID.randomUUID().toString().substring(0, 8) + "-";
    private static final Map<Object, String> names = new IdentityHashMap();
    private static final Map<IBinder, Entry> entries = new LinkedHashMap();
    private static int base = 1000000;
    private static int floor = -1;
    private static String blocked = "";
    private static final Set<String> retiring = new HashSet();
    private static final Map<String, Entry> detached = new HashMap();
    private static final Map<Object, Host> hosts = new LinkedHashMap();
    private static final Map<String, Boolean> foreignWindows = new HashMap();
    private static final Map<String, IBinder> dumpServices = new HashMap();
    private static final ExecutorService dumpReader = Executors.newSingleThreadExecutor(new ThreadFactory() { // from class: com.autogo.server.window.LegacyOwnedSurfaces$$ExternalSyntheticLambda4
        @Override // java.util.concurrent.ThreadFactory
        public final Thread newThread(Runnable runnable) {
            return LegacyOwnedSurfaces.lambda$static$1(runnable);
        }
    });

    /* JADX INFO: Access modifiers changed from: private */
    static final class Host {
        WindowManager manager;
        WindowManager.LayoutParams params;
        View view;

        private Host() {
        }
    }

    public static void track(Object obj, WindowManager windowManager, WindowManager.LayoutParams layoutParams) {
        synchronized (LOCK) {
            Map<Object, Host> map = hosts;
            Host host = map.get(obj);
            if (host == null) {
                host = new Host();
                host.view = (View) obj;
                host.manager = windowManager;
                map.put(obj, host);
            }
            host.params = new WindowManager.LayoutParams();
            host.params.copyFrom(layoutParams);
        }
    }

    public static void untrack(Object obj) {
        synchronized (LOCK) {
            hosts.remove(obj);
            names.remove(obj);
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    static final class Entry {
        Object control;
        int layer;
        WindowManager.LayoutParams params;
        int priority;
        String raw;
        String title;

        private Entry() {
        }
    }

    private LegacyOwnedSurfaces() {
    }

    public static String title(Object obj, CharSequence charSequence) {
        String string;
        synchronized (LOCK) {
            Map<Object, String> map = names;
            string = map.get(obj);
            if (string == null) {
                StringBuilder sbAppend = new StringBuilder().append(PREFIX);
                int i = next + 1;
                next = i;
                string = sbAppend.append(i).append("|").append((Object) charSequence).toString();
                map.put(obj, string);
            }
        }
        return string;
    }

    public static void install() {
        synchronized (LOCK) {
            if (delegate != null) {
                return;
            }
            try {
                sc = Class.forName("android.view.SurfaceControl");
                Class<?> cls = Class.forName("android.view.SurfaceSession");
                ss = cls;
                session = cls.getConstructor(new Class[0]).newInstance(new Object[0]);
                Class<?> cls2 = Class.forName("android.view.WindowManagerGlobal");
                Class<?> cls3 = Class.forName("android.view.IWindowSession");
                delegate = cls2.getDeclaredMethod("getWindowSession", new Class[0]).invoke(null, new Object[0]);
                Object objNewProxyInstance = Proxy.newProxyInstance(cls3.getClassLoader(), new Class[]{cls3}, new InvocationHandler() { // from class: com.autogo.server.window.LegacyOwnedSurfaces$$ExternalSyntheticLambda3
                    @Override // java.lang.reflect.InvocationHandler
                    public final Object invoke(Object obj, Method method, Object[] objArr) {
                        return LegacyOwnedSurfaces.invoke(method, objArr);
                    }
                });
                Field declaredField = cls2.getDeclaredField("sWindowSession");
                declaredField.setAccessible(true);
                declaredField.set(null, objNewProxyInstance);
                System.out.println("OWNED_SESSION_INSTALLED prefix=" + PREFIX);
            } catch (Exception e) {
                throw new IllegalStateException(e);
            }
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    /* JADX WARN: Removed duplicated region for block: B:13:0x0020  */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    public static java.lang.Object invoke(java.lang.reflect.Method r18, java.lang.Object[] r19) throws java.lang.Throwable {
        /*
            Method dump skipped, instructions count: 670
            To view this dump add '--comments-level debug' option
        */
        throw new UnsupportedOperationException("Method not decompiled: com.autogo.server.window.LegacyOwnedSurfaces.invoke(java.lang.reflect.Method, java.lang.Object[]):java.lang.Object");
    }

    private static int priorityForTitle(String str) {
        for (Host host : hosts.values()) {
            if (str.contentEquals(host.params.getTitle())) {
                return WindowLayers.priority(host.view);
            }
        }
        return 0;
    }

    private static Object call(Entry entry, String str, Class<?>[] clsArr, Object... objArr) throws Exception {
        return sc.getMethod(str, clsArr).invoke(entry.control, objArr);
    }

    private static final class Layer {
        String id;
        String name;
        boolean visible;
        int z;

        private Layer() {
        }
    }

    private static void destroy(Entry entry) throws Exception {
        if (entry.control != null) {
            retiring.add(entry.raw);
            call(entry, "destroy", new Class[0], new Object[0]);
            entry.control = null;
            System.out.println("OWNED_SURFACE_DESTROY " + entry.raw);
        }
    }

    static /* synthetic */ Thread lambda$static$1(Runnable runnable) {
        Thread thread = new Thread(runnable, "AutoGoLayerDumpReader");
        thread.setDaemon(true);
        return thread;
    }

    private static String readDump(String str, String[] strArr) throws Exception {
        Map<String, IBinder> map = dumpServices;
        IBinder iBinder = map.get(str);
        if (iBinder == null) {
            iBinder = (IBinder) Class.forName("android.os.ServiceManager").getMethod("getService", String.class).invoke(null, str);
            if (iBinder == null) {
                throw new IOException("Missing service " + str);
            }
            map.put(str, iBinder);
        }
        final ParcelFileDescriptor[] parcelFileDescriptorArrCreatePipe = ParcelFileDescriptor.createPipe();
        Future futureSubmit = dumpReader.submit(new Callable() { // from class: com.autogo.server.window.LegacyOwnedSurfaces$$ExternalSyntheticLambda2
            @Override // java.util.concurrent.Callable
            public final Object call() {
                return LegacyOwnedSurfaces.lambda$readDump$2(parcelFileDescriptorArrCreatePipe);
            }
        });
        try {
            IBinder.class.getMethod("dumpAsync", FileDescriptor.class, String[].class).invoke(iBinder, parcelFileDescriptorArrCreatePipe[1].getFileDescriptor(), strArr);
            parcelFileDescriptorArrCreatePipe[1].close();
            return new String((byte[]) futureSubmit.get(2L, TimeUnit.SECONDS), "UTF-8");
        } finally {
            try {
                parcelFileDescriptorArrCreatePipe[1].close();
            } catch (IOException unused) {
            }
            try {
                parcelFileDescriptorArrCreatePipe[0].close();
            } catch (IOException unused2) {
            }
            futureSubmit.cancel(true);
        }
    }

    static /* synthetic */ byte[] lambda$readDump$2(ParcelFileDescriptor[] parcelFileDescriptorArr) throws Exception {
        ParcelFileDescriptor.AutoCloseInputStream autoCloseInputStream = new ParcelFileDescriptor.AutoCloseInputStream(parcelFileDescriptorArr[0]);
        try {
            ByteArrayOutputStream byteArrayOutputStream = new ByteArrayOutputStream();
            try {
                byte[] bArr = new byte[8192];
                do {
                    int i = autoCloseInputStream.read(bArr);
                    if (i == -1) {
                        byte[] byteArray = byteArrayOutputStream.toByteArray();
                        byteArrayOutputStream.close();
                        autoCloseInputStream.close();
                        return byteArray;
                    }
                    byteArrayOutputStream.write(bArr, 0, i);
                } while (byteArrayOutputStream.size() <= 2097152);
                throw new IOException("Layer dump too large");
            } finally {
            }
        } catch (Throwable th) {
            try {
                autoCloseInputStream.close();
            } catch (Throwable th2) {
                th.addSuppressed(th2);
            }
            throw th;
        }
    }

    private static List<Layer> layers() throws Exception {
        String dump = readDump("SurfaceFlinger", new String[0]);
        scans++;
        ArrayList arrayList = new ArrayList();
        Matcher matcher = Pattern.compile("(?ms)^\\+ Layer[^\\n]* \\(([^\\n]+)\\)\\n(.*?)(?=^\\+ |^Displays |\\z)").matcher(dump);
        while (matcher.find()) {
            Matcher matcher2 = Pattern.compile("layerStack=\\s*0, z=\\s*(-?\\d+)").matcher(matcher.group(2));
            if (matcher2.find()) {
                Matcher matcher3 = Pattern.compile("flags=0x([0-9a-fA-F]+)").matcher(matcher.group(2));
                Matcher matcher4 = Pattern.compile("alpha=0x([0-9a-fA-F]+)").matcher(matcher.group(2));
                Matcher matcher5 = Pattern.compile("activeBuffer=\\[\\s*(\\d+)x\\s*(\\d+)").matcher(matcher.group(2));
                Layer layer = new Layer();
                layer.name = matcher.group(1);
                layer.id = matcher.group(0).substring(0, matcher.group(0).indexOf(10));
                layer.z = Integer.parseInt(matcher2.group(1));
                layer.visible = matcher3.find() && (Integer.parseInt(matcher3.group(1), 16) & 1) == 0 && matcher4.find() && Integer.parseInt(matcher4.group(1), 16) > 0 && matcher5.find() && Integer.parseInt(matcher5.group(1)) > 0 && Integer.parseInt(matcher5.group(2)) > 0;
                arrayList.add(layer);
            }
        }
        if (arrayList.isEmpty()) {
            throw new IOException("No parseable display-0 layers");
        }
        return arrayList;
    }

    private static int[] boundary(List<Layer> list) {
        HashSet hashSet = new HashSet();
        for (Entry entry : entries.values()) {
            if (entry.control != null) {
                hashSet.add(entry.raw);
            }
        }
        HashSet hashSet2 = new HashSet();
        int iMin = AccessibilityWindowInfo.ACTIVE_WINDOW_ID;
        int iMax = -1;
        for (Layer layer : list) {
            if (hashSet.contains(layer.name)) {
                if (!hashSet2.add(layer.name)) {
                    throw new IllegalStateException("Duplicate own layer name");
                }
                iMin = Math.min(iMin, layer.z);
            } else if (layer.visible) {
                iMax = Math.max(iMax, layer.z);
            }
        }
        if (hashSet2.size() != hashSet.size() || hashSet.isEmpty()) {
            throw new IllegalStateException("Own surfaces not ready");
        }
        return new int[]{iMin, iMax};
    }

    private static String dumpWindows() throws Exception {
        return readDump("window", new String[]{"windows"});
    }

    /* JADX WARN: Removed duplicated region for block: B:49:0x0113  */
    /*
        Code decompiled incorrectly, please refer to instructions dump.
        To view partially-correct add '--show-bad-code' argument
    */
    private static boolean foreignInputAbove(java.util.List<com.autogo.server.window.LegacyOwnedSurfaces.Layer> r13) throws java.lang.Exception {
        /*
            Method dump skipped, instructions count: 323
            To view this dump add '--comments-level debug' option
        */
        throw new UnsupportedOperationException("Method not decompiled: com.autogo.server.window.LegacyOwnedSurfaces.foreignInputAbove(java.util.List):boolean");
    }

    private static void scheduleInputReorder() {
        if (reordering) {
            return;
        }
        reordering = true;
        final ArrayList arrayList = new ArrayList(hosts.values());
        arrayList.sort(new Comparator() { // from class: com.autogo.server.window.LegacyOwnedSurfaces$$ExternalSyntheticLambda0
            @Override // java.util.Comparator
            public final int compare(Object obj, Object obj2) {
                return Integer.compare(WindowLayers.priority(((LegacyOwnedSurfaces.Host) obj).view), WindowLayers.priority(((LegacyOwnedSurfaces.Host) obj2).view));
            }
        });
        new Handler(Looper.getMainLooper()).post(new Runnable() { // from class: com.autogo.server.window.LegacyOwnedSurfaces$$ExternalSyntheticLambda1
            @Override // java.lang.Runnable
            public final void run() {
                LegacyOwnedSurfaces.lambda$scheduleInputReorder$4(arrayList);
            }
        });
    }

    static /* synthetic */ void lambda$scheduleInputReorder$4(List list) {
        try {
            Iterator it = list.iterator();
            while (it.hasNext()) {
                Host host = (Host) it.next();
                host.manager.removeViewImmediate(host.view);
                host.manager.addView(host.view, host.params);
            }
            Object obj = LOCK;
            synchronized (obj) {
                remounts++;
                System.out.println("OWNED_INPUT_REORDERED count=" + remounts);
            }
            synchronized (obj) {
                Iterator<Entry> it2 = detached.values().iterator();
                while (it2.hasNext()) {
                    try {
                        destroy(it2.next());
                    } catch (Exception unused) {
                    }
                }
                detached.clear();
                reordering = false;
            }
        } catch (Throwable th) {
            try {
                System.out.println("OWNED_INPUT_REORDER_FAILED=" + th);
                synchronized (LOCK) {
                    Iterator<Entry> it3 = detached.values().iterator();
                    while (it3.hasNext()) {
                        try {
                            destroy(it3.next());
                        } catch (Exception unused2) {
                        }
                    }
                    detached.clear();
                    reordering = false;
                }
            } catch (Throwable th2) {
                synchronized (LOCK) {
                    Iterator<Entry> it4 = detached.values().iterator();
                    while (it4.hasNext()) {
                        try {
                            destroy(it4.next());
                        } catch (Exception unused3) {
                        }
                    }
                    detached.clear();
                    reordering = false;
                    throw th2;
                }
            }
        }
    }

    private static void checkRetiring(List<Layer> list) {
        if (retiring.isEmpty()) {
            return;
        }
        HashSet hashSet = new HashSet();
        for (Layer layer : list) {
            if (retiring.contains(layer.name)) {
                hashSet.add(layer.name);
                if (layer.visible) {
                    throw new IllegalStateException("Own surface still retiring; frame rejected");
                }
            }
        }
        retiring.retainAll(hashSet);
    }

    public static Bitmap capture(int i, int i2) {
        int i3;
        int i4;
        synchronized (LOCK) {
            try {
                if (sc == null) {
                    sc = Class.forName("android.view.SurfaceControl");
                }
                if (reordering) {
                    return null;
                }
                if (entries.isEmpty()) {
                    if (!retiring.isEmpty()) {
                        checkRetiring(layers());
                    }
                    return (Bitmap) sc.getMethod("screenshot", Integer.TYPE, Integer.TYPE).invoke(null, Integer.valueOf(i), Integer.valueOf(i2));
                }
                for (int i5 = 0; i5 < 4; i5++) {
                    List<Layer> listLayers = layers();
                    checkRetiring(listLayers);
                    if (foreignInputAbove(listLayers)) {
                        scheduleInputReorder();
                        return null;
                    }
                    int[] iArrBoundary = boundary(listLayers);
                    int i6 = iArrBoundary[1];
                    int i7 = iArrBoundary[0];
                    if (i6 >= i7) {
                        long j = i6;
                        long j2 = 128 + j;
                        Map<IBinder, Entry> map = entries;
                        if (j + 33554560 + map.size() > 2147483647L) {
                            throw new IllegalStateException("No exclusive upper Z band; capture rejected");
                        }
                        base = (int) j2;
                        sc.getMethod("openTransaction", new Class[0]).invoke(null, new Object[0]);
                        try {
                            int i8 = 0;
                            for (Entry entry : map.values()) {
                                if (entry.control != null) {
                                    i8++;
                                    entry.layer = WindowLayers.layer(base, entry.priority, i8);
                                    call(entry, "setLayer", new Class[]{Integer.TYPE}, Integer.valueOf(entry.layer));
                                }
                            }
                            rawNext = i8;
                            sc.getMethod("closeTransactionSync", new Class[0]).invoke(null, new Object[0]);
                            shifts++;
                            System.out.println("OWNED_REBAND foreignMax=" + iArrBoundary[1] + " newBase=" + base);
                        } catch (Throwable th) {
                            sc.getMethod("closeTransactionSync", new Class[0]).invoke(null, new Object[0]);
                            throw th;
                        }
                    } else {
                        Bitmap bitmap = (Bitmap) sc.getMethod("screenshot", Rect.class, Integer.TYPE, Integer.TYPE, Integer.TYPE, Integer.TYPE, Boolean.TYPE, Integer.TYPE).invoke(null, new Rect(), Integer.valueOf(i), Integer.valueOf(i2), 0, Integer.valueOf(i7 - 1), false, 0);
                        if (bitmap == null) {
                            throw new IllegalStateException("Platform capture returned null; frame rejected");
                        }
                        int[] iArrBoundary2 = boundary(layers());
                        if (bitmap != null && (i3 = iArrBoundary[0]) == (i4 = iArrBoundary2[0]) && iArrBoundary2[1] < i4) {
                            floor = i3;
                            frames++;
                            if (!blocked.isEmpty()) {
                                System.out.println("OWNED_CAPTURE_RECOVERED");
                                blocked = "";
                            }
                            return bitmap;
                        }
                        if (bitmap != null) {
                            bitmap.recycle();
                        }
                        retries++;
                    }
                }
                throw new IllegalStateException("Layer band changed during capture; frame rejected");
            } catch (Exception e) {
                String string = e.toString();
                if (!string.equals(blocked)) {
                    blocked = string;
                    System.out.println("OWNED_CAPTURE_BLOCKED=" + string);
                }
                return null;
            }
        }
    }

    public static String stats() {
        String str;
        synchronized (LOCK) {
            str = "floor=" + floor + " scans=" + scans + " shifts=" + shifts + " retries=" + retries + " frames=" + frames + " remounts=" + remounts + " blocked=" + blocked;
        }
        return str;
    }
}
