package com.gomaton.local;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.provider.Settings;
import android.view.Gravity;
import android.view.View;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.ScrollView;
import android.widget.TextView;
import android.widget.Toast;

import com.gomaton.local.asr.Asr;
import com.gomaton.local.overlay.OverlayService;

/**
 * 主界面:一个输入框 + 一串步骤。
 *
 * 【刻意只有这两块】。脱机版面对的是没有电脑、也没耐心的人,页面上每多一个开关,
 * 首次使用的流失就多一截。设备、连接、租户那些云版的概念在这里一个都不出现 ——
 * 需要处理的事(内核没起、模型没配、悬浮窗没授权)统一收在顶部三个胶囊里,
 * 有问题才亮,点一下就跳到该去的地方。
 */
public class MainActivity extends Activity implements Runner.Listener, Activation.Listener {

    private TextView pillKernel, pillModel, pillOverlay;
    private TextView tvRunState, tvStepNo, tvGoalEcho, tvHintTitle, tvHintBody;
    private EditText etGoal;
    private LinearLayout stepBox, chipBox, runCard, hintCard;
    private Button btnRun, btnPause, btnStop, btnDemo, btnActivate, btnStopAll;
    private ScrollView scroll;

    /** 内核活着吗。每次回到前台探一次,别在 UI 线程上探(会卡)。 */
    private volatile boolean kernelAlive = false;

    /** 常用任务。第一版先写死几条,后面接内核了再换成"最近用过的"。 */
    private static final String[] PRESETS = {
            // 【默认这条不要动网络】WLAN 一关,手机就断网 —— 而模型在云上,后续决策直接
            // no such host,任务当场失败;模拟器上更狠:adb 也走网络,整机变 offline。
            // 蓝牙同样是"进设置→找到开关→打开"的三步活,但断了也不影响任何东西。
            "打开设置,把蓝牙打开",
            "打开相册,把最新一张图发给微信文件传输助手",
            "打开小红书,搜索「露营」,给第一篇笔记点赞",
            "打开日历,看看明天有什么安排",
    };

