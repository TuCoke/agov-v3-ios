package com.autogov.launcher;

import android.app.Activity;
import android.os.Bundle;
import android.widget.Button;
import android.view.View;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.FrameLayout;

public class MainActivity extends Activity {
    private ScriptController controller;
    private GoScriptController goController;
    private ScriptWebPanel web;
    private ImGuiPanel imgui;
    private DisplayPreviewWindows previews;

    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        FrameLayout stage = new FrameLayout(this);
        LinearLayout root = new LinearLayout(this);
        stage.addView(root, new FrameLayout.LayoutParams(-1,-1));
        previews = new DisplayPreviewWindows(stage, (id,event) -> goController.send("vdisplay.pointer", id, event));
        root.setOrientation(LinearLayout.VERTICAL);
        int inset = Math.round(16 * getResources().getDisplayMetrics().density);
        root.setPadding(inset, inset, inset, inset);

        EditText source = new EditText(this);
        source.setHint("输入 JavaScript");
        source.setMinLines(4);
        root.addView(source);

        TextView status = new TextView(this);
        status.setText("待运行");
        controller = new ScriptController((id, phase, detail) ->
                status.setText(detail == null || detail.isEmpty() ? phase : phase + "\n" + detail));

        LinearLayout actions = new LinearLayout(this);
        addAction(actions, "启动", () -> {
            String script = source.getText().toString();
            if (!script.trim().isEmpty()) controller.start(script);
        });
        addAction(actions, "暂停", controller::pause);
        addAction(actions, "恢复", controller::resume);
        addAction(actions, "停止", controller::stop);
        root.addView(actions);
        root.addView(status);
        TextView goStatus = new TextView(this);
        TextView hud = new TextView(this);
        hud.setVisibility(View.GONE);
        EditText message = new EditText(this);
        message.setHint("发送给 Go 脚本");
        message.setSingleLine(true);
        web = new ScriptWebPanel(this);
        goController = new GoScriptController(this, (kind, id, detail) -> {
            switch (kind) {
                case "state": goStatus.setText(detail); break;
                case "message": goStatus.setText(id.isEmpty() ? detail : id + "  " + detail); break;
                case "hud":
                    hud.setText(detail);
                    hud.setVisibility(detail.isEmpty() ? View.GONE : View.VISIBLE);
                    break;
                case "web":
                    web.showText(detail);
                    web.setVisibility(View.VISIBLE);
                    break;
                case "web.html":
                    web.showHtml(id, detail, (contextId, value) ->
                            goController.send("web.message", contextId, value));
                    web.setVisibility(View.VISIBLE);
                    break;
                case "imgui":
                    if (imgui == null) {
                        imgui = new ImGuiPanel(this, () -> goController.send("imgui.click", ""));
                        root.addView(imgui, new LinearLayout.LayoutParams(-1, 0, 1));
                    }
                    imgui.text(detail);
                    imgui.setVisibility(View.VISIBLE);
                    break;
                case "preview":
                case "imgui.frame":
                    if (imgui == null) {
                        imgui = new ImGuiPanel(this, () -> goController.send("imgui.click", ""));
                        root.addView(imgui, new LinearLayout.LayoutParams(-1, 0, 1));
                    }
                    if ("imgui.frame".equals(kind)) {
                        imgui.interactive(id, detail, (screen, event) -> goController.send("imgui.pointer", screen, event));
                    } else {
                        imgui.preview(id, detail, (screen, xy) -> goController.send("preview.tap", screen, xy));
                    }
                    imgui.setVisibility(View.VISIBLE);
                    break;
                case "vdisplay.config": previews.configure(id, detail); break;
                case "vdisplay.frame": previews.frame(id, detail); break;
                case "clear":
                    previews.close();
                    hud.setVisibility(View.GONE);
                    web.clearPage();
                    web.setVisibility(View.GONE);
                    if (imgui != null) {
                        imgui.close();
                        imgui = null;
                    }
                    break;
                default: break;
            }
        });
        LinearLayout goActions = new LinearLayout(this);
        addAction(goActions, "运行 Go", goController::start);
        addAction(goActions, "发送", () -> goController.send("message", message.getText().toString()));
        addAction(goActions, "暂停 Go", () -> goController.send("pause", ""));
        addAction(goActions, "恢复 Go", () -> goController.send("resume", ""));
        addAction(goActions, "停止 Go", goController::stop);
        root.addView(goActions);
        root.addView(message);
        root.addView(goStatus);
        root.addView(hud);
        root.addView(web, new LinearLayout.LayoutParams(-1, 0, 1));
        web.setVisibility(View.GONE);
        setContentView(stage);
    }

    private void addAction(LinearLayout row, String label, Runnable callback) {
        Button button = new Button(this);
        button.setText(label);
        button.setOnClickListener(v -> callback.run());
        row.addView(button, new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1));
    }

    @Override protected void onDestroy() {
        controller.close();
        goController.close();
        ((android.view.ViewGroup) web.getParent()).removeView(web);
        web.clearPage();
        web.destroy();
        if (imgui != null) imgui.close();
        previews.close();
        super.onDestroy();
    }
}
