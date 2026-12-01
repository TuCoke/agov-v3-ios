package com.autogov.launcher;

import android.content.Context;
import android.net.LocalServerSocket;
import android.net.LocalSocket;
import android.os.Handler;
import android.os.Looper;
import android.os.Process;
import android.util.Log;
import org.json.JSONObject;

import java.io.BufferedInputStream;
import java.io.DataInputStream;
import java.io.DataOutputStream;
import java.io.EOFException;
import java.io.File;
import java.io.InputStream;
import java.io.IOException;
import java.nio.charset.StandardCharsets;
import java.util.UUID;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.ScheduledExecutorService;
import java.util.concurrent.ScheduledFuture;
import java.util.concurrent.TimeUnit;

final class GoScriptController implements AutoCloseable {
    interface Listener {
        void event(String kind, String contextId, String message);
    }

    private static final int FRAME_LIMIT = 64 * 1024;
    private final Context context;
    private final Listener listener;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private final ExecutorService sender = Executors.newSingleThreadExecutor();
    private final ScheduledExecutorService timer = Executors.newSingleThreadScheduledExecutor();
    private Attempt current;
    private volatile boolean closed;

    private static final class Attempt {
        volatile boolean stopping;
        volatile java.lang.Process process;
        volatile LocalServerSocket server;
        volatile LocalSocket socket;
        volatile DataOutputStream output;
        volatile boolean ready;
        final java.util.concurrent.ConcurrentHashMap<String, JSONObject> displayFrames =
                new java.util.concurrent.ConcurrentHashMap<>();
        final java.util.concurrent.atomic.AtomicReference<JSONObject> preview =
                new java.util.concurrent.atomic.AtomicReference<>();
    }

    GoScriptController(Context context, Listener listener) {
        this.context = context.getApplicationContext();
        this.listener = listener;
    }

    synchronized void start() {
        if (closed || current != null) return;
        Attempt attempt = new Attempt();
        current = attempt;
        publish("state", "", "Go 脚本启动中");
        worker.execute(() -> run(attempt));
    }

    void send(String kind, String message) {
        send(kind, "", message);
    }

    synchronized void send(String kind, String id, String message) {
        Attempt target = current;
        if (closed || target == null || !target.ready || target.stopping) return;
        sender.execute(() -> write(target, kind, id, message));
    }

    synchronized void stop() {
        Attempt target = current;
        if (target == null || target.stopping) return;
        target.stopping = true;
        if (target.ready && !closed) sender.execute(() -> write(target, "stop", "", ""));
        if (!target.ready || closed) abort(target);
        else timer.schedule(() -> abort(target), 1500, TimeUnit.MILLISECONDS);
    }

    private void run(Attempt attempt) {
        try {
            long packageUpdate = context.getPackageManager().getPackageInfo(context.getPackageName(), 0).lastUpdateTime;
            boolean rollback = context.getSharedPreferences("agov-host", 0)
                    .getLong("rollbackForUpdate", -1) == packageUpdate;
            if (rollback) {
                launch(attempt, "libagov_script_previous.so");
                return;
            }
            try {
                launch(attempt, "libagov_script.so");
            } catch (Exception first) {
                File previous = new File(context.getApplicationInfo().nativeLibraryDir, "libagov_script_previous.so");
                if (attempt.ready || attempt.stopping || !previous.isFile()) throw first;
                publish("state", "", "候选脚本启动失败，回退上一版本");
                launch(attempt, previous.getName(), packageUpdate);
            }
        } catch (Exception e) {
            if (!attempt.stopping) publish("state", "", "Go 脚本失败：" + e.getMessage());
        } finally {
            if (attempt.stopping) publish("state", "", "Go 脚本已停止");
            publish("clear", "", "");
            synchronized (this) {
                if (current == attempt) current = null;
            }
        }
    }

    private void launch(Attempt attempt, String binary) throws Exception {
        launch(attempt, binary, -1);
    }

