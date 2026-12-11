package dev.agov.host;

import android.app.Application;
import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;

public final class AgovHostApp extends Application {
    public volatile String appName = "AGHost";
    public volatile boolean autoRun = false;
    public volatile boolean showFloatingBall = true;
    public volatile boolean recordLog = false;
    public volatile String activationWaitingText = "等待激活";

    private static AgovHostApp instance;

    public static AgovHostApp get() {
        return instance;
    }

    @Override
    public void onCreate() {
        super.onCreate();
        instance = this;
        loadTomlConfig();
        ApkCtlServer.get().start(this);
    }

    private void loadTomlConfig() {
        try (BufferedReader reader = new BufferedReader(
                new InputStreamReader(getAssets().open("agov.toml"), StandardCharsets.UTF_8))) {
            String line;
            while ((line = reader.readLine()) != null) {
                String t = line.trim();
                if (t.isEmpty() || t.startsWith("#") || t.startsWith("[")) continue;
                int eq = t.indexOf('=');
                if (eq <= 0) continue;
                String k = t.substring(0, eq).trim();
                String v = t.substring(eq + 1).trim();
                if (v.length() >= 2 && v.startsWith("\"") && v.endsWith("\"")) {
                    v = v.substring(1, v.length() - 1);
                }
                switch (k) {
                    case "appName" -> appName = v;
                    case "autoRun" -> autoRun = "true".equalsIgnoreCase(v);
                    case "showFloatingBall" -> showFloatingBall = "true".equalsIgnoreCase(v);
                    case "recordLog" -> recordLog = "true".equalsIgnoreCase(v);
                    case "activationWaitingText" -> activationWaitingText = v;
                    default -> {}
                }
            }
        } catch (Exception ignored) {
            // Optional agov.toml in assets; keep defaults.
        }
    }
}
