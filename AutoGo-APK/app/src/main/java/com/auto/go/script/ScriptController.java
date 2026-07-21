package com.auto.go.script;

import android.os.Handler;
import android.os.Looper;
import android.os.Process;

import com.auto.go.common.ThreadUtils;
import com.auto.go.infra.shell.Shell;

/**
 * 脚本控制器
 * 负责脚本的启动、停止、暂停、恢复等操作
 */
public class ScriptController implements ScriptControlGateway {
    
    private final String appDir;
    private final Handler mainHandler;
    private final ScriptCallback callback;
    
    private volatile boolean isRunning = false;
    private volatile boolean isPaused = false;
    private volatile String scriptPid = "0";
    
    public interface ScriptCallback {
        void onScriptStarted();
        void onScriptStopped();
        void onScriptPaused();
        void onScriptResumed();
        void onScriptError(String error);
    }
    
    public ScriptController(String packageName, ScriptCallback callback) {
        this.appDir = ScriptConstants.APP_DIR_PREFIX + packageName;
        this.callback = callback;
        this.mainHandler = new Handler(Looper.getMainLooper());
    }
    
    /**
     * 启动脚本
     */
    @Override
    public void start() {
        if (!isRunning) {
            isRunning = true;
            new Thread(() -> {
                Shell.exec("chmod 755 " + appDir + "/" + ScriptConstants.SCRIPT_BINARY + ";pkill -f " + appDir);
                ThreadUtils.sleep(ScriptConstants.SCRIPT_START_DELAY_MS);
                
                String err = Shell.exec(appDir + "/" + ScriptConstants.SCRIPT_BINARY + " -pid=" + Process.myPid(), true);
                
                if (isRunning) {
                    if (!err.isEmpty()) {
                        mainHandler.post(() -> callback.onScriptError(err));
                    }
                    stop();
                }
            }).start();
            
            mainHandler.post(() -> callback.onScriptStarted());
        }
    }
    
    /**
     * 停止脚本
     */
    @Override
    public void stop() {
        if (isRunning) {
            isRunning = false;
            boolean wasPaused = isPaused;
            isPaused = false;
            killScriptProcess(wasPaused);
            mainHandler.post(() -> callback.onScriptStopped());
        }
    }
    
    /**
     * 暂停脚本
     */
    @Override
    public void pause() {
        if (isRunning && !isPaused) {
            new Thread(() -> {
                Shell.exec("kill -SIGHUP " + scriptPid);
                ThreadUtils.sleep(100);
                Shell.exec("kill -SIGHUP " + scriptPid);
                ThreadUtils.sleep(300);
                Shell.exec("kill -STOP " + scriptPid);
            }).start();
            
            isPaused = true;
            mainHandler.post(() -> callback.onScriptPaused());
        }
    }
    
    /**
     * 恢复脚本
     */
    @Override
    public void resume() {
        if (isRunning && isPaused) {
            new Thread(() -> {
                Shell.exec("kill -CONT " + scriptPid);
                ThreadUtils.sleep(150);
                Shell.exec("kill -SIGCONT " + scriptPid);
            }).start();
            
            isPaused = false;
            mainHandler.post(() -> callback.onScriptResumed());
        }
    }
    
    /**
     * 强制终止所有相关进程
     */
    public void forceKill() {
        isRunning = false;
        boolean wasPaused = isPaused;
        isPaused = false;
        killScriptProcess(wasPaused);
    }
    
    private void killScriptProcess(boolean wasPaused) {
        new Thread(() -> {
            if (wasPaused && !scriptPid.equals("0") && !scriptPid.isEmpty()) {
                Shell.exec("kill -CONT " + scriptPid);
                ThreadUtils.sleep(50);
            }
            Shell.exec("pkill -f " + appDir);
        }).start();
    }
    
    /**
     * 附加到已运行的脚本进程并开始监控
     * 用于 app 被二进制拉起后恢复状态的场景
     */
    @Override
    public void attach(String pid) {
        if (isRunning) return;
        
        this.scriptPid = pid;
        this.isRunning = true;
        this.isPaused = false;
        
        mainHandler.post(() -> callback.onScriptStarted());
        
        // 启动监控线程，使用 shell 权限检测进程
        new Thread(() -> {
            while (isRunning) {
                // 使用 shell 权限检测进程是否存活
                if (Shell.exec("kill -0 " + pid).contains("No such process")) {
                    // 进程已结束
                    if (isRunning) {
                        stop();
                    }
                    break;
                }
                ThreadUtils.sleep(1000);
            }
        }).start();
    }

    public void attachToRunningProcess(String pid) {
        attach(pid);
    }
    
    /**
     * 设置脚本PID
     */
    @Override
    public void setPid(String pid) {
        this.scriptPid = pid;
    }

    public void setScriptPid(String pid) {
        setPid(pid);
    }
    
    /**
     * 获取脚本PID
     */
    public String getScriptPid() {
        return scriptPid;
    }
    
    /**
     * 脚本是否正在运行
     */
    public boolean isRunning() {
        return isRunning;
    }
    
    /**
     * 脚本是否已暂停
     */
    public boolean isPaused() {
        return isPaused;
    }
    
    /**
     * 获取应用目录
     */
    public String getAppDir() {
        return appDir;
    }
}
