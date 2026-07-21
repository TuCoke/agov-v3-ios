package com.autoagent;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.provider.Settings;
import android.widget.Button;
import android.widget.CheckBox;
import android.widget.EditText;
import android.widget.TextView;
import android.widget.Toast;

import com.autoagent.overlay.OverlayService;

/** 配置 + 启停 + 状态。壳的门面。 */
public class MainActivity extends Activity {
    private EditText etServer, etToken, etDevice;
    private CheckBox cbKeep, cbAuto;
    private TextView tvStatus;

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        setContentView(R.layout.activity_main);
        etServer = findViewById(R.id.etServer);
        etToken = findViewById(R.id.etToken);
        etDevice = findViewById(R.id.etDevice);
        cbKeep = findViewById(R.id.cbKeep);
        cbAuto = findViewById(R.id.cbAuto);
        tvStatus = findViewById(R.id.tvStatus);

        etServer.setText(Config.server(this));
        etToken.setText(Config.token(this));
        etDevice.setText(Config.deviceId(this));
        cbKeep.setChecked(Config.keepAlive(this));
        cbAuto.setChecked(Config.autoStart(this));

        ((Button) findViewById(R.id.btnStart)).setOnClickListener(v -> start());
        ((Button) findViewById(R.id.btnStop)).setOnClickListener(v -> stop());
        ((Button) findViewById(R.id.btnOverlay)).setOnClickListener(v -> {
            ensureOverlay();
            startService(new Intent(this, OverlayService.class));
        });
        ((Button) findViewById(R.id.btnRefresh)).setOnClickListener(v -> refresh());

        refresh();
    }

    private void saveCfg() {
        Config.save(this,
                etServer.getText().toString(), etToken.getText().toString(),
                etDevice.getText().toString(), cbAuto.isChecked(), cbKeep.isChecked());
    }

    private void start() {
        if (etServer.getText().toString().trim().isEmpty()) { toast("先填服务端地址"); return; }
        saveCfg();
        ensureOverlay();
        AgentService.startSelf(this);
        startService(new Intent(this, OverlayService.class));
        toast("已启动(部署+拉起 agent)");
        tvStatus.postDelayed(this::refresh, 2500);
    }

    private void stop() {
        AgentService.stopAll(this);
        stopService(new Intent(this, OverlayService.class));
        toast("已停止");
        tvStatus.postDelayed(this::refresh, 1500);
    }

    /** 悬浮窗权限:root 下 selfGrant 已授;没授就跳系统授权页(引导)。 */
    private void ensureOverlay() {
        if (Build.VERSION.SDK_INT >= 23 && !Settings.canDrawOverlays(this)) {
            try {
                startActivity(new Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION,
                        Uri.parse("package:" + getPackageName())));
            } catch (Exception ignored) {}
        }
    }

    private void refresh() {
        new Thread(() -> {
            boolean root = Shell.hasRoot();
            boolean running = AgentLauncher.running();
            String s = "root:   " + (root ? "有" : "无(需 root 或后续无线调试)") + "\n"
                    + "agent:  " + (running ? "运行中" : "未运行") + "\n"
                    + "server: " + Config.server(this) + "\n"
                    + "设备:   " + (Config.deviceId(this).isEmpty() ? "(默认序列号)" : Config.deviceId(this)) + "\n"
                    + "abi:    " + AgentDeployer.deviceAbi();
            runOnUiThread(() -> tvStatus.setText(s));
        }).start();
    }

    private void toast(String m) { Toast.makeText(this, m, Toast.LENGTH_SHORT).show(); }
}