    @Override
    protected void onCreate(Bundle b) {
        super.onCreate(b);
        setContentView(R.layout.activity_main);

        // 【每个会碰内核的入口都要设一次口令】。只在看护服务里设的话,主界面自己
        // 探活时 token 还是空的 → 内核回 403 → 界面误报"内核未连接",而内核明明在跑。
        Kernel.setToken(Cfg.apiToken(this));

        // Shizuku 授权结果。【必须在 Activity 上收】那个授权框是 Shizuku 弹的,
        // 服务里既弹不出来也收不到结果。用户点了允许就直接往下激活,不用他再点一次。
        rikka.shizuku.Shizuku.addRequestPermissionResultListener(shizukuResult);

        // 从通知的「填配对码」进来的
        handleAskCode(getIntent());

        pillKernel  = findViewById(R.id.pillKernel);
        pillModel   = findViewById(R.id.pillModel);
        pillOverlay = findViewById(R.id.pillOverlay);
        tvRunState  = findViewById(R.id.tvRunState);
        tvStepNo    = findViewById(R.id.tvStepNo);
        tvGoalEcho  = findViewById(R.id.tvGoalEcho);
        tvHintTitle = findViewById(R.id.tvHintTitle);
        tvHintBody  = findViewById(R.id.tvHintBody);
        etGoal      = findViewById(R.id.etGoal);
        stepBox     = findViewById(R.id.stepBox);
        chipBox     = findViewById(R.id.chipBox);
        runCard     = findViewById(R.id.runCard);
        hintCard    = findViewById(R.id.hintCard);
        btnRun      = findViewById(R.id.btnRun);
        btnPause    = findViewById(R.id.btnPause);
        btnStop     = findViewById(R.id.btnStop);
        btnDemo     = findViewById(R.id.btnDemo);
        btnActivate = findViewById(R.id.btnActivate);
        btnStopAll  = findViewById(R.id.btnStopAll);
        scroll      = findViewById(R.id.scroll);

        findViewById(R.id.btnSettings).setOnClickListener(v ->
                startActivity(new Intent(this, SettingsActivity.class)));

        pillModel.setOnClickListener(v -> startActivity(new Intent(this, SettingsActivity.class)));
        pillOverlay.setOnClickListener(v -> toggleOverlay());
        pillKernel.setOnClickListener(v -> Toast.makeText(this,
                kernelAlive ? "内核在跑" : "内核没在跑 —— 点下面的「激活内核」",
                Toast.LENGTH_SHORT).show());

        buildChips();

        btnRun.setOnClickListener(v -> run(false));
        btnDemo.setOnClickListener(v -> run(true));
        btnPause.setOnClickListener(v -> Runner.get().pause());
        btnStop.setOnClickListener(v -> Runner.get().stop());

        // 激活内核:铺资源 + 用 root/adb-tcp/无线调试拿到 shell 把它拉起来。
        // 服务里跑,因为它要铺 66MB 资源,压在主线程上会直接 ANR。
        //
        // 【进展看激活卡,不是 toast】原来这里只弹一句"正在激活,十几秒…",然后
        // 3 秒后刷一次界面就完了 —— 而激活要十几秒到几十秒,失败原因只写进了通知栏。
        // 真机上第一次用就卡在这儿。现在进展/结果/下一步都由 Activation 推到激活卡上。
        btnActivate.setOnClickListener(v -> {
            // 【先把通知权限要到】安卓 13+ 通知要运行时授权,而我们的通知不是装饰:
            // 免电脑激活的配对码就填在通知里(RemoteInput),没有它这条路直接断掉。
            // 真机上正是这个原因导致"开了无线调试也配对不了"—— 那条通知根本发不出来。
            if (!hasNotify()) { askNotify(); return; }
            // Shizuku 在跑但还没允许我们 → 先把授权框弹出来。
            // 【只能在这儿弹】那是 Shizuku 的界面,要我们在前台时才出得来;
            // 放进看护服务里的话用户永远等不到框(点了没反应)。
            if (com.gomaton.local.shizuku.Shz.running()
                    && !com.gomaton.local.shizuku.Shz.granted()) {
                com.gomaton.local.shizuku.Shz.request();
                toast("在 Shizuku 的框里点「允许」就行");
                return;
            }
            KernelService.start(this, true);
            renderActivation();
        });

        // 全部停止:停任务 + 停内核 + 关悬浮窗 + 落闸(见 KernelService.stopAll 的注释)
        btnStopAll.setOnClickListener(v -> {
            KernelService.stopAll(this);
            toast("已全部停止 —— 点「激活内核」可以再开");
            btnStopAll.postDelayed(this::render, 1200);
        });

        // 说话输入:按住 → 边说边把识别的字填进输入框 → 松手自动开跑。
        //
        // 【录音权限在这里要】悬浮窗是 Service,弹不了权限框 —— 所以主界面第一次
        // 按麦克风时把权限要到,之后悬浮窗那个麦克风才真能录到声音。
        Button btnMic = findViewById(R.id.btnMic);
        btnMic.setOnTouchListener((v, e) -> {
            switch (e.getAction()) {
                case android.view.MotionEvent.ACTION_DOWN:
                    if (!hasMic()) { askMic(); return true; }
                    Asr.get().prepare(this, null);
                    btnMic.setText("🎤 在听…(松手发送)");
                    Asr.get().startMic(new Asr.Callback() {
                        @Override public void partial(String t) {
                            runOnUiThread(() -> { if (!t.isEmpty()) etGoal.setText(t); });
                        }
                        @Override public void result(String t) {
                            runOnUiThread(() -> {
                                btnMic.setText("🎤 按住说话");
                                if (t.isEmpty()) { toast("没听清,再说一次"); return; }
                                etGoal.setText(t);
                                etGoal.setSelection(t.length());
                                // 【主界面松手后不自动跑】这里有输入框,他看得见也改得动 ——
                                // 让他扫一眼再点「开始执行」。原来松手即跑,"还没说完就启动了"
                                // 的抱怨有一半来自这儿。悬浮条上没有输入框,那边用 3 秒可撤销代替。
                                toast("听到了,看一眼没错就点「开始执行」");
                            });
                        }
                        @Override public void error(String msg) {
                            runOnUiThread(() -> { btnMic.setText("🎤 按住说话"); toast(msg); });
                        }
                    });
                    return true;
                case android.view.MotionEvent.ACTION_UP:
                case android.view.MotionEvent.ACTION_CANCEL:
                    Asr.get().stopMic();
                    btnMic.setText("🎤 识别中…");
                    // 【兜底】一句话都没录到时(模拟器没麦克风、或者被系统静音),
                    // 识别回调根本不会来 —— 没有这一下,按钮就永远停在"识别中"。
                    btnMic.postDelayed(() -> {
                        if ("🎤 识别中…".contentEquals(btnMic.getText())) btnMic.setText("🎤 按住说话");
                    }, 4000);
                    return true;
            }
            return false;
        });

        Runner.get().addListener(this);
        Activation.get().addListener(this);
    }

    @Override
    protected void onResume() {
        super.onResume();
        // 探活放后台线程:它最坏要等一个 500ms 的超时,压在 UI 线程上就是一次可见的卡顿。
        new Thread(() -> {
            boolean a = Kernel.alive();
            runOnUiThread(() -> { kernelAlive = a; render(); });
        }).start();
        // 悬浮窗是【持久开关】:上次开着,这次打开 App(或开机后第一次进来)要自己回来。
        // 服务可能被系统回收过,这里补一次拉起。
        if (Cfg.overlayOn(this) && canOverlay() && !OverlayService.RUNNING) {
            startService(new Intent(this, OverlayService.class));
        }
        // 自己在前台时把面板收成球:同一屏两份步骤流没意义,还挡住自家按钮。
        // 想在 App 里也看见面板的人可以在设置里勾上。
        if (!Cfg.overlayInApp(this)) overlay(OverlayService.ACT_HIDE);
        render();
        renderActivation();   // 切走又回来时,激活的进展/结果还得在

    }

    /**
     * 切走的那一刻把悬浮面板顶上来。
     *
     * 【这个 App 的核心交互就在这一下】:用户点了开始就会切到被操作的 App 去,
     * 我们的 Activity 从这一刻起再也看不见了。面板必须在这时出现,否则他面对的是
     * 一个"自己动起来的手机"却没有任何进度和刹车。
     */
    @Override
    protected void onPause() {
        super.onPause();
        // 【离开就展开】不再要求"有任务在跑"—— 悬浮窗是常驻功能,退出 App 之后
        // 它就是用户唯一的入口和刹车;没任务时它显示空态,也比凭空消失强。
        if (canOverlay() && Cfg.overlayOn(this)) overlay(OverlayService.ACT_SHOW);
    }

