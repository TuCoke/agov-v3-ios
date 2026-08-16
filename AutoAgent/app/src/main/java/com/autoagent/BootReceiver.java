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
 */
public class BootReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context c, Intent intent) {
        if (Config.paused(c)) return;
        if (Config.autoStart(c) && !Config.server(c).isEmpty()) {
            AgentService.startSelf(c);
        }
    }
}
