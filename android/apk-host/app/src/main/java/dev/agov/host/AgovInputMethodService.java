package dev.agov.host;

import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.IntentFilter;
import android.inputmethodservice.InputMethodService;
import android.os.Build;
import android.view.inputmethod.InputConnection;

/**
 * Built-in IME service supporting Unicode/Emoji broadcast input with replay protection.
 */
public final class AgovInputMethodService extends InputMethodService {
    public static final String ACTION_INPUT = "dev.agov.IME_INPUT";
    private long lastSeq = -1L;

    private final BroadcastReceiver receiver = new BroadcastReceiver() {
        @Override
        public void onReceive(Context context, Intent intent) {
            if (!ACTION_INPUT.equals(intent.getAction())) return;
            long seq = intent.getLongExtra("seq", -1L);
            if (seq != -1L && seq == lastSeq) return;
            lastSeq = seq;
            String text = intent.getStringExtra("text");
            InputConnection ic = getCurrentInputConnection();
            if (ic != null && text != null) {
                ic.commitText(text, 1);
            }
        }
    };

    @Override
    public void onCreate() {
        super.onCreate();
        IntentFilter filter = new IntentFilter(ACTION_INPUT);
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            registerReceiver(receiver, filter, Context.RECEIVER_NOT_EXPORTED);
        } else {
            registerReceiver(receiver, filter);
        }
    }

    @Override
    public void onDestroy() {
        try {
            unregisterReceiver(receiver);
        } catch (Exception ignored) {
        }
        super.onDestroy();
    }
}
