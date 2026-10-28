package com.gomaton.local.overlay;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.graphics.PixelFormat;
import android.graphics.drawable.Drawable;
import android.os.Build;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.view.Gravity;
import android.view.LayoutInflater;
import android.view.MotionEvent;
import android.view.View;
import android.view.WindowManager;
import android.widget.LinearLayout;
import android.widget.TextView;

import com.gomaton.local.Cfg;
import com.gomaton.local.MainActivity;
import com.gomaton.local.R;
import com.gomaton.local.Runner;
import com.gomaton.local.asr.Asr;

/**
 * 悬浮窗 —— 屏幕【底部正中】的一颗胶囊,常驻,屏幕上没有第二个悬浮件。
 *
 * 【演化留个记录,免得以后又加回来】
 *   v1 整块步骤流面板(想法/坐标/时间戳全在上面)→ 太复杂,挡掉半屏
 *   v2 底部单行条 + 侧边悬浮球(球负责展开收起)→ 球多余
 *   v3 只剩一条、居中、不可点 → 不能拖也不能收
 *   v4 一条,可拖到任何位置,有任务才出现,收尾几秒后撤掉
 *       → 真机反馈两个毛病:**位置飘忽每次要找**、**运行着运行着就看不见了**
 *   v5(现在)**底部正中的胶囊 + 常驻 + 仍可拖**。默认位置确定不用找、状态一直看得见;
 *       而拖动保留 —— 胶囊会挡住底下 App 的底部按钮(发布、输入框…),必须能挪开。
 *
 * 两态(都是胶囊,宽度按内容和屏宽自适应):
 *   展开 = [停止] 呼吸点 在干什么 [第几步] [🎤]
 *   缩小 = 呼吸点 + 第几步(小胶囊)
 * 点一下切换。停止在最左、麦克风在最右 —— 隔着整个文字区,按住说话不会误触停止。
 *
 * ⚠️ **它会吃点击,这是可拖可点的代价**。我们注入的点击(shell `input tap` / `/dev/input`)
 * 走系统正常的输入派发,那个坐标上最顶层的窗口吃掉它 —— 也就是这条。展开态全宽约占
 * 屏幕 7%,缩小态约 1.4%。表现是自动化"莫名点不动"而日志一切正常,最难查。
 * 缓解手段已经留好接口:{@link #ACT_PASSTHROUGH} —— 内核每次注入前后打一下,
 * 这几百毫秒里悬浮窗临时不吃点击。接内核时把它接上,吃掉率就归零。
 */
public class OverlayService extends Service implements Runner.Listener {

    private static final String CH = "gomaton_overlay";
    private static final int NOTI = 2;

    /** 服务在不在。给 Activity 判断"要不要给它发消息"用。 */
    public static volatile boolean RUNNING = false;

    public static final String ACT = "act";
    /** 手动把条显示出来(设置页调样式时预览用)。 */
    public static final String ACT_SHOW = "show";
    /** 收掉(自家界面在前台时)。 */
    public static final String ACT_HIDE = "hide";
    /** 字号/透明度改了,实时重画。 */
    public static final String ACT_RESTYLE = "restyle";
    /** 通知栏的「停止」。 */
    public static final String ACT_STOP = "stoptask";
    /** 通知栏的「暂停/继续」。 */
    public static final String ACT_PAUSE = "pausetask";
    /**
     * 【给内核留的接口】"我马上要注入点击了,这段时间别吃点击"。
     * 带 extra "ms"(默认 400)。内核接上后每次点击/滑动前打一下,
     * 悬浮窗就永远不会抢走自动化自己的那一下。
     */
    public static final String ACT_PASSTHROUGH = "passthrough";

    private final Handler ui = new Handler(Looper.getMainLooper());

    private WindowManager wm;
    private LinearLayout bar;
    private TextView bDot, bText, bStep, bStop, bMic;
    /** 胶囊本体(bar 现在是外层容器:气泡在上、胶囊在下)。 */
    private LinearLayout bPill;
    private WindowManager.LayoutParams lp;

    private boolean shown = false;   // 在不在屏幕上
    private boolean mini = false;    // 缩着没有
    private boolean hidden = false;  // 被 Activity 要求收掉(自家界面在前台)
    private boolean pass = false;    // 正处于"注入穿透"窗口期

    @Override
    public void onCreate() {
        super.onCreate();
        wm = (WindowManager) getSystemService(WINDOW_SERVICE);
        RUNNING = true;
        Cfg.setOverlayOn(this, true);
        com.gomaton.local.Kernel.setToken(Cfg.apiToken(this)); // 同上:悬浮窗也会发暂停/停止
        mini = Cfg.overlayMini(this);
        build();
        notify(true);
        Runner.get().addListener(this);
        // 提前解包语音模型(42MB,首次几秒)。等用户按下麦克风才开始的话,
        // 他会对着一个"还在准备"的条说完一整句话。
        Asr.get().prepare(this, null);
        sync();
    }

