package com.autogov.launcher;

import android.widget.FrameLayout;
import android.widget.LinearLayout;
import android.widget.TextView;
import org.json.JSONObject;
import java.util.HashMap;
import java.util.Map;
import java.util.function.BiConsumer;

/** Preview windows owned by this Activity and keyed by the script's display context. */
final class DisplayPreviewWindows implements AutoCloseable {
    private final FrameLayout parent;
    private final BiConsumer<String,String> pointer;
    private final Map<String,Window> windows = new HashMap<>();

    DisplayPreviewWindows(FrameLayout parent, BiConsumer<String,String> pointer) {
        this.parent=parent;
        this.pointer=pointer;
    }

    private final class Window {
        final LinearLayout content = new LinearLayout(parent.getContext());
        final TextView title = new TextView(parent.getContext());
        final ImGuiPanel panel = new ImGuiPanel(parent.getContext(), () -> {});
        Window() {
            content.setOrientation(LinearLayout.VERTICAL);
            content.setBackgroundColor(0xff24262b);
            title.setTextColor(0xffffffff);
            int pad=Math.round(8 * parent.getResources().getDisplayMetrics().density);
            title.setPadding(pad,pad,pad,pad);
            content.addView(title,new LinearLayout.LayoutParams(-1,-2));
            content.addView(panel,new LinearLayout.LayoutParams(-1,0,1));
        }
        void close() {
            panel.close();
            parent.removeView(content);
        }
    }

    void configure(String id, String data) {
        if (!id.matches("vdisplay-[0-9]+")) return;
        final JSONObject config;
        try { config=new JSONObject(data); } catch (Exception ignored) { return; }
        if (!config.optBoolean("visible")) {
            Window old=windows.remove(id);
            if (old!=null) old.close();
            return;
        }
        Window window=windows.get(id);
        if (window==null) {
            if (windows.size()>=4) return;
            window=new Window();
            windows.put(id,window);
        }
        window.title.setText(config.optString("title"));
        int maxWidth=parent.getWidth()>0?parent.getWidth():parent.getResources().getDisplayMetrics().widthPixels;
        int maxHeight=parent.getHeight()>0?parent.getHeight():parent.getResources().getDisplayMetrics().heightPixels;
        int w=Math.min(maxWidth, Math.max(1, config.optInt("width",320)));
        int h=Math.min(maxHeight, Math.max(1, config.optInt("height",240)));
        if(config.optInt("width")<=0)w=Math.min(320,maxWidth);
        if(config.optInt("height")<=0)h=Math.min(240,maxHeight);
        FrameLayout.LayoutParams params=new FrameLayout.LayoutParams(w,h);
        params.leftMargin=Math.max(0,Math.min(maxWidth-w,config.optInt("x")));
        params.topMargin=Math.max(0,Math.min(maxHeight-h,config.optInt("y")));
        if(window.content.getParent()==null)parent.addView(window.content,params);
        else window.content.setLayoutParams(params);
    }

    void frame(String id,String data) {
        Window window=windows.get(id);
        if(window!=null) window.panel.interactive(id,data,pointer);
    }

    @Override public void close() {
        for(Window window:windows.values())window.close();
        windows.clear();
    }
}
