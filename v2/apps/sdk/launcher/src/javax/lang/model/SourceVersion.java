package javax.lang.model;

public enum SourceVersion {
    RELEASE_0;
    public static boolean isKeyword(CharSequence s) { return false; }
    public static boolean isIdentifier(CharSequence name) { return true; }
    public static boolean isName(CharSequence name) { return true; }
    public static SourceVersion latest() { return RELEASE_0; }
    public static SourceVersion latestSupported() { return RELEASE_0; }
}
