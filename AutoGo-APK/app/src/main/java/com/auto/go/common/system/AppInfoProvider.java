package com.auto.go.common.system;

import android.content.Context;
import android.content.pm.PackageManager;

public final class AppInfoProvider {

    private AppInfoProvider() {
    }

    public static String getAppName(Context context) {
        PackageManager packageManager = context.getPackageManager();
        try {
            return packageManager.getApplicationLabel(
                    packageManager.getApplicationInfo(context.getPackageName(), 0)).toString();
        } catch (PackageManager.NameNotFoundException e) {
            return context.getPackageName();
        }
    }
}
