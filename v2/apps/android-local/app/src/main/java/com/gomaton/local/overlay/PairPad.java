package com.gomaton.local.overlay;

import android.content.Context;
import android.graphics.PixelFormat;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.view.Gravity;
import android.view.LayoutInflater;
import android.view.View;
import android.view.WindowManager;
import android.widget.LinearLayout;
import android.widget.TextView;

import com.gomaton.local.Activation;
import com.gomaton.local.Cfg;
import com.gomaton.local.R;
import com.gomaton.local.activator.Activator;

/**
 * 配对码输入面板 —— 一个浮在系统「与设备配对」框上面的小键盘。
 *
 * 【为什么要有它】免电脑激活的最后一步是把系统给的 6 位配对码交给我们,而这一步
 * 卡住了所有小白用户。原来走的是通知栏的内联回复(Shizuku 的做法):
 * 下拉通知栏 → 展开那条通知 → 点「填码并激活」→ 输入。**四步,而且 MIUI 上
 * 通知默认折叠**——真机上我用自动化都没点开它,普通用户更不可能。
 *
 * 【为什么可以用悬浮窗,当初却以为不行】那个配对码框是系统设置的一个 Dialog,
 * 普通 Activity 顶不上去 —— 所以当初的结论是"只有通知能浮在它上面"。
 * 但 `TYPE_APPLICATION_OVERLAY` 的层级本来就在应用窗口之上,一样能浮上去,
 * 而且**能和那 6 位码同屏**:用户看着码、在上面直接点数字,不用记、不用切走。
 *
 * 【为什么自己画键盘,不用系统输入法】用输入法就必须让这个窗口可获焦 ——
 * 而它正压在系统那个框上面,抢焦点有风险;输入法弹出来还会把底下的码挡住。
 * 自绘键盘让窗口一直保持 `FLAG_NOT_FOCUSABLE`:不碰底下的系统框、不弹输入法,
 * 而且点数字本来就比打字更适合这个场景。
 */
public final class PairPad {

    private static PairPad I;

    private final Context ctx;
    private final WindowManager wm;
    private final Handler ui = new Handler(Looper.getMainLooper());
    private View root;
    private TextView tvCode, tvHint;
    private final StringBuilder code = new StringBuilder();
    private volatile boolean working = false;

    private PairPad(Context c) {
        this.ctx = c.getApplicationContext();
        this.wm = (WindowManager) ctx.getSystemService(Context.WINDOW_SERVICE);
    }

    /** 显示面板(幂等)。返回是否真的挂上去了 —— 挂不上得让调用方能告诉用户。 */
    public static synchronized boolean show(Context c) {
        if (I == null) I = new PairPad(c);
        return I.open();
    }

    /** 收掉面板。 */
    public static synchronized void hide() {
        if (I != null) I.close();
    }

    public static synchronized boolean showing() {
        return I != null && I.root != null;
    }

    private boolean open() {
        if (root != null) return true;
        try {
            root = LayoutInflater.from(ctx).inflate(R.layout.pair_pad, null);
        } catch (Throwable e) {
            android.util.Log.w("Gomaton", "[pairpad] 布局展开失败: " + e);
            return false;
        }
        tvCode = root.findViewById(R.id.pCode);
        tvHint = root.findViewById(R.id.pHint);
        root.findViewById(R.id.pClose).setOnClickListener(v -> close());

        buildKeys();
        render();

        WindowManager.LayoutParams lp = new WindowManager.LayoutParams(
                WindowManager.LayoutParams.WRAP_CONTENT,
                WindowManager.LayoutParams.WRAP_CONTENT,
                Build.VERSION.SDK_INT >= Build.VERSION_CODES.O
                        ? WindowManager.LayoutParams.TYPE_APPLICATION_OVERLAY
                        : WindowManager.LayoutParams.TYPE_PHONE,
                // NOT_FOCUSABLE:不抢焦点,底下那个系统配对框照常显示;
                // 它隐含 NOT_TOUCH_MODAL,所以面板以外的点击照样落到下面去。
                WindowManager.LayoutParams.FLAG_NOT_FOCUSABLE,
                PixelFormat.TRANSLUCENT);
        // 【放屏幕上半部分】系统那个配对框在下半屏,压住它就等于让用户看不见码了。
        lp.gravity = Gravity.TOP | Gravity.CENTER_HORIZONTAL;
        lp.y = dp(80);
        try {
            wm.addView(root, lp);
            return true;
        } catch (Throwable e) {
            // 【不能静默】挂不上去的时候用户看到的是"点了没反应",而这一步是
            // 免电脑激活的最后一关 —— 原因必须留下来,也必须告诉他。
            android.util.Log.w("Gomaton", "[pairpad] 挂不上悬浮窗: " + e);
            root = null;
            return false;
        }
    }

