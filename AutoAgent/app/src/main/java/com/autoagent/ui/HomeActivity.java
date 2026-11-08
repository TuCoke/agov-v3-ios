package com.autoagent.ui;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.DialogInterface;
import android.content.Intent;
import android.graphics.Color;
import android.graphics.drawable.GradientDrawable;
import android.os.Bundle;
import android.os.Handler;
import android.os.Looper;
import android.view.Gravity;
import android.view.View;
import android.widget.Button;
import android.widget.LinearLayout;
import android.widget.TextView;
import android.widget.Toast;

import com.autoagent.AgentLauncher;
import com.autoagent.Config;
import com.autoagent.MainActivity;
import com.autoagent.R;
import com.autoagent.net.ApiClient;

import java.util.ArrayList;
import java.util.List;

/**
 * 首页外壳：四个 tab 的内容在代码里生成。
 *
 * 【为什么内容用代码生成】设备、任务、最近都是变长列表，XML 写死要四份布局再逐个清空；
 * 这里只留一个容器，按当前 tab 往里塞行。样式集中在下面几个 helper 里，改配色只改一处。
 */
public class HomeActivity extends Activity {

    private static final int TAB_HOME = 0, TAB_DEVICES = 1, TAB_TASKS = 2, TAB_ME = 3;

    private final Handler main = new Handler(Looper.getMainLooper());
    private LinearLayout content;
    private TextView txtTitle, txtAccount;
    private TextView tabHome, tabDevices, tabTasks, tabMe;
    private int tab = TAB_HOME;

    private ApiClient.Me me;
    private List<ApiClient.Device> devices = new ArrayList<ApiClient.Device>();
    private List<ApiClient.Template> templates = new ArrayList<ApiClient.Template>();
    private String loadError = "";