    private void overlay(String act) {
        if (!OverlayService.RUNNING) return;
        Intent i = new Intent(this, OverlayService.class);
        i.putExtra(OverlayService.ACT, act);
        startService(i);
    }

    @Override
    protected void onDestroy() {
        Runner.get().removeListener(this);
        Activation.get().removeListener(this);   // 不摘会把已销毁的 Activity 留在单例里
        try { rikka.shizuku.Shizuku.removeRequestPermissionResultListener(shizukuResult); }
        catch (Throwable ignored) {}
        super.onDestroy();
    }

    /** Shizuku 授权框的结果:允许了就接着激活,拒绝了就说清楚下一步在哪改。 */
    private final rikka.shizuku.Shizuku.OnRequestPermissionResultListener shizukuResult =
            (requestCode, grantResult) -> {
                if (requestCode != com.gomaton.local.shizuku.Shz.REQ_CODE) return;
                if (grantResult == android.content.pm.PackageManager.PERMISSION_GRANTED) {
                    toast("Shizuku 已授权,开始激活");
                    KernelService.start(this, true);
                    renderActivation();
                } else {
                    toast("Shizuku 里拒绝了 —— 打开 Shizuku,在「已授权应用」里把 Gomaton 打开");
                }
            };

    @Override
    public void onRunChanged() { render(); }

    @Override
    public void onActivationChanged() {
        renderActivation();
        // 【也要刷主界面】胶囊和提示卡的显隐都跟激活状态有关:激活成功了胶囊得变绿,
        // 激活卡在场时底下那张"内核未连接"要收起来。只刷激活卡的话,屏幕上会同时
        // 出现"内核本来就在跑"和"内核未连接"两句话(真机上实测)。
        render();
        // 刚激活成功/发现本来就在跑 —— 当场把内核状态探准,别让胶囊挂着过期的"未连接"。
        Activation.State s = Activation.get().state();
        if (s == Activation.State.OK) {
            new Thread(() -> {
                boolean ok = Kernel.alive();
                runOnUiThread(() -> { kernelAlive = ok; render(); });
            }, "gomaton-recheck").start();
        }
    }

    /**
     * 激活卡:现在在干哪一步、到哪儿了、成了还是没成为什么。
     *
     * 【三种收尾都要有明确的下一步】
     *   成功    → 说清走的是哪条路,收起卡片
     *   要你做  → 把要做的事写全(开无线调试 / 借电脑),这时卡片【不自动消失】
     *   出错    → 说原因(空间不够 / 架构不匹配),同样留在屏幕上
     * 只有"进行中"这一档不给按钮 —— 那时候没什么可点的,给了反而像能取消。
     */
    private void renderActivation() {
        Activation a = Activation.get();
        LinearLayout card = findViewById(R.id.actCard);
        if (a.state() == Activation.State.IDLE) {
            card.setVisibility(View.GONE);
            return;
        }
        card.setVisibility(View.VISIBLE);

        TextView phase = findViewById(R.id.tvActPhase);
        TextView pct = findViewById(R.id.tvActPct);
        TextView detail = findViewById(R.id.tvActDetail);
        Button done = findViewById(R.id.btnActDone);
        android.widget.ProgressBar bar = findViewById(R.id.pbAct);

        phase.setText(a.phase());
        boolean working = a.state() == Activation.State.WORKING;

        // 进行中显示百分比;结束了就不显示了(100% 挂着看不出是成还是败)
        pct.setText(working ? (a.percent() + "%") : "");
        bar.setVisibility(working ? View.VISIBLE : View.GONE);
        bar.setProgress(a.percent());

        int color = a.state() == Activation.State.OK ? R.color.ok
                : a.state() == Activation.State.WORKING ? R.color.accent : R.color.warn;
        phase.setTextColor(getResources().getColor(color));

        boolean hasDetail = !a.detail().isEmpty();
        detail.setVisibility(hasDetail ? View.VISIBLE : View.GONE);
        detail.setText(a.detail());
        done.setVisibility(working ? View.GONE : View.VISIBLE);

        // 「要你做一件事」这一档,按钮直接就是那件事的入口 —— 读完说明点一下就到位,
        // 不用他自己在设置里翻(而在几十个开关的开发者选项里翻,基本等于走不下去)。
        //
        // 【为什么主推自己的小键盘,而不是 Shizuku】那一次配对码躲不掉,区别只在"在哪儿输"。
        // Shizuku 是让你把码填进通知栏的内联输入框 —— 而 MIUI/HyperOS 上那条路是断的
        // (新装应用通知默认 importance=NONE,加上通知默认折叠,真机实测填不进去)。
        // 我们的 PairPad 是个悬浮小键盘,和系统那个配对码框同屏,看着数字点就完了,
        // 完全不碰通知栏 —— 这正是当初写它的原因。所以在这台 ROM 上它比 Shizuku 更靠谱。
        //
        // Shizuku 已经跑起来、只差点个"允许"的话,那是一下就完的事,排在前面。
        boolean needUser = a.state() == Activation.State.NEEDS_USER;
        if (needUser && com.gomaton.local.shizuku.Shz.running()
                && !com.gomaton.local.shizuku.Shz.granted()) {
            done.setText("向 Shizuku 要权限");
            done.setOnClickListener(v -> {
                com.gomaton.local.shizuku.Shz.request();
                toast("在 Shizuku 的框里点「允许」");
            });
        } else if (needUser && !hasNotify()) {
            // 码只能填在通知里(系统配对框会藏掉悬浮窗),所以通知是这条路的前提。
            done.setText("打开通知");
            done.setOnClickListener(v -> askNotify());
        } else if (needUser && com.gomaton.local.activator.Activator.wirelessSupported()) {
            // 【分两步,别合成一个按钮】第一次点是"去把无线调试打开、拿到码",
            // 拿完码回来第二次点才是"填码"。合成一个的话,用户第一次点开设置页,
            // 回来再点又把他送回设置页,永远进不到输入框。
            boolean wOn = com.gomaton.local.activator.Activator.wirelessOn(this);
            done.setText(wOn ? "填配对码" : "开始配对");
            done.setOnClickListener(v -> {
                if (wOn) {
                    // 无线调试已经开着、但还没蹲到配对端口 = 用户还没点过那个 6 位码的框。
                    // 直接弹输入框只会得到一句"没发现配对服务",不如把他送过去。
                    if (com.gomaton.local.activator.Activator.pairedEndpoint() == null) {
                        startPairing();
                    } else {
                        showCodeDialog();
                    }
                } else {
                    startPairing();
                }
            });
        } else {
            done.setText(a.state() == Activation.State.OK ? "好" : "知道了");
            done.setOnClickListener(v -> {
                Activation.get().dismiss();
                new Thread(() -> {
                    boolean ok = Kernel.alive();
                    runOnUiThread(() -> { kernelAlive = ok; render(); });
                }).start();
            });
        }

        // 卡片在最底下,进行中时把它滚进视野 —— 不然用户看不到自己刚触发的东西
        if (working) scroll.post(() -> scroll.fullScroll(View.FOCUS_DOWN));
    }

