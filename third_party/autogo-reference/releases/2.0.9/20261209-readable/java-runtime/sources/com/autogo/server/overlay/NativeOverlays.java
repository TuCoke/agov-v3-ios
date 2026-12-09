package com.autogo.server.overlay;

import android.R;
import android.content.Context;
import android.content.res.Configuration;
import android.graphics.Typeface;
import android.graphics.drawable.GradientDrawable;
import android.hardware.display.DisplayManager;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.text.SpannableStringBuilder;
import android.text.style.ForegroundColorSpan;
import android.util.DisplayMetrics;
import android.util.Log;
import android.util.TypedValue;
import android.view.View;
import android.view.ViewGroup;
import android.view.WindowManager;
import android.widget.BaseAdapter;
import android.widget.FrameLayout;
import android.widget.ListAdapter;
import android.widget.ListView;
import android.widget.TextView;
import com.autogo.server.Utils.ShellWindowManager;
import com.autogo.server.overlay.NativeOverlays;
import com.autogo.server.overlay.OverlayModel;
import com.autogo.server.window.WindowLayers;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.Iterator;
import java.util.LinkedHashMap;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import org.json.JSONArray;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class NativeOverlays {
    private static final int APPEND = 4;
    private static final int BACKGROUND = 8;
    private static final int CLEAR = 5;
    private static final int CREATE = 1;
    private static final int DESTROY = 2;
    private static final int HUD_RECT = 12;
    private static final int HUD_TEXT = 11;
    private static final int POSITION = 7;
    private static final int SIZE = 6;
    private static final String TAG = "AutoGoOverlay";
    private static final int TEXT_COLOR = 9;
    private static final int TEXT_SIZE = 10;
    private static final int VISIBLE = 3;
    private static DisplayManager displays;
    private static boolean flushPosted;
    private static Profile profile;
    private static boolean restacking;
    private static boolean watching;
    private static final Object LOCK = new Object();
    private static final Handler MAIN = new Handler(Looper.getMainLooper());
    private static final Map<Integer, OverlayModel> MODELS = new LinkedHashMap();
    private static final Set<Integer> DIRTY = new LinkedHashSet();
    private static final Map<Integer, Panel> PANELS = new HashMap();
    private static int nextId = 1;
    private static final Runnable FLUSH = new Runnable() { // from class: com.autogo.server.overlay.NativeOverlays$$ExternalSyntheticLambda2
        @Override // java.lang.Runnable
        public final void run() {
            NativeOverlays.lambda$static$0();
        }
    };
    private static final DisplayManager.DisplayListener DISPLAY_LISTENER = new DisplayManager.DisplayListener() { // from class: com.autogo.server.overlay.NativeOverlays.1
        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayAdded(int i) {
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayRemoved(int i) {
        }

        @Override // android.hardware.display.DisplayManager.DisplayListener
        public void onDisplayChanged(int i) {
            if (i == 0) {
                NativeOverlays.refreshProfile();
            }
        }
    };
    private static final Runnable WATCH = new Runnable() { // from class: com.autogo.server.overlay.NativeOverlays.2
        @Override // java.lang.Runnable
        public void run() {
            if (NativeOverlays.watching) {
                NativeOverlays.refreshProfile();
                if (NativeOverlays.watching) {
                    NativeOverlays.MAIN.postDelayed(this, 1000L);
                }
            }
        }
    };

    private NativeOverlays() {
    }

    /* JADX WARN: Multi-variable type inference failed */
    /* JADX WARN: Type inference failed for: r12v2, types: [java.lang.StringBuilder] */
    /* JADX WARN: Type inference failed for: r3v0 */
    /* JADX WARN: Type inference failed for: r3v1, types: [int] */
    /* JADX WARN: Type inference failed for: r3v3, types: [org.json.JSONArray] */
    /* JADX WARN: Type inference failed for: r3v4 */
    /* JADX WARN: Type inference failed for: r3v5 */
    public static int command(int i, int i2, int i3, String str) throws Throwable {
        ?? jSONArray;
        Exception e;
        int i4;
        if (i != 1 && i != 2) {
            return 0;
        }
        if (str != null) {
            try {
                if (str.length() <= 600000) {
                    jSONArray = new JSONArray(str);
                    synchronized (LOCK) {
                        try {
                            try {
                                if (i3 == 1) {
                                    Map<Integer, OverlayModel> map = MODELS;
                                    if (map.size() >= 128 || (i4 = nextId) <= 0) {
                                        throw new IllegalStateException("too many overlays");
                                    }
                                    nextId = i4 + 1;
                                    map.put(Integer.valueOf(i4), new OverlayModel(i4, i));
                                    i2 = i4;
                                } else {
                                    Map<Integer, OverlayModel> map2 = MODELS;
                                    OverlayModel overlayModel = map2.get(Integer.valueOf(i2));
                                    if (overlayModel != null && overlayModel.kind == i) {
                                        switch (i3) {
                                            case 2:
                                                map2.remove(Integer.valueOf(i2));
                                                break;
                                            case 3:
                                                overlayModel.visible = jSONArray.getInt(0) != 0;
                                                break;
                                            case 4:
                                                if (i != 1) {
                                                    return 0;
                                                }
                                                overlayModel.append(jSONArray.getString(0));
                                                break;
                                            case 5:
                                                overlayModel.clear();
                                                break;
                                            case 6:
                                                overlayModel.width = dimension(jSONArray.getInt(0));
                                                overlayModel.height = dimension(jSONArray.getInt(1));
                                                break;
                                            case POSITION /* 7 */:
                                                overlayModel.x = coordinate(jSONArray.getInt(0));
                                                overlayModel.y = coordinate(jSONArray.getInt(1));
                                                overlayModel.positioned = true;
                                                break;
                                            case BACKGROUND /* 8 */:
                                                overlayModel.background = OverlayModel.color(jSONArray.getString(0));
                                                break;
                                            case TEXT_COLOR /* 9 */:
                                                overlayModel.textColor = OverlayModel.color(jSONArray.getString(0));
                                                break;
                                            case 10:
                                                overlayModel.textPixels = Math.max(0, Math.min(512, jSONArray.getInt(0)));
                                                break;
                                            case HUD_TEXT /* 11 */:
                                                if (i == 2 && jSONArray.length() <= 1024) {
                                                    String[] strArr = new String[jSONArray.length()];
                                                    String[] strArr2 = new String[jSONArray.length()];
                                                    for (int i5 = 0; i5 < jSONArray.length(); i5++) {
                                                        JSONArray jSONArray2 = jSONArray.getJSONArray(i5);
                                                        strArr[i5] = jSONArray2.getString(0);
                                                        strArr2[i5] = jSONArray2.getString(1);
                                                    }
                                                    overlayModel.setSegments(strArr, strArr2);
                                                    break;
                                                }
                                                return 0;
                                            case 12:
                                                overlayModel.x = coordinate(jSONArray.getInt(0));
                                                overlayModel.y = coordinate(jSONArray.getInt(1));
                                                overlayModel.width = (int) Math.max(1L, Math.min(32768L, jSONArray.getInt(2) - overlayModel.x));
                                                overlayModel.height = (int) Math.max(1L, Math.min(32768L, jSONArray.getInt(3) - overlayModel.y));
                                                overlayModel.positioned = true;
                                                break;
                                            default:
                                                return 0;
                                        }
                                        overlayModel.revision++;
                                    }
                                    return 0;
                                }
                                DIRTY.add(Integer.valueOf(i2));
                                if (!flushPosted) {
                                    flushPosted = true;
                                    if (!MAIN.post(FLUSH)) {
                                        flushPosted = false;
                                        throw new IllegalStateException("UI Looper stopped");
                                    }
                                }
                                return i2;
                            } catch (Throwable th) {
                                jSONArray = i2;
                                th = th;
                                try {
                                    throw th;
                                } catch (Exception e2) {
                                    e = e2;
                                    Log.e(TAG, "Overlay command failed kind=" + i + " id=" + jSONArray + " op=" + i3, e);
                                    return 0;
                                }
                            }
                        } catch (Throwable th2) {
                            th = th2;
                            throw th;
                        }
                    }
                }
            } catch (Exception e3) {
                jSONArray = i2;
                e = e3;
            }
        }
        throw new IllegalArgumentException("oversized overlay payload");
    }

    private static int dimension(int i) {
        return Math.max(0, Math.min(32768, i));
    }

    private static int coordinate(int i) {
        return Math.max(-32768, Math.min(32768, i));
    }

    static /* synthetic */ void lambda$static$0() {
        LinkedHashMap linkedHashMap = new LinkedHashMap();
        synchronized (LOCK) {
            Iterator<Integer> it = DIRTY.iterator();
            while (it.hasNext()) {
                int iIntValue = it.next().intValue();
                OverlayModel overlayModel = MODELS.get(Integer.valueOf(iIntValue));
                linkedHashMap.put(Integer.valueOf(iIntValue), overlayModel == null ? null : overlayModel.snapshot());
            }
            DIRTY.clear();
            flushPosted = false;
        }
        try {
            if (profile == null) {
                profile = readProfile();
            }
            for (Map.Entry entry : linkedHashMap.entrySet()) {
                apply(((Integer) entry.getKey()).intValue(), (OverlayModel.Snapshot) entry.getValue());
            }
            watch();
        } catch (Exception e) {
            Log.e(TAG, "Could not read native overlay display configuration", e);
        }
    }

    private static void apply(int i, OverlayModel.Snapshot snapshot) {
        Map<Integer, Panel> map = PANELS;
        Panel panel = map.get(Integer.valueOf(i));
        try {
            if (snapshot == null) {
                if (panel != null) {
                    panel.detach();
                    map.remove(Integer.valueOf(i));
                    return;
                }
                return;
            }
            if (panel == null) {
                if (!snapshot.visible) {
                    return;
                }
                Panel panel2 = new Panel(snapshot.kind);
                try {
                    map.put(Integer.valueOf(i), panel2);
                    panel = panel2;
                } catch (Exception e) {
                    e = e;
                    panel = panel2;
                    Log.e(TAG, "Could not update native overlay id=" + i, e);
                    if (panel != null) {
                        panel.detach();
                        return;
                    }
                    return;
                }
            }
            panel.state = snapshot;
            if (snapshot.visible) {
                panel.render(profile);
            } else {
                panel.detach();
            }
        } catch (Exception e2) {
            e = e2;
        }
    }

    public static void onLegacyWindowAdded(final int i) {
        if (Looper.myLooper() != Looper.getMainLooper()) {
            MAIN.post(new Runnable() { // from class: com.autogo.server.overlay.NativeOverlays$$ExternalSyntheticLambda0
                @Override // java.lang.Runnable
                public final void run() {
                    NativeOverlays.onLegacyWindowAdded(i);
                }
            });
            return;
        }
        if (restacking) {
            return;
        }
        ArrayList<Panel> arrayList = new ArrayList();
        for (Panel panel : PANELS.values()) {
            if (panel.added && WindowLayers.priority(panel.root) > i) {
                arrayList.add(panel);
            }
        }
        arrayList.sort(new Comparator() { // from class: com.autogo.server.overlay.NativeOverlays$$ExternalSyntheticLambda1
            @Override // java.util.Comparator
            public final int compare(Object obj, Object obj2) {
                return NativeOverlays.lambda$onLegacyWindowAdded$2((NativeOverlays.Panel) obj, (NativeOverlays.Panel) obj2);
            }
        });
        restacking = true;
        try {
            for (Panel panel2 : arrayList) {
                try {
                    panel2.detach();
                    panel2.render(profile);
                } catch (Exception e) {
                    Log.e(TAG, "Could not restore native overlay stacking", e);
                }
            }
        } finally {
            restacking = false;
        }
    }

    static /* synthetic */ int lambda$onLegacyWindowAdded$2(Panel panel, Panel panel2) {
        int iCompare = Integer.compare(WindowLayers.priority(panel.root), WindowLayers.priority(panel2.root));
        return iCompare != 0 ? iCompare : Integer.compare(panel.state.id, panel2.state.id);
    }

    private static void watch() {
        boolean z;
        Iterator<Panel> it = PANELS.values().iterator();
        while (true) {
            if (!it.hasNext()) {
                z = false;
                break;
            } else if (it.next().added) {
                z = true;
                break;
            }
        }
        if (z == watching) {
            return;
        }
        watching = z;
        if (z) {
            Handler handler = MAIN;
            handler.postDelayed(WATCH, 1000L);
            try {
                DisplayManager displayManager = (DisplayManager) FakeContext.get().getSystemService("display");
                displays = displayManager;
                displayManager.registerDisplayListener(DISPLAY_LISTENER, handler);
                return;
            } catch (Exception e) {
                Log.w(TAG, "Display listener unavailable; using shared configuration watch", e);
                return;
            }
        }
        MAIN.removeCallbacks(WATCH);
        DisplayManager displayManager2 = displays;
        try {
            if (displayManager2 != null) {
                try {
                    displayManager2.unregisterDisplayListener(DISPLAY_LISTENER);
                } catch (Exception e2) {
                    Log.w(TAG, "Display listener cleanup failed", e2);
                }
            }
        } finally {
            displays = null;
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static void refreshProfile() {
        try {
            Profile profile2 = readProfile();
            Profile profile3 = profile;
            if (profile3 == null || !profile3.same(profile2)) {
                profile = profile2;
                Iterator it = new ArrayList(PANELS.values()).iterator();
                while (it.hasNext()) {
                    Panel panel = (Panel) it.next();
                    if (panel.added) {
                        try {
                            panel.render(profile);
                        } catch (Exception e) {
                            Log.e(TAG, "Overlay configuration update failed", e);
                        }
                    }
                }
            }
        } catch (Exception e2) {
            Log.w(TAG, "Could not refresh overlay configuration", e2);
        }
    }

    private static Profile readProfile() {
        DisplayMetrics displayMetrics;
        FakeContext fakeContext = FakeContext.get();
        Configuration configuration = ServiceManager.getActivityManager().getConfiguration();
        if (configuration == null) {
            configuration = fakeContext.getResources().getConfiguration();
        }
        DisplayMetrics displayMetrics2 = new DisplayMetrics();
        ((WindowManager) fakeContext.getSystemService("window")).getDefaultDisplay().getRealMetrics(displayMetrics2);
        try {
            displayMetrics = fakeContext.createConfigurationContext(new Configuration(configuration)).getResources().getDisplayMetrics();
        } catch (Exception unused) {
            displayMetrics = displayMetrics2;
        }
        float fApplyDimension = TypedValue.applyDimension(2, 14.0f, displayMetrics);
        return new Profile(displayMetrics2.widthPixels, displayMetrics2.heightPixels, displayMetrics2.density > 0.0f ? displayMetrics2.density : 1.0f, Math.max(1.0f, fApplyDimension), inset(fakeContext, "status_bar_height"), inset(fakeContext, "navigation_bar_height"), (configuration.uiMode & 48) == 32);
    }

    private static int inset(Context context, String str) {
        int identifier = context.getResources().getIdentifier(str, "dimen", "android");
        if (identifier == 0) {
            return 0;
        }
        return context.getResources().getDimensionPixelSize(identifier);
    }

    /* JADX INFO: Access modifiers changed from: private */
    static final class Profile {
        final int background;
        final int border;
        final int bottom;
        final boolean dark;
        final float density;
        final float font;
        final int height;
        final int text;
        final int top;
        final int width;

        Profile(int i, int i2, float f, float f2, int i3, int i4, boolean z) {
            this.width = Math.max(1, i);
            this.height = Math.max(1, i2);
            this.density = f;
            this.font = f2;
            this.top = i3;
            this.bottom = i4;
            this.dark = z;
            this.background = z ? -1289936084 : -1275594244;
            this.text = z ? -1577483 : -14668998;
            this.border = z ? 1715029331 : 1725423593;
        }

        int dp(float f) {
            return Math.max(1, Math.round(f * this.density));
        }

        boolean same(Profile profile) {
            return this.width == profile.width && this.height == profile.height && this.density == profile.density && this.font == profile.font && this.top == profile.top && this.bottom == profile.bottom && this.dark == profile.dark;
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    static final class Panel {
        final LogAdapter adapter;
        boolean added;
        final ListView console;
        final Context context;
        int defaultHeight;
        int defaultWidth;
        final TextView hud;
        final WindowManager.LayoutParams params;
        final FrameLayout root;
        OverlayModel.Snapshot state;
        final WindowManager wm;

        Panel(int i) throws IllegalAccessException, NoSuchFieldException, IllegalArgumentException {
            FakeContext fakeContext = FakeContext.get();
            this.context = fakeContext;
            this.wm = (WindowManager) fakeContext.getSystemService("window");
            FrameLayout frameLayout = new FrameLayout(fakeContext);
            this.root = frameLayout;
            WindowLayers.mark(frameLayout, i == 2 ? 2 : 1);
            frameLayout.setImportantForAccessibility(4);
            frameLayout.setFocusable(false);
            frameLayout.setClickable(false);
            frameLayout.setClipToPadding(true);
            if (i == 1) {
                ListView listView = new ListView(fakeContext);
                this.console = listView;
                this.hud = null;
                LogAdapter logAdapter = new LogAdapter(fakeContext);
                this.adapter = logAdapter;
                listView.setAdapter((ListAdapter) logAdapter);
                listView.setDivider(null);
                listView.setSelector(R.color.transparent);
                listView.setVerticalScrollBarEnabled(false);
                listView.setOverScrollMode(2);
                listView.setVerticalFadingEdgeEnabled(false);
                listView.setHorizontalFadingEdgeEnabled(false);
                listView.setCacheColorHint(0);
                listView.setTranscriptMode(2);
                listView.setFocusable(false);
                listView.setClickable(false);
                frameLayout.addView(listView, new FrameLayout.LayoutParams(-1, -2));
            } else {
                this.console = null;
                this.adapter = null;
                TextView textView = NativeOverlays.textView(fakeContext);
                this.hud = textView;
                frameLayout.addView(textView, new FrameLayout.LayoutParams(-1, -2));
            }
            WindowManager.LayoutParams layoutParams = new WindowManager.LayoutParams(1, 1, Build.VERSION.SDK_INT >= 26 ? 2038 : 2003, 16778008, -3);
            this.params = layoutParams;
            layoutParams.gravity = 51;
            layoutParams.packageName = fakeContext.getPackageName();
            layoutParams.windowAnimations = 0;
            ShellWindowManager.configureTrustedOverlay(fakeContext, layoutParams);
        }

        void render(Profile profile) {
            OverlayModel.Snapshot snapshot = this.state;
            int iDp = profile.dp(12.0f);
            int iDp2 = (snapshot.kind == 2 && snapshot.positioned) ? 0 : profile.dp(snapshot.kind == 1 ? 10.0f : 8.0f);
            if (this.defaultWidth == 0) {
                this.defaultWidth = OverlayModel.defaultWidth(profile.width, profile.height);
                this.defaultHeight = OverlayModel.defaultHeight(snapshot.kind, profile.width, profile.height);
            }
            int i = snapshot.width > 0 ? snapshot.width : this.defaultWidth;
            int i2 = snapshot.height > 0 ? snapshot.height : this.defaultHeight;
            this.root.setPadding(iDp2, iDp2, iDp2, iDp2);
            GradientDrawable gradientDrawable = new GradientDrawable();
            gradientDrawable.setColor(snapshot.background != null ? snapshot.background.intValue() : profile.background);
            gradientDrawable.setCornerRadius(profile.dp(10.0f));
            if (snapshot.background == null) {
                gradientDrawable.setStroke(profile.dp(1.0f), profile.border);
            }
            this.root.setBackground(gradientDrawable);
            float f = snapshot.textPixels > 0 ? snapshot.textPixels : profile.font;
            if (this.console != null) {
                this.adapter.update(snapshot.texts, f, profile.text, profile.dp(2.0f));
                FrameLayout.LayoutParams layoutParams = (FrameLayout.LayoutParams) this.console.getLayoutParams();
                layoutParams.height = -1;
                this.console.setLayoutParams(layoutParams);
            } else {
                this.hud.setTextSize(0, f);
                this.hud.setTextColor(profile.text);
                SpannableStringBuilder spannableStringBuilder = new SpannableStringBuilder();
                for (OverlayModel.Text text : snapshot.texts) {
                    int length = spannableStringBuilder.length();
                    spannableStringBuilder.append((CharSequence) text.value);
                    if (text.color != null) {
                        spannableStringBuilder.setSpan(new ForegroundColorSpan(text.color.intValue()), length, spannableStringBuilder.length(), 33);
                    }
                }
                this.hud.setText(spannableStringBuilder);
            }
            this.root.measure(View.MeasureSpec.makeMeasureSpec(Math.max(1, i), 1073741824), View.MeasureSpec.makeMeasureSpec(Math.max(1, i2), 1073741824));
            int i3 = snapshot.positioned ? snapshot.x : iDp;
            int iMax = snapshot.positioned ? snapshot.y : snapshot.kind == 1 ? profile.top + iDp : Math.max(profile.top, ((profile.height - profile.bottom) - iDp) - i2);
            boolean z = (this.params.width == i && this.params.height == i2 && this.params.x == i3 && this.params.y == iMax) ? false : true;
            this.params.width = i;
            this.params.height = i2;
            this.params.x = i3;
            this.params.y = iMax;
            this.params.setTitle((snapshot.kind == 1 ? "AutoGoConsole-" : "AutoGoHUD-") + snapshot.id);
            if (!this.added) {
                this.wm.addView(this.root, this.params);
                this.added = true;
            } else if (z) {
                this.wm.updateViewLayout(this.root, this.params);
            }
            if (this.console == null || this.adapter.getCount() <= 0) {
                return;
            }
            this.console.setSelection(this.adapter.getCount() - 1);
        }

        void detach() {
            if (this.added) {
                try {
                    try {
                        this.wm.removeViewImmediate(this.root);
                    } catch (Exception e) {
                        Log.w(NativeOverlays.TAG, "Overlay detach failed", e);
                    }
                } finally {
                    this.added = false;
                }
            }
        }
    }

    /* JADX INFO: Access modifiers changed from: private */
    public static TextView textView(Context context) {
        TextView textView = new TextView(context);
        textView.setTypeface(Typeface.DEFAULT);
        textView.setIncludeFontPadding(false);
        textView.setGravity(51);
        textView.setPadding(0, 0, 0, 0);
        textView.setFocusable(false);
        textView.setClickable(false);
        textView.setTextIsSelectable(false);
        return textView;
    }

    private static final class LogAdapter extends BaseAdapter {
        int color;
        final Context context;
        List<OverlayModel.Text> lines = new ArrayList();
        int padding;
        float pixels;

        @Override // android.widget.BaseAdapter, android.widget.ListAdapter
        public boolean areAllItemsEnabled() {
            return false;
        }

        @Override // android.widget.Adapter
        public long getItemId(int i) {
            return i;
        }

        @Override // android.widget.BaseAdapter, android.widget.ListAdapter
        public boolean isEnabled(int i) {
            return false;
        }

        LogAdapter(Context context) {
            this.context = context;
        }

        void update(List<OverlayModel.Text> list, float f, int i, int i2) {
            this.lines = list;
            this.pixels = f;
            this.color = i;
            this.padding = i2;
            notifyDataSetChanged();
        }

        @Override // android.widget.Adapter
        public int getCount() {
            return this.lines.size();
        }

        @Override // android.widget.Adapter
        public Object getItem(int i) {
            return this.lines.get(i);
        }

        @Override // android.widget.Adapter
        public View getView(int i, View view, ViewGroup viewGroup) {
            TextView textView = view instanceof TextView ? (TextView) view : NativeOverlays.textView(this.context);
            OverlayModel.Text text = this.lines.get(i);
            textView.setTextSize(0, this.pixels);
            textView.setTextColor(text.color != null ? text.color.intValue() : this.color);
            int i2 = this.padding;
            textView.setPadding(0, i2, 0, i2);
            textView.setText(text.value);
            return textView;
        }
    }
}
