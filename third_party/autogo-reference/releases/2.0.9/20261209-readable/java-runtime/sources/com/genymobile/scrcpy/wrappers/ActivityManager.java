package com.genymobile.scrcpy.wrappers;

import android.content.IContentProvider;
import android.content.Intent;
import android.content.res.Configuration;
import android.os.Binder;
import android.os.Bundle;
import android.os.IBinder;
import android.os.IInterface;
import com.genymobile.scrcpy.FakeContext;
import com.genymobile.scrcpy.util.Ln;
import java.lang.reflect.Field;
import java.lang.reflect.InvocationTargetException;
import java.lang.reflect.Method;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class ActivityManager {
    private boolean configurationLookupFailed;
    private boolean configurationWarningLogged;
    private Method forceStopPackageMethod;
    private Method getConfigurationMethod;
    private Method getContentProviderExternalMethod;
    private boolean getContentProviderExternalMethodNewVersion = true;
    private final IInterface manager;
    private Method removeContentProviderExternalMethod;
    private Method startActivityAsUserMethod;

    static ActivityManager create() {
        try {
            return new ActivityManager((IInterface) Class.forName("android.app.ActivityManagerNative").getDeclaredMethod("getDefault", new Class[0]).invoke(null, new Object[0]));
        } catch (ReflectiveOperationException e) {
            throw new AssertionError(e);
        }
    }

    private ActivityManager(IInterface iInterface) {
        this.manager = iInterface;
    }

    public Configuration getConfiguration() {
        if (this.configurationLookupFailed) {
            return null;
        }
        try {
            if (this.getConfigurationMethod == null) {
                try {
                    Method method = this.manager.getClass().getMethod("getConfiguration", new Class[0]);
                    this.getConfigurationMethod = method;
                    method.setAccessible(true);
                } catch (NoSuchMethodException e) {
                    this.configurationLookupFailed = true;
                    throw e;
                }
            }
            return (Configuration) this.getConfigurationMethod.invoke(this.manager, new Object[0]);
        } catch (ReflectiveOperationException | RuntimeException e2) {
            if (!this.configurationWarningLogged) {
                this.configurationWarningLogged = true;
                Ln.w("Could not read global UI configuration: " + e2);
            }
            return null;
        }
    }

    private Method getGetContentProviderExternalMethod() throws NoSuchMethodException {
        if (this.getContentProviderExternalMethod == null) {
            try {
                this.getContentProviderExternalMethod = this.manager.getClass().getMethod("getContentProviderExternal", String.class, Integer.TYPE, IBinder.class, String.class);
            } catch (NoSuchMethodException unused) {
                this.getContentProviderExternalMethod = this.manager.getClass().getMethod("getContentProviderExternal", String.class, Integer.TYPE, IBinder.class);
                this.getContentProviderExternalMethodNewVersion = false;
            }
        }
        return this.getContentProviderExternalMethod;
    }

    private Method getRemoveContentProviderExternalMethod() throws NoSuchMethodException {
        if (this.removeContentProviderExternalMethod == null) {
            this.removeContentProviderExternalMethod = this.manager.getClass().getMethod("removeContentProviderExternal", String.class, IBinder.class);
        }
        return this.removeContentProviderExternalMethod;
    }

    public IContentProvider getContentProviderExternal(String str, IBinder iBinder) throws IllegalAccessException, NoSuchFieldException, IllegalArgumentException, InvocationTargetException {
        Object[] objArr;
        try {
            Method getContentProviderExternalMethod = getGetContentProviderExternalMethod();
            if (this.getContentProviderExternalMethodNewVersion) {
                objArr = new Object[]{str, 0, iBinder, null};
            } else {
                objArr = new Object[]{str, 0, iBinder};
            }
            Object objInvoke = getContentProviderExternalMethod.invoke(this.manager, objArr);
            if (objInvoke == null) {
                return null;
            }
            Field declaredField = objInvoke.getClass().getDeclaredField("provider");
            declaredField.setAccessible(true);
            return (IContentProvider) declaredField.get(objInvoke);
        } catch (ReflectiveOperationException e) {
            Ln.e("Could not invoke method", e);
            return null;
        }
    }

    void removeContentProviderExternal(String str, IBinder iBinder) throws IllegalAccessException, IllegalArgumentException, InvocationTargetException {
        try {
            getRemoveContentProviderExternalMethod().invoke(this.manager, str, iBinder);
        } catch (ReflectiveOperationException e) {
            Ln.e("Could not invoke method", e);
        }
    }

    public ContentProvider createSettingsProvider() throws IllegalAccessException, NoSuchFieldException, IllegalArgumentException, InvocationTargetException {
        Binder binder = new Binder();
        IContentProvider contentProviderExternal = getContentProviderExternal("settings", binder);
        if (contentProviderExternal == null) {
            return null;
        }
        return new ContentProvider(this, contentProviderExternal, "settings", binder);
    }

    private Method getStartActivityAsUserMethod() throws NoSuchMethodException, ClassNotFoundException {
        if (this.startActivityAsUserMethod == null) {
            this.startActivityAsUserMethod = this.manager.getClass().getMethod("startActivityAsUser", Class.forName("android.app.IApplicationThread"), String.class, Intent.class, String.class, IBinder.class, String.class, Integer.TYPE, Integer.TYPE, Class.forName("android.app.ProfilerInfo"), Bundle.class, Integer.TYPE);
        }
        return this.startActivityAsUserMethod;
    }

    public int startActivity(Intent intent) {
        return startActivity(intent, null);
    }

    public int startActivity(Intent intent, Bundle bundle) {
        try {
        } catch (Throwable th) {
            th = th;
        }
        try {
            return ((Integer) getStartActivityAsUserMethod().invoke(this.manager, null, FakeContext.PACKAGE_NAME, intent, null, null, null, 0, 0, null, bundle, -2)).intValue();
        } catch (Throwable th2) {
            th = th2;
            Ln.e("Could not invoke method", th);
            return 0;
        }
    }

    private Method getForceStopPackageMethod() throws NoSuchMethodException {
        if (this.forceStopPackageMethod == null) {
            this.forceStopPackageMethod = this.manager.getClass().getMethod("forceStopPackage", String.class, Integer.TYPE);
        }
        return this.forceStopPackageMethod;
    }

    public void forceStopPackage(String str) {
        try {
            getForceStopPackageMethod().invoke(this.manager, str, -2);
        } catch (Throwable th) {
            Ln.e("Could not invoke method", th);
        }
    }
}
