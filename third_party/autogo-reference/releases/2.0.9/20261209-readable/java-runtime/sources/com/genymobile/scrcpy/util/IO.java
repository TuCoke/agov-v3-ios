package com.genymobile.scrcpy.util;

import android.system.ErrnoException;
import android.system.OsConstants;
import com.genymobile.scrcpy.audio.AudioConfig;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.nio.ByteBuffer;
import java.util.Scanner;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class IO {
    private IO() {
    }

    public static void writeFully(OutputStream outputStream, ByteBuffer byteBuffer) throws IOException {
        int iRemaining = byteBuffer.remaining();
        byte[] bArr = new byte[AudioConfig.MAX_READ_SIZE];
        while (iRemaining > 0) {
            int iMin = Math.min(iRemaining, AudioConfig.MAX_READ_SIZE);
            byteBuffer.get(bArr, 0, iMin);
            try {
                outputStream.write(bArr, 0, iMin);
                outputStream.flush();
                iRemaining -= iMin;
            } catch (IOException unused) {
            }
        }
    }

    public static String toString(InputStream inputStream) {
        StringBuilder sb = new StringBuilder();
        Scanner scanner = new Scanner(inputStream);
        while (scanner.hasNextLine()) {
            sb.append(scanner.nextLine()).append('\n');
        }
        return sb.toString();
    }

    public static boolean isBrokenPipe(IOException iOException) {
        Throwable cause = iOException.getCause();
        return (cause instanceof ErrnoException) && ((ErrnoException) cause).errno == OsConstants.EPIPE;
    }

    public static boolean isBrokenPipe(Exception exc) {
        return (exc instanceof IOException) && isBrokenPipe((IOException) exc);
    }
}
