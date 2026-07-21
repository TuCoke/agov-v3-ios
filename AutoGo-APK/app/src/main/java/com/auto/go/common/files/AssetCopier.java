package com.auto.go.common.files;

import android.content.ContentResolver;
import android.content.ContentUris;
import android.content.ContentValues;
import android.content.Context;
import android.content.res.AssetManager;
import android.database.Cursor;
import android.net.Uri;
import android.os.Build;
import android.provider.MediaStore;
import android.webkit.MimeTypeMap;

import androidx.annotation.RequiresApi;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;

public final class AssetCopier {

    private AssetCopier() {
    }

    public static void copyToExternalStorage(Context context, String name) {
        try {
            copyAssetsRecursively(context, name, context.getExternalFilesDir(null));
        } catch (IOException ignored) {
        }
    }

    public static void copyToDownloads(Context context, String assetPath) {
        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
                copyAssetsViaMediaStore(context, assetPath);
            }
        } catch (IOException e) {
            e.printStackTrace();
        }
    }

    public static boolean isAssetFileExists(Context context, String filePath) {
        AssetManager assetManager = context.getAssets();
        try (InputStream ignored = assetManager.open(filePath)) {
            return true;
        } catch (IOException e) {
            return false;
        }
    }

    private static void copyAssetsRecursively(Context context, String assetPath, File outDir) throws IOException {
        String[] assets = context.getAssets().list(assetPath);
        if (assets == null || assets.length == 0) {
            try (InputStream in = context.getAssets().open(assetPath);
                 OutputStream out = new FileOutputStream(new File(outDir, new File(assetPath).getName()))) {
                byte[] buffer = new byte[4096];
                int read;
                while ((read = in.read(buffer)) > 0) {
                    out.write(buffer, 0, read);
                }
            }
        } else {
            File dir = new File(outDir, new File(assetPath).getName());
            if (!dir.exists()) {
                dir.mkdirs();
            }
            for (String asset : assets) {
                String childPath = assetPath.isEmpty() ? asset : assetPath + "/" + asset;
                copyAssetsRecursively(context, childPath, dir);
            }
        }
    }

    @RequiresApi(api = Build.VERSION_CODES.R)
    private static void copyAssetsViaMediaStore(Context context, String assetPath) throws IOException {
        String[] childAssets = context.getAssets().list(assetPath);
        if (childAssets == null || childAssets.length == 0) {
            writeFileToDownloads(context, assetPath);
        } else {
            for (String child : childAssets) {
                String fullPath = assetPath.isEmpty() ? child : assetPath + "/" + child;
                copyAssetsViaMediaStore(context, fullPath);
            }
        }
    }

    @RequiresApi(api = Build.VERSION_CODES.R)
    private static void writeFileToDownloads(Context context, String assetPath) throws IOException {
        int lastSlash = assetPath.lastIndexOf('/');
        String fileName = lastSlash == -1 ? assetPath : assetPath.substring(lastSlash + 1);
        String relativeDir = lastSlash == -1 ? "" : assetPath.substring(0, lastSlash);
        String relativePath = "Download/" + context.getPackageName() + "/" + relativeDir;

        ContentResolver resolver = context.getContentResolver();
        String selection = MediaStore.Downloads.RELATIVE_PATH + "=? AND " +
                MediaStore.Downloads.DISPLAY_NAME + "=?";
        String[] selectionArgs = new String[]{relativePath + "/", fileName};
        Cursor cursor = resolver.query(MediaStore.Downloads.EXTERNAL_CONTENT_URI,
                new String[]{MediaStore.Downloads._ID}, selection, selectionArgs, null);
        if (cursor != null) {
            while (cursor.moveToNext()) {
                long id = cursor.getLong(0);
                Uri deleteUri = ContentUris.withAppendedId(MediaStore.Downloads.EXTERNAL_CONTENT_URI, id);
                resolver.delete(deleteUri, null, null);
            }
            cursor.close();
        }

        ContentValues values = new ContentValues();
        values.put(MediaStore.Downloads.DISPLAY_NAME, fileName);
        values.put(MediaStore.Downloads.MIME_TYPE, getMimeType(fileName));
        values.put(MediaStore.Downloads.RELATIVE_PATH, relativePath);

        Uri uri = resolver.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, values);
        if (uri == null) {
            throw new IOException("Failed to create MediaStore entry");
        }

        try (InputStream in = context.getAssets().open(assetPath);
             OutputStream out = resolver.openOutputStream(uri, "w")) {
            if (out == null) {
                throw new IOException("Failed to open output stream");
            }

            byte[] buffer = new byte[4096];
            int bytesRead;
            while ((bytesRead = in.read(buffer)) != -1) {
                out.write(buffer, 0, bytesRead);
            }
        } catch (IOException e) {
            resolver.delete(uri, null, null);
            throw e;
        }
    }

    private static String getMimeType(String fileName) {
        String extension = MimeTypeMap.getFileExtensionFromUrl(fileName);
        String mimeType = MimeTypeMap.getSingleton().getMimeTypeFromExtension(extension);
        return mimeType != null ? mimeType : "application/octet-stream";
    }
}