    // ---- 动作 ----

    private void run(boolean demo) {
        String goal = etGoal.getText().toString();
        // 演示不该有门槛:点了就该看到东西。空着就替他填一条,免得只弹个"先写清楚要做什么"
        // 的提示 —— 那对"我只是想看看它长什么样"的人是纯粹的挡路。
        if (demo && goal.trim().isEmpty()) {
            goal = PRESETS[0];
            etGoal.setText(goal);
        }
        // 【这里不再自己判"内核/模型齐不齐"】统一交给 Runner.preflight,原因有两个:
        //
        // ① 两个入口(这颗按钮、悬浮条上的语音)必须给一样的判断和一样的话。检查写在
        //    界面里的时候,悬浮条那条就绕过去了 —— 用户对着条说完一句,拿到的是
        //    "Failed to connect to /127.0.0.1:9099" 这种原始异常。
        // ② kernelAlive 是 onResume 探好的【缓存值,会过期】。真机上实测:刚激活完内核
        //    马上点执行,缓存还是 false → 被告知"内核还没激活",而它明明刚起来。
        //    Runner 那边是当场探一次活,不会误拒。
        //
        // 代价是内核真没起时要等 2~4 秒(探活超时)才出提示,不像原来那样瞬间弹 ——
        // 换来的是"不会说错话",这笔划得来。
        String err = Runner.get().start(this, goal, demo);
        if (err != null) {
            Toast.makeText(this, err, Toast.LENGTH_LONG).show();
            return;
        }
        // 执行时把悬浮服务拉起来,但【先收着】—— 这会儿主界面还在前台,
        // 展开只会盖住自己。它会在 onPause(用户切走)那一刻自己顶上来。
        if (Cfg.autoOverlay(this) && canOverlay()) {
            Intent oi = new Intent(this, OverlayService.class);
            oi.putExtra(OverlayService.ACT, OverlayService.ACT_HIDE);
            startService(oi);
        }

        // 【任务一开始就把自己退到后台】。
        //
        // 不退的话模型看到的是【我们自己的界面】—— 真机上它第一步就点了我们的输入框、
        // 还往里打了字(模型的原话:"当前屏幕显示的是 Gomaton 应用,看起来是一个自动化工具")。
        // 之后它会花好几步去按返回/回桌面,把步数和钱都耗在逃离我们自己身上。
        //
        // 【必须是"回桌面",不能用 moveTaskToBack】。
        // moveTaskToBack 是"退到我后面那个界面",而我后面可能什么都没有 ——
        // 真机上实测:屏幕整片全黑,模型唯一看得见的东西就是我们自己的悬浮条,
        // 于是它把「点击屏幕右上 / 第1步 / 停止」当成了被操作的界面,原地打转好几步。
        //
        // 回桌面给的是一个【确定的起点】:任何任务都能从桌面开始,而且和人的做法一致。
        // 延 400ms 让执行卡先画出来 —— 用户能看到"开始了"再被切走,不然像点了没反应。
        // 演示模式不退:那一档本来就是给人看界面的。
        // 【切走要等任务真的开跑,不能一点就走】前置检查(内核在不在、模型填了没)
        // 是在后台线程里做的,要 2~4 秒。原来无条件延 400ms 就回桌面,于是
        // "模型没填"这种情况下用户看到的是:点了执行 → App 消失 → 屏幕上什么都没有,
        // 失败原因写在了他已经看不见的那张卡上(真机上实测)。
        //
        // 现在改成【只有跑起来了才切】:每 300ms 看一次,拿到第一步就回桌面;
        // 中途失败或停了就留在前台,让他当场看见原因。
        if (!demo) waitThenHome(0);
        render();

    }

