package com.gomaton.local.shizuku;

import android.content.Context;
import android.util.Log;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;

/**
 * 这个类不跑在我们的应用进程里 —— Shizuku 会用 app_process 单独把它拉起来,
 * 身份是 shell(uid 2000),正好是内核要的那个身份。
 *
 * 【所以这里不许碰任何应用的东西】没有我们的 Application、没有资源、没有 SharedPreferences。
 * 它只做一件事:收一条命令,用 shell 身份跑掉,把输出回传。
 *
 * 【两个构造函数都得留】Shizuku API v13 起优先用带 Context 的那个,老版本用无参的;
 * 少一个的话在对应版本上会实例化失败,表现是"绑定了但 onServiceConnected 收到空 binder"。
 */
public class ShellService extends IShellService.Stub {

    private static final String TAG = "GomatonShz";

    public ShellService() {
        Log.i(TAG, "ShellService 起来了(无参)");
    }

    public ShellService(Context context) {
        Log.i(TAG, "ShellService 起来了(带 Context)");
    }

    @Override
    public void destroy() {
        Log.i(TAG, "ShellService 退出");
        System.exit(0);
    }

    @Override
    public String whoami() {
        return "uid=" + android.os.Process.myUid() + " pid=" + android.os.Process.myPid();
    }

    @Override
    public String exec(String cmd) {
        StringBuilder out = new StringBuilder();
        try {
            // 【合并 stderr】激活脚本失败时有用的话全在 stderr 上(cp 不动、chmod 不了),
            // 只读 stdout 的话错误原因会整段丢掉,界面上只剩一句"没起来"。
            Process p = new ProcessBuilder("sh", "-c", cmd).redirectErrorStream(true).start();
            BufferedReader r = new BufferedReader(
                    new InputStreamReader(p.getInputStream(), StandardCharsets.UTF_8));
            String line;
            while ((line = r.readLine()) != null) out.append(line).append('\n');
            // 脚本最后是 `nohup … & exit 0`,内核的 fd 已经全脱离这根管子,
            // 所以这里 waitFor 等到的是脚本自己结束,不会被内核吊住。
            p.waitFor();
        } catch (Throwable t) {
            Log.w(TAG, "exec 失败", t);
            out.append("exec 失败: ").append(t);
        }
        return out.toString();
    }
}
