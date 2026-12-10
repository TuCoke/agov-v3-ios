package dev.agov.server.vdisplay;

import android.content.Context;
import android.hardware.display.VirtualDisplay;
import android.os.Build;
import android.os.IBinder;
import android.os.SystemClock;
import dev.agov.server.vdisplay.RuntimeTaskState;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.device.Device;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.lang.reflect.Method;
import java.security.SecureRandom;
import java.util.HashMap;
import java.util.HashSet;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.Set;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

public final class DisplayHandoff {
    private static final String CHANGE = "181136395";
    private static final Map<String, Integer> compatUsers = new HashMap();
    private boolean associated;
    private Object device;
    private final int dpi;
    private final int id;
    private String mac;
    private final Set<String> packages = new HashSet();
    private final int smallestDp;
    private Object touch;
    private int user;

    private DisplayHandoff(int i, int i2, int i3, int i4) {
        this.id = i;
        this.dpi = i4;
        this.smallestDp = (Math.min(i2, i3) * 160) / i4;
    }

    public static DisplayHandoff prepare(VirtualDisplay virtualDisplay, int i, int i2, int i3) {
        if (Build.VERSION.SDK_INT < 34) {
            return null;
        }
        DisplayHandoff displayHandoff = new DisplayHandoff(virtualDisplay.getDisplay().getDisplayId(), i, i2, i3);
        try {
            displayHandoff.createTouch(i, i2);
            virtualDisplay.resize(i, i2, i3 + 1);
            SystemClock.sleep(500L);
            virtualDisplay.resize(i, i2, i3);
            SystemClock.sleep(500L);
            return displayHandoff;
        } catch (Exception e) {
            try {
                virtualDisplay.resize(i, i2, i3);
            } catch (Exception unused) {
            }
            displayHandoff.close();
            Throwable cause = e;
            while (cause.getCause() != null && cause != cause.getCause()) {
                cause = cause.getCause();
            }
            log("unavailable; using legacy lifecycle: " + cause);
            return null;
        }
    }

    private void createTouch(int i, int i2) throws Exception {
        this.user = Integer.parseInt(command("am get-current-user").trim());
        byte[] bArr = new byte[5];
        new SecureRandom().nextBytes(bArr);
        StringBuilder sb = new StringBuilder("02");
        for (int i3 = 0; i3 < 5; i3++) {
            sb.append(String.format(Locale.ROOT, ":%02X", Integer.valueOf(bArr[i3] & 255)));
        }
        this.mac = sb.toString();
        if (command("cmd companiondevice list " + this.user).toLowerCase(Locale.ROOT).contains(this.mac.toLowerCase(Locale.ROOT))) {
            throw new IllegalStateException("association address collision");
        }
        this.associated = true;
        command("cmd companiondevice associate " + this.user + " com.android.shell " + this.mac + " android.app.role.COMPANION_DEVICE_APP_STREAMING");
        int i4 = -1;
        for (String str : command("cmd companiondevice list " + this.user).split("\n")) {
            if (str.toLowerCase(Locale.ROOT).contains(this.mac.toLowerCase(Locale.ROOT))) {
                // Android 13: "<id> | <pkg> | <mac> ..."; Android 14+: "<pkg> <mac> <id>"
                Matcher matcher = Pattern.compile("^\\s*(\\d+)\\s*\\|").matcher(str);
                if (matcher.find()) {
                    i4 = Integer.parseInt(matcher.group(1));
                } else {
                    Matcher tail = Pattern.compile("(\\d+)\\s*$").matcher(str.trim());
                    if (tail.find()) {
                        i4 = Integer.parseInt(tail.group(1));
                    }
                }
            }
        }
        if (i4 < 0) {
            throw new IllegalStateException("association not found");
        }
        Object objNewInstance = Class.forName("android.companion.virtual.VirtualDeviceManager").getConstructor(Class.forName("android.companion.virtual.IVirtualDeviceManager"), Context.class).newInstance(service("virtualdevice", "android.companion.virtual.IVirtualDeviceManager$Stub"), FakeContext.get());
        Object objNewInstance2 = Class.forName("android.companion.virtual.VirtualDeviceParams$Builder").getConstructor(new Class[0]).newInstance(new Object[0]);
        invoke(objNewInstance2, "setName", "AutoGoDisplay-" + this.id);
        this.device = invoke(objNewInstance, "createVirtualDevice", Integer.valueOf(i4), invoke(objNewInstance2, "build", new Object[0]));
        try {
            Object objNewInstance3 = Class.forName("android.hardware.input.VirtualTouchscreenConfig$Builder").getConstructor(Integer.TYPE, Integer.TYPE).newInstance(Integer.valueOf(i), Integer.valueOf(i2));
            invoke(objNewInstance3, "setInputDeviceName", "AutoGoDisplayTouch-" + this.id);
            invoke(objNewInstance3, "setAssociatedDisplayId", Integer.valueOf(this.id));
            invoke(objNewInstance3, "setVendorId", 4660);
            invoke(objNewInstance3, "setProductId", 1);
            this.touch = invoke(this.device, "createVirtualTouchscreen", invoke(objNewInstance3, "build", new Object[0]));
        } catch (Exception unused) {
            // Android 14+ / HyperOS rejects createVirtualTouchscreen for displays not owned by VirtualDevice.
            // Clean up the unused VirtualDevice + association, but keep DisplayHandoff active for task handoff & compat.
            close();
        }
    }