    private void launch(Attempt attempt, String binary, long rollbackUpdate) throws Exception {
        File executable = new File(context.getApplicationInfo().nativeLibraryDir, binary);
        if (!executable.isFile()) throw new IOException("APK 缺少 " + binary);
        if (attempt.stopping) return;
        String name = "agov-host-" + UUID.randomUUID();
        try (LocalServerSocket server = new LocalServerSocket(name)) {
            attempt.server = server;
            ScheduledFuture<?> deadline = timer.schedule(() -> {
                if (attempt.server == server && !attempt.ready) abort(attempt);
            }, 5, TimeUnit.SECONDS);
            try {
                ProcessBuilder builder = new ProcessBuilder(executable.getAbsolutePath())
                        .directory(context.getFilesDir()).redirectErrorStream(true);
                builder.environment().put("AGOV_HOST_SOCKET", name);
                builder.environment().put("LD_LIBRARY_PATH", executable.getParent());
                builder.environment().put("AGOV_IMGUI_LIB", new File(executable.getParent(), "libagov_script_imgui.so").getPath());
                attempt.process = builder.start();
                if (attempt.stopping) abort(attempt);
                drain(attempt.process.getInputStream());
                try (LocalSocket socket = server.accept()) {
                    attempt.socket = socket;
                    if (socket.getPeerCredentials().getUid() != Process.myUid()) {
                        throw new IOException("script socket UID mismatch");
                    }
                    attempt.output = new DataOutputStream(socket.getOutputStream());
                    receive(attempt, rollbackUpdate, new DataInputStream(new BufferedInputStream(socket.getInputStream())));
                }
                if (!attempt.ready) throw new IOException("脚本退出前没有发送就绪回执");
                if (!awaitExit(attempt.process)) throw new IOException("脚本关闭会话后仍在运行");
                int exit = attempt.process.exitValue();
                if (exit != 0) throw new IOException("退出码 " + exit);
                if (!attempt.stopping) publish("state", "", "Go 脚本已结束");
            } finally {
                deadline.cancel(false);
                abort(attempt);
                attempt.server = null;
                attempt.socket = null;
                attempt.output = null;
                attempt.process = null;
            }
        }
    }

    private void receive(Attempt attempt, long rollbackUpdate, DataInputStream in) throws Exception {
        while (true) {
            int first = in.read();
            if (first == -1) return;
            int size;
            try { size = (first << 24) | (in.readUnsignedByte() << 16) | in.readUnsignedShort(); }
            catch (EOFException e) { throw new IOException("truncated host frame", e); }
            if (size <= 0 || size > 2 * 1024 * 1024) throw new IOException("invalid host frame length");
            byte[] bytes = new byte[size];
            in.readFully(bytes);
            JSONObject event = new JSONObject(new String(bytes, StandardCharsets.UTF_8));
            String kind = event.getString("kind");
            if (size > FRAME_LIMIT && !kind.equals("preview") && !kind.equals("imgui.frame") && !kind.equals("vdisplay.frame")) throw new IOException("oversized control event");
            if (!attempt.ready) {
                if (!kind.equals("ready")) throw new IOException("first event must be ready");
                attempt.ready = true;
                if (rollbackUpdate != -1) context.getSharedPreferences("agov-host", 0).edit()
                        .putLong("rollbackForUpdate", rollbackUpdate).apply();
                publish("state", "", "Go 脚本已就绪");
            } else if (kind.equals("vdisplay.frame")) {
                String id = event.optString("contextId");
                if (!id.matches("vdisplay-[0-9]{1,10}")) continue;
                if (attempt.displayFrames.size() >= 4 && !attempt.displayFrames.containsKey(id)) continue;
                if (attempt.displayFrames.put(id,event) == null) ui.post(() -> {
                    JSONObject latest = attempt.displayFrames.remove(id);
                    if (!closed && !attempt.stopping && latest != null)
                        listener.event("vdisplay.frame", id, latest.optString("message"));
                });
            } else if (kind.equals("vdisplay.config")) {
                publish(kind, event.optString("contextId"), event.optString("message"));
            } else if (kind.equals("preview") || kind.equals("imgui.frame")) {
                if (attempt.preview.getAndSet(event) == null) ui.post(() -> {
                    JSONObject latest = attempt.preview.getAndSet(null);
                    if (!closed && !attempt.stopping && latest != null)
                        listener.event(latest.optString("kind"), latest.optString("contextId"), latest.optString("message"));
                });
            } else if (kind.equals("gesture")) {
                String id = event.optString("contextId");
                JSONObject spec = new JSONObject(event.getString("message"));
                ui.post(() -> {
                    if (closed || attempt.stopping) return;
                    AutomationService service = AutomationService.get();
                    if (service == null) gestureResult(attempt, id, "accessibility service unavailable");
                    else service.dispatchDisplayGesture(spec, result -> gestureResult(attempt, id, result));
                });
            } else if (kind.equals("message") || kind.equals("web") || kind.equals("web.html") || kind.equals("hud") || kind.equals("imgui")) {
                publish(kind, event.optString("contextId"), event.optString("message"));
            } else {
                throw new IOException("unknown script event");
            }
        }
    }

