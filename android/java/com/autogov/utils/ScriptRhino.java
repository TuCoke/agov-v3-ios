package com.autogov.utils;

import android.util.Base64;
import dalvik.system.PathClassLoader;
import java.lang.reflect.Method;
import java.nio.charset.StandardCharsets;

// Optional EvalEngine supplied by a standalone script. The built-in JS engine is separate.
final class ScriptRhino {
    private static Object engine;
    private static Method eval;

    static synchronized String load(String path) throws Exception {
        if (path.isEmpty()) return "err missing Rhino dex path";
        Class<?> type = new PathClassLoader(path, ScriptRhino.class.getClassLoader()).loadClass("com.rhino.EvalEngine");
        Object instance = type.getDeclaredConstructor().newInstance();
        Method method = type.getMethod("eval", String.class, String.class);
        engine = instance;
        eval = method;
        return "ok";
    }

    static synchronized String eval(String id, String script) throws Exception {
        if (engine == null) return "err Rhino engine unavailable";
        Object result = eval.invoke(engine, id, script);
        String text = result == null ? "" : result.toString();
        return "ok " + Base64.encodeToString(text.getBytes(StandardCharsets.UTF_8), Base64.NO_WRAP);
    }
}
