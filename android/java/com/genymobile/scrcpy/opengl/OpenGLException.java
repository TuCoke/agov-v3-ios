package com.genymobile.scrcpy.opengl;

import java.io.IOException;

public class OpenGLException extends IOException {
    public OpenGLException(String str) {
        super(str);
    }

    public OpenGLException(String str, Throwable th) {
        super(str, th);
    }
}
