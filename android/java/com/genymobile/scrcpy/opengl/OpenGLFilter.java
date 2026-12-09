package com.genymobile.scrcpy.opengl;

public interface OpenGLFilter {
    void draw(int i, float[] fArr);

    void init() throws OpenGLException;

    void release();
}
