package com.autogov.launcher;

import android.app.Activity;
import android.os.Bundle;
import android.widget.TextView;

/**
 * 启动器：把 Go 运行时拉起来。
 *
 * 与 AutoGo 的 app 启动器同构——APK 只负责进程/权限/Activity，业务在 libAutoGo.so 里。
 */
public class MainActivity extends Activity {
    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);

        TextView tv = new TextView(this);
        tv.setText("AutoAgent Go 运行时启动中…");
        tv.setTextSize(18);
        setContentView(tv);

        GoJni.setContext(this);
        GoJni.goStart();
    }
}
