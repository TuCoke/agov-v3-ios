package com.autoagent;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;

/** 开机自启:已配置且开了自启 → 拉起前台服务(它再拉 agent)。 */
public class BootReceiver extends BroadcastReceiver {
    @Override
    public void onReceive(Context c, Intent intent) {
        if (Config.autoStart(c) && !Config.server(c).isEmpty()) {
            AgentService.startSelf(c);
        }
    }
}