    /**
     * 引擎是否在跑。**只在工作线程里算，一次都不在主线程调**。
     *
     * 【为什么单独存一个字段】AgentLauncher.running() 里会走 priv()：没 root 时它要连
     * 127.0.0.1:5555 发 pgrep，那是网络往返，可能要几秒。原来直接在 renderHome 里调，
     * 首屏就卡在那儿 —— 真机表现是"只画出一个卡片头，其余什么都没有"。
     */
    private boolean engineRunning;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_home);

        content = (LinearLayout) findViewById(R.id.content);
        txtTitle = (TextView) findViewById(R.id.txtTitle);
        txtAccount = (TextView) findViewById(R.id.txtAccount);
        tabHome = (TextView) findViewById(R.id.tabHome);
        tabDevices = (TextView) findViewById(R.id.tabDevices);
        tabTasks = (TextView) findViewById(R.id.tabTasks);
        tabMe = (TextView) findViewById(R.id.tabMe);

        tabHome.setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { switchTab(TAB_HOME); }
        });
        tabDevices.setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { switchTab(TAB_DEVICES); }
        });
        tabTasks.setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { switchTab(TAB_TASKS); }
        });
        tabMe.setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { switchTab(TAB_ME); }
        });

        // 允许从外部指定初始 tab（am start --ei tab 2）。
        // 用途有两个：装机自检时不用手点就能看某一屏；以后通知点进来也能直达对应页。
        int start = getIntent() == null ? 0 : getIntent().getIntExtra("tab", TAB_HOME);
        if (start < TAB_HOME || start > TAB_ME) start = TAB_HOME;
        tab = start;
    }

    @Override
    protected void onResume() {
        super.onResume();
        if (!ApiClient.hasToken(this)) {
            startActivity(new Intent(this, LoginActivity.class));
            finish();
            return;
        }
        loadAndRender();
    }

    // ---------------- 数据 ----------------

    private void loadAndRender() {
        new Thread(new Runnable() {
            @Override
            public void run() {
                String err = "";
                // 引擎状态也在这里取：它内部可能走 adb 连接（几秒），绝不能放主线程
                boolean running = false;
                try { running = AgentLauncher.running(HomeActivity.this); } catch (Throwable ignored) {}
                ApiClient.Me m = null;
                List<ApiClient.Device> ds = new ArrayList<ApiClient.Device>();
                List<ApiClient.Template> ts = new ArrayList<ApiClient.Template>();
                try {
                    m = ApiClient.me(HomeActivity.this);
                    ds = ApiClient.devices(HomeActivity.this);
                    ts = ApiClient.templates(HomeActivity.this);
                } catch (Exception e) {
                    err = e.getMessage();
                }
                final ApiClient.Me fm = m;
                final List<ApiClient.Device> fds = ds;
                final List<ApiClient.Template> fts = ts;
                final String ferr = err;
                final boolean frunning = running;
                main.post(new Runnable() {
                    @Override
                    public void run() {
                        engineRunning = frunning;
                        me = fm;
                        devices = fds;
                        templates = fts;
                        loadError = ferr;
                        render();
                    }
                });
            }
        }).start();
    }

    private void switchTab(int which) {
        tab = which;
        render();
    }

    private void render() {
        txtAccount.setText(me == null || me.name.isEmpty() ? "未登录" : me.name);
        int dim = getResources().getColor(R.color.dkDim);
        int green = getResources().getColor(R.color.dkGreen);
        tabHome.setTextColor(tab == TAB_HOME ? green : dim);
        tabDevices.setTextColor(tab == TAB_DEVICES ? green : dim);
        tabTasks.setTextColor(tab == TAB_TASKS ? green : dim);
        tabMe.setTextColor(tab == TAB_ME ? green : dim);

        txtTitle.setText(tab == TAB_HOME ? "AutoAgent" : tab == TAB_DEVICES ? "设备"
                : tab == TAB_TASKS ? "任务" : "我的");

        content.removeAllViews();
        if (!loadError.isEmpty()) {
            content.addView(banner("连不上服务端：" + loadError, R.color.dkAmber));
        }
        // 【渲染整体兜住】任何一个 tab 的渲染异常都不该让界面停在半截：
        // 把异常原文打出来，比"只画了半个卡片"好排查得多（调试期真踩过）。
        try {
            switch (tab) {
                case TAB_HOME: renderHome(); break;
                case TAB_DEVICES: renderDevices(); break;
                case TAB_TASKS: renderTasks(); break;
                default: renderMe(); break;
            }
        } catch (Throwable t) {
            content.addView(banner("界面渲染失败：" + t, R.color.dkRed));
        }
    }

    // ---------------- 首页 tab ----------------

    private void renderHome() {
        // 明确给 content 一个"从顶部开始、按内容撑高"的约束。
        // 真机上踩过：往 content 里塞 view 时如果父容器按屏幕高度测量（fillViewport），
        // 第一张卡片会被拉成整屏高 —— 表现是"卡片头孤零零地垂直居中，别的什么都没有"。
        content.setGravity(Gravity.TOP);

        boolean running = engineRunning;   // 已由工作线程算好，这里不碰设备
        LinearLayout card = card();

        LinearLayout head = new LinearLayout(this);
        head.setOrientation(LinearLayout.HORIZONTAL);
        head.setGravity(Gravity.CENTER_VERTICAL);
        head.addView(dot(running ? R.color.dkGreen : R.color.dkDim2));
        // 用"标题占满剩余宽度"代替空 View 撑开：空 View 在横向 LinearLayout 里
        // 高度会被父容器的测量方式带歪（就是上面那个整屏卡片）。
        head.addView(text("  这台手机", 15, R.color.dkText, true),
                new LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f));
        head.addView(pill(running ? "运行中" : "未运行", running ? R.color.dkGreen : R.color.dkDim2));
        card.addView(head, new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT));

        card.addView(dim("内核 " + kernelVersion() + " · 服务端 " + Config.server(this)));
        if (me != null) {
            card.addView(dim("剩余设备名额 " + Math.max(0, me.maxDevices - me.usedSlots)
                    + " / " + me.maxDevices));
        }

        LinearLayout btns = new LinearLayout(this);
        btns.setOrientation(LinearLayout.HORIZONTAL);
        LinearLayout.LayoutParams bp = new LinearLayout.LayoutParams(0,
                LinearLayout.LayoutParams.WRAP_CONTENT, 1f);
        bp.rightMargin = dp(8);
        Button btnStop = ghostButton(running ? "停止引擎" : "启动引擎");
        btnStop.setLayoutParams(bp);
        btnStop.setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { toggleEngine(); }
        });
        Button btnRefresh = ghostButton("刷新状态");
        btnRefresh.setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { loadAndRender(); }
        });
        btns.addView(btnStop);
        btns.addView(btnRefresh);
        card.addView(btns);
        content.addView(card);

        // 设备（前 3）
        if (!devices.isEmpty()) {
            LinearLayout devCard = card();
            devCard.addView(text("设备", 14, R.color.dkText, true));
            int n = Math.min(3, devices.size());
            for (int i = 0; i < n; i++) devCard.addView(deviceRow(devices.get(i), false));
            devCard.addView(linkRow("全部设备 →", new View.OnClickListener() {
                @Override public void onClick(View v) { switchTab(TAB_DEVICES); }
            }));
            content.addView(devCard);
        }

        // 快速任务（前 2）
        if (!templates.isEmpty()) {
            LinearLayout tCard = card();
            tCard.addView(text("快速任务", 14, R.color.dkText, true));
            int n = Math.min(2, templates.size());
            for (int i = 0; i < n; i++) tCard.addView(templateRow(templates.get(i)));
            tCard.addView(linkRow("更多 →", new View.OnClickListener() {
                @Override public void onClick(View v) { switchTab(TAB_TASKS); }
            }));
            content.addView(tCard);
        }

        if (devices.isEmpty() && templates.isEmpty() && loadError.isEmpty()) {
            content.addView(banner("还没有设备。先完成「接入这台手机」。", R.color.dkDim));
            content.addView(primaryButton("接入这台手机", new View.OnClickListener() {
                @Override public void onClick(View v) {
                    startActivity(new Intent(HomeActivity.this, OnboardActivity.class));
                }
            }));
        }
    }

    private void toggleEngine() {
        boolean running = engineRunning;   // 同上：不在这条主线程路径上查设备
        if (running) {
            // 停止靠"闸":写下来之后 agent 自己退出（见 Config.paused 的注释）
            Config.setPaused(this, true);
            AgentLauncher.stop(this);
            Toast.makeText(this, "已停止（闸已落下）", Toast.LENGTH_SHORT).show();
            main.postDelayed(new Runnable() {
                @Override public void run() { loadAndRender(); }
            }, 1200);
            return;
        }
        Config.setPaused(this, false);
        Toast.makeText(this, "正在启动…", Toast.LENGTH_SHORT).show();
        new Thread(new Runnable() {
            @Override
            public void run() {
                final boolean ok = AgentLauncher.start(HomeActivity.this);
                main.post(new Runnable() {
                    @Override
                    public void run() {
                        if (!ok) {
                            Toast.makeText(HomeActivity.this,
                                    "启动失败：还没有接入权限（没有 root，也没配对过）", Toast.LENGTH_LONG).show();
                        }
                        loadAndRender();   // 重新拉状态，running 由工作线程算
                    }
                });
            }
        }).start();
    }

    // ---------------- 设备 tab ----------------

    private void renderDevices() {
        if (devices.isEmpty()) {
            content.addView(banner("这个账号下还没有设备", R.color.dkDim));
            return;
        }
        LinearLayout card = card();
        for (int i = 0; i < devices.size(); i++) card.addView(deviceRow(devices.get(i), true));
        content.addView(card);

        content.addView(dim("离线设备会排队等上线；正在被别的任务占用的设备会等它跑完。"));
        content.addView(primaryButton("给设备发任务", new View.OnClickListener() {
            @Override public void onClick(View v) { switchTab(TAB_TASKS); }
        }));
    }

    private View deviceRow(final ApiClient.Device d, boolean clickable) {
        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.setGravity(Gravity.CENTER_VERTICAL);
        row.setPadding(0, dp(10), 0, dp(10));
        long ageMin = (System.currentTimeMillis() / 1000 - d.updatedAt) / 60;
        boolean active = ageMin < 5;
        row.addView(dot(active ? R.color.dkGreen : R.color.dkDim2));

        LinearLayout col = new LinearLayout(this);
        col.setOrientation(LinearLayout.VERTICAL);
        LinearLayout.LayoutParams cp = new LinearLayout.LayoutParams(0,
                LinearLayout.LayoutParams.WRAP_CONTENT, 1f);
        cp.leftMargin = dp(10);
        col.setLayoutParams(cp);
        col.addView(text(d.name, 14, R.color.dkText, false));
        String sub = d.id;
        if (d.model != null && !d.model.isEmpty() && !d.name.contains(d.model)) sub = d.model + " · " + d.id;
        sub += ageMin < 1 ? " · 刚刚活跃" : (" · " + ageMin + " 分钟前活跃");
        col.addView(dim(sub));
        row.addView(col);

        if (clickable) {
            row.addView(pill(active ? "在线" : "离线", active ? R.color.dkGreen : R.color.dkDim2));
        }
        return row;
    }

    // ---------------- 任务 tab ----------------

    private void renderTasks() {
        if (templates.isEmpty()) {
            content.addView(banner("服务端没有可用的内置模板（或没启用 JS 执行器）", R.color.dkDim));
            return;
        }
        content.addView(dim("平台维护的固定模板，只能填参数，不能改脚本"));
        for (int i = 0; i < templates.size(); i++) {
            LinearLayout card = card();
            card.addView(text(templates.get(i).name, 14.5f, R.color.dkText, true));
            card.addView(dim(templates.get(i).description));
            card.addView(dim("版本 " + templates.get(i).version + " · 最长 "
                    + templates.get(i).timeoutSec + " 秒"));
            final ApiClient.Template t = templates.get(i);
            card.addView(primaryButton("选择设备并运行", new View.OnClickListener() {
                @Override public void onClick(View v) { pickDeviceAndRun(t); }
            }));
            content.addView(card);
        }
    }

    private void pickDeviceAndRun(final ApiClient.Template t) {
        if (devices.isEmpty()) {
            Toast.makeText(this, "还没有设备可用", Toast.LENGTH_SHORT).show();
            return;
        }
        final String[] names = new String[devices.size()];
        for (int i = 0; i < devices.size(); i++) names[i] = devices.get(i).name;
        new AlertDialog.Builder(this)
                .setTitle("选择执行设备")
                .setItems(names, new DialogInterface.OnClickListener() {
                    @Override
                    public void onClick(DialogInterface dialog, int which) {
                        runTask(t, devices.get(which));
                    }
                })
                .setNegativeButton("取消", null)
                .show();
    }

    private void runTask(final ApiClient.Template t, final ApiClient.Device d) {
        Toast.makeText(this, "已提交给「" + d.name + "」", Toast.LENGTH_SHORT).show();
        new Thread(new Runnable() {
            @Override
            public void run() {
                String msg;
                try {
                    String batch = ApiClient.dispatch(HomeActivity.this, t, d.id);
                    msg = batch.isEmpty() ? "已预约（设备忙时会排队）" : "已预约批次 " + batch;
                } catch (Exception e) {
                    msg = "提交失败：" + e.getMessage();
                }
                final String fmsg = msg;
                main.post(new Runnable() {
                    @Override
                    public void run() {
                        Toast.makeText(HomeActivity.this, fmsg, Toast.LENGTH_LONG).show();
                    }
                });
            }
        }).start();
    }

    private View templateRow(final ApiClient.Template t) {
        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.setGravity(Gravity.CENTER_VERTICAL);
        row.setPadding(0, dp(10), 0, dp(10));
        LinearLayout col = new LinearLayout(this);
        col.setOrientation(LinearLayout.VERTICAL);
        LinearLayout.LayoutParams cp = new LinearLayout.LayoutParams(0,
                LinearLayout.LayoutParams.WRAP_CONTENT, 1f);
        col.setLayoutParams(cp);
        col.addView(text(t.name, 14, R.color.dkText, false));
        col.addView(dim("只读模板 · " + t.version));
        row.addView(col);
        Button run = ghostButton("运行");
        run.setOnClickListener(new View.OnClickListener() {
            @Override public void onClick(View v) { pickDeviceAndRun(t); }
        });
        row.addView(run);
        return row;
    }

    // ---------------- 我的 tab ----------------

    private void renderMe() {
        LinearLayout card = card();
        card.addView(text(me == null ? "未登录" : me.name, 15, R.color.dkText, true));
        if (me != null) {
            card.addView(dim(me.roleName + " · 设备 " + me.usedSlots + " / " + me.maxDevices));
            if (me.expiresAt > 0) {
                java.text.SimpleDateFormat f = new java.text.SimpleDateFormat("yyyy-MM-dd");
                card.addView(dim("到期：" + f.format(new java.util.Date(me.expiresAt * 1000L))));
            }
        }
        content.addView(card);

        LinearLayout list = card();
        list.addView(linkRow("本机接入（重新配对 / 诊断）", new View.OnClickListener() {
            @Override public void onClick(View v) {
                startActivity(new Intent(HomeActivity.this, OnboardActivity.class));
            }
        }));
        list.addView(linkRow("高级：服务器地址 / 设备名 / 停止内核", new View.OnClickListener() {
            @Override public void onClick(View v) {
                startActivity(new Intent(HomeActivity.this, MainActivity.class));
            }
        }));
        list.addView(linkRow("退出登录（清掉卡密）", new View.OnClickListener() {
            @Override public void onClick(View v) { logout(); }
        }));
        content.addView(list);

        // 保活 / 自启
        LinearLayout sw = card();
        sw.addView(switchRow("开机自启", Config.autoStart(this), new Toggle() {
            @Override public void set(boolean on) { Config.setAutoStart(HomeActivity.this, on); }
        }));
        sw.addView(switchRow("后台保活", Config.keepAlive(this), new Toggle() {
            @Override public void set(boolean on) { Config.setKeepAlive(HomeActivity.this, on); }
        }));
        content.addView(sw);
    }

    private interface Toggle { void set(boolean on); }

    private View switchRow(String label, boolean checked, final Toggle t) {
        LinearLayout row = new LinearLayout(this);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.setGravity(Gravity.CENTER_VERTICAL);
        row.setPadding(0, dp(12), 0, dp(12));
        row.addView(text(label, 14, R.color.dkText, false), new LinearLayout.LayoutParams(0,
                LinearLayout.LayoutParams.WRAP_CONTENT, 1f));
        final Button b = ghostButton(checked ? "已开启" : "已关闭");
        b.setOnClickListener(new View.OnClickListener() {
            @Override
            public void onClick(View v) {
                boolean now = !"已开启".equals(b.getText().toString());
                b.setText(now ? "已开启" : "已关闭");
                t.set(now);
            }
        });
        row.addView(b);
        return row;
    }

    private void logout() {
        Config.setToken(this, "");
        Config.setAccount(this, "", "");
        startActivity(new Intent(this, LoginActivity.class));
        finish();
    }

    // ---------------- 小工具 ----------------

    private String kernelVersion() {
        String v = Config.kernelVersion(this);
        return v == null || v.isEmpty() ? "未知" : v;
    }

    private int dp(int v) {
        return (int) (v * getResources().getDisplayMetrics().density + 0.5f);
    }

    private LinearLayout card() {
        LinearLayout l = new LinearLayout(this);
        l.setOrientation(LinearLayout.VERTICAL);
        GradientDrawable bg = new GradientDrawable();
        bg.setColor(getResources().getColor(R.color.dkCard));
        bg.setCornerRadius(dp(14));
        l.setBackground(bg);
        l.setPadding(dp(14), dp(14), dp(14), dp(14));
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT);
        lp.bottomMargin = dp(12);
        l.setLayoutParams(lp);
        return l;
    }

    private View dot(int colorRes) {
        View v = new View(this);
        GradientDrawable g = new GradientDrawable();
        g.setShape(GradientDrawable.OVAL);
        g.setColor(getResources().getColor(colorRes));
        v.setBackground(g);
        v.setLayoutParams(new LinearLayout.LayoutParams(dp(8), dp(8)));
        return v;
    }

    private TextView text(String s, float size, int colorRes, boolean bold) {
        TextView t = new TextView(this);
        t.setText(s);
        t.setTextSize(size);
        t.setTextColor(getResources().getColor(colorRes));
        if (bold) t.setTypeface(null, android.graphics.Typeface.BOLD);
        return t;
    }

    private TextView dim(String s) {
        TextView t = text(s == null ? "" : s, 12.5f, R.color.dkDim, false);
        t.setPadding(0, dp(4), 0, 0);
        t.setLineSpacing(dp(2), 1f);
        return t;
    }

    private TextView pill(String s, int colorRes) {
        TextView t = text(s, 11, colorRes, false);
        GradientDrawable g = new GradientDrawable();
        g.setCornerRadius(dp(20));
        g.setColor(getResources().getColor(R.color.dkCard2));
        t.setBackground(g);
        t.setPadding(dp(10), dp(3), dp(10), dp(3));
        return t;
    }

    private Button primaryButton(String s, View.OnClickListener l) {
        Button b = new Button(this);
        b.setText(s);
        b.setAllCaps(false);
        b.setTextColor(Color.parseColor("#FF04120A"));
        b.setTextSize(15);
        GradientDrawable g = new GradientDrawable();
        g.setCornerRadius(dp(12));
        g.setColor(getResources().getColor(R.color.dkGreen));
        b.setBackground(g);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT);
        lp.topMargin = dp(10);
        b.setLayoutParams(lp);
        b.setOnClickListener(l);
        return b;
    }

    private Button ghostButton(String s) {
        Button b = new Button(this);
        b.setText(s);
        b.setAllCaps(false);
        b.setTextColor(getResources().getColor(R.color.dkText));
        b.setTextSize(13);
        GradientDrawable g = new GradientDrawable();
        g.setCornerRadius(dp(10));
        g.setColor(getResources().getColor(R.color.dkCard2));
        b.setBackground(g);
        return b;
    }

    private View linkRow(String s, View.OnClickListener l) {
        TextView t = text(s, 13.5f, R.color.dkBlue, false);
        t.setPadding(0, dp(12), 0, dp(12));
        t.setOnClickListener(l);
        return t;
    }

    private View banner(String s, int colorRes) {
        LinearLayout l = card();
        l.addView(text(s, 12.5f, colorRes, false));
        return l;
    }
}
