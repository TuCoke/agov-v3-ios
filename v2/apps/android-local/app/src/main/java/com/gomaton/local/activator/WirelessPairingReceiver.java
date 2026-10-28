package com.gomaton.local.activator;

import android.app.RemoteInput;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.os.Bundle;

/**
 * 收无线调试配对码(通知 RemoteInput 的内联回复)。对标 AutoGo privshell 的 WirelessDebugNotificationReceiver。
 * 取到码 → 后台线程:mDNS 找配对服务 + libadb 配对 + tcpip + 起 agent,进度回写通知。
 */
public class WirelessPairingReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context context, Intent intent) {
        if (!WirelessPairing.ACTION_SUBMIT.equals(intent.getAction())) return;
        Bundle res = RemoteInput.getResultsFromIntent(intent);
        CharSequence cc = res != null ? res.getCharSequence(WirelessPairing.KEY_CODE) : null;
        String c0 = cc != null ? cc.toString().trim() : "";
        // 【回退:普通 extra 也认】通知里的 RemoteInput 是正常路径;这条回退是给排查用的
        // (我们可以让用户用一条 adb 命令把码送进来,而不是隔着屏幕教他下拉通知栏)。
        // 这个 receiver 是 exported=false,只有本应用和 shell 能发,不构成对外入口。
        if (c0.isEmpty()) {
            String ex = intent.getStringExtra(WirelessPairing.KEY_CODE);
            if (ex != null) c0 = ex.trim();
        }
        final String code = c0;
        final Context app = context.getApplicationContext();
        if (code.isEmpty()) {
            WirelessPairing.post(app, "配对码为空,请重新下拉通知输入", false);
            return;
        }
        WirelessPairing.post(app, "配对中…(码 " + code + ")", false);
        final PendingResult pr = goAsync(); // 让进程在异步配对期间别被回收
        new Thread(() -> {
            boolean ok = false;
            // 【把最后一条进展留下来】原来 finally 里用一句固定的"激活失败——确认已点…"
            // 覆盖掉了真实原因(配对码不对?配对成了但连不上?),用户看到的永远是同一句
            // 套话,而我们也没法从他那儿问出到底卡在哪一步。
            final String[] last = {""};
            try {
                ok = Activator.wirelessPairAndActivate(app, code, s -> {
                    last[0] = s;
                    WirelessPairing.post(app, s, false);
                });
            } catch (Throwable t) {
                last[0] = "配对异常: " + t.getMessage();
            } finally {
                if (ok) {
                    // 【记一笔"配过了"】下次失败时才能说对话:是"第一次要配对"还是"配对失效了"
                    com.gomaton.local.Cfg.setPairedOnce(app, true);
                    com.gomaton.local.Activation.get().ok("wireless");
                    WirelessPairing.post(app, "✓ 已激活,内核已在后台运行", true);
                } else {
                    String why = last[0].isEmpty()
                            ? "激活失败 —— 确认已点『使用配对码配对设备』,再重新下拉输入配对码"
                            : last[0];
                    // 也推到主界面的激活卡:用户填完码大概会回 App 看,别让他只能盯着通知栏
                    com.gomaton.local.Activation.get().needsUser(why);
                    WirelessPairing.post(app, why, false);
                }
                pr.finish();
            }
        }, "wireless-pair").start();
    }
}