    /**
     * 一步到位地开始配对:把填码的小键盘浮出来,再把人送到「无线调试」页。
     *
     * 【为什么不再走通知栏】原来那条路是"下拉通知栏 → 展开那条通知 → 点「填码并激活」
     * → 输入",四步,而且 MIUI 上通知默认折叠 —— 真机上我用自动化都没能点开它。
     * 现在:配对码框和我们的键盘同屏,他看着码点数字就完了。
     *
     * 顺序很重要:**先把键盘挂上去,再跳设置页**。反过来的话跳过去之后
     * Activity 就不在前台了,有的 ROM 会拦掉这种后台起窗口的动作。
     */
    /**
     * 我们自己的填码框。
     *
     * 【为什么不用通知栏的内联回复】真机实测(小米 12S Pro / HyperOS):点通知上的
     * 「填码并激活」,广播确实送到了,但 RemoteInput 带过来的是空串 —— 这个 ROM 的
     * 通知栏没渲染内联输入框,把 action 当普通按钮直接触发了。用户看到的是
     * "没有能输入的地方"。自己画一个输入框就不用看 ROM 脸色。
     *
     * 【离开系统的配对码框会不会让配对会话失效】这是这条路唯一的未知数。真失效的话
     * 我们会报"没发现配对服务"(和"码填错了"是两句不同的话),一次就能看出来。
     */
    private void showCodeDialog() {
        final android.widget.EditText et = new android.widget.EditText(this);
        et.setInputType(android.text.InputType.TYPE_CLASS_NUMBER);
        et.setHint("6 位配对码");
        et.setTextSize(24);
        et.setGravity(android.view.Gravity.CENTER);
        int pad = (int) (getResources().getDisplayMetrics().density * 20);
        android.widget.FrameLayout box = new android.widget.FrameLayout(this);
        box.setPadding(pad, pad, pad, 0);
        box.addView(et);

        new android.app.AlertDialog.Builder(this)
                .setTitle("填配对码")
                .setMessage("系统那个「与设备配对」的框里显示的 6 位数字。\n"
                        + "【那个框别关掉】—— 关了配对就失效了,得重新点一次。")
                .setView(box)
                .setNegativeButton("取消", null)
                .setPositiveButton("配对", (d, w) -> {
                    String code = et.getText().toString().trim();
                    if (code.length() < 6) { toast("要 6 位数字"); return; }
                    Activation.get().begin();
                    Activation.get().step("正在配对…", 30);
                    new Thread(() -> {
                        boolean ok = com.gomaton.local.activator.Activator
                                .wirelessPairAndActivate(this, code, s -> {
                                    Activation.get().step(s, 60);
                                    com.gomaton.local.activator.WirelessPairing.post(this, s, false);
                                });
                        if (ok) {
                            Cfg.setPairedOnce(this, true);
                            Activation.get().ok("wireless");
                            com.gomaton.local.activator.WirelessPairing.post(this, "✓ 已激活", true);
                        }
                        // 失败时 wirelessPairAndActivate 已经把原因 say 出来了,
                        // 上面那个回调把它写进了激活卡和通知,这里不要再盖一句套话。
                    }, "pair-code").start();
                })
                .show();
        et.requestFocus();
    }

    /** 录屏授权的请求码。 */
    private static final int REQ_SHOT = 21;

    /**
     * 请求录屏权限 —— 为了自己把系统配对框里的 6 位码读出来。
     * 【只能从 Activity 弹】这是系统的授权框,服务里既弹不出来也收不到结果。
     */
    private void askShot() {
        try {
            android.media.projection.MediaProjectionManager mpm =
                    (android.media.projection.MediaProjectionManager)
                            getSystemService(MEDIA_PROJECTION_SERVICE);
            startActivityForResult(mpm.createScreenCaptureIntent(), REQ_SHOT);
        } catch (Throwable e) {
            toast("这台手机不让录屏:" + e);
        }
    }

    @Override
    protected void onActivityResult(int req, int result, android.content.Intent data) {
        super.onActivityResult(req, result, data);
        if (req != REQ_SHOT) return;
        if (result != RESULT_OK || data == null) {
            // 【拒了不能就卡住】退回手动填码那条路,并且说清楚接下来怎么做。
            toast("没给录屏权限 —— 那就手动填:记下 6 位码,回来点「填配对码」");
            com.gomaton.local.activator.Activator.watchPairing(this);
            com.gomaton.local.activator.WirelessPairing.start(this);
            return;
        }
        android.content.Intent i = new android.content.Intent(this,
                com.gomaton.local.shot.ShotService.class)
                .putExtra(com.gomaton.local.shot.ShotService.EXTRA_CODE, result)
                .putExtra(com.gomaton.local.shot.ShotService.EXTRA_DATA, data);
        if (android.os.Build.VERSION.SDK_INT >= 26) startForegroundService(i); else startService(i);
        Activation.get().begin();
        Activation.get().step("正在读屏找配对码…", 20);
        toast("接下来点「使用配对码配对设备」,剩下的我来");
        // 【先起服务再跳设置页】反过来的话我们已经不在前台,有的 ROM 会拦掉后台起服务。
        com.gomaton.local.activator.WirelessPairing.openWirelessDebugSettings(this);
    }