    @Override
    public int onStartCommand(Intent i, int flags, int startId) {
        String act = i == null ? null : i.getStringExtra(ACT);
        if (ACT_SHOW.equals(act)) {
            hidden = false;
            show(true);
        } else if (ACT_HIDE.equals(act)) {
            hidden = true;
            show(false);
        } else if (ACT_RESTYLE.equals(act)) {
            applyStyle();
        } else if (ACT_STOP.equals(act)) {
            Runner.get().stop();
        } else if (ACT_PAUSE.equals(act)) {
            Runner.get().pause();
        } else if (ACT_PASSTHROUGH.equals(act)) {
            passthrough(i.getIntExtra("ms", 400));
        }
        // START_STICKY:被系统回收后自己回来。悬浮窗是用户显式开的常驻功能,
        // 不该因为一次内存紧张就无声消失(消失了他也不知道该去哪儿重开)。
        return START_STICKY;
    }

    /**
     * 让悬浮窗让开点击 ms 毫秒 —— 内核每次注入前由 Runner 调这里。
     *
     * 【为什么必须有】注入的点击走系统正常输入派发,那个坐标最顶层的窗口吃掉它。
     * 悬浮窗可拖可点就必然是 touchable,落在它身上的那一下会被它吞掉 ——
     * 表现是自动化"莫名点不动"而日志全正常,最难查的一类。
     */
    public static void passthrough(Context c, int ms) {
        if (!RUNNING) return;
        Intent i = new Intent(c, OverlayService.class);
        i.putExtra(ACT, ACT_PASSTHROUGH);
        i.putExtra("ms", ms);
        try {
            c.startService(i);
        } catch (Exception ignored) {
            // 后台启动服务在高版本可能被拦。服务本来就是前台常驻的,拦了也只是这一次没让开。
        }
    }

    @Override
    public void onDestroy() {

        RUNNING = false;
        Runner.get().removeListener(this);
        hideBubble();   // 独立窗口,不撤会留在屏幕上
        safeRemove();
        super.onDestroy();
    }

    @Override
    public IBinder onBind(Intent i) { return null; }

    // ---- 建窗 ----

    private int dp(float v) { return (int) (v * getResources().getDisplayMetrics().density); }
    private int sw() { return getResources().getDisplayMetrics().widthPixels; }
    private int sh() { return getResources().getDisplayMetrics().heightPixels; }

    private void build() {
        bar   = (LinearLayout) LayoutInflater.from(this).inflate(R.layout.overlay_bar, null);
        bDot  = bar.findViewById(R.id.bDot);
        bText = bar.findViewById(R.id.bText);
        bStep = bar.findViewById(R.id.bStep);
        bStop = bar.findViewById(R.id.bStop);
        bMic  = bar.findViewById(R.id.bMic);
        bPill = bar.findViewById(R.id.bPill);

        bStop.setOnClickListener(v -> Runner.get().stop());

        // 按住说话、松手发送。
        //
        // 【为什么用 onTouch 而不是长按】长按有 500ms 判定延迟,那段时间用户已经在说了,
        // 开头几个字会被吃掉。按下即录最准。
        //
        // 【必须 return true】不返回 true 就收不到后续的 UP —— 松手不会停,一直录下去
        // (表现是"点了麦克风之后再也停不了")。
        bMic.setOnTouchListener((v, e) -> {
            switch (e.getAction()) {
                case MotionEvent.ACTION_DOWN:
                    startVoice();
                    return true;
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL:
                    stopVoice();
                    return true;
            }
            return false;
        });

        int type = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                : WindowManager.LayoutParams.TYPE_PHONE;
        lp = new WindowManager.LayoutParams(
                WindowManager.LayoutParams.WRAP_CONTENT,
                WindowManager.LayoutParams.WRAP_CONTENT, type, flags(), PixelFormat.TRANSLUCENT);
        // 宽度按内容自适应(WRAP_CONTENT),文字那一格另有上限 —— 见 applyForm。
        //
        // 【gravity 定在底部居中,x/y 是相对它的偏移】这样"默认位置"天然就是底部正中
        // (x=0),拖动只是在这个基准上加偏移 —— 换了设备尺寸也不用重算。
        //   x:相对屏幕中线的水平偏移(右正、左负)
        //   y:离屏幕底边的距离(往上为正)
        lp.gravity = Gravity.BOTTOM | Gravity.CENTER_HORIZONTAL;
        int sx0 = Cfg.overlayX(this), sy0 = Cfg.overlayY(this);
        lp.x = sx0 != Integer.MIN_VALUE ? sx0 : 0;
        // 【默认离底 145dp】真机上一格格量出来的:26dp 压在小米桌面的搜索栏上、
        // 72dp 压在 dock 图标上、120dp 还蹭着 dock 的上沿 —— 145dp 才完全让开。
        // 这个高度在别的 App 里也大致避开底部导航/输入框那一条。
        // 反正用户拖得动,默认值只要"多数情况不碍事"就够。
        lp.y = sy0 >= 0 ? sy0 : dp(145);

        // 【可拖】底部居中只是**默认位置**,不是固定位置 —— 胶囊会挡住底下 App 的
        // 底部按钮(发布、输入框…),必须能挪开。拖过之后位置记住,下次还在那儿。
        bar.setOnTouchListener(new Drag());

        applyForm();
        applyStyle();
    }

