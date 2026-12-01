package com.genymobile.scrcpy.opengl;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public interface OpenGLFilter {
    void draw(int i, float[] fArr);

    void init() throws OpenGLException;

    void release();
}
