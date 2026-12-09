package com.autogo.server.ime;

import android.view.KeyCharacterMap;
import android.view.KeyEvent;
import com.genymobile.scrcpy.device.Device;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.Map;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class KeyTextInput {
    public static final int FAILED = -1;
    public static final int INJECTED = 1;
    public static final int UNMAPPABLE = 0;
    private static KeyCharacterMap keyboard;

    private KeyTextInput() {
    }

    public static synchronized int input(String str, int i) {
        if (str != null && i >= 0) {
            if (Device.supportsInputEvents(i)) {
                if (str.isEmpty()) {
                    return 1;
                }
                try {
                    if (keyboard == null) {
                        keyboard = KeyCharacterMap.load(-1);
                    }
                    KeyEvent[] events = keyboard.getEvents(str.toCharArray());
                    if (events != null && events.length != 0) {
                        LinkedHashMap linkedHashMap = new LinkedHashMap();
                        try {
                            for (KeyEvent keyEvent : events) {
                                if (keyEvent.getAction() == 0) {
                                    linkedHashMap.put(Integer.valueOf(keyEvent.getKeyCode()), keyEvent);
                                }
                                if (!Device.injectEvent(keyEvent, i, 2)) {
                                    releaseHeld(linkedHashMap, i);
                                    return -1;
                                }
                                if (keyEvent.getAction() == 1) {
                                    linkedHashMap.remove(Integer.valueOf(keyEvent.getKeyCode()));
                                }
                            }
                            return 1;
                        } catch (RuntimeException unused) {
                            releaseHeld(linkedHashMap, i);
                            return -1;
                        }
                    }
                    return 0;
                } catch (RuntimeException unused2) {
                    return -1;
                }
            }
        }
        return -1;
    }

    private static void releaseHeld(Map<Integer, KeyEvent> map, int i) {
        ArrayList arrayList = new ArrayList(map.values());
        for (int size = arrayList.size() - 1; size >= 0; size--) {
            try {
                Device.injectEvent(KeyEvent.changeAction((KeyEvent) arrayList.get(size), 1), i, 0);
            } catch (RuntimeException unused) {
            }
        }
    }
}
