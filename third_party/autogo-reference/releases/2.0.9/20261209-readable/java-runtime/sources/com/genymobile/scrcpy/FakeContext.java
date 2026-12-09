package com.genymobile.scrcpy;

import android.content.AttributionSource;
import android.content.ContentResolver;
import android.content.Context;
import android.content.ContextWrapper;
import android.content.IContentProvider;
import android.content.pm.ApplicationInfo;
import android.media.AudioManager;
import android.os.Binder;
import android.view.WindowManager;
import com.autogo.server.Utils.ShellWindowManager;
import com.genymobile.scrcpy.wrappers.ServiceManager;
import java.lang.reflect.Constructor;
import java.lang.reflect.Field;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class FakeContext extends ContextWrapper {
    private static final FakeContext INSTANCE = new FakeContext();
    public static final String PACKAGE_NAME = "com.android.shell";
    public static final int ROOT_UID = 0;
    private ApplicationInfo applicationInfo;
    private AudioManager audioManager;
    private final ContentResolver contentResolver;

    @Override // android.content.ContextWrapper, android.content.Context
    public Context createPackageContext(String str, int i) {
        return this;
    }

    @Override // android.content.ContextWrapper, android.content.Context
    public Context getApplicationContext() {
        return this;
    }

    @Override // android.content.ContextWrapper, android.content.Context
    public int getDeviceId() {
        return 0;
    }

    public static FakeContext get() {
        return INSTANCE;
    }

    private FakeContext() {
        super(Workarounds.getSystemContext());
        this.contentResolver = new ContentResolver(this) { // from class: com.genymobile.scrcpy.FakeContext.1
            protected IContentProvider acquireUnstableProvider(Context context, String str) {
                return null;
            }

            public boolean releaseProvider(IContentProvider iContentProvider) {
                return false;
            }

            public boolean releaseUnstableProvider(IContentProvider iContentProvider) {
                return false;
            }

            public void unstableProviderDied(IContentProvider iContentProvider) {
            }

            protected IContentProvider acquireProvider(Context context, String str) {
                return ServiceManager.getActivityManager().getContentProviderExternal(str, new Binder());
            }
        };
    }

    @Override // android.content.ContextWrapper, android.content.Context
    public String getPackageName() {
        return PACKAGE_NAME;
    }

    @Override // android.content.ContextWrapper, android.content.Context
    public String getOpPackageName() {
        return PACKAGE_NAME;
    }

    @Override // android.content.ContextWrapper, android.content.Context
    public AttributionSource getAttributionSource() {
        AttributionSource.Builder builder = new AttributionSource.Builder(2000);
        builder.setPackageName(PACKAGE_NAME);
        return builder.build();
    }

    @Override // android.content.ContextWrapper, android.content.Context
    public ApplicationInfo getApplicationInfo() {
        if (this.applicationInfo == null) {
            ApplicationInfo applicationInfo = super.getApplicationInfo();
            if (applicationInfo == null) {
                applicationInfo = new ApplicationInfo();
            }
            applicationInfo.packageName = PACKAGE_NAME;
            applicationInfo.processName = PACKAGE_NAME;
            this.applicationInfo = applicationInfo;
        }
        return this.applicationInfo;
    }

    @Override // android.content.ContextWrapper, android.content.Context
    public ContentResolver getContentResolver() {
        return this.contentResolver;
    }

    @Override // android.content.ContextWrapper, android.content.Context
    public Object getSystemService(String str) throws IllegalAccessException, NoSuchFieldException, IllegalArgumentException {
        if ("audio".equals(str)) {
            return getAudioManager();
        }
        Object systemService = super.getSystemService(str);
        if (systemService == null) {
            return null;
        }
        if ("window".equals(str)) {
            return ShellWindowManager.wrap(this, (WindowManager) systemService);
        }
        if ("clipboard".equals(str) || "semclipboard".equals(str) || "activity".equals(str)) {
            try {
                Field declaredField = systemService.getClass().getDeclaredField("mContext");
                declaredField.setAccessible(true);
                declaredField.set(systemService, this);
            } catch (ReflectiveOperationException e) {
                throw new RuntimeException(e);
            }
        }
        return systemService;
    }

    private synchronized AudioManager getAudioManager() {
        if (this.audioManager == null) {
            try {
                Constructor declaredConstructor = AudioManager.class.getDeclaredConstructor(Context.class);
                declaredConstructor.setAccessible(true);
                this.audioManager = (AudioManager) declaredConstructor.newInstance(this);
            } catch (ReflectiveOperationException e) {
                throw new IllegalStateException("Could not create shell AudioManager", e);
            }
        }
        return this.audioManager;
    }
}
