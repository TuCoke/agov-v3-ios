package com.autogo.server.vdisplay;

import android.app.ActivityManager;
import android.content.ComponentName;
import android.content.Context;
import android.content.pm.ApplicationInfo;
import android.hardware.display.DisplayManager;
import android.media.AudioFormat;
import android.media.AudioManager;
import android.media.AudioRecord;
import android.os.Handler;
import android.os.HandlerThread;
import android.os.Looper;
import android.util.Log;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.audio.AudioConfig;
import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.Collections;
import java.util.HashMap;
import java.util.HashSet;
import java.util.Iterator;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.TreeSet;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.FutureTask;
import java.util.function.Function;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class PreviewAudio {
    private static final DirectAudioMute DIRECT;
    private static final Handler MAIN = new Handler(Looper.getMainLooper());
    private static final Map<Integer, Session> SESSIONS;
    private static final String TAG = "AutoGoPreviewAudio";
    private static final HandlerThread THREAD;
    private static final Runnable WATCH;
    private static final Handler WORK;
    private static volatile boolean stopping;

    public interface Listener {
        void changed(boolean z, String str);
    }

    static {
        HandlerThread handlerThread = new HandlerThread("PreviewAudio");
        THREAD = handlerThread;
        SESSIONS = new HashMap();
        DIRECT = new DirectAudioMute();
        handlerThread.start();
        WORK = new Handler(handlerThread.getLooper());
        WATCH = new Runnable() { // from class: com.autogo.server.vdisplay.PreviewAudio$$ExternalSyntheticLambda3
            @Override // java.lang.Runnable
            public final void run() {
                PreviewAudio.lambda$static$4();
            }
        };
    }

    private PreviewAudio() {
    }

    public static void setMuted(final int i, final boolean z, final Listener listener) {
        WORK.post(new Runnable() { // from class: com.autogo.server.vdisplay.PreviewAudio$$ExternalSyntheticLambda4
            @Override // java.lang.Runnable
            public final void run() {
                PreviewAudio.lambda$setMuted$0(listener, i, z);
            }
        });
    }

    static /* synthetic */ void lambda$setMuted$0(Listener listener, int i, boolean z) {
        if (stopping) {
            notifyResult(listener, false, "虚拟屏正在退出");
            return;
        }
        Map<Integer, Session> map = SESSIONS;
        Session session = map.get(Integer.valueOf(i));
        try {
        } catch (Exception e) {
            if (z) {
                remove(i);
            }
            try {
                refreshDirectAudio();
            } catch (Exception e2) {
                e.addSuppressed(e2);
            }
            Log.e(TAG, "display=" + i + " mute=" + z, e);
            notifyResult(listener, SESSIONS.containsKey(Integer.valueOf(i)), message(e));
        }
        if (i <= 0) {
            throw new IllegalArgumentException("不能静音主屏幕");
        }
        if (!z) {
            if (session != null) {
                session.close();
                map.remove(Integer.valueOf(i));
            }
            refreshDirectAudio();
            notifyResult(listener, false, null);
        } else {
            if (session == null) {
                session = new Session(i, listener);
            }
            session.listener = listener;
            reconcile(session, tasks());
            map.put(Integer.valueOf(i), session);
            refreshDirectAudio();
            notifyResult(listener, true, null);
        }
        schedule();
    }

    static /* synthetic */ void lambda$release$1(int i) {
        remove(i);
        refreshDirectAudioSafely();
        schedule();
    }

    public static void release(final int i) {
        onWorker(new Runnable() { // from class: com.autogo.server.vdisplay.PreviewAudio$$ExternalSyntheticLambda0
            @Override // java.lang.Runnable
            public final void run() {
                PreviewAudio.lambda$release$1(i);
            }
        });
    }

    public static void releaseAll() {
        stopping = true;
        onWorker(new Runnable() { // from class: com.autogo.server.vdisplay.PreviewAudio$$ExternalSyntheticLambda1
            @Override // java.lang.Runnable
            public final void run() {
                PreviewAudio.lambda$releaseAll$2();
            }
        });
    }

    static /* synthetic */ void lambda$releaseAll$2() {
        WORK.removeCallbacks(WATCH);
        Iterator it = new ArrayList(SESSIONS.keySet()).iterator();
        while (it.hasNext()) {
            remove(((Integer) it.next()).intValue());
        }
        DIRECT.close();
    }

    private static void onWorker(Runnable runnable) {
        FutureTask futureTask = new FutureTask(runnable, null);
        if (Looper.myLooper() == THREAD.getLooper()) {
            futureTask.run();
        } else if (!WORK.post(futureTask)) {
            Log.e(TAG, "Audio cleanup worker is unavailable");
            return;
        }
        boolean z = false;
        while (true) {
            try {
                try {
                    futureTask.get();
                    break;
                } catch (InterruptedException unused) {
                    z = true;
                } catch (ExecutionException e) {
                    Log.e(TAG, "Audio cleanup failed", e.getCause());
                    if (z) {
                        Thread.currentThread().interrupt();
                        return;
                    }
                    return;
                }
            } catch (Throwable th) {
                if (z) {
                    Thread.currentThread().interrupt();
                }
                throw th;
            }
        }
        if (z) {
            Thread.currentThread().interrupt();
        }
    }

    static /* synthetic */ void lambda$releaseAsync$3(int i) {
        remove(i);
        refreshDirectAudioSafely();
        schedule();
    }

    public static void releaseAsync(final int i) {
        WORK.post(new Runnable() { // from class: com.autogo.server.vdisplay.PreviewAudio$$ExternalSyntheticLambda5
            @Override // java.lang.Runnable
            public final void run() {
                PreviewAudio.lambda$releaseAsync$3(i);
            }
        });
    }

    private static void remove(int i) {
        Map<Integer, Session> map = SESSIONS;
        Session session = map.get(Integer.valueOf(i));
        if (session != null) {
            try {
                session.close();
                map.remove(Integer.valueOf(i));
                notifyResult(session.listener, false, null);
            } catch (Exception e) {
                session.closing = true;
                Log.e(TAG, "Retrying audio cleanup for display=" + i, e);
            }
        }
    }

    static /* synthetic */ void lambda$static$4() {
        try {
            Map<Integer, Set<Integer>> mapTasks = tasks();
            Iterator it = new ArrayList(SESSIONS.values()).iterator();
            while (it.hasNext()) {
                Session session = (Session) it.next();
                try {
                    if (session.closing || ((DisplayManager) FakeContext.get().getSystemService(DisplayManager.class)).getDisplay(session.id) == null) {
                        remove(session.id);
                    } else {
                        reconcile(session, mapTasks);
                    }
                } catch (Exception e) {
                    Log.w(TAG, "Mute stopped for display=" + session.id, e);
                    remove(session.id);
                    notifyResult(session.listener, SESSIONS.containsKey(Integer.valueOf(session.id)), message(e));
                }
            }
        } catch (Exception e2) {
            Iterator it2 = new ArrayList(SESSIONS.values()).iterator();
            while (it2.hasNext()) {
                Session session2 = (Session) it2.next();
                remove(session2.id);
                notifyResult(session2.listener, SESSIONS.containsKey(Integer.valueOf(session2.id)), message(e2));
            }
        }
        refreshDirectAudioSafely();
        schedule();
    }

    private static void refreshDirectAudio() throws Exception {
        HashSet hashSet = new HashSet();
        for (Session session : SESSIONS.values()) {
            if (!session.closing) {
                hashSet.addAll(session.uids);
            }
        }
        DIRECT.update(hashSet);
    }

    private static void refreshDirectAudioSafely() {
        try {
            refreshDirectAudio();
        } catch (Exception e) {
            Log.e(TAG, "Direct audio mute failed; restoring muted displays", e);
            Iterator it = new ArrayList(SESSIONS.values()).iterator();
            while (it.hasNext()) {
                Session session = (Session) it.next();
                remove(session.id);
                notifyResult(session.listener, SESSIONS.containsKey(Integer.valueOf(session.id)), message(e));
            }
            DIRECT.close();
        }
    }

    private static void schedule() {
        Handler handler = WORK;
        Runnable runnable = WATCH;
        handler.removeCallbacks(runnable);
        if (SESSIONS.isEmpty()) {
            return;
        }
        handler.postDelayed(runnable, 500L);
    }

    private static void notifyResult(final Listener listener, final boolean z, final String str) {
        if (listener != null) {
            MAIN.post(new Runnable() { // from class: com.autogo.server.vdisplay.PreviewAudio$$ExternalSyntheticLambda2
                @Override // java.lang.Runnable
                public final void run() {
                    listener.changed(z, str);
                }
            });
        }
    }

    private static String message(Throwable th) {
        while (th.getCause() != null) {
            th = th.getCause();
        }
        return th.getMessage() == null ? th.getClass().getSimpleName() : th.getMessage();
    }

    private static Map<Integer, Set<Integer>> tasks() throws Exception {
        FakeContext fakeContext = FakeContext.get();
        List<ActivityManager.RunningTaskInfo> runningTasks = ((ActivityManager) fakeContext.getSystemService("activity")).getRunningTasks(1024);
        if (runningTasks.size() >= 1024) {
            throw new IllegalStateException("任务列表不完整，无法安全静音");
        }
        HashMap map = new HashMap();
        HashMap map2 = new HashMap();
        for (ActivityManager.RunningTaskInfo runningTaskInfo : runningTasks) {
            if (runningTaskInfo.numActivities > 0) {
                int i = runningTaskInfo.getClass().getField("displayId").getInt(runningTaskInfo);
                int i2 = runningTaskInfo.getClass().getField("userId").getInt(runningTaskInfo);
                ComponentName[] componentNameArr = {runningTaskInfo.baseActivity, runningTaskInfo.topActivity};
                int i3 = 0;
                for (int i4 = 2; i3 < i4; i4 = 2) {
                    ComponentName componentName = componentNameArr[i3];
                    if (componentName != null) {
                        String packageName = componentName.getPackageName();
                        String str = i2 + ":" + packageName;
                        Integer numValueOf = (Integer) map2.get(str);
                        if (numValueOf == null) {
                            Class<?> cls = fakeContext.getPackageManager().getClass();
                            Class<?>[] clsArr = new Class[3];
                            clsArr[0] = String.class;
                            clsArr[1] = Integer.TYPE;
                            clsArr[i4] = Integer.TYPE;
                            numValueOf = Integer.valueOf(((ApplicationInfo) cls.getMethod("getApplicationInfoAsUser", clsArr).invoke(fakeContext.getPackageManager(), packageName, 0, Integer.valueOf(i2))).uid);
                            map2.put(str, numValueOf);
                        }
                        if (numValueOf.intValue() % 100000 >= 10000) {
                            ((Set) map.computeIfAbsent(numValueOf, new Function() { // from class: com.autogo.server.vdisplay.PreviewAudio$$ExternalSyntheticLambda6
                                @Override // java.util.function.Function
                                public final Object apply(Object obj) {
                                    return PreviewAudio.lambda$tasks$6((Integer) obj);
                                }
                            })).add(Integer.valueOf(i));
                        }
                    }
                    i3++;
                }
            }
        }
        return map;
    }

    static /* synthetic */ Set lambda$tasks$6(Integer num) {
        return new HashSet();
    }

    private static void reconcile(Session session, Map<Integer, Set<Integer>> map) throws Exception {
        TreeSet treeSet = new TreeSet();
        for (Map.Entry<Integer, Set<Integer>> entry : map.entrySet()) {
            if (entry.getValue().contains(Integer.valueOf(session.id))) {
                if (entry.getValue().size() != 1) {
                    throw new IllegalStateException("同一应用还在其他屏幕，不能单独静音");
                }
                treeSet.add(entry.getKey());
            }
        }
        if (session.sink != null && !session.sink.running) {
            throw new IllegalStateException("静音通道已中断，恢复声音");
        }
        if (session.uids.equals(treeSet)) {
            return;
        }
        session.close();
        if (!treeSet.isEmpty()) {
            session.sink = new Sink(treeSet);
        }
        session.uids = treeSet;
    }

    /* JADX INFO: Access modifiers changed from: private */
    static final class Session {
        boolean closing;
        final int id;
        Listener listener;
        Sink sink;
        Set<Integer> uids = Collections.emptySet();

        Session(int i, Listener listener) {
            this.id = i;
            this.listener = listener;
        }

        void close() throws Exception {
            Sink sink = this.sink;
            if (sink != null) {
                sink.close();
                this.sink = null;
            }
            this.uids = Collections.emptySet();
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    static final class Sink {
        Thread drain;
        Object policy;
        AudioRecord record;
        volatile boolean running;
        final AudioManager manager = (AudioManager) FakeContext.get().getSystemService("audio");
        final Class<?> policyClass = Class.forName("android.media.audiopolicy.AudioPolicy");

        Sink(Set<Integer> set) throws Exception {
            Class<?> cls = Class.forName("android.media.audiopolicy.AudioMixingRule");
            Class<?> cls2 = Class.forName("android.media.audiopolicy.AudioMix");
            Object objNewInstance = Class.forName(cls.getName() + "$Builder").getConstructor(new Class[0]).newInstance(new Object[0]);
            Iterator<Integer> it = set.iterator();
            while (it.hasNext()) {
                PreviewAudio.call(objNewInstance, "addMixRule", new Class[]{Integer.TYPE, Object.class}, 4, Integer.valueOf(it.next().intValue()));
            }
            Object objNewInstance2 = Class.forName(cls2.getName() + "$Builder").getConstructor(cls).newInstance(PreviewAudio.call(objNewInstance, "build", new Class[0], new Object[0]));
            PreviewAudio.call(objNewInstance2, "setRouteFlags", new Class[]{Integer.TYPE}, 2);
            PreviewAudio.call(objNewInstance2, "setFormat", new Class[]{AudioFormat.class}, new AudioFormat.Builder().setSampleRate(AudioConfig.SAMPLE_RATE).setEncoding(2).setChannelMask(12).build());
            Object objCall = PreviewAudio.call(objNewInstance2, "build", new Class[0], new Object[0]);
            Object objNewInstance3 = Class.forName(this.policyClass.getName() + "$Builder").getConstructor(Context.class).newInstance(FakeContext.get());
            PreviewAudio.call(objNewInstance3, "addMix", new Class[]{cls2}, objCall);
            Object objCall2 = PreviewAudio.call(objNewInstance3, "build", new Class[0], new Object[0]);
            int iIntValue = ((Integer) PreviewAudio.call(this.manager, "registerAudioPolicy", new Class[]{this.policyClass}, objCall2)).intValue();
            if (iIntValue != 0) {
                throw new IllegalStateException("系统不支持应用独立静音（" + iIntValue + "）");
            }
            this.policy = objCall2;
            try {
                AudioRecord audioRecord = (AudioRecord) PreviewAudio.call(objCall2, "createAudioRecordSink", new Class[]{cls2}, objCall);
                this.record = audioRecord;
                if (audioRecord == null || audioRecord.getState() != 1) {
                    throw new IllegalStateException("静音通道初始化失败");
                }
                this.record.startRecording();
                if (this.record.getRecordingState() != 3) {
                    throw new IllegalStateException("静音通道启动失败");
                }
                this.running = true;
                Thread thread = new Thread(new Runnable() { // from class: com.autogo.server.vdisplay.PreviewAudio$Sink$$ExternalSyntheticLambda0
                    @Override // java.lang.Runnable
                    public final void run() {
                        this.f$0.m19lambda$new$0$comautogoservervdisplayPreviewAudio$Sink();
                    }
                }, "PreviewAudioDrain");
                this.drain = thread;
                thread.setDaemon(true);
                this.drain.start();
            } catch (Exception e) {
                try {
                    close();
                } catch (Exception e2) {
                    e.addSuppressed(e2);
                }
                throw e;
            }
        }

        /* renamed from: lambda$new$0$com-autogo-server-vdisplay-PreviewAudio$Sink, reason: not valid java name */
        /* synthetic */ void m19lambda$new$0$comautogoservervdisplayPreviewAudio$Sink() {
            byte[] bArr = new byte[9600];
            while (this.running) {
                try {
                    if (this.record.read(bArr, 0, 9600) <= 0) {
                        this.running = false;
                        return;
                    }
                } catch (RuntimeException e) {
                    if (this.running) {
                        Log.w(PreviewAudio.TAG, "Audio drain interrupted", e);
                    }
                    this.running = false;
                    return;
                }
            }
        }

        void close() throws Exception {
            this.running = false;
            Object obj = this.policy;
            if (obj != null) {
                PreviewAudio.call(this.manager, "unregisterAudioPolicy", new Class[]{this.policyClass}, obj);
                this.policy = null;
            }
            AudioRecord audioRecord = this.record;
            if (audioRecord != null) {
                try {
                    audioRecord.stop();
                } catch (IllegalStateException unused) {
                }
                Thread thread = this.drain;
                if (thread != null) {
                    thread.join(500L);
                    if (this.drain.isAlive()) {
                        throw new IllegalStateException("静音通道正在退出");
                    }
                }
                this.record.release();
                this.record = null;
            }
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static Object call(Object obj, String str, Class<?>[] clsArr, Object... objArr) throws Exception {
        Method method = obj.getClass().getMethod(str, clsArr);
        method.setAccessible(true);
        return method.invoke(obj, objArr);
    }
}