    private void close() {
        if (root != null) {
            try { wm.removeView(root); } catch (Exception ignored) {}
            root = null;
        }
        code.setLength(0);
        working = false;
    }

    // ---- 键盘 ----

    private void buildKeys() {
        int[] rows = {R.id.pRow1, R.id.pRow2, R.id.pRow3, R.id.pRow4};
        String[][] keys = {
                {"1", "2", "3"},
                {"4", "5", "6"},
                {"7", "8", "9"},
                {"⌫", "0", "确定"},
        };
        for (int r = 0; r < rows.length; r++) {
            LinearLayout row = root.findViewById(rows[r]);
            for (int i = 0; i < keys[r].length; i++) {
                row.addView(key(keys[r][i]), lpKey(i));
            }
        }
    }

    private LinearLayout.LayoutParams lpKey(int idx) {
        LinearLayout.LayoutParams p = new LinearLayout.LayoutParams(0, dp(48), 1f);
        p.leftMargin = idx == 0 ? 0 : dp(8);
        return p;
    }

    private TextView key(String label) {
        TextView t = new TextView(ctx);
        t.setText(label);
        t.setGravity(Gravity.CENTER);
        t.setTextSize("确定".equals(label) ? 14 : 18);
        boolean ok = "确定".equals(label);
        t.setTextColor(ok ? 0xFFFFFFFF : ctx.getResources().getColor(R.color.textMain));
        t.setBackgroundResource(ok ? R.drawable.btn_primary : R.drawable.btn_neutral);
        t.setOnClickListener(v -> onKey(label));
        return t;
    }

    private void onKey(String k) {
        if (working) return;                       // 正在配对,别让他改数字
        if ("⌫".equals(k)) {
            if (code.length() > 0) code.deleteCharAt(code.length() - 1);
        } else if ("确定".equals(k)) {
            submit();
            return;
        } else if (code.length() < 6) {
            code.append(k);
        }
        render();
        // 【满 6 位就自动提交】配对码固定 6 位,还要他再点一次"确定"是多余的一步。
        if (code.length() == 6) submit();
    }

    private void render() {
        StringBuilder s = new StringBuilder();
        for (int i = 0; i < 6; i++) {
            if (i > 0) s.append(' ');
            s.append(i < code.length() ? code.charAt(i) : '-');
        }
        tvCode.setText(s.toString());
    }

    // ---- 配对 ----

    private void submit() {
        if (working) return;
        if (code.length() != 6) {
            tvHint.setText("配对码是 6 位数字,再看一眼下面那个框");
            return;
        }
        working = true;
        tvHint.setText("正在配对…(十几秒,别关那个框)");
        final String c = code.toString();
        new Thread(() -> {
            boolean ok = false;
            final String[] last = {""};
            try {
                ok = Activator.wirelessPairAndActivate(ctx, c, s -> {
                    last[0] = s;
                    ui.post(() -> { if (tvHint != null) tvHint.setText(s); });
                });
            } catch (Throwable t) {
                last[0] = "配对出错: " + t.getMessage();
            }
            final boolean done = ok;
            ui.post(() -> {
                working = false;
                if (done) {
                    Cfg.setPairedOnce(ctx, true);
                    Activation.get().ok("wireless");
                    if (tvHint != null) tvHint.setText("✓ 成了,内核已经在跑了");
                    // 停两秒让他看见这句话,再收掉面板
                    ui.postDelayed(PairPad::hide, 2000);
                } else {
                    code.setLength(0);
                    render();
                    if (tvHint != null) {
                        tvHint.setText(last[0].isEmpty()
                                ? "没成功 —— 重新点一次「使用配对码配对设备」拿个新码"
                                : last[0]);
                    }
                    Activation.get().needsUser(last[0].isEmpty() ? "配对没成功,再拿一个新码试一次" : last[0]);
                }
            });
        }, "pairpad").start();
    }

    private int dp(float v) {
        return (int) (v * ctx.getResources().getDisplayMetrics().density);
    }
}
