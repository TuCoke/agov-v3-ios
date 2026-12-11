package dev.agov.host;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Person;
import android.app.RemoteInput;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.net.nsd.NsdManager;
import android.net.nsd.NsdServiceInfo;
import android.os.Build;
import android.os.Bundle;
import android.os.IBinder;

import java.net.InetAddress;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.atomic.AtomicBoolean;

/**
 * Shizuku-style Wireless Debugging pairing service:
 * discovers _adb-tls-pairing._tcp via mDNS and accepts the 6-digit pairing code directly via notification RemoteInput.
 * Shizuku 同款无线调试通知栏配对服务：通过 mDNS 自动发现配对端口，并在原生通知栏直接输入 6 位配对码完成本机激活。
 */
public final class WirelessPairingService extends Service {
    public static final String ACTION_START_SEARCH = "dev.agov.host.action.START_PAIRING_SEARCH";
    public static final String ACTION_SUBMIT_CODE = "dev.agov.host.action.SUBMIT_PAIRING_CODE";
    public static final String ACTION_AUTO_ACTIVATE = "dev.agov.host.action.AUTO_WIRELESS_ACTIVATE";
    public static final String ACTION_STOP = "dev.agov.host.action.STOP_PAIRING";

    private static final String CHANNEL_ID = "agov_wireless_pairing";
    private static final int NOTIF_ID = 4001;
    private static final String KEY_PAIRING_CODE = "pairing_code";
    private static final String SERVICE_TYPE_PAIRING = "_adb-tls-pairing._tcp.";

    private final ExecutorService executor = Executors.newSingleThreadExecutor();
    private final AtomicBoolean resolving = new AtomicBoolean(false);
    private NsdManager nsdManager;
    private NsdManager.DiscoveryListener discoveryListener;
    public static volatile String discoveredHost = "127.0.0.1";
    public static volatile int discoveredPort = 0;

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    @Override
    public void onCreate() {
        super.onCreate();
        ensureChannel();
        nsdManager = (NsdManager) getSystemService(Context.NSD_SERVICE);
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        String action = intent != null ? intent.getAction() : ACTION_START_SEARCH;
        if (ACTION_STOP.equals(action)) {
            stopDiscovery();
            stopForeground(true);
            stopSelf();
            return START_NOT_STICKY;
        }
        if (ACTION_AUTO_ACTIVATE.equals(action)) {
            startForeground(NOTIF_ID, buildStatusNotification("AGOV 无线激活", "正在尝试静默连接已配对的无线调试..."));
            executor.execute(() -> {
                String res = AdbConnectionManager.tryAutoConnectAndLaunch(this);
                if ("OK".equals(res)) {
                    notifyResult("✅ AGOV 云控已激活", "无线调试静默激活成功，点击返回应用");
                } else {
                    notifyResult("需要配对无线调试", res);
                }
            });
            return START_NOT_STICKY;
        }
        if (ACTION_SUBMIT_CODE.equals(action)) {
            Bundle remoteInput = RemoteInput.getResultsFromIntent(intent);
            String code = remoteInput != null ? String.valueOf(remoteInput.getCharSequence(KEY_PAIRING_CODE, "")).trim() : "";
            int port = intent.getIntExtra("port", discoveredPort);
            String host = intent.getStringExtra("host");
            if (host == null || host.isEmpty()) host = discoveredHost;

            if (code.length() < 6 || port <= 0) {
                notifyReplyPrompt(host, port, "请输入完整的 6 位配对码（或将 AGOV云控 设为小窗直接粘贴输入）");
                return START_NOT_STICKY;
            }
            notifyStatus("正在配对并激活...", "端口 " + port + " / 配对码 " + code);
            final String fHost = host;
            final int fPort = port;
            executor.execute(() -> {
                String res = AdbConnectionManager.pairAndLaunch(this, fHost, fPort, code);
                if ("OK".equals(res)) {
                    stopDiscovery();
                    notifyResult("✅ AGOV 云控激活成功", "底座已在后台运行 (127.0.0.1:18821)，点击返回应用");
                } else {
                    notifyReplyPrompt(fHost, fPort, res);
                }
            });
            return START_NOT_STICKY;
        }

        // Default: ACTION_START_SEARCH
        startForeground(NOTIF_ID, buildStatusNotification(
                "正在搜索无线调试配对服务...",
                "请停留在「无线调试」页面，点击「使用配对码配对设备」不要切回应用"));
        startDiscovery();
        return START_NOT_STICKY;
    }