    /**
     * NOT_FOCUSABLE 一定要有:悬浮件不能抢焦点,否则底下被操作的 App 会失焦 ——
     * 输入法收起、有的 App 还会暂停刷新,而那画面正是我们要观察的。
     * 它同时隐含 NOT_TOUCH_MODAL,所以条以外的点击照样穿透到下面的 App。
     *
     * pass=true 是"内核正在注入"的窗口期,这几百毫秒里整条不吃点击(见 ACT_PASSTHROUGH)。
     */
    private int flags() {
        int f = WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                | WindowManager.LayoutParams.FLAG_LAYOUT_NO_LIMITS;
        if (pass) f |= WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE;
        return f;
    }

    /** 注入穿透窗口期:ms 毫秒内不吃点击。 */
    private void passthrough(int ms) {
        pass = true;
        pushFlags();
        ui.removeCallbacks(passOff);
        ui.postDelayed(passOff, Math.max(50, Math.min(3000, ms)));
    }

    private final Runnable passOff = () -> { pass = false; pushFlags(); };

    private void pushFlags() {
        // 【语音期间绝不动这个窗口】pushFlags 会 wm.updateViewLayout(bar),而在麦克风【被按住说话】时
        // 更新窗口,系统会把正在进行的触摸手势判成 ACTION_CANCEL —— 松手逻辑被提前触发,
        // 表现就是用户报的"语音说着说着突然停/暂停"。触发条件正好是"有时候":当前有任务在执行
        // (Runner 每次注入前都调 passthrough → 这里,见 Runner:191),而用户此刻正按住麦克风
        // 想给新指令 / 打断当前任务 —— 那一下 updateViewLayout 就把他的语音掐断了。
        // 录音优先:语音期间宁可这几百毫秒里 bar 照常吃点击(极小概率的坐标重叠),也不能中断说话。
        if (!shown || voicing) return;
        lp.flags = flags();
        try { wm.updateViewLayout(bar, lp); } catch (Exception ignored) {}
    }

    // ---- 语音输入(按住条上的麦克风说话)----

    /** 正在录音。录音期间条上显示"在听…"和实时识别的字,不显示任务进度。 */
    /** 现在条上显示的是一条"少做了哪一步"的提示 —— 这会儿点条 = 去办,不是收起。 */
    private boolean fixable = false;

    /** 听到了、正在倒计时准备开跑的那一句;非 null 时点条 = 撤销。 */
    private String pending = null;
    private int left = 0;

    private boolean voicing = false;
    private String heard = "";

    /**
     * 开始听。
     *
     * 【录音必须由这个前台服务来做】用户在别的 App 里说话时,我们的 App 是后台,
     * 而安卓 11+ 禁止后台应用访问麦克风 —— 录出来是一片静音,不报错也不崩。
     * 只有"带 microphone 类型的前台服务"能录(见 manifest 里的 foregroundServiceType)。
     */
    private void startVoice() {
        if (voicing) return;
        // 又开口了 = 上一句不作数了(他多半是发现说错了想重说),把它的倒计时撤掉。
        // 不撤的话:他正在说新的一句,旧的那句时间一到就自己跑了。
        if (pending != null) {
            pending = null;
            ui.removeCallbacks(tick);
        }
        if (!Asr.get().ready()) {
            // 首次进来模型可能还在解包(65MB,几秒)。这里顺手催一下,并如实告诉用户等一下。
            heard = "语音还在准备…";
            voicing = false;
            render();
            // 【这句话必须有人来收】早先只写了上面那行,于是"语音还在准备…"会一直
            // 挂在条上不走 —— 模型早就好了,用户还以为坏了。prepare 现在带成败回调,用它。
            Asr.get().prepare(this, ok -> ui.post(() -> {
                heard = ok ? "" : "这个包里没有离线语音";
                render();
                if (!ok) ui.postDelayed(() -> { heard = ""; render(); }, 3000);
            }));
            return;
        }
        voicing = true;
        heard = "";
        render();
        Asr.get().startMic(new Asr.Callback() {
            @Override public void partial(String t) {
                // 边说边显示 —— 用户能看出"它听见了",这一点对信任感很关键
                ui.post(() -> { if (voicing && !t.isEmpty()) { heard = t; renderSoon(); } });
            }
            @Override public void result(String t) {
                ui.post(() -> onHeard(t));
            }
            @Override public void error(String msg) {
                ui.post(() -> { voicing = false; heard = msg; render();
                    ui.postDelayed(() -> { heard = ""; render(); }, 3000); });
            }
        });
    }

    private void stopVoice() {
        if (!voicing) return;
        Asr.get().stopMic();
        // 不在这里清 voicing:最后那一小段音频还在识别,结果由 result 回调送来。
        // 立刻清掉的话条会闪回"待命"再跳成任务,看着像出错了。
        heard = heard.isEmpty() ? "识别中…" : heard;
        render();
        // 兜底:识别回调万一不来(引擎异常),4 秒后自己恢复,别让条卡在"识别中"
        ui.postDelayed(() -> { if (voicing) { voicing = false; heard = ""; render(); } }, 4000);
    }

