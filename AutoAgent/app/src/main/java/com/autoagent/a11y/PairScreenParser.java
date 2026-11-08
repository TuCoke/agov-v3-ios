package com.autoagent.a11y;

import java.util.List;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * 从「无线调试」页读到的文字里挑出配对码和端口。
 *
 * 【为什么按形状认，不按文案找】那行标题各家 ROM 不一样（还有英文版），
 * 按文案找等于把兼容性赌在字符串上。6 位纯数字、IP:端口 这两个形状是协议定的。
 *
 * 规则来自我们离线版（locaAgent/shot/PairScan.java）踩过的坑，这里补了两条：
 *   · 配对码要求【整段文字恰好 6 位】，且前后不是数字 —— 否则会从
 *     "192.168.10.195:42687" 里切出一段 6 位数来当配对码
 *   · 同一屏出现两个不同的码/端口就当没读到（宁可退回手动输，也不瞎试）
 */
public final class PairScreenParser {

    private static final Pattern CODE = Pattern.compile("(?<!\\d)(\\d{6})(?!\\d)");
    private static final Pattern HOSTPORT =
            Pattern.compile("((?:\\d{1,3}\\.){3}\\d{1,3}:\\d{2,5})");

    public static final class Result {
        public final String code;
        public final String hostPort; // "192.168.1.5:41234"

        Result(String code, String hostPort) {
            this.code = code;
            this.hostPort = hostPort;
        }
    }

    /** 从一屏的所有文字里挑码和端口；缺一个就返回 null。 */
    public static Result parse(List<String> texts) {
        if (texts == null || texts.isEmpty()) return null;

        String code = null;
        boolean codeAmbiguous = false;
        String hostPort = null;
        boolean portAmbiguous = false;

        for (String raw : texts) {
            if (raw == null) continue;
            String s = raw.replace(" ", "").replace("\u00A0", "");
            if (s.isEmpty()) continue;

            // 端口：只认 IPv4:port（IPv6 的配对页极少见，出现时退回手动）
            Matcher hp = HOSTPORT.matcher(s);
            while (hp.find()) {
                String found = hp.group(1);
                if (hostPort == null) hostPort = found;
                else if (!hostPort.equals(found)) portAmbiguous = true;
            }

            // 配对码：整段恰好 6 位，且不含 IP/端口的字符
            if (s.indexOf(':') < 0 && s.indexOf('.') < 0) {
                Matcher m = CODE.matcher(s);
                if (m.matches()) {
                    if (code == null) code = s;
                    else if (!code.equals(s)) codeAmbiguous = true;
                }
            }
        }

        if (codeAmbiguous || portAmbiguous) return null;
        if (code == null || hostPort == null) return null;
        return new Result(code, hostPort);
    }

    /**
     * 另一条路：只拿到码、没拿到端口（配对页和端口不在同一屏）。
     * 这时端口交给 mDNS 去发现（Activator.discoverPairing），所以只要有码就能试。
     */
    public static String codeOnly(List<String> texts) {
        if (texts == null) return null;
        String code = null;
        for (String raw : texts) {
            if (raw == null) continue;
            String s = raw.replace(" ", "").replace("\u00A0", "");
            if (s.isEmpty() || s.indexOf(':') >= 0 || s.indexOf('.') >= 0) continue;
            if (CODE.matcher(s).matches()) {
                if (code == null) code = s;
                else if (!code.equals(s)) return null; // 有歧义
            }
        }
        return code;
    }

    private PairScreenParser() {}
}
