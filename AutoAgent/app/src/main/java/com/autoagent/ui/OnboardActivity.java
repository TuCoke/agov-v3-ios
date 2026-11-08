package com.autoagent.ui;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.provider.Settings;
import android.text.TextUtils;
import android.view.View;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ProgressBar;
import android.widget.TextView;
import android.widget.Toast;

import com.autoagent.R;
import com.autoagent.activator.Activator;
import com.autoagent.a11y.PairCodeService;

/**
 * 接入引导：三步。
 *
 * 第 1 步讲清楚为什么；第 2 步把人送到开发者选项 / USB 调试；
 * 第 3 步配对 —— 优先让无障碍在后台读码（用户停在设置页不用动），
 * 读不到再手输。
 *
 * 【为什么不做一个"开始配对"按钮直接跳设置再跳回来】
 * 真机实测：切到别的 App，Settings 会 onStop，配对会话当场作废（连上去几毫秒被拒）。
 * 所以配对这件事必须"人不动、我们读" —— 这就是无障碍服务的用处。
 */
public class OnboardActivity extends Activity implements PairCodeService.Bridge {

    private final Handler main = new Handler(Looper.getMainLooper());
    private LinearLayout step1, step2, step3, pairBox;
    private TextView num1, num2, txtPairMsg, txtPairTag;
    private ProgressBar pairBar;
    private EditText edtCode;
    private Button btnPair;
    /** 第 3 步的自动连接只试一次：用户手动点"配对"之后不要再被后台检查覆盖状态。 */
    private boolean autoTried;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_onboard);

        step1 = (LinearLayout) findViewById(R.id.step1);
        step2 = (LinearLayout) findViewById(R.id.step2);
        step3 = (LinearLayout) findViewById(R.id.step3);
        pairBox = (LinearLayout) findViewById(R.id.pairBox);
        num1 = (TextView) findViewById(R.id.num1);
        num2 = (TextView) findViewById(R.id.num2);
        txtPairMsg = (TextView) findViewById(R.id.txtPairMsg);
        txtPairTag = (TextView) findViewById(R.id.txtPairTag);
        pairBar = (ProgressBar) findViewById(R.id.pairBar);
        edtCode = (EditText) findViewById(R.id.edtCode);
        btnPair = (Button) findViewById(R.id.btnPair);

        Button back = (Button) findViewById(R.id.onbBack);
        back.setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { finish(); }
        });

        findViewById(R.id.btnStartSetup).setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { showStep(2); }
        });
        findViewById(R.id.btnSkip).setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { goHome(); }
        });
        findViewById(R.id.btnOpenDev).setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { openDevOptions(); }
        });
        findViewById(R.id.btnOpenUsb).setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { openDevOptions(); }
        });
        findViewById(R.id.btnStep2Next).setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { showStep(3); }
        });
        findViewById(R.id.btnStep2Cant).setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { showStep(3); }
        });
        findViewById(R.id.btnA11y).setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { openAccessibility(); }
        });
        findViewById(R.id.btnOpenWireless).setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { openWireless(); }
        });
        findViewById(R.id.btnStep3Later).setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { goHome(); }
        });
        btnPair.setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) {
                String code = edtCode.getText().toString().trim();
                if (code.length() != 6) {
                    Toast.makeText(OnboardActivity.this, "请输入 6 位数字", Toast.LENGTH_SHORT).show();
                    return;
                }
                startPair(code);
            }
        });

        showStep(1);

        // 允许外部指定起始步骤（am start --ei step 3）：装机自检/售后引导时不用手点。
        int step = getIntent() == null ? 1 : getIntent().getIntExtra("step", 1);
        if (step < 1 || step > 3) step = 1;
        showStep(step);
    }

    @Override
    protected void onResume() {
        super.onResume();
        PairCodeService.setBridge(this);
        if (PairCodeService.isRunning()) {
            setA11yButton(true);
        }
        // 轮询服务里的配对进度：真机流程是"人在设置页看码、我们的 Activity 在后台"，
        // 配对由无障碍服务自己发起，界面只负责把进度显示出来。
        main.post(pollPairStatus);
    }

    private final Runnable pollPairStatus = new Runnable() {
        @Override
        public void run() {
            String s = PairCodeService.status();
            if (s != null && !s.isEmpty() && step3 != null && step3.getVisibility() == View.VISIBLE) {
                pairBox.setVisibility(View.VISIBLE);
                txtPairMsg.setText(s);
                if (s.startsWith("已连接")) {
                    pairBar.setProgress(100);
                    txtPairTag.setText("已就绪");
                    edtCode.setVisibility(View.GONE);
                    btnPair.setText("完成");
                    btnPair.setEnabled(true);
                    btnPair.setOnClickListener(new View.OnClickListener() {
                        @Override public void onClick(View v) { goHome(); }
                    });
                } else if (s.startsWith("配对失败")) {
                    pairBar.setProgress(0);
                    txtPairTag.setText("失败");
                    btnPair.setEnabled(true);
                    btnPair.setText("重试");
                } else {
                    pairBar.setProgress(60);
                    txtPairTag.setText("进行中");
                }
            }
            main.postDelayed(this, 1000);
        }
    };

    @Override
    protected void onPause() {
        super.onPause();
        PairCodeService.setBridge(null);
        main.removeCallbacks(pollPairStatus);
    }

    private void showStep(int n) {
        step1.setVisibility(n == 1 ? View.VISIBLE : View.GONE);
        step2.setVisibility(n == 2 ? View.VISIBLE : View.GONE);
        step3.setVisibility(n == 3 ? View.VISIBLE : View.GONE);
        if (n >= 2) markDone(num1);
        if (n >= 3) markDone(num2);
        if (n == 3) tryAutoConnect();
    }

    /**
     * 进第 3 步先试"自动连接"，成功就完全不出现配对码输入框。
     *
     * 【为什么必须先试这个】配对码是**一次性**的：配过一次之后，设备已经把我们的公钥记进
     * adb_keys，之后直接用证书连就行（root 机器更是连配对都不需要）。
     * 一上来就摆一个"输入 6 位码"的框，会让已经配对过的用户以为"又要配一次" ——
     * 那不是协议要求，是我们界面没先试。
     *
     * 这个检查放在后台线程：tryAuto 里会走 su 或 adb 连接，都可能要几秒。
     */
    private void tryAutoConnect() {
        if (autoTried) return;
        autoTried = true;

        pairBox.setVisibility(View.VISIBLE);
        txtPairMsg.setText("正在检查是否已经配对过…");
        txtPairTag.setText("检测中");
        pairBar.setProgress(10);

        new Thread(new Runnable() {
            @Override
            public void run() {
                final String via = Activator.tryAuto(OnboardActivity.this, new Activator.Log() {
                    @Override
                    public void log(final String s) {
                        main.post(new Runnable() {
                            @Override public void run() { txtPairMsg.setText(s); }
                        });
                    }
                });
                main.post(new Runnable() {
                    @Override
                    public void run() {
                        if (via != null) {
                            pairBar.setProgress(100);
                            txtPairMsg.setText("已自动连接（" + via + "），不需要配对码");
                            txtPairTag.setText("已就绪");
                            edtCode.setVisibility(View.GONE);
                            btnPair.setText("完成");
                            btnPair.setOnClickListener(new View.OnClickListener() {
                                @Override public void onClick(View v) { goHome(); }
                            });
                        } else {
                            pairBar.setProgress(0);
                            txtPairMsg.setText("没检测到已配对的连接。需要配对一次（只需一次，以后都自动连）");
                            txtPairTag.setText("待配对");
                        }
                    }
                });
            }
        }).start();
    }

    private void markDone(TextView num) {
        num.setText("✓");
        num.setTextColor(getResources().getColor(R.color.dkGreen));
        num.setBackgroundColor(getResources().getColor(R.color.dkGreenBg));
    }

    private void setA11yButton(boolean on) {
        Button b = (Button) findViewById(R.id.btnA11y);
        if (b != null) b.setText(on ? "① 无障碍已开启（会自动读码）" : "① 授权无障碍（自动读码）");
    }

    // ---------------- 跳系统设置 ----------------

    private void openDevOptions() {
        try {
            startActivity(new Intent(Settings.ACTION_APPLICATION_DEVELOPMENT_SETTINGS));
        } catch (Exception e) {
            try {
                startActivity(new Intent(Settings.ACTION_SETTINGS));
            } catch (Exception ignored) {
                Toast.makeText(this, "打不开设置，请手动进入", Toast.LENGTH_SHORT).show();
            }
        }
    }

    private void openAccessibility() {
        try {
            startActivity(new Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS));
            Toast.makeText(this, "在列表里找到「AutoAgent 配对助手」并打开", Toast.LENGTH_LONG).show();
        } catch (Exception e) {
            Toast.makeText(this, "打不开无障碍设置", Toast.LENGTH_SHORT).show();
        }
    }

    private void openWireless() {
        // 各家 ROM 无线调试页的 Action 不一致，先试标准的，失败就退到开发者选项
        try {
            startActivity(new Intent("android.settings.WIRELESS_DEBUGGING_SETTINGS"));
        } catch (Exception e) {
            openDevOptions();
            Toast.makeText(this, "在开发者选项里找「无线调试」", Toast.LENGTH_LONG).show();
        }
    }

    // ---------------- 配对 ----------------

    @Override
    public void onCode(String code, String hostPort) {
        if (code == null) return;
        edtCode.setText(code);
        Toast.makeText(this, "已读到配对码 " + code + "，正在配对…", Toast.LENGTH_SHORT).show();
        startPair(code);
    }

    @Override
    public void onSeen(boolean codeFound, boolean portFound) {
        // 只更新提示，不打扰用户
        if (step3.getVisibility() == View.VISIBLE && codeFound) {
            txtPairMsg.setText("已看到配对码，正在配对…");
        }
    }

    private void startPair(final String code) {
        pairBox.setVisibility(View.VISIBLE);
        pairBar.setProgress(8);
        txtPairMsg.setText("配对中…");
        txtPairTag.setText("进行中");
        btnPair.setEnabled(false);
        btnPair.setText("配对中…");

        new Thread(new Runnable() {
            @Override
            public void run() {
                final boolean ok = Activator.wirelessPairAndActivate(OnboardActivity.this, code,
                        new Activator.Log() {
                            @Override
                            public void log(final String s) {
                                main.post(new Runnable() {
                                    @Override
                                    public void run() {
                                        txtPairMsg.setText(s);
                                        int p = pairBar.getProgress();
                                        pairBar.setProgress(Math.min(92, p + 12));
                                    }
                                });
                            }
                        });
                main.post(new Runnable() {
                    @Override
                    public void run() {
                        btnPair.setEnabled(true);
                        btnPair.setText("配对");
                        if (ok) {
                            pairBar.setProgress(100);
                            txtPairMsg.setText("已连接，本机引擎已启动");
                            txtPairTag.setText("已就绪");
                            btnPair.setText("完成");
                            btnPair.setOnClickListener(new View.OnClickListener() {
                                @Override public void onClick(View v) { goHome(); }
                            });
                        } else {
                            pairBar.setProgress(0);
                            txtPairMsg.setText("没配上。检查：① 配对框还开着 ② 码是 6 位 ③ 无线调试已打开");
                            txtPairTag.setText("失败");
                        }
                    }
                });
            }
        }).start();
    }

    private void goHome() {
        startActivity(new Intent(this, HomeActivity.class));
        finish();
    }
}
