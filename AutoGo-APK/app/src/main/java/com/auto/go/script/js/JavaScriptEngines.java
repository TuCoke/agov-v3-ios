package com.auto.go.script.js;

public final class JavaScriptEngines {

    private static final JavaScriptEngine RHINO = new RhinoJavaScriptEngine();

    private JavaScriptEngines() {
    }

    public static JavaScriptEngine rhino() {
        return RHINO;
    }
}
