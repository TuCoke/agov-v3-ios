package android.window;

import android.util.Pair;
import android.view.InputWindowHandle;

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