    /**
     * 开始配对 —— **默认走"我们自己读码",用户一个字都不用打**。
     *
     * 【为什么非这么做不可】那 6 位码只能在系统配对框还在屏幕上时提交,而真机实测
     * (小米 12S Pro / HyperOS)三条"让用户输入"的入口全被系统堵死:
     *   · 悬浮窗 —— 那一屏 mForceHideNonSystemOverlayWindow=true,系统强制隐藏
     *   · 我们自己的输入框 —— 一打开 Settings 就 onStop,配对会话当场作废(7ms 拒连)
     *   · 通知栏内联回复 —— 这个 ROM 不渲染输入框,RemoteInput 送过来是空串
     * 录屏是唯一不抢焦点的读法:抓帧 + OCR 都在服务里,配对框全程不受影响。
     *
     * 不给录屏权限就退回"手动填码"(见 onActivityResult)——那条路现在也通了
     * (Conscrypt 那个配对 bug 已修)。
     */
    private void startPairing() {
        // 【跳走之前先开始蹲配对端口】手动填码那条路要用它:用户点开那个码的框时
        // 系统才广播配对服务,一离开就停 —— 提前蹲着,才能在它出现的一瞬间记住 host:port。
        // (自动读码那条不需要,因为端口就印在屏幕上,和码一起读出来。)
        com.gomaton.local.activator.Activator.watchPairing(this);
        askShot();
    }

    /**
     * 通知里点「填配对码」会带着这个 extra 回到这里。
     * 【必须同时处理 onCreate 和 onNewIntent】Activity 已经在前台时系统走的是
     * onNewIntent,只在 onCreate 里认的话,第二次点通知就"没反应"了。
     */
    private void handleAskCode(android.content.Intent i) {
        if (i != null && i.getBooleanExtra(
                com.gomaton.local.activator.WirelessPairing.EXTRA_ASK_CODE, false)) {
            i.removeExtra(com.gomaton.local.activator.WirelessPairing.EXTRA_ASK_CODE);
            showCodeDialog();
        }
    }

    @Override
    protected void onNewIntent(android.content.Intent i) {
        super.onNewIntent(i);
        setIntent(i);
        handleAskCode(i);
    }

    /**
     * 等任务真的开跑了再回桌面。
     *
     * 【为什么必须等】回桌面是这个 App 的核心一步:被操作的界面得从桌面开始,而我们
     * 自己不能留在前台(不然模型会把我们自己的界面当成操作对象 —— 真机上出现过它往
     * 我们的目标输入框里打字)。但"开跑"在前置检查(探内核 2~4 秒)之后才确定,
     * 一点就切的话,失败原因会写在用户已经看不见的界面上。
     *
     * 判据是【收到了内核的第一步】,不是 state==RUNNING —— 后者在 start() 里就乐观地
     * 设上了,那会儿任务还没发出去。
     *
     * @param tries 已经试了几次。上限 8 秒:超过这个还没动静,那就是卡住了,
     *              留在前台比切走强(至少他看得见那张卡)。
     */
    private void waitThenHome(int tries) {
        Runner r = Runner.get();
        if (!r.busy()) return;                       // 已经失败/停了:留在前台看原因
        if (r.steps().isEmpty() && tries < 26) {     // 还没真跑起来,再等一下
            etGoal.postDelayed(() -> waitThenHome(tries + 1), 300);
            return;
        }
        if (r.steps().isEmpty()) return;             // 8 秒还没动静:别切了
        Intent home = new Intent(Intent.ACTION_MAIN);
        home.addCategory(Intent.CATEGORY_HOME);
        home.setFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        try {
            startActivity(home);
        } catch (Exception e) {
            moveTaskToBack(true); // 没有桌面(极少见的定制 ROM)时退而求其次
        }
    }

    /** 有录音权限吗。没有的话麦克风按下去只会录到静音(而且不报错)。 */
    private boolean hasMic() {
        return Build.VERSION.SDK_INT < 23
                || checkSelfPermission(android.Manifest.permission.RECORD_AUDIO)
                   == android.content.pm.PackageManager.PERMISSION_GRANTED;
    }

    private void askMic() {
        toast("要用语音,先允许录音权限");
        if (Build.VERSION.SDK_INT >= 23) {
            requestPermissions(new String[]{android.Manifest.permission.RECORD_AUDIO}, 7);
        }
    }

    /**
     * 能发通知吗(安卓 13+ 要运行时授权)。
     *
     * 【这个权限对我们不是可选项】两件核心功能挂在通知上:
     *   ① 免电脑激活的**配对码填在通知里**(RemoteInput)—— 没通知就没有填码的地方
     *   ② 任务的暂停/停止在通知栏有一份(悬浮条那颗停止的备份,而且它永远不会
     *      抢走自动化自己注入的点击)
     * 真机上就是因为它没授权,用户"开了无线调试、也配对了"却永远激活不了 ——
     * 那条要他填码的通知从来没能发出来。
     */
    private boolean hasNotify() {
        // 【要问"通知能不能发",不是"权限给了没"】这两件事在 MIUI 上是分开的:
        // POST_NOTIFICATIONS 授权了,而 App 级的通知开关仍可能是关的
        // (真机 dumpsys 里 `importance=NONE userSet=false` —— 系统给新装应用的默认值)。
        // 只看权限的话,这里返回 true 而通知一条也发不出去。
        android.app.NotificationManager nm =
                (android.app.NotificationManager) getSystemService(NOTIFICATION_SERVICE);
        return nm != null && nm.areNotificationsEnabled();
    }

