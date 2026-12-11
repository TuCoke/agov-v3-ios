package dev.agov.host;

import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Handler;
import android.os.Looper;
import android.widget.Toast;
import org.json.JSONObject;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.InetAddress;
import java.net.ServerSocket;
import java.net.Socket;
import java.nio.charset.StandardCharsets;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicBoolean;

/**
 * Localhost-only 127.0.0.1:8989 apkctl bridge (compatible with gomaton.dev/sdk/apkctl).
 */
public final class ApkCtlServer {
    public static final int PORT = 8989;
    private static final ApkCtlServer INSTANCE = new ApkCtlServer();

    private final ExecutorService pool = Executors.newCachedThreadPool();
    private final AtomicBoolean running = new AtomicBoolean(false);
    private final AtomicBoolean paused = new AtomicBoolean(false);
    private final Handler mainHandler = new Handler(Looper.getMainLooper());
    private volatile Context appContext;
    private volatile ServerSocket serverSocket;

    public static ApkCtlServer get() {
        return INSTANCE;
    }

    public boolean isPaused() {
        return paused.get();
    }

    public void setPaused(boolean value) {
        paused.set(value);
    }

    public void start(Context ctx) {
        this.appContext = ctx.getApplicationContext();
        if (!running.compareAndSet(false, true)) return;
        pool.execute(() -> {
            try (ServerSocket ss = new ServerSocket(PORT, 16, InetAddress.getByName("127.0.0.1"))) {
                serverSocket = ss;
                while (running.get()) {
                    Socket client = ss.accept();
                    pool.execute(() -> handleClient(client));
                }
            } catch (Exception ignored) {
                running.set(false);
            }
        });
    }

    private void handleClient(Socket sock) {
        try (Socket s = sock) {
            BufferedReader in = new BufferedReader(new InputStreamReader(s.getInputStream(), StandardCharsets.UTF_8));
            String reqLine = in.readLine();
            if (reqLine == null) return;
            String[] parts = reqLine.split(" ");
            String path = parts.length >= 2 ? parts[1] : "/";
            int contentLen = 0;
            String header;
            while ((header = in.readLine()) != null && !header.isEmpty()) {
                if (header.toLowerCase().startsWith("content-length:")) {
                    contentLen = Integer.parseInt(header.substring("content-length:".length()).trim());
                }
            }
            char[] bodyChars = new char[Math.min(contentLen, 1 << 20)];
            int read = contentLen > 0 ? in.read(bodyChars) : 0;
            String body = read > 0 ? new String(bodyChars, 0, read) : "{}";

            JSONObject resp = dispatch(path, body);
            byte[] bytes = resp.toString().getBytes(StandardCharsets.UTF_8);
            OutputStream out = s.getOutputStream();
            String http = "HTTP/1.1 200 OK\r\nContent-Type: application/json; charset=utf-8\r\nContent-Length: "
                    + bytes.length + "\r\nConnection: close\r\n\r\n";
            out.write(http.getBytes(StandardCharsets.US_ASCII));
            out.write(bytes);
            out.flush();
        } catch (Exception ignored) {
        }
    }

    private JSONObject dispatch(String path, String rawBody) throws Exception {
        JSONObject req = rawBody.trim().startsWith("{") ? new JSONObject(rawBody) : new JSONObject();
        JSONObject res = new JSONObject().put("ok", true);
        switch (path) {
            case "/health" -> res.put("paused", paused.get()).put("host", "dev.agov.host");
            case "/pause" -> {
                paused.set(true);
                res.put("paused", true);
            }
            case "/resume" -> {
                paused.set(false);
                res.put("paused", false);
            }
            case "/stop" -> {
                paused.set(false);
                ActivationManager.stopScript();
                res.put("stopped", true);
            }
            case "/lifecycle" -> {
                String state = req.optString("state", "");
                if ("pause".equals(state)) paused.set(true);
                else if ("resume".equals(state)) paused.set(false);
                res.put("paused", paused.get());
            }
            case "/toast" -> {
                String msg = req.optString("text", "");
                if (!msg.isEmpty() && appContext != null) {
                    mainHandler.post(() -> Toast.makeText(appContext, msg, Toast.LENGTH_SHORT).show());
                }
            }
            case "/webview" -> {
                if (appContext != null) {
                    Intent intent = new Intent(appContext, WebUiActivity.class);
                    intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
                    intent.putExtra("url", req.optString("url", "file:///android_asset/webui/ui.html"));
                    appContext.startActivity(intent);
                }
            }
            case "/ime" -> {
                if (appContext != null) {
                    Intent b = new Intent(AgovInputMethodService.ACTION_INPUT);
                    b.putExtra("text", req.optString("text", ""));
                    b.putExtra("seq", req.optLong("seq", System.nanoTime()));
                    appContext.sendBroadcast(b);
                }
            }
            default -> res.put("ok", false).put("error", "unknown path: " + path);
        }
        return res;
    }
}
