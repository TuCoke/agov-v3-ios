package com.gomaton.local.shot;

import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * 从 OCR 结果里把「配对码」和「IP:端口」挑出来。
 *
 * ppocr 回的是一串 JSON:[{"text":"036181","score":0.98,"cx":..,"cy":..,"x":..,...}, ...]
 * 我们只关心两样东西,而且都有很强的形状特征,所以不做版面分析,直接按形状认:
 *   · 配对码 = 独立成块的 6 位纯数字
 *   · 端口   = 形如 192.168.10.195:42687
 *
 * 【为什么不按"在『WLAN 配对码』下面"来找】那行标题的文案各家 ROM 不一样(还有英文版),
 * 按文案找等于把兼容性赌在字符串上。6 位纯数字 + IP:端口 这两个形状是协议定的,不会变。
 */
public final class PairScan {

    /** 【要求前后不是数字】否则会从 "192.168.10.195:42687" 里切出一段 6 位数来当配对码。 */
    private static final Pattern CODE = Pattern.compile("(?<!\\d)(\\d{6})(?!\\d)");
    private static final Pattern HOSTPORT =
            Pattern.compile("((?:\\d{1,3}\\.){3}\\d{1,3}:\\d{2,5})");
    private static final Pattern TEXT = Pattern.compile("\"text\"\\s*:\\s*\"((?:[^\"\\\\]|\\\\.)*)\"");

    /** 返回 {配对码, host:port};缺任何一个都返回 null(缺一个都配不了对)。 */
    public static String[] scan(String json) {
        if (json == null) return null;
        String code = null, hp = null;

        Matcher t = TEXT.matcher(json);
        while (t.find()) {
            String s = t.group(1).replace(" ", "");

            if (hp == null) {
                Matcher m = HOSTPORT.matcher(s);
                if (m.find()) hp = m.group(1);
            }
            // 【先排除掉含 IP 的那一块再找 6 位码】同一块文字里既有 IP 又有端口时,
            // 端口可能正好是 5 位、拼上前面的点分段就会误判成配对码。
            if (code == null && !s.contains(":") && !s.contains(".")) {
                Matcher m = CODE.matcher(s);
                if (m.find()) code = m.group(1);
            }
        }
        return (code != null && hp != null) ? new String[]{ code, hp } : null;
    }

    private PairScan() {}
}
