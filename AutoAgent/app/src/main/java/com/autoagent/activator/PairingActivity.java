package com.autoagent.activator;

import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;
import android.text.InputType;
import android.view.Gravity;
import android.view.ViewGroup;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;

/**
 * 无线调试免电脑激活界面(纯原生控件,不引 appcompat)。
 * 流程:打开"无线调试"设置页 → 后台 mDNS 找配对服务 → 用户输配对码 → pair+tcpip+起 agent。
 */
public class PairingActivity extends Activity {
    private TextView status;
    private EditText codeInput;
    private volatile String pairHost;
    private volatile int pairPort;

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        LinearLayout root = new LinearLayout(this);
        root.setOrientation(LinearLayout.VERTICAL);
        int pad = dp(16);
        root.setPadding(pad, pad, pad, pad);

        TextView title = new TextView(this);
        title.setText("免电脑激活(无线调试)");
        title.setTextSize(18);
        root.addView(title);

        TextView tip = new TextView(this);
        tip.setText("\n步骤:\n1. 已为你打开「无线调试」——请打开它的开关\n2. 点「使用配对码配对设备」,记下弹出的 6 位配对码\n3. 把配对码填到下面,点「配对并激活」\n(首次系统可能弹「允许调试」,点允许)\n");
        root.addView(tip);

        status = new TextView(this);
        status.setText("正在搜索配对服务…(请先在设置里打开无线调试)");
        root.addView(status);

        codeInput = new EditText(this);
        codeInput.setHint("输入 6 位配对码");
        codeInput.setInputType(InputType.TYPE_CLASS_NUMBER);
        root.addView(codeInput);

        Button go = new Button(this);
        go.setText("配对并激活");
        go.setOnClickListener(v -> submit());
        root.addView(go);

        ScrollView sv = new ScrollView(this);
        sv.addView(root, new ViewGroup.LayoutParams(
                ViewGroup.LayoutParams.MATCH_PARENT, ViewGroup.LayoutParams.WRAP_CONTENT));
        setContentView(sv);

        openWirelessDebugSettings();
        discover();
    }

    private void openWirelessDebugSettings() {
        try {
            Intent i = new Intent("android.settings.APPLICATION_DEVELOPMENT_SETTINGS");
            i.putExtra(":settings:fragment_args_key", "toggle_adb_wireless"); // 直接定位无线调试
            i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
            startActivity(i);
        } catch (Exception ignored) {
        }
    }

    private void discover() {
        new Thread(() -> {
            for (int i = 0; i < 30 && pairHost == null; i++) {
                String hp = Activator.discoverPairing(this, 4000);
                if (hp != null) {
                    String[] a = hp.split(":");
                    pairHost = a[0];
                    pairPort = Integer.parseInt(a[1]);
                    setStatus("已找到配对服务 " + hp + ",请输入配对码");
                    return;
                }
            }
            if (pairHost == null) setStatus("没找到配对服务——请确认「无线调试」已打开、并点了「使用配对码配对设备」");
        }, "pair-discover").start();
    }

    private void submit() {
        String code = codeInput.getText().toString().trim();
        if (code.isEmpty()) {
            setStatus("请先输入配对码");
            return;
        }
        if (pairHost == null) {
            setStatus("还没找到配对服务,请确认无线调试已开");
            return;
        }
        setStatus("配对并激活中…");
        new Thread(() -> {
            boolean ok = Activator.wirelessActivate(this, pairHost, pairPort, code, this::setStatus);
            setStatus(ok ? "✓ 激活成功!agent 已在后台运行,可返回。" : "激活失败,见上方原因,可重试。");
        }, "pair-activate").start();
    }

    private void setStatus(String s) {
        runOnUiThread(() -> status.setText(s));
    }

    private int dp(int v) {
        return (int) (v * getResources().getDisplayMetrics().density);
    }
}