    /**
     * 听清了一句话 → 直接当任务派下去。
     *
     * 【为什么不弹个确认框】悬浮窗不抢焦点,弹框会把底下被操作的 App 打断;而且多一次
     * 确认就多一次操作。识别出的文字会先显示在条上,跑错了随手按停止就行 —— 停止一直在手边。
     */
    private void onHeard(String text) {
        voicing = false;
        // 【必须先掐掉上一轮的倒计时】否则两个 tick 会同时跑:上一句还在倒计时里,
        // 你又说了一句 —— 旧 tick 照样数到 0,把【上一句】派了出去,而你以为发的是
        // 刚说的这句;紧接着新 tick 又派一次。多说几次就彻底乱套
        // (用户报的"多次语音下达指令会出现混乱")。
        ui.removeCallbacks(tick);
        if (text == null || text.trim().isEmpty()) {
            heard = "没听清,再说一次";
            render();
            ui.postDelayed(() -> { heard = ""; render(); }, 2500);
            return;
        }
        // 【不立刻跑,给 3 秒后悔窗口】听错了、或者话没说完就松手了,这 3 秒里点一下条就撤销。
        //
        // 为什么不用"确认才发送":那会给每一次语音都加一步点击,而绝大多数时候是对的。
        // 倒计时是默认继续、可以打断 —— 既没多一步,又有刹车。
        // (主界面那边不需要这个:那儿有输入框,看得见也改得动,所以是填进去等他点开始。)
        pending = text;
        left = 3;
        heard = "";
        render();
        ui.postDelayed(tick, 1000);
    }

    /** 撤销倒计时中的那一句(点条触发)。 */
    private void cancelPending() {
        pending = null;
        ui.removeCallbacks(tick);
        heard = "已取消";
        render();
        ui.postDelayed(() -> { heard = ""; render(); }, 1500);
    }

    private final Runnable tick = new Runnable() {
        @Override
        public void run() {
            if (pending == null) return;      // 已经被撤销了
            left--;
            if (left > 0) {
                render();
                ui.postDelayed(this, 1000);
                return;
            }
            String goal = pending;
            pending = null;
            render();
            String err = Runner.get().start(OverlayService.this, goal, false);
            if (err != null) showFix(err);
        }
    };

    /**
     * 报一条"少做了哪一步"的提示,并且让这条**点一下就能去办**。
     *
     * 【为什么不能只显示一句话就撤】用户在别的 App 里对着条说了一句,结果条上闪过
     * 一行字就没了 —— 他既不知道自己少做了哪步,也没有任何地方可点。所以这类提示
     * 留久一点(8 秒),而且这段时间里点条 = 直接把 Gomaton 拉到前台。
     */
    private void showFix(String msg) {
        heard = msg;
        fixable = true;
        render();
        ui.postDelayed(() -> {
            if (fixable) { fixable = false; heard = ""; render(); }
        }, 8000);
    }

