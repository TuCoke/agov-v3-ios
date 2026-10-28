package com.gomaton.local;

/**
 * 版本号。AGP 8 默认不生成 BuildConfig(要单独开 buildFeatures),
 * 而这里只需要一个字符串给关于页用,不值得为它多开一个构建特性。
 * 改版本时和 app/build.gradle 的 versionName 一起改。
 */
public final class BuildInfo {
    public static final String VERSION = "0.1.0";
    private BuildInfo() {}
}