    public boolean launch(String str) {
        if (!str.matches("[A-Za-z0-9_]+(?:\\.[A-Za-z0-9_]+)+")) {
            return Device.startApp(str, this.id, false);
        }
        try {
            if (!this.packages.contains(str)) {
                acquireCompat(str);
                this.packages.add(str);
            }
            RuntimeTaskState.Task taskFindTask = RuntimeTaskState.findTask(command("am stack list"), str, this.user);
            if (taskFindTask != null) {
                if (taskFindTask.display == this.id) {
                    return true;
                }
                if (taskFindTask.display != 0) {
                    throw new IllegalStateException("application already on display " + taskFindTask.display);
                }
                if (RuntimeTaskState.hasCompatibleActivity(command("dumpsys activity activities " + str), str, taskFindTask.task, this.dpi, this.smallestDp)) {
                    command("am display move-stack " + taskFindTask.root + " " + this.id);
                    RuntimeTaskState.Task taskFindTask2 = RuntimeTaskState.findTask(command("am stack list"), str, this.user);
                    if (taskFindTask2 != null && taskFindTask2.task == taskFindTask.task && taskFindTask2.display == this.id) {
                        return true;
                    }
                    throw new IllegalStateException("Task move not confirmed");
                }
            }
            return Device.startApp(str, this.id, true);
        } catch (Exception e) {
            log("launch failed package=" + str + ": " + e);
            return false;
        }
    }

    private void acquireCompat(String str) throws Exception {
        String str2;
        Map<String, Integer> map = compatUsers;
        Integer num = map.get(str);
        if (num != null) {
            int iIntValue = num.intValue();
            int iIntValue2 = num.intValue();
            map.put(str, Integer.valueOf(iIntValue > 0 ? iIntValue2 + 1 : iIntValue2 - 1));
            return;
        }
        String[] strArrSplit = command("dumpsys platform_compat").split("\n");
        int length = strArrSplit.length;
        int i = 0;
        while (true) {
            if (i >= length) {
                str2 = null;
                break;
            }
            str2 = strArrSplit[i];
            if (str2.contains("ChangeId(181136395;")) {
                break;
            } else {
                i++;
            }
        }
        if (str2 == null) {
            throw new IllegalStateException("compat change not available");
        }
        if (Pattern.compile("(?<![A-Za-z0-9_.])" + Pattern.quote(str) + "\\s*=").matcher(str2).find()) {
            if (!Boolean.TRUE.equals(invoke(service("platform_compat", "com.android.internal.compat.IPlatformCompat$Stub"), "isChangeEnabledByPackageName", 181136395L, str, Integer.valueOf(this.user)))) {
                throw new IllegalStateException("pre-existing disabled FORCE_NON_RESIZE_APP override; left unchanged");
            }
            compatUsers.put(str, -1);
            return;
        }
        try {
            command("am compat enable --no-kill 181136395 " + str);
            compatUsers.put(str, 1);
        } catch (Exception e) {
            try {
                command("am compat reset --no-kill 181136395 " + str);
            } catch (Exception e2) {
                e.addSuppressed(e2);
            }
            throw e;
        }
    }

    public void release(VirtualDisplay virtualDisplay) {
        try {
            try {
                virtualDisplay.release();
                long jUptimeMillis = SystemClock.uptimeMillis() + 8000;
                Object objService = service("activity_task", "android.app.IActivityTaskManager$Stub");
                loop0: while (true) {
                    for (Object obj : (List) invoke(objService, "getAllRootTaskInfos", new Object[0])) {
                        if (obj.getClass().getField("displayId").getInt(obj) == this.id) {
                            if (SystemClock.uptimeMillis() >= jUptimeMillis) {
                                throw new IllegalStateException("Task handoff timed out");
                            }
                            SystemClock.sleep(25L);
                        }
                    }
                    break loop0;
                }
            } catch (Exception e) {
                log("handoff not confirmed display=" + this.id + ": " + e);
            }
        } finally {
            close();
        }
    }

