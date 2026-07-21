package com.auto.go.overlay;

import android.annotation.SuppressLint;
import android.app.Service;
import android.content.BroadcastReceiver;
import android.content.ComponentName;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.content.pm.PackageManager;
import android.content.pm.ServiceInfo;
import android.os.Build;
import android.os.Bundle;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import android.util.Log;

import com.auto.go.common.AppConstants;
import com.auto.go.common.AppRuntimeState;
import com.auto.go.common.ThreadUtils;
import com.auto.go.control.AutoGoControlCenter;
import com.auto.go.control.ControlServer;
import com.auto.go.control.HttpControlServer;
import com.auto.go.script.ScriptControlGateway;
import com.auto.go.script.ScriptController;
import com.auto.go.script.js.JavaScriptEngine;
import com.auto.go.script.js.JavaScriptEngines;
import com.auto.go.script.js.JavaScriptExecutionException;
import com.auto.go.scriptui.ScriptUiController;
import com.auto.go.scriptui.ScriptUiRegistry;
import com.auto.go.webui.WebUiLaunchStore;
import com.auto.go.webui.WebViewFloatingService;
import com.song.privshell.PrivShellManager;

import java.io.IOException;
import java.nio.ByteBuffer;
import java.util.Objects;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;
import java.util.concurrent.atomic.AtomicReference;

/**
 * 悬浮球服务
 * 应用的核心服务，负责生命周期协调、脚本状态编排和 overlay 能力门面。
 */
