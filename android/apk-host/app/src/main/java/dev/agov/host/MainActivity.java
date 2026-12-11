package dev.agov.host;

import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;
import android.provider.Settings;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;

public final class MainActivity extends Activity {
    private TextView statusView;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        AgovHostApp app = AgovHostApp.get();
        setTitle(app != null ? app.appName : getString(R.string.app_name));

        LinearLayout layout = new LinearLayout(this);
        layout.setOrientation(LinearLayout.VERTICAL);
        layout.setPadding(48, 48, 48, 48);

        statusView = new TextView(this);
        statusView.setText(app != null ? app.activationWaitingText : getString(R.string.activation_waiting));
        layout.addView(statusView);

        Button runBtn = new Button(this);
        runBtn.setText("Start Script");
        runBtn.setOnClickListener(v -> {
            if (app != null && app.showFloatingBall && Settings.canDrawOverlays(this)) {
                startService(new Intent(this, FloatingBallService.class));
            }
            boolean ok = ActivationManager.startScript(this);
            statusView.setText(ok ? "Script running (" + ActivationManager.detectMode() + ")" : "Failed to start script");
        });
        layout.addView(runBtn);

        Button uiBtn = new Button(this);
        uiBtn.setText("Open WebUI");
        uiBtn.setOnClickListener(v -> startActivity(new Intent(this, WebUiActivity.class)));
        layout.addView(uiBtn);

        setContentView(layout);

        if (app != null && app.autoRun && ActivationManager.detectMode() != ActivationManager.Mode.NONE) {
            ActivationManager.startScript(this);
        }
    }
}
