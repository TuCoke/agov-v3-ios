package com.autoagent.activator;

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
        final String code = cc != null ? cc.toString().trim() : "";
        final Context app = context.getApplicationContext();
        if (code.isEmpty()) {
            WirelessPairing.post(app, "配对码为空,请重新下拉通知输入", false);
            return;
        }
        WirelessPairing.post(app, "配对中…(码 " + code + ")", false);
        final PendingResult pr = goAsync(); // 让进程在异步配对期间别被回收
        new Thread(() -> {
            boolean ok = false;
            try {
                ok = Activator.wirelessPairAndActivate(app, code, s -> WirelessPairing.post(app, s, false));
            } catch (Throwable t) {
                WirelessPairing.post(app, "配对异常: " + t.getMessage(), false);
            } finally {
                WirelessPairing.post(app, ok ? "✓ 已激活,agent 已在后台运行" : "激活失败——确认已点『使用配对码配对设备』,再重新下拉输入配对码重试", ok);
                pr.finish();
            }
        }, "wireless-pair").start();
    }
}
