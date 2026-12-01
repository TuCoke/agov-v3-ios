package com.autogo.binder;

import android.os.Binder;
import android.os.IBinder;
import android.os.IInterface;
import android.os.Parcel;
import android.os.RemoteException;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v2-latest\v2\third_party\autogo-reference\android\sdk\Release\classes.dex */
public interface IAutoGoService extends IInterface {
    public static final String DESCRIPTOR = "com.autogo.binder.IAutoGoService";

    public static class Default implements IAutoGoService {
        @Override // com.autogo.binder.IAutoGoService
        public String Version() throws RemoteException {
            return null;
        }

        @Override // android.os.IInterface
        public IBinder asBinder() {
            return null;
        }

        @Override // com.autogo.binder.IAutoGoService
        public String getClipboardText() throws RemoteException {
            return null;
        }

        @Override // com.autogo.binder.IAutoGoService
        public boolean setClipboardText(String str) throws RemoteException {
            return false;
        }

        @Override // com.autogo.binder.IAutoGoService
        public void showToast(String str, int i, int i2, int i3) throws RemoteException {
        }

        @Override // com.autogo.binder.IAutoGoService
        public boolean startApp(String str, int i) throws RemoteException {
            return false;
        }

        @Override // com.autogo.binder.IAutoGoService
        public int vdisplayCreate(int i, int i2, int i3) throws RemoteException {
            return 0;
        }

        @Override // com.autogo.binder.IAutoGoService
        public void vdisplayDestroy(int i) throws RemoteException {
        }
    }

    String Version() throws RemoteException;

    String getClipboardText() throws RemoteException;

    boolean setClipboardText(String str) throws RemoteException;

    void showToast(String str, int i, int i2, int i3) throws RemoteException;

    boolean startApp(String str, int i) throws RemoteException;

    int vdisplayCreate(int i, int i2, int i3) throws RemoteException;

    void vdisplayDestroy(int i) throws RemoteException;

    public static abstract class Stub extends Binder implements IAutoGoService {
        static final int TRANSACTION_Version = 7;
        static final int TRANSACTION_getClipboardText = 2;
        static final int TRANSACTION_setClipboardText = 3;
        static final int TRANSACTION_showToast = 1;
        static final int TRANSACTION_startApp = 6;
        static final int TRANSACTION_vdisplayCreate = 4;
        static final int TRANSACTION_vdisplayDestroy = 5;

        @Override // android.os.IInterface
        public IBinder asBinder() {
            return this;
        }

        public Stub() {
            attachInterface(this, IAutoGoService.DESCRIPTOR);
        }

        public static IAutoGoService asInterface(IBinder iBinder) {
            if (iBinder == null) {
                return null;
            }
            IInterface iInterfaceQueryLocalInterface = iBinder.queryLocalInterface(IAutoGoService.DESCRIPTOR);
            if (iInterfaceQueryLocalInterface != null && (iInterfaceQueryLocalInterface instanceof IAutoGoService)) {
                return (IAutoGoService) iInterfaceQueryLocalInterface;
            }
            return new Proxy(iBinder);
        }

        @Override // android.os.Binder
        public boolean onTransact(int i, Parcel parcel, Parcel parcel2, int i2) throws RemoteException {
            if (i >= 1 && i <= 16777215) {
                parcel.enforceInterface(IAutoGoService.DESCRIPTOR);
            }
            if (i == 1598968902) {
                parcel2.writeString(IAutoGoService.DESCRIPTOR);
                return true;
            }
            switch (i) {
                case 1:
                    showToast(parcel.readString(), parcel.readInt(), parcel.readInt(), parcel.readInt());
                    parcel2.writeNoException();
                    return true;
                case 2:
                    String clipboardText = getClipboardText();
                    parcel2.writeNoException();
                    parcel2.writeString(clipboardText);
                    return true;
                case TRANSACTION_setClipboardText /* 3 */:
                    boolean clipboardText2 = setClipboardText(parcel.readString());
                    parcel2.writeNoException();
                    parcel2.writeInt(clipboardText2 ? 1 : 0);
                    return true;
                case TRANSACTION_vdisplayCreate /* 4 */:
                    int iVdisplayCreate = vdisplayCreate(parcel.readInt(), parcel.readInt(), parcel.readInt());
                    parcel2.writeNoException();
                    parcel2.writeInt(iVdisplayCreate);
                    return true;
                case TRANSACTION_vdisplayDestroy /* 5 */:
                    vdisplayDestroy(parcel.readInt());
                    parcel2.writeNoException();
                    return true;
                case TRANSACTION_startApp /* 6 */:
                    boolean zStartApp = startApp(parcel.readString(), parcel.readInt());
                    parcel2.writeNoException();
                    parcel2.writeInt(zStartApp ? 1 : 0);
                    return true;
                case TRANSACTION_Version /* 7 */:
                    String strVersion = Version();
                    parcel2.writeNoException();
                    parcel2.writeString(strVersion);
                    return true;
                default:
                    return super.onTransact(i, parcel, parcel2, i2);
            }
        }

        private static class Proxy implements IAutoGoService {
            private IBinder mRemote;

