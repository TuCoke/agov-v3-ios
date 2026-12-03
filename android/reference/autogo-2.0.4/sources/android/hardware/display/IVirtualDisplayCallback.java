package android.hardware.display;

import android.os.IInterface;
import android.os.RemoteException;

/* loaded from: C:\Users\hb\AppData\Local\Temp\autogo204-review-tj0pielm\classes.dex */
public interface IVirtualDisplayCallback extends IInterface {
    void onPaused() throws RemoteException;

    void onResumed() throws RemoteException;

    void onStopped() throws RemoteException;
}
