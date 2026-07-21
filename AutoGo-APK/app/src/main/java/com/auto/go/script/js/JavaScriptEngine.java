package com.auto.go.script.js;

public interface JavaScriptEngine {
    String eval(String contextId, String js) throws JavaScriptExecutionException;

    void putBinding(String contextId, String name, Object value);

    void clearContext(String contextId);

    void clearAllContexts();
}
