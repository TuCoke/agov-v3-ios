package com.auto.go.script;

public interface ScriptControlGateway {
    void start();
    void stop();
    void pause();
    void resume();
    void attach(String pid);
    void setPid(String pid);
}
