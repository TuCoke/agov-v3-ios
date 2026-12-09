package com.autogo.server.vdisplay;

import android.media.AudioManager;
import android.media.AudioPlaybackConfiguration;
import android.util.Log;
import com.genymobile.scrcpy.FakeContext;
import java.lang.reflect.Method;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.Iterator;
import java.util.Map;
import java.util.Set;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
final class DirectAudioMute {
    private static final int PLAYER_AAUDIO = 13;
    private static final String TAG = "AutoGoDirectAudio";
    private final Map<Integer, Object> muted = new HashMap();

    DirectAudioMute() {
    }

    void update(Set<Integer> set) throws Exception {
        if (set.isEmpty()) {
            close();
            return;
        }
        try {
            AudioManager audioManager = (AudioManager) FakeContext.get().getSystemService("audio");
            HashMap map = new HashMap();
            for (AudioPlaybackConfiguration audioPlaybackConfiguration : audioManager.getActivePlaybackConfigurations()) {
                if (((Integer) call(audioPlaybackConfiguration, "getPlayerType", new Class[0], new Object[0])).intValue() == PLAYER_AAUDIO) {
                    int iIntValue = ((Integer) call(audioPlaybackConfiguration, "getClientUid", new Class[0], new Object[0])).intValue();
                    if (iIntValue % 100000 >= 10000 && set.contains(Integer.valueOf(iIntValue))) {
                        int iIntValue2 = ((Integer) call(audioPlaybackConfiguration, "getPlayerInterfaceId", new Class[0], new Object[0])).intValue();
                        Object objCall = call(audioPlaybackConfiguration, "getPlayerProxy", new Class[0], new Object[0]);
                        if (objCall == null) {
                            throw new IllegalStateException("无法获取AAudio音轨控制接口");
                        }
                        map.put(Integer.valueOf(iIntValue2), objCall);
                    }
                }
            }
            Iterator it = new ArrayList(this.muted.keySet()).iterator();
            while (it.hasNext()) {
                int iIntValue3 = ((Integer) it.next()).intValue();
                if (!map.containsKey(Integer.valueOf(iIntValue3))) {
                    restore(this.muted.remove(Integer.valueOf(iIntValue3)));
                }
            }
            for (Map.Entry entry : map.entrySet()) {
                this.muted.put((Integer) entry.getKey(), entry.getValue());
                volume(entry.getValue(), 0.0f);
            }
        } catch (Exception e) {
            close();
            throw e;
        }
    }

    void close() {
        int size = this.muted.size();
        Iterator<Object> it = this.muted.values().iterator();
        while (it.hasNext()) {
            restore(it.next());
        }
        this.muted.clear();
        if (size > 0) {
            Log.i(TAG, "AAudio multipliers restored: " + size);
        }
    }

    private static void restore(Object obj) {
        try {
            volume(obj, 1.0f);
        } catch (Exception e) {
            Log.w(TAG, "Could not restore AAudio player (it may already be released)", e);
        }
    }

    private static void volume(Object obj, float f) throws Exception {
        call(obj, "setVolume", new Class[]{Float.TYPE}, Float.valueOf(f));
    }

    private static Object call(Object obj, String str, Class<?>[] clsArr, Object... objArr) throws Exception {
        Method method = obj.getClass().getMethod(str, clsArr);
        method.setAccessible(true);
        return method.invoke(obj, objArr);
    }
}
