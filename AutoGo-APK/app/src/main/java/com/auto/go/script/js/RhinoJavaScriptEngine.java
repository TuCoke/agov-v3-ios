package com.auto.go.script.js;

import android.util.Log;

import org.mozilla.javascript.BaseFunction;
import org.mozilla.javascript.Context;
import org.mozilla.javascript.ContextFactory;
import org.mozilla.javascript.ImporterTopLevel;
import org.mozilla.javascript.RhinoException;
import org.mozilla.javascript.Scriptable;
import org.mozilla.javascript.ScriptableObject;

import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.ConcurrentMap;

/**
 * 标准 APK 内直接嵌入的 Rhino 执行器。
 * 不做 dex 动态加载，仅保留 Android 上稳定运行需要的常规上下文配置。
 */
public final class RhinoJavaScriptEngine implements JavaScriptEngine {

    private static final String TAG = "RhinoJavaScriptEngine";
    private static final ContextFactory FACTORY = new ContextFactory() {
        @Override
        protected Context makeContext() {
            Context context = super.makeContext();
            // Android 环境下使用解释模式更稳妥，避免 Rhino 的字节码优化路径带来兼容问题。
            context.setOptimizationLevel(-1);
            context.setLanguageVersion(Context.VERSION_ES6);
            return context;
        }
    };

    private final ConcurrentMap<String, ScriptableObject> persistentScopes = new ConcurrentHashMap<>();

    @Override
    public String eval(String contextId, String js) throws JavaScriptExecutionException {
        if (js == null) {
            return "";
        }

        Context context = FACTORY.enterContext();
        try {
            ScriptableObject scope = resolveScope(contextId, context);
            Object result = context.evaluateString(scope, js, sourceName(contextId), 1, null);
            if (result == Context.getUndefinedValue()) {
                return "";
            }
            return Context.toString(result);
        } catch (RhinoException e) {
            throw new JavaScriptExecutionException(formatRhinoError(e), e);
        } finally {
            Context.exit();
        }
    }

    @Override
    public void putBinding(String contextId, String name, Object value) {
        if (isBlank(contextId) || isBlank(name)) {
            return;
        }

        Context context = FACTORY.enterContext();
        try {
            ScriptableObject scope = persistentScopes.computeIfAbsent(contextId, id -> createScope(context));
            Object wrappedValue = Context.javaToJS(value, scope);
            ScriptableObject.putProperty(scope, name, wrappedValue);
        } finally {
            Context.exit();
        }
    }

    @Override
    public void clearContext(String contextId) {
        if (isBlank(contextId)) {
            return;
        }
        persistentScopes.remove(contextId);
    }

    @Override
    public void clearAllContexts() {
        persistentScopes.clear();
    }

    private ScriptableObject resolveScope(String contextId, Context context) {
        if (isBlank(contextId)) {
            return createScope(context);
        }
        return persistentScopes.computeIfAbsent(contextId, id -> createScope(context));
    }

    private ScriptableObject createScope(Context context) {
        ImporterTopLevel scope = new ImporterTopLevel(context);
        BaseFunction printFunction = new BaseFunction() {
            @Override
            public Object call(Context cx, Scriptable scope, Scriptable thisObj, Object[] args) {
                StringBuilder builder = new StringBuilder();
                for (int i = 0; i < args.length; i++) {
                    if (i > 0) {
                        builder.append(' ');
                    }
                    builder.append(Context.toString(args[i]));
                }
                String message = builder.toString();
                Log.d(TAG, message);
                return message;
            }
        };
        printFunction.setParentScope(scope);
        printFunction.setPrototype(ScriptableObject.getFunctionPrototype(scope));
        ScriptableObject.putProperty(scope, "print", printFunction);
        return scope;
    }

    private String formatRhinoError(RhinoException exception) {
        StringBuilder builder = new StringBuilder("Error: ")
                .append(exception.details());
        if (exception.lineNumber() > 0) {
            builder.append(" (line ").append(exception.lineNumber());
            if (exception.columnNumber() > 0) {
                builder.append(", column ").append(exception.columnNumber());
            }
            builder.append(')');
        }
        return builder.toString();
    }

    private String sourceName(String contextId) {
        return isBlank(contextId) ? "<eval>" : contextId + ".js";
    }

    private boolean isBlank(String value) {
        return value == null || value.trim().isEmpty();
    }
}