    private void startDiscovery() {
        stopDiscovery();
        if (nsdManager == null) return;
        discoveryListener = new NsdManager.DiscoveryListener() {
            @Override
            public void onStartDiscoveryFailed(String serviceType, int errorCode) {
                notifyStatus("搜索配对服务失败", "错误码: " + errorCode);
            }

            @Override
            public void onStopDiscoveryFailed(String serviceType, int errorCode) {
            }

            @Override
            public void onDiscoveryStarted(String serviceType) {
            }

            @Override
            public void onDiscoveryStopped(String serviceType) {
            }

            @Override
            public void onServiceFound(NsdServiceInfo serviceInfo) {
                // Serialize resolveService calls to avoid FAILURE_ALREADY_ACTIVE on Android 11-13 multi-interface Wi-Fi.
                // 串行化 resolveService 调用，避免 Android 11~13 双栈 Wi-Fi 下并发解析报错 FAILURE_ALREADY_ACTIVE。
                if (!resolving.compareAndSet(false, true)) {
                    return;
                }
                try {
                    nsdManager.resolveService(serviceInfo, new NsdManager.ResolveListener() {
                        @Override
                        public void onResolveFailed(NsdServiceInfo si, int errorCode) {
                            resolving.set(false);
                        }

                        @Override
                        public void onServiceResolved(NsdServiceInfo si) {
                            resolving.set(false);
                            InetAddress addr = si.getHost();
                            int port = si.getPort();
                            if (port > 0) {
                                String rawHost = (addr != null && addr.getHostAddress() != null)
                                        ? addr.getHostAddress() : "127.0.0.1";
                                int pct = rawHost.indexOf('%');
                                if (pct > 0) {
                                    rawHost = rawHost.substring(0, pct);
                                }
                                discoveredHost = rawHost;
                                discoveredPort = port;
                                notifyReplyPrompt(discoveredHost, discoveredPort,
                                        "已自动发现配对端口 " + port + "，直接在此输入 6 位配对码（无需切回 App）");
                            }
                        }
                    });
                } catch (Throwable ignored) {
                    resolving.set(false);
                }
            }

            @Override
            public void onServiceLost(NsdServiceInfo serviceInfo) {
            }
        };
        try {
            nsdManager.discoverServices(SERVICE_TYPE_PAIRING, NsdManager.PROTOCOL_DNS_SD, discoveryListener);
        } catch (Throwable e) {
            notifyStatus("mDNS 启动失败", String.valueOf(e.getMessage()));
        }
    }

    private void stopDiscovery() {
        if (nsdManager != null && discoveryListener != null) {
            try {
                nsdManager.stopServiceDiscovery(discoveryListener);
            } catch (Throwable ignored) {
            }
            discoveryListener = null;
        }
    }

    private void ensureChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationChannel ch = new NotificationChannel(
                    CHANNEL_ID,
                    "AGOV 无线调试配对激活",
                    NotificationManager.IMPORTANCE_HIGH
            );
            ch.setDescription("用于在原生通知栏直接输入 6 位无线调试配对码");
            NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
            if (nm != null) nm.createNotificationChannel(ch);
        }
    }

    private Notification buildStatusNotification(String title, String text) {
        Intent openIntent = new Intent(this, MainActivity.class);
        PendingIntent contentPi = PendingIntent.getActivity(this, 0, openIntent,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);

        Notification.Builder b = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? new Notification.Builder(this, CHANNEL_ID)
                : new Notification.Builder(this);
        return b.setSmallIcon(android.R.drawable.stat_sys_data_bluetooth)
                .setContentTitle(title)
                .setContentText(text)
                .setStyle(new Notification.BigTextStyle().bigText(text))
                .setContentIntent(contentPi)
                .setOngoing(true)
                .build();
    }

    private void notifyStatus(String title, String text) {
        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm != null) nm.notify(NOTIF_ID, buildStatusNotification(title, text));
    }

    private void notifyReplyPrompt(String host, int port, String text) {
        Intent replyIntent = new Intent(this, WirelessPairingService.class);
        replyIntent.setAction(ACTION_SUBMIT_CODE);
        replyIntent.putExtra("host", host);
        replyIntent.putExtra("port", port);

        int flags = PendingIntent.FLAG_UPDATE_CURRENT;
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            flags |= PendingIntent.FLAG_MUTABLE;
        }
        PendingIntent replyPi = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? PendingIntent.getForegroundService(this, 1, replyIntent, flags)
                : PendingIntent.getService(this, 1, replyIntent, flags);

        RemoteInput remoteInput = new RemoteInput.Builder(KEY_PAIRING_CODE)
                .setLabel("输入 6 位配对码")
                .build();

        Notification.Action action = new Notification.Action.Builder(
                (android.graphics.drawable.Icon) null, "输入配对码", replyPi)
                .addRemoteInput(remoteInput)
                .build();

        Notification.Builder b = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? new Notification.Builder(this, CHANNEL_ID)
                : new Notification.Builder(this);
        b.setSmallIcon(android.R.drawable.stat_sys_data_bluetooth)
                .setContentTitle("已发现配对服务 (端口 " + port + ")")
                .setContentText(text)
                .setCategory(Notification.CATEGORY_MESSAGE)
                .addAction(action);
        // Use MessagingStyle on Android 9+ so Xiaomi HyperOS / MIUI renders the inline RemoteInput reply box like chat apps.
        // 在 Android 9+ 上使用 MessagingStyle，让小米澎湃OS/MIUI 像微信/聊天消息一样正常渲染通知栏内联输入框。
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
            Person sender = new Person.Builder().setName("AGOV 配对助手 (端口 " + port + ")").build();
            Notification.MessagingStyle style = new Notification.MessagingStyle(sender)
                    .addMessage(text, System.currentTimeMillis(), sender);
            b.setStyle(style);
        }
        Notification n = b.build();

        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm != null) nm.notify(NOTIF_ID, n);
    }

    private void notifyResult(String title, String text) {
        Intent openIntent = new Intent(this, MainActivity.class);
        openIntent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_SINGLE_TOP);
        PendingIntent contentPi = PendingIntent.getActivity(this, 2, openIntent,
                PendingIntent.FLAG_UPDATE_CURRENT | PendingIntent.FLAG_IMMUTABLE);

        Notification.Builder b = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? new Notification.Builder(this, CHANNEL_ID)
                : new Notification.Builder(this);
        Notification n = b.setSmallIcon(android.R.drawable.stat_sys_download_done)
                .setContentTitle(title)
                .setContentText(text)
                .setStyle(new Notification.BigTextStyle().bigText(text))
                .setContentIntent(contentPi)
                .setAutoCancel(true)
                .setOngoing(false)
                .build();

        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (nm != null) nm.notify(NOTIF_ID, n);
    }

    @Override
    public void onDestroy() {
        stopDiscovery();
        executor.shutdownNow();
        super.onDestroy();
    }
}