            Proxy(IBinder iBinder) {
                this.mRemote = iBinder;
            }

            @Override // android.os.IInterface
            public IBinder asBinder() {
                return this.mRemote;
            }

            public String getInterfaceDescriptor() {
                return IAutoGoService.DESCRIPTOR;
            }

            @Override // com.autogo.binder.IAutoGoService
            public void showToast(String str, int i, int i2, int i3) throws RemoteException {
                Parcel parcelObtain = Parcel.obtain();
                Parcel parcelObtain2 = Parcel.obtain();
                try {
                    parcelObtain.writeInterfaceToken(IAutoGoService.DESCRIPTOR);
                    parcelObtain.writeString(str);
                    parcelObtain.writeInt(i);
                    parcelObtain.writeInt(i2);
                    parcelObtain.writeInt(i3);
                    this.mRemote.transact(1, parcelObtain, parcelObtain2, 0);
                    parcelObtain2.readException();
                } finally {
                    parcelObtain2.recycle();
                    parcelObtain.recycle();
                }
            }

            @Override // com.autogo.binder.IAutoGoService
            public String getClipboardText() throws RemoteException {
                Parcel parcelObtain = Parcel.obtain();
                Parcel parcelObtain2 = Parcel.obtain();
                try {
                    parcelObtain.writeInterfaceToken(IAutoGoService.DESCRIPTOR);
                    this.mRemote.transact(2, parcelObtain, parcelObtain2, 0);
                    parcelObtain2.readException();
                    return parcelObtain2.readString();
                } finally {
                    parcelObtain2.recycle();
                    parcelObtain.recycle();
                }
            }

            @Override // com.autogo.binder.IAutoGoService
            public boolean setClipboardText(String str) throws RemoteException {
                Parcel parcelObtain = Parcel.obtain();
                Parcel parcelObtain2 = Parcel.obtain();
                try {
                    parcelObtain.writeInterfaceToken(IAutoGoService.DESCRIPTOR);
                    parcelObtain.writeString(str);
                    this.mRemote.transact(Stub.TRANSACTION_setClipboardText, parcelObtain, parcelObtain2, 0);
                    parcelObtain2.readException();
                    return parcelObtain2.readInt() != 0;
                } finally {
                    parcelObtain2.recycle();
                    parcelObtain.recycle();
                }
            }

            @Override // com.autogo.binder.IAutoGoService
            public int vdisplayCreate(int i, int i2, int i3) throws RemoteException {
                Parcel parcelObtain = Parcel.obtain();
                Parcel parcelObtain2 = Parcel.obtain();
                try {
                    parcelObtain.writeInterfaceToken(IAutoGoService.DESCRIPTOR);
                    parcelObtain.writeInt(i);
                    parcelObtain.writeInt(i2);
                    parcelObtain.writeInt(i3);
                    this.mRemote.transact(Stub.TRANSACTION_vdisplayCreate, parcelObtain, parcelObtain2, 0);
                    parcelObtain2.readException();
                    return parcelObtain2.readInt();
                } finally {
                    parcelObtain2.recycle();
                    parcelObtain.recycle();
                }
            }

            @Override // com.autogo.binder.IAutoGoService
            public void vdisplayDestroy(int i) throws RemoteException {
                Parcel parcelObtain = Parcel.obtain();
                Parcel parcelObtain2 = Parcel.obtain();
                try {
                    parcelObtain.writeInterfaceToken(IAutoGoService.DESCRIPTOR);
                    parcelObtain.writeInt(i);
                    this.mRemote.transact(Stub.TRANSACTION_vdisplayDestroy, parcelObtain, parcelObtain2, 0);
                    parcelObtain2.readException();
                } finally {
                    parcelObtain2.recycle();
                    parcelObtain.recycle();
                }
            }

            @Override // com.autogo.binder.IAutoGoService
            public boolean startApp(String str, int i) throws RemoteException {
                Parcel parcelObtain = Parcel.obtain();
                Parcel parcelObtain2 = Parcel.obtain();
                try {
                    parcelObtain.writeInterfaceToken(IAutoGoService.DESCRIPTOR);
                    parcelObtain.writeString(str);
                    parcelObtain.writeInt(i);
                    this.mRemote.transact(Stub.TRANSACTION_startApp, parcelObtain, parcelObtain2, 0);
                    parcelObtain2.readException();
                    return parcelObtain2.readInt() != 0;
                } finally {
                    parcelObtain2.recycle();
                    parcelObtain.recycle();
                }
            }

            @Override // com.autogo.binder.IAutoGoService
            public String Version() throws RemoteException {
                Parcel parcelObtain = Parcel.obtain();
                Parcel parcelObtain2 = Parcel.obtain();
                try {
                    parcelObtain.writeInterfaceToken(IAutoGoService.DESCRIPTOR);
                    this.mRemote.transact(Stub.TRANSACTION_Version, parcelObtain, parcelObtain2, 0);
                    parcelObtain2.readException();
                    return parcelObtain2.readString();
                } finally {
                    parcelObtain2.recycle();
                    parcelObtain.recycle();
                }
            }
        }
    }
}
