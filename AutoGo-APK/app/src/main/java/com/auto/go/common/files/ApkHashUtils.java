package com.auto.go.common.files;

import android.content.Context;

import java.io.File;
import java.io.FileInputStream;
import java.io.InputStream;
import java.security.MessageDigest;

public final class ApkHashUtils {

    private ApkHashUtils() {
    }

    public static String getApkMd5(Context context) {
        try {
            return calculateMd5(new File(context.getPackageCodePath()));
        } catch (Exception e) {
            e.printStackTrace();
            return null;
        }
    }

    private static String calculateMd5(File file) {
        try (InputStream is = new FileInputStream(file)) {
            MessageDigest digest = MessageDigest.getInstance("MD5");
            byte[] buffer = new byte[8192];
            int read;
            while ((read = is.read(buffer)) != -1) {
                digest.update(buffer, 0, read);
            }
            byte[] md5sum = digest.digest();
            StringBuilder sb = new StringBuilder();
            for (byte b : md5sum) {
                sb.append(String.format("%02x", b));
            }
            return sb.toString();
        } catch (Exception e) {
            e.printStackTrace();
            return null;
        }
    }
}