public class FloatingBallService extends Service implements
        FloatingBallManager.FloatingBallCallback,
        ScriptController.ScriptCallback,
        OverlayControlGateway,
        AutoGoControlCenter.CommandTarget,
        HttpControlServer.Handler {

    private FloatingBallManager floatingBallManager;
    private ScriptController scriptController;
    private ScriptControlGateway scriptGateway;
    private OverlayDialogPresenter dialogPresenter;
    private OverlayToastPresenter toastPresenter;
    private ServiceNotificationController notificationController;
    private JavaScriptEngine javaScriptEngine;
    private ScriptUiController scriptUiController;
    private Handler handler;

    private boolean showingUi = false;

    private final BroadcastReceiver orientationChangeReceiver = new BroadcastReceiver() {
        @Override
        public void onReceive(Context context, Intent intent) {
            if (Objects.equals(intent.getAction(), Intent.ACTION_CONFIGURATION_CHANGED)) {
                floatingBallManager.updateOrientation();
            }
        }
    };

    @SuppressLint("UnspecifiedRegisterReceiverFlag")
    @Override
    public void onCreate() {
        super.onCreate();
        AutoGoControlCenter.setHttpHandler(this);
        AutoGoControlCenter.start(getApplicationContext());

        handler = new Handler(Looper.getMainLooper());
        initComponents();
        registerReceivers();
        checkAutoStart();
        notificationController.startForegroundNotification();
        AutoGoControlCenter.attach(this);
    }

    private void initComponents() {
        floatingBallManager = new FloatingBallManager(this, this);
        scriptController = new ScriptController(getPackageName(), this);
        scriptGateway = scriptController;
        toastPresenter = new OverlayToastPresenter(this, handler);
        dialogPresenter = new OverlayDialogPresenter(this, handler, toastPresenter);
        notificationController = new ServiceNotificationController(this);
        javaScriptEngine = JavaScriptEngines.rhino();
        scriptUiController = new ScriptUiController(getApplicationContext());
    }

    @SuppressLint("UnspecifiedRegisterReceiverFlag")
    private void registerReceivers() {
        IntentFilter orientationFilter = new IntentFilter(Intent.ACTION_CONFIGURATION_CHANGED);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            registerReceiver(orientationChangeReceiver, orientationFilter, Context.RECEIVER_NOT_EXPORTED);
        } else {
            registerReceiver(orientationChangeReceiver, orientationFilter);
        }
    }

    private void checkAutoStart() {
        if (!AppRuntimeState.isBootStart()) {
            ComponentName componentName = new ComponentName(this, FloatingBallService.class);
            try {
                ServiceInfo serviceInfo = getPackageManager().getServiceInfo(componentName, PackageManager.GET_META_DATA);
                Bundle metaData = serviceInfo.metaData;
                if (metaData != null) {
                    AppRuntimeState.setBootStart(metaData.getBoolean(AppConstants.META_AUTORUN, false));
                }
            } catch (PackageManager.NameNotFoundException ignored) {
            }
        }

        if (AppRuntimeState.isBootStart()) {
            new Thread(() -> {
                ThreadUtils.sleep(1000);
                scriptGateway.start();
            }).start();
        }
    }

    @Override
    public int onStartCommand(Intent intent, int flags, int startId) {
        floatingBallManager.show();
        handleStartupIntent(intent);
        return super.onStartCommand(intent, flags, startId);
    }

    private void handleStartupIntent(Intent intent) {
        if (intent == null) {
            return;
        }

        String pid = intent.getStringExtra("script_pid");
        if (pid == null || pid.trim().isEmpty()) {
            return;
        }

        if (intent.getBooleanExtra("script_running", false)) {
            scriptGateway.attach(pid.trim());
        } else {
            scriptGateway.setPid(pid.trim());
        }
    }

    @Override
    public void onDestroy() {
        super.onDestroy();

        if (scriptController.isRunning() || scriptController.isPaused()) {
            scriptController.forceKill();
        }

        hideMainUi();
        scriptUiController.close();
        dialogPresenter.dismissAll();
        floatingBallManager.hide();
        AutoGoControlCenter.detach(this);
        AutoGoControlCenter.setHttpHandler(null);
        AutoGoControlCenter.stop();

        unregisterReceiver(orientationChangeReceiver);
        PrivShellManager.release(this);

        System.exit(0);
    }

    @Override
    public IBinder onBind(Intent intent) {
        return null;
    }

    @Override
    public void onStartClicked() {
        if (scriptController.isRunning()) {
            scriptGateway.stop();
        } else {
            scriptGateway.start();
        }
    }

    @Override
    public void onPauseClicked() {
        if (scriptController.isPaused()) {
            scriptGateway.resume();
        } else {
            scriptGateway.pause();
        }
    }

    @Override
    public void onCloseClicked() {
        scriptController.forceKill();
        stopSelf();
    }

    @Override
    public void onScriptStarted() {
        hideMainUi();
        floatingBallManager.setRunningState();
    }

    @Override
    public void onScriptStopped() {
        closeScriptDrivenUi();
        floatingBallManager.setStoppedState();
    }

    @Override
    public void onScriptPaused() {
        floatingBallManager.setPausedState();
    }

    @Override
    public void onScriptResumed() {
        floatingBallManager.setResumedState();
    }

    @Override
    public void onScriptError(String error) {
        stopScriptBeforeAlert();
        showInternalAlert(new AlertRequest("出错啦!", error, null, true));
    }

    @Override
    public void showMainUi(String url) {
        Log.d("FloatingBallService", "showMainUi called, url=" + url + ", showingUi=" + showingUi);
        if (!showingUi) {
            showingUi = true;
            try {
                WebUiLaunchStore.savePendingUrl(this, url);
                startService(new Intent(this, WebViewFloatingService.class));
            } catch (Exception e) {
                Log.e("FloatingBallService", "Failed to start WebViewFloatingService: " + e.getMessage(), e);
                showingUi = false;
            }
        }
    }

    @Override
    public void hideMainUi() {
        if (showingUi) {
            showingUi = false;
            WebUiLaunchStore.clearPendingUrl(this);
            stopService(new Intent(this, WebViewFloatingService.class));
        }
    }

    @Override
    public void moveBall(int side, int y) {
        runOnMainThread(() -> floatingBallManager.moveTo(side, y));
    }

    private void showInternalAlert(AlertRequest request) {
        dialogPresenter.showAlert(request);
    }

    private void stopScriptBeforeAlert() {
        closeScriptDrivenUi();
        if (scriptController.isRunning() || scriptController.isPaused()) {
            scriptGateway.stop();
        }
    }

    private void closeScriptDrivenUi() {
        hideMainUi();
        scriptUiController.close();
    }

    @Override
    public HttpControlServer.Response handle(HttpControlServer.Request request) {
        if (request == null) {
            return HttpControlServer.json(400, HttpControlServer.errorJson("bad request"));
        }

        if (!"GET".equalsIgnoreCase(request.getMethod())) {
            return HttpControlServer.json(405, HttpControlServer.errorJson("only GET is supported"));
        }

        switch (request.getPath()) {
            case "/task":
                return handleHttpTaskRequest(request);
            case "/float":
                return handleHttpFloatRequest(request);
            default:
                return HttpControlServer.json(404, HttpControlServer.errorJson("unsupported path"));
        }
    }

    private HttpControlServer.Response handleHttpTaskRequest(HttpControlServer.Request request) {
        String cmd = request.getQuery("cmd");
        if (cmd == null || cmd.trim().isEmpty()) {
            return HttpControlServer.json(400, HttpControlServer.errorJson("cmd is empty"));
        }

        switch (cmd.trim()) {
            case "start":
                scriptGateway.start();
                break;
            case "stop":
                scriptGateway.stop();
                break;
            case "pause":
                scriptGateway.pause();
                break;
            case "resume":
                scriptGateway.resume();
                break;
            default:
                return HttpControlServer.json(400, HttpControlServer.errorJson("unsupported cmd"));
        }

        return HttpControlServer.json(
                200,
                HttpControlServer.okJson(
                        HttpControlServer.jsonField("path", "/task") + ","
                                + HttpControlServer.jsonField("cmd", cmd.trim())
                )
        );
    }

    private HttpControlServer.Response handleHttpFloatRequest(HttpControlServer.Request request) {
        String xValue = request.getQuery("x");
        String yValue = request.getQuery("y");
        if (xValue == null || yValue == null) {
            return HttpControlServer.json(400, HttpControlServer.errorJson("x or y is missing"));
        }

        final int side;
        final int y;
        try {
            side = Integer.parseInt(xValue.trim());
            y = Integer.parseInt(yValue.trim());
        } catch (NumberFormatException e) {
            return HttpControlServer.json(400, HttpControlServer.errorJson("x or y is invalid"));
        }

        runOnMainThread(() -> floatingBallManager.moveTo(side, y));
        return HttpControlServer.json(
                200,
                HttpControlServer.okJson(
                        HttpControlServer.jsonField("path", "/float") + ","
                                + HttpControlServer.jsonField("x", side) + ","
                                + HttpControlServer.jsonField("y", y)
                )
        );
    }

    @Override
    public ControlServer.Response handleControlRequest(ControlServer.Request request) {
        try {
            switch (request.getCommand()) {
                case ControlServer.COMMAND_RUN_JS:
                    return handleRunJsRequest(request);
                case ControlServer.COMMAND_SHOW_UI:
                    return handleShowUiRequest(request);
                case ControlServer.COMMAND_CLOSE_UI:
                    return handleCloseUiRequest(request);
                case ControlServer.COMMAND_MOVE_BALL:
                    return handleMoveBallRequest(request);
                case ControlServer.COMMAND_SET_PID:
                    return handleSetPidRequest(request);
                case ControlServer.COMMAND_ALERT:
                    return handleAlertRequest(request);
                case ControlServer.COMMAND_INPUT_ALERT:
                    return handleInputAlertRequest(request);
                case ControlServer.COMMAND_TOAST:
                    return handleToastRequest(request);
                default:
                    return ControlServer.error(
                            request.getMessageId(),
                            ControlServer.STATUS_INVALID_COMMAND,
                            "Unsupported command: " + request.getCommand()
                    );
            }
        } catch (IOException e) {
            return ControlServer.error(
                    request.getMessageId(),
                    ControlServer.STATUS_INVALID_REQUEST,
                    e.getMessage()
            );
        } catch (Exception e) {
            return ControlServer.error(
                    request.getMessageId(),
                    ControlServer.STATUS_INTERNAL_ERROR,
                    e.getMessage()
            );
        }
    }

    private ControlServer.Response handleRunJsRequest(ControlServer.Request request) throws IOException {
        ByteBuffer buffer = ControlServer.payloadBuffer(request);
        String contextId = ControlServer.readString(buffer);
        String source = ControlServer.readString(buffer);

        JavaScriptExecutionResult result = executeJavaScript(request.getClientId(), contextId, source);
        if (result.isSuccess()) {
            return ControlServer.ok(request.getMessageId(), result.message);
        }
        stopScriptBeforeAlert();
        showInternalAlert(new AlertRequest("出错啦!", result.message, null, true));
        Log.e("FloatingBallService", "Control JS error: " + result.message);
        return ControlServer.error(request.getMessageId(), ControlServer.STATUS_JS_ERROR, result.message);
    }

    private ControlServer.Response handleShowUiRequest(ControlServer.Request request) throws IOException {
        ByteBuffer buffer = ControlServer.payloadBuffer(request);
        String url = ControlServer.readString(buffer);
        if (url == null || url.trim().isEmpty()) {
            return ControlServer.error(request.getMessageId(), ControlServer.STATUS_INVALID_REQUEST, "url is empty");
        }

        runOnMainThread(() -> showMainUi(url));
        return ControlServer.ok(request.getMessageId());
    }

    private ControlServer.Response handleCloseUiRequest(ControlServer.Request request) {
        runOnMainThread(this::hideMainUi);
        return ControlServer.ok(request.getMessageId());
    }

    private ControlServer.Response handleMoveBallRequest(ControlServer.Request request) throws IOException {
        ByteBuffer buffer = ControlServer.payloadBuffer(request);
        int side = ControlServer.readInt(buffer);
        int y = ControlServer.readInt(buffer);
        runOnMainThread(() -> floatingBallManager.moveTo(side, y));
        return ControlServer.ok(request.getMessageId());
    }

    private ControlServer.Response handleSetPidRequest(ControlServer.Request request) throws IOException {
        ByteBuffer buffer = ControlServer.payloadBuffer(request);
        String pid = ControlServer.readString(buffer);
        if (pid == null || pid.trim().isEmpty()) {
            return ControlServer.error(request.getMessageId(), ControlServer.STATUS_INVALID_REQUEST, "pid is empty");
        }

        scriptGateway.setPid(pid);
        return ControlServer.ok(request.getMessageId());
    }

    private ControlServer.Response handleAlertRequest(ControlServer.Request request) throws IOException {
        ByteBuffer buffer = ControlServer.payloadBuffer(request);
        String title = ControlServer.readString(buffer);
        String message = ControlServer.readString(buffer);
        String btn1Text = ControlServer.readString(buffer);
        String btn2Text = ControlServer.readString(buffer);
        int result = dialogPresenter.showBlockingAlert(title, message, btn1Text, btn2Text);
        return ControlServer.ok(request.getMessageId(), String.valueOf(result));
    }

    private ControlServer.Response handleInputAlertRequest(ControlServer.Request request) throws IOException {
        ByteBuffer buffer = ControlServer.payloadBuffer(request);
        String title = ControlServer.readString(buffer);
        String message = ControlServer.readString(buffer);
        String placeholder = ControlServer.readString(buffer);
        String defaultText = ControlServer.readString(buffer);
        String btn1Text = ControlServer.readString(buffer);
        String btn2Text = ControlServer.readString(buffer);
        int flags = ControlServer.readInt(buffer);
        boolean multiline = (flags & 0x01) != 0;
        boolean numeric = (flags & 0x02) != 0;
        InputAlertResult result = dialogPresenter.showBlockingInputAlert(
                title,
                message,
                placeholder,
                defaultText,
                btn1Text,
                btn2Text,
                multiline,
                numeric
        );
        return ControlServer.ok(request.getMessageId(), result.isConfirmed() ? "1" + result.getText() : "0");
    }

    private ControlServer.Response handleToastRequest(ControlServer.Request request) throws IOException {
        ByteBuffer buffer = ControlServer.payloadBuffer(request);
        String message = ControlServer.readString(buffer);
        int x = ControlServer.readInt(buffer);
        int y = ControlServer.readInt(buffer);
        int duration = ControlServer.readInt(buffer);
        toastPresenter.show(message, x, y, duration);
        return ControlServer.ok(request.getMessageId());
    }

    private JavaScriptExecutionResult executeJavaScript(int clientId, String requestedContextId, String source) {
        if (source == null || source.trim().isEmpty()) {
            return JavaScriptExecutionResult.error("JavaScript source is empty");
        }

        boolean temporaryContext = requestedContextId == null || requestedContextId.trim().isEmpty();
        String contextId = temporaryContext
                ? "control_" + System.nanoTime()
                : requestedContextId.trim();
        AutoGoControlCenter.bindJsContextOwner(contextId, clientId);
        return executeJavaScriptSource(contextId, source, temporaryContext);
    }

    private JavaScriptExecutionResult executeJavaScriptSource(String contextId, String script, boolean clearWhenDone) {
        javaScriptEngine.putBinding(contextId, "context", this);
        javaScriptEngine.putBinding(contextId, "service", this);
        javaScriptEngine.putBinding(contextId, "appContext", getApplicationContext());
        GoBridge goBridge = new GoBridge(contextId);
        javaScriptEngine.putBinding(contextId, "go", goBridge);
        javaScriptEngine.putBinding(contextId, "scriptUi", scriptUiController);
        javaScriptEngine.putBinding(contextId, "uiActivity", ScriptUiRegistry.getActivity());
        javaScriptEngine.putBinding(contextId, "uiContext", ScriptUiRegistry.getActivity());
        javaScriptEngine.putBinding(contextId, "uiRoot", ScriptUiRegistry.getRoot());

        try {
            String result = javaScriptEngine.eval(contextId, script);
            return JavaScriptExecutionResult.success(result == null ? "" : result);
        } catch (JavaScriptExecutionException e) {
            return JavaScriptExecutionResult.error(e.getMessage());
        } finally {
            if (clearWhenDone) {
                AutoGoControlCenter.clearJsContextOwner(contextId);
                javaScriptEngine.clearContext(contextId);
            }
        }
    }

    private void runOnMainThread(Runnable action) {
        if (Looper.myLooper() == Looper.getMainLooper()) {
            action.run();
            return;
        }

        CountDownLatch latch = new CountDownLatch(1);
        AtomicReference<RuntimeException> errorRef = new AtomicReference<>();
        handler.post(() -> {
            try {
                action.run();
            } catch (RuntimeException e) {
                errorRef.set(e);
            } finally {
                latch.countDown();
            }
        });

        try {
            if (!latch.await(5, TimeUnit.SECONDS)) {
                throw new IllegalStateException("Main thread execution timed out");
            }
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException("Main thread execution interrupted", e);
        }

        RuntimeException error = errorRef.get();
        if (error != null) {
            throw error;
        }
    }

    public static final class GoBridge {
        private final String contextId;

        private GoBridge(String contextId) {
            this.contextId = contextId;
        }

        public boolean send(String message) {
            return AutoGoControlCenter.emitMessage(contextId, message);
        }
    }

    private static final class JavaScriptExecutionResult {
        private final boolean success;
        private final String message;

        private JavaScriptExecutionResult(boolean success, String message) {
            this.success = success;
            this.message = message;
        }

        private static JavaScriptExecutionResult success(String message) {
            return new JavaScriptExecutionResult(true, message);
        }

        private static JavaScriptExecutionResult error(String message) {
            return new JavaScriptExecutionResult(false, message);
        }

        private boolean isSuccess() {
            return success;
        }
    }
}
