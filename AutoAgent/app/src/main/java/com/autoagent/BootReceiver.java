package com.autoagent;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/**
 * 开机自启:已配置且开了自启 → 拉起前台服务(它再拉 agent)。
 *
 * 【第三道闸:用户勾了"停止内核"就不自启】。这是"停止"最容易漏的一处 ——
 * 前面两处停得再干净,手机一重启这里照样把它拉回来,而用户根本不会把
 * "内核又活了"和"我昨天重启过手机"联系起来。
 *
 * 停止的语义是"保持停着",那就得跨重启还成立。想恢复请到 App 里取消勾选。
 *
 * 【重启后为什么要先开无线调试】安卓在重启时会关掉无线调试（系统行为）。无 root 的机器
 * 靠它拿 shell，关着就等于连不上、agent 起不来 —— 现象是"每次重启都要人再配一次"。
 * 所以这里先尝试把它打开（需要配对时自授的 WRITE_SECURE_SETTINGS，见 Activator），
 * 打开失败也照常往下走：有 root 的机器不依赖它。
 */
public class BootReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context c, Intent intent) {
        if (Config.paused(c)) return;
        if (!Config.autoStart(c) || Config.server(c).isEmpty()) return;

        WirelessDebugging.ensureOn(c);   // 无 root 机器的前提：无线调试关着就永远连不上
        AgentService.startSelf(c);
    }
}