    private void close() {
        Object[] objArr = {this.touch, this.device};
        for (int i = 0; i < 2; i++) {
            Object obj = objArr[i];
            if (obj != null) {
                try {
                    invoke(obj, "close", new Object[0]);
                } catch (Exception e) {
                    log("input cleanup: " + e);
                }
            }
        }
        this.device = null;
        this.touch = null;
        if (this.associated) {
            try {
                command("cmd companiondevice disassociate " + this.user + " com.android.shell " + this.mac);
            } catch (Exception e2) {
                log("association cleanup: " + e2);
            }
            this.associated = false;
        }
        for (String str : this.packages) {
            Map<String, Integer> map = compatUsers;
            Integer num = map.get(str);
            if (num != null && num.intValue() > 1) {
                map.put(str, Integer.valueOf(num.intValue() - 1));
            } else if (num != null && num.intValue() < 0) {
                if (num.intValue() < -1) {
                    map.put(str, Integer.valueOf(num.intValue() + 1));
                } else {
                    map.remove(str);
                }
            } else {
                try {
                    command("am compat reset --no-kill 181136395 " + str);
                } catch (Exception e3) {
                    log("compat cleanup: " + e3);
                }
                compatUsers.remove(str);
            }
        }
        this.packages.clear();
    }

    private static Object service(String str, String str2) throws Exception {
        IBinder iBinder = (IBinder) Class.forName("android.os.ServiceManager").getMethod("getService", String.class).invoke(null, str);
        if (iBinder != null) {
            return Class.forName(str2).getMethod("asInterface", IBinder.class).invoke(null, iBinder);
        }
        throw new IllegalStateException("service missing: " + str);
    }

    private static Object invoke(Object obj, String str, Object... objArr) throws Exception {
        for (Method method : obj.getClass().getMethods()) {
            if (method.getName().equals(str) && method.getParameterTypes().length == objArr.length) {
                Class<?>[] parameterTypes = method.getParameterTypes();
                boolean z = true;
                for (int i = 0; i < objArr.length; i++) {
                    if (objArr[i] != null && !parameterTypes[i].isPrimitive() && !parameterTypes[i].isInstance(objArr[i])) {
                        z = false;
                    }
                }
                if (z) {
                    method.setAccessible(true);
                    return method.invoke(obj, objArr);
                }
            }
        }
        throw new NoSuchMethodException(str);
    }

    private static String command(String str) throws Exception {
        final Process processStart = new ProcessBuilder("sh", "-c", str).redirectErrorStream(true).start();
        final ByteArrayOutputStream byteArrayOutputStream = new ByteArrayOutputStream();
        Thread thread = new Thread(new Runnable() {
            @Override // java.lang.Runnable
            public final void run() {
                try {
                    DisplayHandoff.lambda$command$0(processStart, byteArrayOutputStream);
                } catch (IOException unused) {
                }
            }
        }, "vdisplay-command");
        thread.setDaemon(true);
        thread.start();
        long jUptimeMillis = SystemClock.uptimeMillis() + 10000;
        while (true) {
            try {
                int iExitValue = processStart.exitValue();
                thread.join(1000L);
                if (thread.isAlive()) {
                    throw new IllegalStateException("output timeout: " + str);
                }
                String string = byteArrayOutputStream.toString("UTF-8");
                if (iExitValue != 0 || string.startsWith("Error:") || string.contains("Exception occurred while executing")) {
                    throw new IllegalStateException(str + " exit=" + iExitValue + ": " + string.trim());
                }
                return string;
            } catch (IllegalThreadStateException unused) {
                if (SystemClock.uptimeMillis() >= jUptimeMillis) {
                    processStart.destroy();
                    throw new IllegalStateException("command timeout: " + str);
                }
                SystemClock.sleep(20L);
            }
        }
    }

    static /* synthetic */ void lambda$command$0(Process process, ByteArrayOutputStream byteArrayOutputStream) throws IOException {
        try {
            byte[] bArr = new byte[8192];
            while (true) {
                int i = process.getInputStream().read(bArr);
                if (i == -1) {
                    return;
                } else {
                    byteArrayOutputStream.write(bArr, 0, i);
                }
            }
        } catch (IOException unused) {
        }
    }

    private static void log(String str) {
        System.err.println("AutoGoHandoff: " + str);
    }
}
