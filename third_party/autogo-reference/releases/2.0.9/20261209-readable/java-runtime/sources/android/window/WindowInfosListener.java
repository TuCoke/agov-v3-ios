package android.window;

import android.util.Pair;
import android.view.InputWindowHandle;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public abstract class WindowInfosListener {

    public static class DisplayInfo {
    }

    public abstract void onWindowInfosChanged(InputWindowHandle[] inputWindowHandleArr, DisplayInfo[] displayInfoArr);

    public Pair<InputWindowHandle[], DisplayInfo[]> register() {
        throw new UnsupportedOperationException("framework stub");
    }

    public void unregister() {
        throw new UnsupportedOperationException("framework stub");
    }
}
