package com.gomaton.local;

import android.content.Context;
import android.graphics.Color;
import android.view.Gravity;
import android.view.View;
import android.widget.LinearLayout;
import android.widget.TextView;

/**
 * 一步的数据 + 它长什么样。
 *
 * 【为什么把画法也放这儿】主界面的执行卡和悬浮面板显示的是同一份步骤流,
 * 两处各画一遍必然会走形(改了一处忘了另一处)。这里出一个 View,两边都用它。
 *
 * 版式:【编号在左,动作在右】—— 一步一行,从上往下扫一眼就是一串步号。
 * 模型的想法【不渲染】(见 card() 里的说明):它一步三四行,十几步就把
 * 真正有用的那行动作埋掉了。想法留在数据里,给诊断包用。
 */
public final class Steps {

    /** 一步。thinking = 模型这一步的想法;action = 它最后落到手机上的动作。 */
    public static final class Step {
        public final int no;
        public final String thinking;
        public final String action;
        public final String level; // info / ok / warn / err
        /** 这一步是什么时候发生的。排查"卡在哪一步、卡了多久"时,时间比步号有用得多。 */
        public final String time;

        public Step(int no, String thinking, String action, String level) {
            this.no = no;
            this.thinking = thinking;
            this.action = action;
            this.level = level == null ? "info" : level;
            this.time = new java.text.SimpleDateFormat("HH:mm:ss", java.util.Locale.US)
                    .format(new java.util.Date());
        }
    }

    /**
     * 要不要把模型的想法渲染出来。默认【不要】—— 见 card() 里那段说明。
     * 留成常量而不是删掉那段代码:排查时改一行就能看,不用重写渲染。
     */
    private static final boolean SHOW_THINKING = false;

    private static int dp(Context c, float v) {
        return (int) (v * c.getResources().getDisplayMetrics().density);
    }

    /**
     * 画一张步骤卡。
     * compact=true 是悬浮窗那一档:字号小一点、内边距紧一点,盖在别人 App 上时少挡地方。
     */
    public static View card(Context c, Step s, boolean compact) {
        return card(c, s, compact, 1f);
    }

    /**
     * 带字号缩放的版本(悬浮窗用)。font=1 是原样,0.8~1.4 由用户在设置里拖。
     * 缩放只作用在字号上,内边距/圆点跟着一起缩一点,免得字大了框还是原来那么小。
     */
    public static View card(Context c, Step s, boolean compact, float font) {
        LinearLayout row = new LinearLayout(c);
        row.setOrientation(LinearLayout.HORIZONTAL);
        row.setBackgroundResource(R.drawable.step_bg);
        int pad = dp(c, compact ? 11 : 14);
        row.setPadding(pad, pad, pad, pad);
        LinearLayout.LayoutParams lp = new LinearLayout.LayoutParams(
                LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT);
        lp.bottomMargin = dp(c, compact ? 8 : 10);
        row.setLayoutParams(lp);

        // 左列:步号圆点
        TextView no = new TextView(c);
        no.setText(String.valueOf(s.no));
        no.setTextColor(Color.WHITE);
        no.setTextSize((compact ? 11 : 12) * font);
        no.setGravity(Gravity.CENTER);
        no.setBackgroundResource(R.drawable.dot_num);
        int d = dp(c, (compact ? 22 : 24) * font);
        LinearLayout.LayoutParams nlp = new LinearLayout.LayoutParams(d, d);
        nlp.rightMargin = dp(c, 10);
        nlp.topMargin = dp(c, 1);
        row.addView(no, nlp);

        // 右列:动作(想法不渲染)
        LinearLayout col = new LinearLayout(c);
        col.setOrientation(LinearLayout.VERTICAL);
        row.addView(col, new LinearLayout.LayoutParams(0,
                LinearLayout.LayoutParams.WRAP_CONTENT, 1f));

        // 【模型的想法不显示】。
        //
        // 它一步就是三四行("用户要求…当前屏幕显示的是…我可以看到屏幕上有…"),
        // 十几步铺下来整页都是字,而用户真正想知道的只有"它现在在干什么"——
        // 那一行动作反而被埋掉了(真机上一眼就看出来了)。
        //
        // 想法仍然存在 Step.thinking 里,不显示只是不渲染:排查要看它的时候
        // 走诊断包/内核日志,那儿屏幕是自己的、爱多长都行。
        if (SHOW_THINKING && s.thinking != null && !s.thinking.isEmpty()) {
            TextView t = new TextView(c);
            t.setText(s.thinking);
            t.setTextColor(c.getResources().getColor(R.color.muted));
            t.setTextSize((compact ? 12.5f : 13) * font);
            t.setLineSpacing(dp(c, 3), 1f);
            col.addView(t);
        }

        if (s.action != null && !s.action.isEmpty()) {
            LinearLayout line = new LinearLayout(c);
            line.setOrientation(LinearLayout.HORIZONTAL);
            line.setGravity(Gravity.CENTER_VERTICAL);
            LinearLayout.LayoutParams llp = new LinearLayout.LayoutParams(
                    LinearLayout.LayoutParams.MATCH_PARENT, LinearLayout.LayoutParams.WRAP_CONTENT);
            llp.topMargin = dp(c, 7);
            col.addView(line, llp);

            TextView a = new TextView(c);
            a.setText("• " + s.action);
            a.setTextColor(c.getResources().getColor(colorOf(s.level)));
            // 想法不显示了,动作就是这张卡的主角 —— 字号提一档,别还是"附注"的样子
            a.setTextSize((compact ? 12.5f : 14.5f) * font);
            line.addView(a, new LinearLayout.LayoutParams(0,
                    LinearLayout.LayoutParams.WRAP_CONTENT, 1f));

            // 时间靠右、压得很淡:平时不抢眼,真要查"卡了多久"时它就在那儿。
            TextView tm = new TextView(c);
            tm.setText(s.time);
            tm.setTextColor(c.getResources().getColor(R.color.hint));
            tm.setTextSize((compact ? 10 : 11) * font);
            line.addView(tm);
        }
        return row;
    }

    private static int colorOf(String level) {
        switch (level) {
            case "ok":   return R.color.ok;
            case "warn": return R.color.warn;
            case "err":  return R.color.danger;
            default:     return R.color.accent;
        }
    }

    private Steps() {}
}