    private synchronized void gestureResult(Attempt attempt, String id, String message) {
        if (closed || current != attempt || attempt.stopping) return;
        sender.execute(() -> write(attempt, "gesture.result", id, message));
    }

    private void write(Attempt target, String kind, String id, String message) {
        DataOutputStream output = target.output;
        if (output == null) return;
        try {
            byte[] bytes = new JSONObject().put("kind", kind).put("contextId", id).put("message", message)
                    .toString().getBytes(StandardCharsets.UTF_8);
            if (bytes.length > FRAME_LIMIT) return;
            output.writeInt(bytes.length);
            output.write(bytes);
            output.flush();
        } catch (Exception ignored) {
            // The reader observes child exit or socket loss.
        }
    }

    private static void drain(InputStream stream) {
        Thread reader = new Thread(() -> {
            try (InputStream input = stream) {
                byte[] buffer = new byte[4096];
                int n;
                while ((n = input.read(buffer)) != -1) {
                    Log.d("AGOV-Script", new String(buffer, 0, n, StandardCharsets.UTF_8));
                }
            } catch (IOException ignored) {}
        }, "agov-script-log");
        reader.setDaemon(true);
        reader.start();
    }

    private void publish(String kind, String id, String detail) {
        ui.post(() -> { if (!closed) listener.event(kind, id, detail); });
    }

    private static boolean awaitExit(java.lang.Process child) throws InterruptedException {
        if (android.os.Build.VERSION.SDK_INT >= 26) return child.waitFor(2, TimeUnit.SECONDS);
        for (int attempt = 0; attempt < 40; attempt++) {
            try { child.exitValue(); return true; }
            catch (IllegalThreadStateException stillRunning) { Thread.sleep(50); }
        }
        return false;
    }

    private static void abort(Attempt attempt) {
        java.lang.Process child = attempt.process;
        if (child != null) {
            if (android.os.Build.VERSION.SDK_INT >= 26) child.destroyForcibly();
            else child.destroy();
        }
        LocalSocket socket = attempt.socket;
        if (socket != null) {
            try { socket.shutdownInput(); } catch (IOException ignored) {}
            try { socket.close(); } catch (IOException ignored) {}
        }
        LocalServerSocket server = attempt.server;
        if (server != null) {
            // shutdown wakes accept on ROMs where closing the descriptor alone leaves it blocked.
            try {
                android.system.Os.shutdown(server.getFileDescriptor(), android.system.OsConstants.SHUT_RDWR);
            } catch (android.system.ErrnoException ignored) {}
            try { server.close(); } catch (IOException ignored) {}
        }
    }

    @Override public synchronized void close() {
        closed = true;
        if (current != null) {
            current.stopping = true;
            abort(current);
        }
        worker.shutdown();
        sender.shutdownNow();
        timer.shutdownNow();
    }
}
