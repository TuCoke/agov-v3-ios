package com.auto.go.control;

import android.content.Context;

import com.auto.go.common.AppConstants;

public final class AutoGoControlCenter {

    public interface CommandTarget {
        ControlServer.Response handleControlRequest(ControlServer.Request request);
    }

    private static final Object LOCK = new Object();

    private static ControlServer server;
    private static volatile CommandTarget commandTarget;
    private static volatile HttpControlServer.Handler httpHandler;

    private AutoGoControlCenter() {
    }

    public static void start(Context context) {
        synchronized (LOCK) {
            if (server != null) {
                return;
            }
            Context appContext = context == null ? null : context.getApplicationContext();
            server = new ControlServer(
                    AppConstants.HTTP_CONTROL_PORT,
                    request -> dispatch(appContext, request),
                    request -> dispatchHttp(request)
            );
            server.start();
        }
    }

    public static void stop() {
        synchronized (LOCK) {
            if (server == null) {
                return;
            }
            server.stop();
            server = null;
            commandTarget = null;
            httpHandler = null;
        }
    }

    public static void attach(CommandTarget target) {
        commandTarget = target;
    }

    public static void detach(CommandTarget target) {
        if (commandTarget == target) {
            commandTarget = null;
        }
    }

    public static void setHttpHandler(HttpControlServer.Handler handler) {
        httpHandler = handler;
    }

    public static boolean emitMessage(String contextId, String message) {
        synchronized (LOCK) {
            return server != null && server.emitMessageToContext(contextId, message);
        }
    }

    public static void bindJsContextOwner(String contextId, int clientId) {
        synchronized (LOCK) {
            if (server != null) {
                server.bindContextOwner(contextId, clientId);
            }
        }
    }

    public static void clearJsContextOwner(String contextId) {
        synchronized (LOCK) {
            if (server != null) {
                server.clearContextOwner(contextId);
            }
        }
    }

    private static ControlServer.Response dispatch(Context context, ControlServer.Request request) {
        CommandTarget target = commandTarget;
        if (target == null) {
            return ControlServer.error(
                    request.getMessageId(),
                    ControlServer.STATUS_INTERNAL_ERROR,
                    "service not ready"
            );
        }
        return target.handleControlRequest(request);
    }

    private static HttpControlServer.Response dispatchHttp(HttpControlServer.Request request) {
        HttpControlServer.Handler target = httpHandler;
        if (target == null) {
            return HttpControlServer.json(500, HttpControlServer.errorJson("service not ready"));
        }
        return target.handle(request);
    }
}
