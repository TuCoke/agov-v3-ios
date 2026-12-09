package com.autogo.server.vdisplay;

import java.util.regex.Matcher;
import java.util.regex.Pattern;

/* loaded from: C:\Users\hb\Documents\Codex\agent-cgo-v3\out\autogo209-audit\source\archive-03\platforms\android\Release\classes.dex */
public final class RuntimeTaskState {
    private RuntimeTaskState() {
    }

    public static final class Task {
        public final int display;
        public final int root;
        public final int task;

        Task(int i, int i2, int i3) {
            this.root = i;
            this.task = i2;
            this.display = i3;
        }
    }

    public static Task findTask(String str, String str2, int i) throws NumberFormatException {
        Task task = null;
        for (String str3 : str.split("(?m)(?=^RootTask id=)")) {
            Matcher matcher = Pattern.compile("^RootTask id=(\\d+).*?displayId=(\\d+) userId=(\\d+)").matcher(str3);
            if (matcher.find() && Integer.parseInt(matcher.group(3)) == i && str3.contains("topActivity=ComponentInfo{" + str2 + "/")) {
                Matcher matcher2 = Pattern.compile("(?m)^\\s+taskId=(\\d+):").matcher(str3);
                if (!matcher2.find()) {
                    throw new IllegalStateException("missing child Task");
                }
                int i2 = Integer.parseInt(matcher2.group(1));
                if (matcher2.find() || task != null) {
                    throw new IllegalStateException("ambiguous/multi-app Task; refusing to move");
                }
                task = new Task(Integer.parseInt(matcher.group(1)), i2, Integer.parseInt(matcher.group(2)));
            }
        }
        return task;
    }

    public static boolean hasCompatibleActivity(String str, String str2, int i, int i2, int i3) {
        boolean z = false;
        for (String str3 : str.split("(?m)(?=^\\s*\\* Hist\\s)")) {
            String str4 = str3.split("\n", 2)[0];
            if (str4.contains("ActivityRecord{") && Pattern.compile(" t" + i + "[ }]").matcher(str4).find() && str3.contains("mActivityComponent=" + str2 + "/") && str3.contains("app=ProcessRecord{")) {
                Matcher matcher = Pattern.compile("(?m)^\\s*RequestedOverrideConfiguration=(.*)$").matcher(str3);
                if (!matcher.find()) {
                    return false;
                }
                String strGroup = matcher.group(1);
                if (!Pattern.compile("(?:^|[ {])" + i2 + "dpi(?:[ }]|$)").matcher(strGroup).find() || !Pattern.compile("(?:^|[ {])sw" + i3 + "dp(?:[ }]|$)").matcher(strGroup).find()) {
                    return false;
                }
                z = true;
            }
        }
        return z;
    }
}