    /**
     * 把 Gomaton 拉到前台(条上正提示"少做了哪一步"时,点条走这里)。
     *
     * NEW_TASK 是从 Service 起 Activity 的硬性要求;CLEAR_TOP 是为了别在栈里
     * 叠出第二个主界面 —— 用户按返回时会一层层退,看着像卡住了。
     */
    private void openApp() {
        fixable = false;
        heard = "";
        render();
        try {
            Intent i = new Intent(this, MainActivity.class);
            i.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK | Intent.FLAG_ACTIVITY_CLEAR_TOP);
            startActivity(i);
        } catch (Exception ignored) {
            // 后台起 Activity 在高版本可能被拦(没有前台窗口时)。拦了就只是这一次没跳过去,
            // 提示文案本身已经说清该去点哪个按钮了。
        }
    }

    // ---- 两个形态 ----

    /**
     * 展开 ⇄ 缩小。
     *
     * 缩小态只留"呼吸点 + 第几步"——【必须留步号】。只剩一个点的话,用户看得出它还活着,
     * 却不知道跑到哪儿了,于是每次都要点开一次,缩小就白缩了。
     */
    private void applyForm() {
        boolean m = mini;
        bText.setVisibility(m ? View.GONE : View.VISIBLE);
        // 麦克风【待命时也留着】——"说一句话"是这个产品最顺的入口,不该藏起来
        bMic.setVisibility(m ? View.GONE : View.VISIBLE);

        // 【停止:永远占着位置,只在能不能点之间切换】
        // 原来是"没任务就 GONE" —— 一开跑它就冒出来,把右边的东西整体推走,
        // 手指原本对着麦克风,按下去时那儿已经变成别的了。位置恒定才点得准。
        bStop.setVisibility(m ? View.GONE : View.VISIBLE);
        // 【永远可点】只用透明度分主次,不禁用。本地状态可能已经和内核脱节
        // (事件流断过、App 重启过),那时手机还在被操作而按钮却是灰的、点不动 ——
        // 这是最糟的一种"停不下来"。停止是刹车,任何时候都得能踩。
        bStop.setAlpha(Runner.get().busy() ? 1f : 0.45f);

        // 【步号并进文字里,不再单独占一格】它出现/消失同样会推着别的元素走。
        bStep.setVisibility(View.GONE);

        // 【文字区给**固定宽度**,不是上限】按屏宽的 42% 算,所以是随分辨率自适应的。
        //
        // 【为什么必须固定】原来是 wrap_content:模型每一步的动作文案长短不同,
        // 胶囊宽度就一步一变 —— 两端的「停止」和「麦克风」跟着左右横跳,
        // 手指按下去的那一刻按钮已经挪到别的位置了,最常见的后果是**误触停止**
        // (用户反馈的原话:"胶囊按钮不要变动,不然容易被停止")。
        // 固定之后:文字再怎么变,两端按钮纹丝不动。
        bText.setWidth(m ? 0 : (int) (sw() * 0.34f));

        // 胶囊靠自己的内容撑开;两端留足内边距,圆角才像"胶囊"而不是"圆角方块"
        bPill.setPadding(dp(m ? 15 : 18), dp(m ? 10 : 12), dp(m ? 15 : 18), dp(m ? 10 : 12));
        lp.width = WindowManager.LayoutParams.WRAP_CONTENT;
        if (shown) {
            try { wm.updateViewLayout(bar, lp); } catch (Exception ignored) {}
        }
    }

    private void toggleMini() {
        mini = !mini;
        Cfg.setOverlayMini(this, mini);
        applyForm();
        render();
    }

    // ---- 显示/隐藏 ----

    private void show(boolean on) {
        if (hidden && on) return;
        if (on == shown) {
            if (on) render();
            return;
        }
        shown = on;
        try {
            if (on) {
                lp.width = mini ? WindowManager.LayoutParams.WRAP_CONTENT : sw() - dp(20);
                lp.flags = flags();
                clamp();
                wm.addView(bar, lp);
                applyStyle();
                render();
            } else {
                safeRemove();
            }
        } catch (Exception ignored) {
        }
    }

    private void safeRemove() {
        try { if (bar != null) wm.removeView(bar); } catch (Exception ignored) {}
    }

    // ---- 状态同步 ----

    @Override
    public void onRunChanged() {
        // 失败的原因是"少做了哪一步"(没填模型 / 内核没激活)时,这条也要变成可点的 ——
        // 【这两种失败有同步和异步两条路】缺模型是 start() 当场返回的(走 showFix),
        // 而"内核没激活"要真去探一次活,是后台线程里才知道的,只能在这儿接。
        // 少了这一句,用户在别的 App 里说完一句话,看到的还是一行点不动的字。
        if (Runner.get().state() == Runner.State.FAILED && Runner.get().need() != Runner.Need.NONE) {
            fixable = true;
        } else if (Runner.get().busy()) {
            fixable = false;   // 新任务真跑起来了,点条就该恢复成平时的展开/收起
        }
        sync();          // 里面已经会 render,别再来一次(每步任务都白跑两遍布局)
        notify(false);
    }

    /**
     * 【常驻】—— 只要用户开着悬浮窗开关,这颗胶囊就一直在底部,不再"有任务才出现"。
     *
     * 原来是"有任务就显示,收尾 6 秒后撤掉"。真机上用户的反馈是"运行着运行着就看不到了",
     * 原因有好几个,而它们都指向同一件事 —— 一个会自己消失的东西不可信:
     *   ① 任务其实已经结束(失败/完成),6 秒后它就撤了,而用户以为还在跑
     *   ② 服务被系统回收再重建时 Runner 是新的、状态是 IDLE,于是重建后再也不显示
     *   ③ 主界面 onPause 才发 ACT_SHOW —— 从悬浮条语音派的任务根本没经过主界面
     *
     * 常驻之后待命态就是「● 待命 🎤」,很小,而且麦克风一直在手边(那是主入口)。
     */
    private void sync() {
        if (hidden) return;
        show(true);
    }

    private void render() {
        Runner r = Runner.get();
        boolean any = !r.steps().isEmpty();

        // 说话时/倒计时中,把内容放大显示在胶囊上方的气泡里(独立窗口,见 showBubble)
        if (voicing || pending != null) {
            showBubble(pending != null ? pending : (heard.isEmpty() ? "在听…" : heard));
        } else {
            hideBubble();
        }

        // 【倒计时排最前】这几秒里屏幕上唯一要紧的事就是"要不要拦下它"。
        // 期间把停止和麦克风都收掉:此刻能做的动作只有一个 —— 点条取消。
        if (pending != null) {
            bDot.setTextColor(getResources().getColor(R.color.warn));
            bText.setText(left + " 秒后开始:" + pending + "   点这里取消");
            // 【这里也不动按钮的显隐】一动位置就跳,手指按着麦克风的时候最忌讳这个。
            bStop.setAlpha(0.45f);
            return;
        }

        // 【录音/识别的状态优先于任务状态】用户正在说话时,他要看的是"听见了没有",
        // 而不是上一个任务的收尾语。
        if (voicing || !heard.isEmpty()) {
            bDot.setTextColor(getResources().getColor(R.color.warn));
            // fixable 时这行字是可点的(点一下去办),加个「›」提示 —— 见 showFix/openApp
            bText.setText(voicing ? (heard.isEmpty() ? "在听…(松手发送)" : heard)
                                  : (fixable ? heard + "  ›" : heard));
            // 同上:说话期间【绝对不能】改按钮的显隐或尺寸 —— 手指正按在麦克风上,
            // 布局一变就会触发 ACTION_CANCEL,录音直接被判成"松手了"。
            bStop.setAlpha(0.45f);
            return;
        }

        int color;
        String text;
        switch (r.state()) {
            case RUNNING:
                color = R.color.accent;
                // 一行里说的是【动作】,不是模型那段想法(想法要读三行,回 App 看)。
                // 【不要拼"正在…"】动作是模型给的自由文本,拼前缀迟早出病句:
                // 真机上出现过"正在任务完成"。闪动的点 + 步号已经表达了"进行中"。
                text = any ? r.steps().get(r.steps().size() - 1).action : "准备中…";
                break;
            case PAUSED:  color = R.color.warn;   text = "已暂停"; break;
            case DONE:    color = R.color.ok;     text = "已完成"; break;
            case STOPPED: color = R.color.muted;  text = "已停止"; break;
            case FAILED:  color = R.color.danger; text = notEmpty(r.note(), "失败"); break;
            // 需要人工接管:用 warn 色而不是红色 —— 它不是错误,是"该你上手了"
            case TAKEOVER: color = R.color.warn; text = notEmpty(r.note(), "需要你接手"); break;
            default:      color = R.color.muted;  text = "待命";
        }
        if (r.demo() && r.busy()) text = "演示 · " + text;
        // 这会儿点条 = 去把那一步办掉(见 openApp)。加个「›」告诉用户它能点 ——
        // 不加的话这就是一行看着和平时一样、却行为不同的字,没人会去点它。
        if (fixable) text = text + "  ›";

        bDot.setTextColor(getResources().getColor(color));
        // 【步号并进这一行,不单独占一格】它出现/消失会推着两端的按钮走(见 applyForm)
        bText.setText(any && r.busy() ? (r.steps().size() + "步 · " + text) : text);
        // 停止只切透明度,不切显隐、也不禁用 —— 位置恒定手指才点得准,而且任何时候都能踩刹车
        bStop.setAlpha(r.busy() ? 1f : 0.45f);
    }

    private static String notEmpty(String s, String def) {
        return s == null || s.trim().isEmpty() ? def : s;
    }

    // ---- 字号 / 透明度 ----

    private void applyStyle() {
        if (bar == null) return;
        float f = Cfg.overlayFont(this) / 100f;

        // 【基准字号整体调大一档】原来 13/11/12/10sp 在 1440p 的机器上又小又难点,
        // 用户反馈"胶囊有点小,不好点击"。dp/sp 虽然是密度无关的,但基准值本身定小了,
        // 在哪台机器上都小。
        bText.setTextSize(15 * f);
        bStep.setTextSize(13 * f);
        bStop.setTextSize(14 * f);
        bDot.setTextSize(12 * f);
        bMic.setTextSize(18 * f);

        // 【触摸目标不小于 44dp】这是拇指能稳稳点到的下限(Material 给的是 48dp)。
        // 停止和麦克风是这条上仅有的两个按钮,点不准的代价一个是停不下来、
        // 一个是说不了话 —— 宁可胶囊胖一点。字号调大时跟着一起长。
        int touch = dp(44 * Math.max(1f, f));
        bMic.setMinWidth(touch);
        bMic.setMinHeight(touch);
        bStop.setMinHeight(touch);

        // 只压背景 alpha,不动文字。
        //
        // 【背景在 bPill 上,不在 bar 上】bar 现在是外层容器(气泡曾经也挂在它下面),
        // 它自己没有背景 —— 早先这里写的是 bar.getBackground(),于是透明度设置
        // 一直是失效的(改了滑块没有任何反应)。
        //
        // 【为什么不用 View.setAlpha】那个会把文字一起变淡,半透明上的小字直接没法读。
        // mutate() 是必须的 —— 不然改的是资源的共享状态,主界面里同款卡片会跟着变淡。
        //
        // 默认偏实(94%):安卓悬浮窗拿不到系统级毛玻璃,半透明深色压在白底 App 上,
        // 底下的字会穿进条里,两组字叠着谁都读不了(真机实测)。
        Drawable d = bPill.getBackground();
        if (d != null) {
            d = d.mutate();
            d.setAlpha(Math.round(Cfg.overlayAlpha(this) * 255f / 100f));
            bPill.setBackground(d);
        }
        if (shown) render();
    }


    // ---- 拖动 + 点击 ----

    /**
     * 按住拖 = 换位置(松手时吸边);点一下 = 缩小/展开。
     *
     * 判据是位移:超过阈值算拖,否则算点 —— 不这么分的话,手指稍微一抖就变成"拖了一下",
     * 点不动它。
     */
    /**
     * 拖动 + 点击。
     *
     * 【坐标语义和普通悬浮窗不一样】gravity 是 BOTTOM|CENTER_HORIZONTAL,所以:
     *   lp.x 是相对屏幕中线的偏移 → 手指右移,x 增大(同向)
     *   lp.y 是离屏幕底边的距离   → 手指下移,y 【减小】(反向,这里最容易写错)
     *
     * 判据是位移:超过阈值算拖,否则算点 —— 不这么分的话手指稍微一抖就变成"拖了一下",
     * 点不动它。
     */
    private final class Drag implements View.OnTouchListener {
        private int sx, sy, ox, oy;
        private boolean moved;

        @Override
        public boolean onTouch(View v, MotionEvent e) {
            switch (e.getAction()) {
                case MotionEvent.ACTION_DOWN:
                    sx = (int) e.getRawX(); sy = (int) e.getRawY();
                    ox = lp.x; oy = lp.y; moved = false;
                    return true;
                case MotionEvent.ACTION_MOVE:
                    int dx = (int) e.getRawX() - sx, dy = (int) e.getRawY() - sy;
                    if (Math.abs(dx) > dp(6) || Math.abs(dy) > dp(6)) moved = true;
                    lp.x = ox + dx;
                    lp.y = oy - dy;          // 见上:y 是距底距离,和手指方向相反
                    clamp();
                    try { wm.updateViewLayout(bar, lp); } catch (Exception ignored) {}
                    return true;
                case MotionEvent.ACTION_UP:
                case MotionEvent.ACTION_CANCEL:
                    if (!moved) {
                        // 倒计时中 → 撤销那一句(最要紧,排最前);
                        // 正在提示"少做了哪一步"→ 把 App 拉到前台去办;
                        // 平时 → 展开/收起。
                        if (pending != null) cancelPending();
                        else if (fixable) openApp();
                        else toggleMini();
                        return true;
                    }
                    snapBack();
                    Cfg.setOverlayPos(OverlayService.this, lp.x, lp.y);
                    return true;
            }
            return false;
        }
    }

    /** 别让它被拖出屏幕(拖丢了就只能重开悬浮窗才找得回来)。 */
    private void clamp() {
        int w = bar.getWidth() > 0 ? bar.getWidth() : dp(120);
        int h = bar.getHeight() > 0 ? bar.getHeight() : dp(44);
        int halfFree = Math.max(0, (sw() - w) / 2);
        if (lp.x < -halfFree) lp.x = -halfFree;
        if (lp.x > halfFree) lp.x = halfFree;
        if (lp.y < 0) lp.y = 0;
        if (lp.y > sh() - h) lp.y = sh() - h;
    }

    /**
     * 松手时轻微吸附回"底部正中"。
     *
     * 【只在很接近默认位置时才吸】拖走是用户的明确意图(他在躲底下 App 的按钮),
     * 硬拉回去会让人恼火;但手抖偏了几十像素时对齐一下,比留个歪的舒服。
     */
    private void snapBack() {
        if (Math.abs(lp.x) < dp(24)) lp.x = 0;
        if (Math.abs(lp.y - dp(72)) < dp(20)) lp.y = dp(72);
        clamp();
        try { wm.updateViewLayout(bar, lp); } catch (Exception ignored) {}
    }

    /**
     * 节流版的 render —— 说话时用它,别用 render()。
     *
     * 【为什么必须节流】Vosk 的 partial 每秒回调十来次,每次都跑完整的 render
     * (量布局 + 可能的跨进程 updateViewLayout),叠在正在被自动化操作的界面上,
     * 手感就是"悬浮窗有点卡"。人眼看字上屏,每秒 8 次已经绰绰有余。
     *
     * 【是节流不是防抖】防抖(每次来都往后推)在持续说话时永远不会触发,
     * 字就一直不上屏了 —— 这里要的是"最多每 120ms 画一次,但一定会画"。
     */
    private long lastRenderAt = 0L;
    private final Runnable renderTask = () -> {
        lastRenderAt = android.os.SystemClock.uptimeMillis();
        render();
    };

    private void renderSoon() {
        long now = android.os.SystemClock.uptimeMillis();
        long gap = now - lastRenderAt;
        ui.removeCallbacks(renderTask);
        if (gap >= 120) {
            lastRenderAt = now;
            render();
        } else {
            ui.postDelayed(renderTask, 120 - gap);
        }
    }

    // ---- 说话时的大字气泡(独立窗口)----

    private TextView voiceView;
    private WindowManager.LayoutParams voiceLp;
    private boolean voiceShown = false;

    /**
     * 把识别到的字放大显示在胶囊【上方】。
     *
     * 【为什么是独立窗口,不是胶囊里的一个 TextView】胶囊那个窗口是 WRAP_CONTENT ——
     * 气泡的字一多就换行,窗口高度跟着变,**而窗口尺寸变化会让系统把正在进行的触摸
     * 手势判为 ACTION_CANCEL**。那一下正好打在"按住说话"的手指上:松手逻辑被提前执行,
     * 表现就是"说着说着自己就结束了,而且字越多越容易"(用户报的原话)。
     * 拆成独立窗口之后,胶囊那个窗口在整段说话期间尺寸纹丝不动。
     *
     * 另外这个窗口带 NOT_TOUCHABLE:它只负责显示,永远不接触摸,不可能再干扰手势。
     */
    private void showBubble(String text) {
        if (voiceView == null) {
            voiceView = new TextView(this);
            voiceView.setBackgroundResource(R.drawable.voice_bg);
            voiceView.setTextColor(getResources().getColor(R.color.textMain));
            voiceView.setTextSize(17);
            voiceView.setGravity(Gravity.CENTER);
            voiceView.setMaxLines(3);
            voiceView.setEllipsize(android.text.TextUtils.TruncateAt.START);
            voiceView.setPadding(dp(18), dp(12), dp(18), dp(12));
            int type = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                    ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                    : WindowManager.LayoutParams.TYPE_PHONE;
            voiceLp = new WindowManager.LayoutParams(
                    WindowManager.LayoutParams.WRAP_CONTENT,
                    WindowManager.LayoutParams.WRAP_CONTENT, type,
                    WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE
                            | WindowManager.LayoutParams.FLAG_NOT_TOUCHABLE,
                    PixelFormat.TRANSLUCENT);
            voiceLp.gravity = Gravity.BOTTOM | Gravity.CENTER_HORIZONTAL;
        }
        voiceView.setText(text);
        // 跟着胶囊走:同样的水平偏移,竖直方向摞在胶囊上面
        int nx = lp.x;
        int ny = lp.y + (bar.getHeight() > 0 ? bar.getHeight() : dp(44)) + dp(10);
        try {
            if (!voiceShown) {
                voiceView.setMaxWidth(sw() - dp(48));
                voiceLp.x = nx;
                voiceLp.y = ny;
                wm.addView(voiceView, voiceLp);
                voiceShown = true;
            } else if (voiceLp.x != nx || voiceLp.y != ny) {
                // 【只有位置真的变了才调 updateViewLayout】它是跨进程调用
                // (要走到 WindowManagerService)。说话时 partial 每秒回调十来次,
                // 每次都调就是每秒十几次 IPC —— 那正是"悬浮窗有点卡"的来源。
                // 文字变化交给 setText 就够了,WRAP_CONTENT 的窗口会自己重新量。
                voiceLp.x = nx;
                voiceLp.y = ny;
                wm.updateViewLayout(voiceView, voiceLp);
            }
        } catch (Exception ignored) {
        }
    }

    private void hideBubble() {
        if (voiceShown && voiceView != null) {
            try { wm.removeView(voiceView); } catch (Exception ignored) {}
            voiceShown = false;
        }
    }


    // ---- 通知栏:屏幕之外的第二条控制通道 ----

    /**
     * 前台通知。除了让服务活着,它还是**不占屏幕、也抢不到注入点击**的那套控制:
     * 暂停/停止都在这儿,和条上那颗「停止」互为备份。
     *
     * first=true 时走 startForeground(建服务),之后每步 notify 刷新文案。
     */
    private void notify(boolean first) {
        NotificationManager nm = (NotificationManager) getSystemService(Context.NOTIFICATION_SERVICE);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O && nm != null && first) {
            NotificationChannel ch = new NotificationChannel(CH, "执行提示", NotificationManager.IMPORTANCE_LOW);
            ch.setShowBadge(false);
            nm.createNotificationChannel(ch);
        }
        int flag = Build.VERSION.SDK_INT >= 23 ? PendingIntent.FLAG_IMMUTABLE : 0;
        PendingIntent open = PendingIntent.getActivity(this, 0,
                new Intent(this, MainActivity.class), flag);

        Runner r = Runner.get();
        Notification.Builder b = Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? new Notification.Builder(this, CH) : new Notification.Builder(this);
        b.setContentTitle(r.busy() ? (r.demo() ? "演示中" : "执行中") : "Gomaton")
                .setContentText(noteText(r))
                .setSmallIcon(android.R.drawable.ic_menu_compass)
                .setContentIntent(open)
                .setOnlyAlertOnce(true)   // 每步都刷新,不能每步都响一下
                .setOngoing(true);

        // 控制按钮只在跑着的时候给 —— 待命时摆两个点了没反应的按钮属于骗人。
        if (r.busy()) {
            b.addAction(android.R.drawable.ic_media_pause,
                    r.state() == Runner.State.PAUSED ? "继续" : "暂停", svc(ACT_PAUSE, 1, flag));
            b.addAction(android.R.drawable.ic_delete, "停止", svc(ACT_STOP, 2, flag));
        }

        Notification n = b.build();
        if (first) startForeground(NOTI, n);
        else if (nm != null) nm.notify(NOTI, n);
    }

    private String noteText(Runner r) {
        if (!r.busy()) return "常驻中 · 有任务时会在屏幕上提示";
        String s = r.steps().isEmpty() ? "准备中…"
                : r.steps().get(r.steps().size() - 1).action;
        return s + "　·　第 " + r.steps().size() + " 步";
    }

    private PendingIntent svc(String act, int req, int flag) {
        Intent i = new Intent(this, OverlayService.class).putExtra(ACT, act);
        return Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                ? PendingIntent.getForegroundService(this, req, i, flag)
                : PendingIntent.getService(this, req, i, flag);
    }
}
