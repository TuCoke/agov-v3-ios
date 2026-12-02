package com.autogov.utils;

import android.content.Context;
import android.os.Build;
import java.io.ByteArrayOutputStream;
import java.io.PrintStream;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;
import java.util.regex.Pattern;

public final class ThemeCompatibility {
    private ThemeCompatibility() {}
    private static final Pattern OPTIONAL_FILE_TRACE = Pattern.compile(
        "(?m)^java\\.io\\.FileNotFoundException: /data/system/theme_config/theme_compatibility\\.xml: open failed: ENOENT \\(No such file or directory\\)\\r?\\n"
        + "(?:[ \\t]+at [^\\r\\n]+\\r?\\n)*?"
        + "[ \\t]+at miui\\.content\\.res\\.ThemeCompatibilityLoader\\.[^\\r\\n]+\\r?\\n"
        + "(?:[ \\t]+at [^\\r\\n]+\\r?\\n)*"
        + "Caused by: android\\.system\\.ErrnoException: open failed: ENOENT \\(No such file or directory\\)\\r?\\n"
        + "(?:[ \\t]+at [^\\r\\n]+\\r?\\n)*[ \\t]+\\.\\.\\. [0-9]+ more(?:\\r?\\n|$)");

    public static Object startSystemThread(Class<?> activityThread) throws Exception {
        return initialize(activityThread.getMethod("systemMain"), null);
    }

    static Context getSystemContext(Method method, Object thread) throws Exception {
        return (Context) initialize(method, thread);
    }

    // Keep all diagnostics when framework initialization fails.
    private static synchronized Object initialize(Method method, Object thread) throws Exception {
        if (!"xiaomi".equalsIgnoreCase(Build.MANUFACTURER)) return method.invoke(thread);
        PrintStream previous = System.err;
        ByteArrayOutputStream captured = new ByteArrayOutputStream();
        PrintStream temporary = new PrintStream(captured, true, "UTF-8");
        boolean initialized = false;
        System.setErr(temporary);
        try {
            Object result = method.invoke(thread);
            initialized = result != null;
            return result;
        } finally {
            System.setErr(previous);
            temporary.flush();
            String diagnostic = new String(captured.toByteArray(), StandardCharsets.UTF_8);
            previous.print(initialized ? OPTIONAL_FILE_TRACE.matcher(diagnostic).replaceAll("") : diagnostic);
            previous.flush();
        }
    }
}
