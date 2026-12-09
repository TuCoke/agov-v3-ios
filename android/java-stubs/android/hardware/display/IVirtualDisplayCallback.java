package android.hardware.display;

import android.os.IInterface;
import android.os.RemoteException;

public interface IVirtualDisplayCallback extends IInterface {
    void onPaused() throws RemoteException;

    void onResumed() throws RemoteException;

    void onStopped() throws RemoteException;
}
