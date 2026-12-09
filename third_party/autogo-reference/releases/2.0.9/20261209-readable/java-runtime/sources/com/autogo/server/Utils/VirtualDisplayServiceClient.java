package com.autogo.server.Utils;

import android.os.IBinder;
import android.os.Process;
import android.os.SystemClock;
import com.autogo.GoJni;
import com.autogo.binder.IAutoGoService;
import java.io.File;
import java.lang.reflect.Method;
import java.util.concurrent.atomic.AtomicBoolean;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class VirtualDisplayServiceClient {
    private static IAutoGoService service;
    private static String serviceName;
    private static final AtomicBoolean warming = new AtomicBoolean();

    private VirtualDisplayServiceClient() {
    }

    public static void prepare() {
        if (Process.myUid() == 0 && warming.compareAndSet(false, true)) {
            Thread thread = new Thread(new Runnable() { // from class: com.autogo.server.Utils.VirtualDisplayServiceClient$$ExternalSyntheticLambda0
                @Override // java.lang.Runnable
                public final void run() {
                    VirtualDisplayServiceClient.lambda$prepare$0();
                }
            }, "virtual-display-warmup");
            thread.setDaemon(true);
            try {
                thread.start();
            } catch (RuntimeException e) {
                warming.set(false);
                System.err.println("Cannot schedule virtual-display Binder warmup: " + e);
            }
        }
    }

    static /* synthetic */ void lambda$prepare$0() {
        try {
            getOrStart();
        } finally {
            try {
            } finally {
            }
        }
    }

    public static synchronized IAutoGoService getExisting() {
        IAutoGoService iAutoGoService = service;
        if (iAutoGoService != null && !iAutoGoService.asBinder().isBinderAlive()) {
            service = null;
        }
        return service;
    }

    public static synchronized IAutoGoService getOrStart() throws Exception {
        if (Process.myUid() != 0) {
            throw new IllegalStateException("root caller required");
        }
        IAutoGoService existing = getExisting();
        if (existing != null) {
            return existing;
        }
        serviceName = "autogo-vdisplay-" + Process.myPid() + "-" + Long.toHexString(System.nanoTime());
        String str = System.getenv("APPRUNPATH");
        String str2 = str == null ? null : str + ".dex";
        if (str2 == null || !new File(str2).isFile()) {
            throw new IllegalStateException("Virtual-display DEX is missing: " + str2);
        }
        if (!GoJni.startVirtualDisplayService(serviceName, str2)) {
            throw new IllegalStateException("Cannot start virtual-display Binder service");
        }
        try {
            Method method = Class.forName("android.os.ServiceManager").getMethod("checkService", String.class);
            long jUptimeMillis = SystemClock.uptimeMillis() + 10000;
            while (SystemClock.uptimeMillis() < jUptimeMillis) {
                IBinder iBinder = (IBinder) method.invoke(null, serviceName);
                if (iBinder != null) {
                    IAutoGoService iAutoGoServiceAsInterface = IAutoGoService.Stub.asInterface(iBinder);
                    if (!"3.0-vdisplay".equals(iAutoGoServiceAsInterface.Version())) {
                        throw new IllegalStateException("Virtual-display Binder version mismatch");
                    }
                    service = iAutoGoServiceAsInterface;
                    return iAutoGoServiceAsInterface;
                }
                Thread.sleep(50L);
            }
            throw new IllegalStateException("Virtual-display Binder connection timed out");
        } catch (Exception e) {
            GoJni.stopVirtualDisplayService();
            if (e instanceof InterruptedException) {
                Thread.currentThread().interrupt();
            }
            throw e;
        }
    }
}
