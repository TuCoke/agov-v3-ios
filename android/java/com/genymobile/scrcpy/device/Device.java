package com.genymobile.scrcpy.device;

import android.content.pm.ApplicationInfo;
import android.content.pm.PackageManager;
import android.content.res.Resources;
import android.graphics.Bitmap;
import android.graphics.Canvas;
import android.graphics.drawable.Drawable;
import java.io.ByteArrayOutputStream;

public final class Device {
    private Device() {}

    public static byte[] getAppIconBytes(PackageManager manager, String packageName) {
        try {
            ApplicationInfo info = manager.getApplicationInfo(packageName, PackageManager.GET_META_DATA);
            Drawable icon = null;
            if (info.icon != 0) {
                try {
                    icon = manager.getResourcesForApplication(info).getDrawable(info.icon, null);
                } catch (Resources.NotFoundException missing) {
                    // A resource overlay may omit the declared icon.
                }
            }
            if (icon == null) icon = info.loadIcon(manager);
            if (icon == null) return null;
            int width = Math.min(512, Math.max(1, icon.getIntrinsicWidth()));
            int height = Math.min(512, Math.max(1, icon.getIntrinsicHeight()));
            Bitmap pixels = Bitmap.createBitmap(width, height, Bitmap.Config.ARGB_8888);
            try {
                icon.setBounds(0, 0, width, height);
                icon.draw(new Canvas(pixels));
                ByteArrayOutputStream output = new ByteArrayOutputStream();
                return pixels.compress(Bitmap.CompressFormat.PNG, 100, output) ? output.toByteArray() : null;
            } finally {
                pixels.recycle();
            }
        } catch (PackageManager.NameNotFoundException missing) {
            return null;
        }
    }
}
