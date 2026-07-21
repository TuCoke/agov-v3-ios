package com.auto.go.webui;

import android.content.Context;

import java.io.BufferedReader;
import java.io.File;
import java.io.FileReader;
import java.io.FileWriter;
import java.io.IOException;

public final class WebUiLaunchStore {

    private static final String FILE_NAME = "webui_pending_url.txt";

    private WebUiLaunchStore() {
    }

    public static void savePendingUrl(Context context, String url) {
        if (context == null || url == null) {
            return;
        }

        File file = file(context);
        try (FileWriter writer = new FileWriter(file, false)) {
            writer.write(url);
            writer.flush();
        } catch (IOException ignored) {
        }
    }

    public static String consumePendingUrl(Context context) {
        File file = file(context);
        if (!file.exists() || !file.isFile()) {
            return null;
        }

        StringBuilder builder = new StringBuilder();
        try (BufferedReader reader = new BufferedReader(new FileReader(file))) {
            String line;
            while ((line = reader.readLine()) != null) {
                if (builder.length() > 0) {
                    builder.append('\n');
                }
                builder.append(line);
            }
        } catch (IOException ignored) {
            return null;
        } finally {
            if (file.exists()) {
                // Best-effort cleanup so later launches don't accidentally reuse stale UI commands.
                //noinspection ResultOfMethodCallIgnored
                file.delete();
            }
        }

        String url = builder.toString().trim();
        return url.isEmpty() ? null : url;
    }

    public static void clearPendingUrl(Context context) {
        File file = file(context);
        if (file.exists()) {
            //noinspection ResultOfMethodCallIgnored
            file.delete();
        }
    }

    private static File file(Context context) {
        return new File(context.getFilesDir(), FILE_NAME);
    }
}
