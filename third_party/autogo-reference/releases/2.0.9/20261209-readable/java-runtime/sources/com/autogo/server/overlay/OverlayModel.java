package com.autogo.server.overlay;

import java.util.ArrayDeque;
import java.util.ArrayList;
import java.util.List;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
final class OverlayModel {
    static final int CONSOLE = 1;
    static final int HUD = 2;
    static final int MAX_LINE = 8192;
    static final int MAX_LOGS = 100;
    static final int MAX_TEXT = 65536;
    Integer background;
    int height;
    final int id;
    final int kind;
    private int logCharacters;
    boolean positioned;
    long revision;
    Integer textColor;
    int textPixels;
    int width;
    int x;
    int y;
    boolean visible = true;
    private final ArrayDeque<Text> logs = new ArrayDeque<>();
    private List<Text> segments = new ArrayList();

    static final class Text {
        final Integer color;
        final String value;

        Text(String str, Integer num) {
            this.value = str;
            this.color = num;
        }
    }

    OverlayModel(int i, int i2) {
        this.id = i;
        this.kind = i2;
    }

    static int defaultWidth(int i, int i2) {
        return Math.max(1, Math.round(Math.max(1, Math.min(i, i2)) * 0.6f));
    }

    static int defaultHeight(int i, int i2, int i3) {
        return Math.max(1, Math.round(Math.max(1, Math.min(i2, i3)) * (i == 1 ? 0.32f : 0.1f)));
    }

    void append(String str) {
        String strBounded = bounded(str, MAX_LINE);
        this.logs.addLast(new Text(strBounded, this.textColor));
        this.logCharacters += strBounded.length();
        while (true) {
            if (this.logs.size() > MAX_LOGS || this.logCharacters > MAX_TEXT) {
                this.logCharacters -= this.logs.removeFirst().value.length();
            } else {
                this.revision++;
                return;
            }
        }
    }

    void clear() {
        this.logs.clear();
        this.logCharacters = 0;
        this.revision++;
    }

    void setSegments(String[] strArr, String[] strArr2) {
        ArrayList arrayList = new ArrayList();
        int length = MAX_TEXT;
        for (int i = 0; i < strArr.length && length > 0; i++) {
            String strBounded = bounded(strArr[i], length);
            if (!strBounded.isEmpty()) {
                arrayList.add(new Text(strBounded, color(strArr2[i])));
                length -= strBounded.length();
            }
        }
        this.segments = arrayList;
        this.revision++;
    }

    static String bounded(String str, int i) {
        if (str == null) {
            return "";
        }
        if (str.length() <= i) {
            return str;
        }
        int iMax = Math.max(0, i - 1);
        if (iMax > 0 && Character.isHighSurrogate(str.charAt(iMax - 1))) {
            iMax--;
        }
        return str.substring(0, iMax) + "…";
    }

    static Integer color(String str) throws NumberFormatException {
        if (str == null || str.isEmpty()) {
            return null;
        }
        if (str.startsWith("#")) {
            str = str.substring(1);
        }
        if (str.length() != 6 && str.length() != 8) {
            return -1;
        }
        for (int i = 0; i < str.length(); i++) {
            if (Character.digit(str.charAt(i), 16) < 0) {
                return -1;
            }
        }
        try {
            long j = Long.parseLong(str, 16);
            return Integer.valueOf((int) (str.length() == 6 ? 4278190080L | j : (j >>> 8) | ((j & 255) << 24)));
        } catch (NumberFormatException unused) {
            return -1;
        }
    }

    Snapshot snapshot() {
        return new Snapshot(this);
    }

    static final class Snapshot {
        final Integer background;
        final int height;
        final int id;
        final int kind;
        final boolean positioned;
        final long revision;
        final int textPixels;
        final List<Text> texts;
        final boolean visible;
        final int width;
        final int x;
        final int y;

        Snapshot(OverlayModel overlayModel) {
            this.id = overlayModel.id;
            int i = overlayModel.kind;
            this.kind = i;
            this.x = overlayModel.x;
            this.y = overlayModel.y;
            this.width = overlayModel.width;
            this.height = overlayModel.height;
            this.textPixels = overlayModel.textPixels;
            this.visible = overlayModel.visible;
            this.positioned = overlayModel.positioned;
            this.background = overlayModel.background;
            this.revision = overlayModel.revision;
            this.texts = new ArrayList(i == 1 ? overlayModel.logs : overlayModel.segments);
        }
    }
}