    /**
     * 把通知弄成能发的状态。
     *
     * 【两种情况要分开处理】权限没给 → 弹权限框;权限给了但被系统/用户关掉 →
     * **只能跳设置页**。这一点不分的话会死循环:`requestPermissions` 在已授权的情况下
     * 直接返回、不弹任何框,用户点「激活内核」看到的就是"点了没反应"。
     */
    private void askNotify() {
        boolean granted = Build.VERSION.SDK_INT < 33
                || checkSelfPermission("android.permission.POST_NOTIFICATIONS")
                   == android.content.pm.PackageManager.PERMISSION_GRANTED;
        if (!granted) {
            toast("激活要用到通知(配对码填在通知里),先允许一下");
            requestPermissions(new String[]{"android.permission.POST_NOTIFICATIONS"}, 8);
            return;
        }
        toast("这台手机把 Gomaton 的通知关掉了 —— 打开它才能激活");
        Intent i = new Intent("android.settings.APP_NOTIFICATION_SETTINGS")
                .putExtra("android.provider.extra.APP_PACKAGE", getPackageName())
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        try {
            startActivity(i);
        } catch (Exception e) {
            // 有的 ROM 没有这个页面,退到应用详情页(通知开关也在那儿)
            try {
                startActivity(new Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS,
                        Uri.parse("package:" + getPackageName())));
            } catch (Exception ignored) {
                toast("请去「设置 → 应用管理 → Gomaton → 通知」里打开");
            }
        }
    }

    /**
     * 权限框的回应。
     *
     * 【通知权限允许之后要接着把激活跑下去】否则用户点了「激活内核」→ 弹权限框 →
     * 点允许 → 什么都没发生,还得再点一次激活,像是刚才那一下没生效。
     */
    @Override
    public void onRequestPermissionsResult(int code, String[] perms, int[] result) {
        super.onRequestPermissionsResult(code, perms, result);
        if (code == 8) {
            if (hasNotify()) {
                KernelService.start(this, true);
                renderActivation();
            } else {
                toast("没有通知权限的话,免电脑激活那条路用不了(配对码要填在通知里)");
            }
        }
    }

    private void toast(String s) {
 Toast.makeText(this, s, Toast.LENGTH_SHORT).show(); }

    /** 胶囊 = 悬浮窗的总开关。开了就常驻(退出 App 也在),再点一次关掉。 */
    private void toggleOverlay() {
        if (!canOverlay()) {
            Toast.makeText(this, "先给「显示在其他应用上层」的权限", Toast.LENGTH_LONG).show();
            if (Build.VERSION.SDK_INT >= 23) {
                startActivity(new Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION,
                        Uri.parse("package:" + getPackageName())));
            }
            return;
        }
        if (OverlayService.RUNNING) {
            Cfg.setOverlayOn(this, false);
            stopService(new Intent(this, OverlayService.class));
            Toast.makeText(this, "悬浮窗已关闭", Toast.LENGTH_SHORT).show();
        } else {
            Cfg.setOverlayOn(this, true);
            startService(new Intent(this, OverlayService.class));
            Toast.makeText(this, "悬浮窗已开启 —— 退出 App 也会一直在", Toast.LENGTH_SHORT).show();
        }
        pillOverlay.postDelayed(this::render, 300);
    }

    private boolean canOverlay() {
        return Build.VERSION.SDK_INT < 23 || Settings.canDrawOverlays(this);
    }

    // ---- 渲染 ----

    private void render() {
        Runner r = Runner.get();

        pill(pillKernel, "内核", kernelAlive ? "运行中" : "未连接", kernelAlive);
        pill(pillModel, "模型", Cfg.modelReady(this) ? "已配置" : "未配置", Cfg.modelReady(this));
        // 胶囊显示的是【开没开】而不是"有没有授权":用户关心的是它在不在,
        // 没授权时点一下自然会去要权限。
        boolean ov = OverlayService.RUNNING;
        pill(pillOverlay, "悬浮窗", !canOverlay() ? "需授权" : (ov ? "常驻中" : "已关闭"), ov);

        boolean show = r.state() != Runner.State.IDLE;
        runCard.setVisibility(show ? View.VISIBLE : View.GONE);
        btnRun.setEnabled(!r.busy());
        btnRun.setAlpha(r.busy() ? 0.45f : 1f);

        if (show) {
            tvStepNo.setText("步骤: " + r.steps().size());
            switch (r.state()) {
                case RUNNING: tvRunState.setText("执行中");  color(R.color.accent); break;
                case PAUSED:  tvRunState.setText("已暂停");  color(R.color.warn);   break;
                case DONE:    tvRunState.setText("已完成");  color(R.color.ok);     break;
                case STOPPED: tvRunState.setText("已停止");  color(R.color.muted);  break;
                case FAILED:  tvRunState.setText("失败");    color(R.color.danger); break;
                // 【接管不是失败】登录/验证码/支付这一步只有本人能做,混成失败他就不知道该不该上手
                case TAKEOVER: tvRunState.setText("等你接手"); color(R.color.warn); break;
                default: break;
            }

            // 【收尾了就把原因顶上来,别只显示目标】原来这一行永远是目标,而失败原因
            // (r.note())在主界面【根本没有地方显示】—— 只有悬浮条看得见。于是任务失败时
            // 屏幕上只有"失败 / 步骤: 0 / 打开设置,把蓝牙打开",为什么失败一个字没有。
            // 目标本来就还在上面那个输入框里,这一行让给更要紧的信息。
            boolean over = r.state() == Runner.State.FAILED
                    || r.state() == Runner.State.TAKEOVER
                    || r.state() == Runner.State.DONE
                    || r.state() == Runner.State.STOPPED;
            if (over && !r.note().trim().isEmpty()) {
                tvGoalEcho.setText(r.note());
                tvGoalEcho.setTextColor(getResources().getColor(
                        r.state() == Runner.State.DONE ? R.color.ok
                                : r.state() == Runner.State.STOPPED ? R.color.muted : R.color.warn));
            } else {
                tvGoalEcho.setText((r.demo() ? "演示 · " : "") + r.goal());
                tvGoalEcho.setTextColor(getResources().getColor(R.color.muted));
            }
            btnPause.setText(r.state() == Runner.State.PAUSED ? "继续" : "暂停");
            btnPause.setEnabled(r.busy());
            // 【停止永远可点】本地状态和内核会脱节(事件流断过、进程重启过),
            // 那时手机还在被操作而按钮是灰的 —— 刹车任何时候都得能踩。
            btnStop.setEnabled(true);
            btnPause.setAlpha(r.busy() ? 1f : 0.4f);
            btnStop.setAlpha(r.busy() ? 1f : 0.55f);
            renderSteps();
        }

        // 提示卡:只在真有事要处理时才占地方。
        // 【跑起来之后一律收起】—— 正在执行时用户盯的是步骤流,底下再挂一张
        // "内核未连接/去填模型"的卡片纯属噪声,还会把执行卡往上顶。
        // 激活卡在场时也收起来:那张卡已经在说"内核怎么才能起来"了,底下再挂一张
        // "内核未连接"是把同一件事说两遍,而且两张卡的说法还不一样。
        boolean activating = Activation.get().state() != Activation.State.IDLE;
        if (r.busy() || activating || (kernelAlive && Cfg.modelReady(this))) {
            hintCard.setVisibility(View.GONE);
        } else {
            hintCard.setVisibility(View.VISIBLE);
            if (!kernelAlive) {
                tvHintTitle.setText("内核未连接");
                tvHintTitle.setTextColor(getResources().getColor(R.color.warn));
                tvHintBody.setText("真正干活的内核还没在这台机器上跑起来(激活流程正在接)。\n"
                        + "现在可以先用演示把界面走一遍 —— 演示不会碰你的手机。");
                btnDemo.setVisibility(View.VISIBLE);
            } else {
                tvHintTitle.setText("还没填模型");
                tvHintTitle.setTextColor(getResources().getColor(R.color.warn));
                tvHintBody.setText("去设置里选一个服务商、粘上你自己的 Key 就能用。截图和任务直接发给它,不经过任何中转。");
                btnDemo.setVisibility(View.GONE);
            }
        }
    }

    private void color(int c) { tvRunState.setTextColor(getResources().getColor(c)); }

    /** 步骤只增量补,不整块重画 —— 重画会把用户正在看的位置顶掉。 */
    private void renderSteps() {
        Runner r = Runner.get();
        int have = stepBox.getChildCount();
        for (int i = have; i < r.steps().size(); i++) {
            stepBox.addView(Steps.card(this, r.steps().get(i), false));
        }
        if (have == 0 && r.steps().isEmpty()) {
            stepBox.removeAllViews();
        }
        if (r.steps().size() > have) {
            scroll.post(() -> scroll.fullScroll(View.FOCUS_DOWN));
        }
        // 换了一次新任务(步骤被清空)时把旧卡片扔掉
        if (r.steps().size() < have) {
            stepBox.removeAllViews();
            for (Steps.Step s : r.steps()) stepBox.addView(Steps.card(this, s, false));
        }
    }

    private void pill(TextView v, String name, String val, boolean ok) {
        v.setText(name + " " + val);
        v.setTextColor(getResources().getColor(ok ? R.color.ok : R.color.muted));
    }

    private void buildChips() {
        float d = getResources().getDisplayMetrics().density;
        for (String p : PRESETS) {
            TextView t = new TextView(this);
            t.setText(p);
            t.setTextSize(12);
            t.setTextColor(getResources().getColor(R.color.muted));
            t.setBackgroundResource(R.drawable.chip_bg);
            t.setGravity(Gravity.CENTER);
            t.setPadding((int) (14 * d), (int) (8 * d), (int) (14 * d), (int) (8 * d));
            LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                    LinearLayout.LayoutParams.WRAP_CONTENT, LinearLayout.LayoutParams.WRAP_CONTENT);
            lp.rightMargin = (int) (8 * d);
            t.setLayoutParams(lp);
            t.setOnClickListener(v -> {
                etGoal.setText(p);
                etGoal.setSelection(p.length());
            });
            chipBox.addView(t);
        }
    }
}
