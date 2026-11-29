// Rhino 的 JavaMembers 会引用 javax.lang.model.SourceVersion（JDK 才有），
// Android 上没有这个类 → 提供一个最小 enum stub（Rhino 会调用 ordinal()）。
package javax.lang.model;

public enum SourceVersion {
    RELEASE_0;

    public static boolean isKeyword(CharSequence s) { return false; }
    public static boolean isIdentifier(CharSequence name) { return true; }
    public static boolean isName(CharSequence name) { return true; }
    public static SourceVersion latest() { return RELEASE_0; }
    public static SourceVersion latestSupported() { return RELEASE_0; }
}