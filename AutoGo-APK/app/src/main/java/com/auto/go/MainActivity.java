package com.auto.go;

import android.content.Intent;
import android.content.pm.PackageManager;
import android.net.Uri;
import android.os.Bundle;
import android.provider.Settings;

import androidx.appcompat.app.AppCompatActivity;

import com.auto.go.activation.ActivationManager;
import com.auto.go.common.AppConstants;
import com.auto.go.common.AppRuntimeState;
import com.auto.go.common.files.AssetCopier;
import com.auto.go.common.system.AppInfoProvider;
import com.auto.go.common.system.OverlayPermissionChecker;
import com.auto.go.common.system.ToastDisplayer;
import com.auto.go.overlay.FloatingBallService;
import com.auto.go.script.ScriptConstants;
import com.song.privshell.PrivShellManager;

public class MainActivity extends AppCompatActivity implements ActivationManager.ActivationCallback {
    private static final int REQUEST_POST_NOTIFICATIONS = 1002;

    private ActivationManager activationManager;

    @Override
    protected void onCreate(Bundle savedInstanceState) {
        super.onCreate(savedInstanceState);
        setContentView(R.layout.activity_main);

        Bundle extras = getIntent().getExtras();
        if (extras != null) {
            AppRuntimeState.setBootStart(extras.getInt("run", 0) == 1);
        }

        copyBaseResources();

        activationManager = new ActivationManager(this, this);
        new Thread(() -> activationManager.startActivation()).start();
    }

    private void copyBaseResources() {
        AssetCopier.copyToExternalStorage(this, ScriptConstants.SHELL_DEX);
        java.io.File file = new java.io.File(getFilesDir(), ScriptConstants.SHELL_DEX);
        file.setExecutable(true, false);
        file.setReadable(true, false);
        file.setWritable(true);

        AssetCopier.copyToExternalStorage(this, ScriptConstants.RUN_SCRIPT);
        file = new java.io.File(getFilesDir(), ScriptConstants.RUN_SCRIPT);
        file.setExecutable(true, false);
        file.setReadable(true, false);
        file.setWritable(true);
    }

    @Override
    public void onActivationSuccess() {
        PrivShellManager.stopWirelessDebugFlow(this);
        startService(new Intent(this, FloatingBallService.class));
        finishAffinity();
    }

    @Override
    public void onActivationWaiting(int attempts) {
        // Waiting toast is shown directly by ActivationManager for reliability.
    }

    @Override
    public void onNeedOverlayPermission() {
        ToastDisplayer.show(this, "请授予" + AppInfoProvider.getAppName(this) + "悬浮窗权限");
        Intent intent = new Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION,
                Uri.parse("package:" + getPackageName()));
        startActivityForResult(intent, AppConstants.REQUEST_OVERLAY_PERMISSION);
    }

    @Override
    public void onShowWirelessDebugButton() {
        runOnUiThread(() -> {
            if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.TIRAMISU) {
                if (checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS)
                        != PackageManager.PERMISSION_GRANTED) {
                    requestPermissions(
                            new String[]{android.Manifest.permission.POST_NOTIFICATIONS}, REQUEST_POST_NOTIFICATIONS);
                    return;
                }
            }
            activationManager.startWirelessDebug(this);
        });
    }

    @Override
    public void onRequestPermissionsResult(int requestCode,
            @androidx.annotation.NonNull String[] permissions,
            @androidx.annotation.NonNull int[] grantResults) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults);
        if (requestCode == REQUEST_POST_NOTIFICATIONS) {
            if (grantResults.length > 0 && grantResults[0] == PackageManager.PERMISSION_GRANTED) {
                activationManager.startWirelessDebug(this);
            } else {
                ToastDisplayer.show(this, "需要通知权限来显示配对码");
            }
        }
    }

    @Override
    protected void onActivityResult(int requestCode, int resultCode, Intent data) {
        super.onActivityResult(requestCode, resultCode, data);
        if (requestCode == AppConstants.REQUEST_OVERLAY_PERMISSION) {
            if (OverlayPermissionChecker.canDrawOverlaysCompat(this)) {
                startService(new Intent(this, FloatingBallService.class));
                finish();
            }
        }
    }

    @Override
    protected void onDestroy() {
        super.onDestroy();
    }
}
