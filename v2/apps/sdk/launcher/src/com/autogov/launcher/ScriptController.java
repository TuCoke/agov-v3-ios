package com.autogov.launcher;

import android.os.Handler;
import android.os.Looper;
import org.mozilla.javascript.Context;
import org.mozilla.javascript.ContextFactory;
import org.mozilla.javascript.Scriptable;
import org.mozilla.javascript.ScriptableObject;

import java.util.HashMap;
import java.util.Map;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;

final class ScriptController implements AutoCloseable {
    interface Listener {
        void changed(long id, String state, String detail);
    }

    private final Handler ui = new Handler(Looper.getMainLooper());
    private final ExecutorService worker = Executors.newSingleThreadExecutor();
    private final Listener listener;
    private Session current;
    private long nextId;
    private boolean closed;

    ScriptController(Listener listener) {
        this.listener = listener;
    }

    synchronized void start(String source) {
        if (closed || current != null) return;
        Session session = new Session(++nextId);
        current = session;
        publish(session.id, "启动中", "");
        worker.execute(() -> run(session, source));
    }

    synchronized void pause() {
        if (current != null) current.pause();
    }

    synchronized void resume() {
        if (current != null) current.resume();
    }

    synchronized void stop() {
        if (current != null) current.stop();
    }

    private void run(Session session, String source) {
        String state = "已结束";
        String detail = "";
        try {
            detail = session.evaluate("main", source);
        } catch (StopSignal ignored) {
            state = "已停止";
        } catch (RuntimeException e) {
            state = "执行失败";
            detail = e.getMessage();
        } finally {
            session.scopes.clear();
            synchronized (this) {
                if (session.stopping()) {
                    state = "已停止";
                    detail = "";
                }
                publish(session.id, state, detail);
                current = null;
            }
        }
    }

    private void publish(long id, String state, String detail) {
        ui.post(() -> {
            synchronized (ScriptController.this) {
                if (closed || id != nextId) return;
            }
            listener.changed(id, state, detail);
        });
    }

    @Override public synchronized void close() {
        closed = true;
        stop();
        worker.shutdown();
    }

    // An Error keeps cancellation outside the script's own try/catch.
    private static final class StopSignal extends Error {}

    private final class Session {
        private final long id;
        private final Map<String, Scriptable> scopes = new HashMap<>();
        private boolean pauseRequested;
        private boolean paused;
        private boolean stopped;
        private boolean ready;

        Session(long id) { this.id = id; }

        synchronized boolean stopping() { return stopped; }

        synchronized void pause() {
            if (!stopped) pauseRequested = true;
        }

        synchronized void resume() {
            pauseRequested = false;
            notifyAll();
        }

        synchronized void stop() {
            if (stopped) return;
            stopped = true;
            publish(id, "停止中", "");
            notifyAll();
        }

        synchronized void checkpoint() {
            if (!ready && !stopped) {
                ready = true;
                publish(id, "运行中", "");
            }
            while (pauseRequested && !stopped) {
                if (!paused) {
                    paused = true;
                    publish(id, "已暂停", "");
                }
                try {
                    wait();
                } catch (InterruptedException e) {
                    Thread.currentThread().interrupt();
                    stopped = true;
                }
            }
            if (stopped) throw new StopSignal();
            if (paused) {
                paused = false;
                publish(id, "运行中", "");
            }
        }

        String evaluate(String contextId, String source) {
            return factory.call(cx -> {
                Scriptable scope = scopes.computeIfAbsent(contextId, key -> cx.initSafeStandardObjects());
                checkpoint();
                return Context.toString(cx.evaluateString(scope, source, contextId, 1, null));
            });
        }

        private final ContextFactory factory = new ContextFactory() {
            @Override protected Context makeContext() {
                Context cx = super.makeContext();
                cx.setOptimizationLevel(-1);
                cx.setLanguageVersion(Context.VERSION_ES6);
                cx.setInstructionObserverThreshold(10000);
                cx.setClassShutter(name -> false);
                return cx;
            }

            @Override protected void observeInstructionCount(Context cx, int count) {
                checkpoint();
            }
        };
    }
}
