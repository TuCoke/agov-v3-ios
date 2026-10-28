package com.gomaton.local.shizuku;

import android.content.ContentProvider;
import android.content.ContentValues;
import android.database.Cursor;
import android.database.MatrixCursor;
import android.net.Uri;
import android.os.ParcelFileDescriptor;
import android.provider.OpenableColumns;

import java.io.File;
import java.io.FileNotFoundException;

/**
 * 只干一件事:把随包带的 Shizuku 安装包递给系统安装器。
 *
 * 【为什么要自己写一个,不用 FileProvider】用 androidx 的 FileProvider 就得把
 * androidx.core 整个拖进来,而这个工程一直刻意不引 appcompat/androidx(包更小、构建快)。
 * 我们只需要暴露一个固定文件,三十行就够了。
 *
 * 【为什么不能直接给 file:// 】安卓 7 起给别的应用传 file:// 会当场
 * FileUriExposedException 崩掉 —— 必须走 content://。
 */
public class ApkProvider extends ContentProvider {

    public static final String AUTH = "com.gomaton.local.apk";
    /** 缓存里那份 Shizuku 安装包的文件名(Shz 负责从 assets 里释放出来)。 */
    public static final String NAME = "shizuku.apk";

    private File file() {
        return new File(getContext().getCacheDir(), NAME);
    }

    @Override public boolean onCreate() { return true; }

    @Override
    public ParcelFileDescriptor openFile(Uri uri, String mode) throws FileNotFoundException {
        File f = file();
        if (!f.exists()) throw new FileNotFoundException("还没释放出来: " + f);
        return ParcelFileDescriptor.open(f, ParcelFileDescriptor.MODE_READ_ONLY);
    }

    /**
     * 【这个必须实现】系统安装器打开之前一定会先查 DISPLAY_NAME 和 SIZE。
     * 返回 null 的话它不会报错,只是静静地什么都不装 —— 最难查的那种。
     */
    @Override
    public Cursor query(Uri uri, String[] projection, String sel, String[] args, String sort) {
        String[] cols = { OpenableColumns.DISPLAY_NAME, OpenableColumns.SIZE };
        MatrixCursor c = new MatrixCursor(cols, 1);
        c.addRow(new Object[] { NAME, file().length() });
        return c;
    }

    @Override public String getType(Uri uri) { return "application/vnd.android.package-archive"; }

    // 只读,下面三个都不支持
    @Override public Uri insert(Uri uri, ContentValues v) { throw new UnsupportedOperationException(); }
    @Override public int delete(Uri uri, String sel, String[] args) { throw new UnsupportedOperationException(); }
    @Override public int update(Uri uri, ContentValues v, String sel, String[] args) { throw new UnsupportedOperationException(); }
}
