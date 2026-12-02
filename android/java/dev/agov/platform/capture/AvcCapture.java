
package dev.agov.platform.capture;

import android.graphics.Rect;
import android.media.MediaCodec;
import android.media.MediaCodecInfo;
import android.media.MediaFormat;
import dev.agov.compat.DisplayMirror;
import android.view.Surface;


public final class AvcCapture {
    private static native boolean active(long session);
    public static void run(int id, int w, int h, int bitrate, int fps, long session) throws Exception {
        Class<?> dm = Class.forName("android.hardware.display.DisplayManagerGlobal");
        Object info = dm.getMethod("getDisplayInfo", int.class).invoke(dm.getMethod("getInstance").invoke(null), id);
        if (info == null) throw new IllegalArgumentException("Unknown display " + id);
        Class<?> type = info.getClass();
        Rect source = new Rect(0,0,type.getField("logicalWidth").getInt(info),type.getField("logicalHeight").getInt(info));
        int stack = type.getField("layerStack").getInt(info);
        boolean recoverStalls = id == 0 && (android.os.Build.MODEL.contains("SM-F926")
                || android.os.Build.MODEL.contains("SM-F916"));
        MediaCodec codec = MediaCodec.createEncoderByType("video/avc");
        Surface surface = null;
        AutoCloseable mirror = null;
        try {
            MediaFormat f = MediaFormat.createVideoFormat("video/avc",w,h);
            f.setInteger(MediaFormat.KEY_COLOR_FORMAT,MediaCodecInfo.CodecCapabilities.COLOR_FormatSurface);
            f.setInteger(MediaFormat.KEY_BIT_RATE,bitrate);
            f.setInteger(MediaFormat.KEY_FRAME_RATE,fps);
            f.setInteger(MediaFormat.KEY_I_FRAME_INTERVAL,1);
            codec.configure(f,null,null,MediaCodec.CONFIGURE_FLAG_ENCODE);
            surface = codec.createInputSurface();
            codec.start();
            mirror = DisplayMirror.attach(id,w,h,stack,source,surface);
            MediaCodec.BufferInfo buffer = new MediaCodec.BufferInfo();
            long lastFrame = 0;
            while (active(session)) {
                int index = codec.dequeueOutputBuffer(buffer,50000);
                if (index >= 0) {
                    AvcOutput.deliver(session,codec,index,buffer);
                    if (buffer.size > 0 && (buffer.flags & MediaCodec.BUFFER_FLAG_CODEC_CONFIG) == 0)
                        lastFrame = android.os.SystemClock.elapsedRealtime();
                }
                if (recoverStalls && lastFrame != 0 && android.os.SystemClock.elapsedRealtime() - lastFrame > 5000) {
                    mirror.close();
                    mirror = null;
                    Object current = dm.getMethod("getDisplayInfo", int.class).invoke(dm.getMethod("getInstance").invoke(null), id);
                    if (current == null) throw new IllegalStateException("Display removed during capture");
                    source.set(0, 0, type.getField("logicalWidth").getInt(current), type.getField("logicalHeight").getInt(current));
                    mirror = DisplayMirror.attach(id,w,h,type.getField("layerStack").getInt(current),source,surface);
                    lastFrame = android.os.SystemClock.elapsedRealtime();
                }
            }
        } finally {
            try {
                if (mirror != null) mirror.close();
            } finally {
                try { codec.release(); } finally { if (surface != null) surface.release(); }
            }
        }
    }
}
