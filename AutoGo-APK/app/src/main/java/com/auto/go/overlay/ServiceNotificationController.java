package com.auto.go.overlay;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.Service;
import android.os.Build;

import androidx.core.app.NotificationCompat;

import com.auto.go.R;
import com.auto.go.common.AppConstants;
import com.auto.go.common.system.AppInfoProvider;

public class ServiceNotificationController {

    private final Service service;

    public ServiceNotificationController(Service service) {
        this.service = service;
    }

    public void startForegroundNotification() {
        createNotificationChannel();

        NotificationCompat.Builder builder = new NotificationCompat.Builder(service, AppConstants.NOTIFICATION_CHANNEL_ID)
                .setContentTitle(AppInfoProvider.getAppName(service))
                .setContentText("程序正常运行中")
                .setSmallIcon(R.mipmap.ic_launcher)
                .setPriority(NotificationCompat.PRIORITY_LOW)
                .setOngoing(true)
                .setAutoCancel(false);

        Notification notification = builder.build();
        service.startForeground(AppConstants.NOTIFICATION_ID, notification);
    }

    private void createNotificationChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            NotificationChannel channel = new NotificationChannel(
                    AppConstants.NOTIFICATION_CHANNEL_ID,
                    "脚本前台保活服务",
                    NotificationManager.IMPORTANCE_LOW
            );
            channel.setDescription("脚本前台保活服务");
            channel.enableLights(false);
            channel.enableVibration(false);
            channel.setShowBadge(false);

            NotificationManager manager = service.getSystemService(NotificationManager.class);
            if (manager != null) {
                manager.createNotificationChannel(channel);
            }
        }
    }
}
