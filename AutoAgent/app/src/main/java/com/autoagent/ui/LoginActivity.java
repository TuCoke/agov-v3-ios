package com.autoagent.ui;

import android.app.Activity;
import android.content.Intent;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.text.TextUtils;
import android.view.View;
import android.widget.Button;
import android.widget.EditText;
import android.widget.TextView;
import android.widget.Toast;

import com.autoagent.Config;
import com.autoagent.R;
import com.autoagent.net.ApiClient;

/**
 * 登录页：一张卡密进来。
 *
 * 【为什么不用账号密码】服务端的 /api/* 既认会话 id 也认卡密（authTenant 里两条路），
 * 而 agent 连 /agent 用的必须是卡密。既然设备接入一定要卡密，登录就只用卡密，
 * 少维护一套账号密码流程。
 */
public class LoginActivity extends Activity {

    private final Handler main = new Handler(Looper.getMainLooper());
    private EditText edtCard;
    private Button btnLogin;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_login);

        edtCard = (EditText) findViewById(R.id.loginCard);
        btnLogin = (Button) findViewById(R.id.btnLogin);
        Button btnScan = (Button) findViewById(R.id.btnScan);
        TextView btnHelp = (TextView) findViewById(R.id.btnHelp);

        // 先读外部跳转参数，再决定是"直接进首页"还是"停在登录页"。
        // （顺序踩过：把 nav 判断放在"已登录就跳首页"之后，带 nav=onboard 启动时会先被
        //  跳去首页，永远到不了接入引导。）
        final Intent in = getIntent();
        final String nav = in == null ? null : in.getStringExtra("nav");
        final int step = in == null ? 1 : in.getIntExtra("step", 1);
        final int wantedTab = in == null ? 0 : in.getIntExtra("tab", 0);
        final boolean loggedIn = ApiClient.hasToken(this) && !ApiClient.base(this).isEmpty();

        if (loggedIn && "onboard".equals(nav)) {
            Intent i = new Intent(this, OnboardActivity.class);
            i.putExtra("step", step);
            startActivity(i);
            finish();
            return;
        }

        // 已经登录过就直接进首页；用户想换卡在「我的」里退出登录
        if (loggedIn) {
            goHome(wantedTab);
            return;
        }
        // 服务端地址还没配过：用默认公网地址（高级页可以改）
        if (TextUtils.isEmpty(Config.server(this))) {
            Config.setServer(this, "wss://frpc.api-y.cn/agent");
        }

        // 允许从外部预填卡密（am start --es card <32位>）。
        // 用途：售后远程带参拉起、装机自检、以后扫码/深链解析出来的卡密也走这里。
        String prefill = in == null ? null : in.getStringExtra("card");
        if (prefill != null && !prefill.trim().isEmpty()) {
            edtCard.setText(prefill.trim());
        }

        btnLogin.setOnClickListener(new View.OnClickListener() {
            @Override
            public void onClick(View v) { doLogin(wantedTab); }
        });

        // --ez auto true：带卡密直接提交（装机自检 / 售后远程拉起用，省一次手点）。
        // 只在有卡密时生效；没卡密照常等用户输入，不会自动做任何事。
        if (in != null && in.getBooleanExtra("auto", false) && !TextUtils.isEmpty(prefill)) {
            doLogin(wantedTab);
        }
        btnScan.setOnClickListener(new View.OnClickListener() {
            @Override
            public void onClick(View v) {
                Toast.makeText(LoginActivity.this, "扫码功能即将支持：先用粘贴卡密", Toast.LENGTH_SHORT).show();
            }
        });
        btnHelp.setOnClickListener(new View.OnClickListener() {
            @Override
            public void onClick(View v) {
                Toast.makeText(LoginActivity.this, "请联系给你卡密的服务商", Toast.LENGTH_SHORT).show();
            }
        });
    }

    private void doLogin(final int wantedTab) {
        final String card = edtCard.getText().toString().trim();
        if (card.isEmpty()) {
            Toast.makeText(this, "先填卡密", Toast.LENGTH_SHORT).show();
            return;
        }
        btnLogin.setEnabled(false);
        btnLogin.setText("正在校验…");
        new Thread(new Runnable() {
            @Override
            public void run() {
                Config.setToken(LoginActivity.this, card);
                String err = null;
                final ApiClient.Me[] me = new ApiClient.Me[1];
                try {
                    me[0] = ApiClient.me(LoginActivity.this);
                } catch (Exception e) {
                    err = e.getMessage();
                }
                final String ferr = err;
                main.post(new Runnable() {
                    @Override
                    public void run() {
                        btnLogin.setEnabled(true);
                        btnLogin.setText("开始使用");
                        if (ferr != null) {
                            // 校验失败把卡密留在这儿，用户可以改了重试
                            Toast.makeText(LoginActivity.this, "登录失败：" + ferr, Toast.LENGTH_LONG).show();
                            return;
                        }
                        Config.setAccount(LoginActivity.this,
                                me[0] == null ? "" : me[0].name,
                                me[0] == null ? "" : me[0].roleName);
                        goHome(wantedTab);
                    }
                });
            }
        }).start();
    }

    /** 进首页；tab>0 时停在指定 tab（1 设备 / 2 任务 / 3 我的）。 */
    private void goHome(int tab) {
        Intent i = new Intent(this, HomeActivity.class);
        if (tab > 0) i.putExtra("tab", tab);
        startActivity(i);
        finish();
    }
}
