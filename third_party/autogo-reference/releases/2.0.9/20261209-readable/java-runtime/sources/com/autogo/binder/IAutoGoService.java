package com.autogo.binder;

import android.os.Binder;
import android.os.IBinder;
import android.os.IInterface;
import android.os.Parcel;
import android.os.RemoteException;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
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

    boolean startApp(String str, int i) throws RemoteException;

    int vdisplayCreate(int i, int i2, int i3) throws RemoteException;

    void vdisplayDestroy(int i) throws RemoteException;

    public static abstract class Stub extends Binder implements IAutoGoService {
        static final int TRANSACTION_Version = 4;
        static final int TRANSACTION_startApp = 3;
        static final int TRANSACTION_vdisplayCreate = 1;
        static final int TRANSACTION_vdisplayDestroy = 2;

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
            if (i == 1) {
                int iVdisplayCreate = vdisplayCreate(parcel.readInt(), parcel.readInt(), parcel.readInt());
                parcel2.writeNoException();
                parcel2.writeInt(iVdisplayCreate);
            } else if (i == 2) {
                vdisplayDestroy(parcel.readInt());
                parcel2.writeNoException();
            } else if (i == 3) {
                boolean zStartApp = startApp(parcel.readString(), parcel.readInt());
                parcel2.writeNoException();
                parcel2.writeInt(zStartApp ? 1 : 0);
            } else if (i == 4) {
                String strVersion = Version();
                parcel2.writeNoException();
                parcel2.writeString(strVersion);
            } else {
                return super.onTransact(i, parcel, parcel2, i2);
            }
            return true;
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
            public int vdisplayCreate(int i, int i2, int i3) throws RemoteException {
                Parcel parcelObtain = Parcel.obtain();
                Parcel parcelObtain2 = Parcel.obtain();
                try {
                    parcelObtain.writeInterfaceToken(IAutoGoService.DESCRIPTOR);
                    parcelObtain.writeInt(i);
                    parcelObtain.writeInt(i2);
                    parcelObtain.writeInt(i3);
                    this.mRemote.transact(1, parcelObtain, parcelObtain2, 0);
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
                    this.mRemote.transact(2, parcelObtain, parcelObtain2, 0);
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
                    this.mRemote.transact(3, parcelObtain, parcelObtain2, 0);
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
                    this.mRemote.transact(4, parcelObtain, parcelObtain2, 0);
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
