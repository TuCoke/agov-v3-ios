package android.hardware.display;

import android.os.IBinder;
import android.os.IInterface;
import android.os.RemoteException;
import android.view.DisplayInfo;

public interface IDisplayManager extends IInterface {

    public static abstract class Stub {
        public static IDisplayManager asInterface(IBinder iBinder) throws RemoteException {
            return null;
        }
    }

    DisplayInfo getDisplayInfo(int i);
}
