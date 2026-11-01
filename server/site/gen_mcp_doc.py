#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""gen_mcp_doc.py —— 用【真实的 tools/list 结果】生成 MCP 文档页。

为什么要用脚本生成而不是手写：
  · 工具是 83 个、参数还会变，手写必然和线上不一致（文档写错了比没有更糟）
  · 这里直接读 mcp_tools.json（tools/list 的原始返回），参数名/必填/说明全部来自服务端
  · 生成物是单文件 HTML，不依赖外网，方便直接丢进官网静态目录
"""

import html
import json
import os
import re

HERE = os.path.dirname(os.path.abspath(__file__))
TOOLS_JSON = os.path.join(os.environ.get("TEMP", "."), "mcp_tools.json")
OUT = os.path.join(HERE, "mcp.html")

# 分组：按工具名归到人话分类里（没列到的进"其它"）
GROUPS = [
    ("设备与状态", "先确认「在哪台机器、现在什么状态」，是所有自动化的第一步。", [
        "list_devices", "device_info", "current_app", "app_info", "list_apps",
        "notifications", "get_clipboard", "get_ime_list", "cpu_usage", "proc_info",
    ]),
    ("屏幕与视觉", "看不清就没有自动化。截图/OCR/找图/找色都在这组。", [
        "screenshot", "screenshot_region", "ocr", "find_text", "find_image",
        "find_color", "find_multi_colors", "color_count", "cmp_color", "pixel",
        "yolo", "tap_by_vision", "watch",
    ]),
    ("点击与输入", "所有坐标都是【归一化 0..1】：x=距左边比例，y=距顶端比例。", [
        "tap", "long_press", "swipe", "pinch", "press_key", "input_text",
        "ime_on", "ime_off", "set_ime", "set_clipboard", "ui_paste",
        "launch_app", "stop_app", "open_url",
    ]),
    ("设备控制", "屏幕/音量/震动/重启等。", [
        "set_screen", "set_brightness", "set_volume", "vibrate", "cancel_vibration",
        "reboot_device", "restart_agent",
    ]),
    ("控件树（确定性定位）", "比视觉更快更稳：走无障碍控件树，不依赖像素。", [
        "observe", "ui_dump", "tap_element", "long_press_element", "ui_tap",
        "ui_long_click", "ui_scroll", "ui_expand", "ui_collapse", "ui_copy",
        "ui_cut", "ui_set_selection", "wait_for",
    ]),
    ("文件与网络", "在设备上读写文件、发请求、写媒体库。", [
        "read_file", "write_file", "append_file", "delete_file", "copy_file",
        "move_file", "list_dir", "file_info", "download_file", "http_get",
        "http_post", "scan_media", "view_file",
    ]),
    ("键值存储", "设备侧持久化的小数据库，适合存进度/账号/轮次。", [
        "kv_get", "kv_put", "kv_delete", "kv_list", "kv_clear",
    ]),
    ("应用管理", "装/卸/清数据/禁用。不可逆操作请二次确认包名。", [
        "install_app", "uninstall_app", "clear_app", "set_app_enabled", "ignore_batt_opt",
    ]),
    ("能力编排", "把上面的命令编排成可复用能力，或查一次操作的最终归宿。", [
        "list_capabilities", "invoke_tool", "get_operation",
    ]),
]

# 实测数据（本机 Xiaomi 12 / 公网，用于给读者一个量级参考）
PERF = [
    ("screenshot", "约 210~240 ms", "走 screencap 原始帧；含 TLS 往返整次调用约 1.8 s"),
    ("find_image（全屏）", "1.0~2.4 s", "含一次截图；限定区域后可降到 0.9~1.4 s"),
    ("ocr（整屏）", "约 1~3 s", "PP-OCRv5，文字越多越慢"),
    ("watch（设备端盯图）", "约 220~240 ms / 轮", "截图 209 ms + 匹配 16 ms，设备内循环，不受公网影响"),
    ("tap", "约 1.1 s（墙钟）", "公网往返占大头"),
    ("ui_dump", "约 2.1 s", "控件树较大时更慢"),
]


def esc(s):
    return html.escape(str(s or ""))


def short(desc, n=140):
    d = re.sub(r"\s+", " ", desc or "").strip()
    return d if len(d) <= n else d[: n - 1] + "…"


def params_html(props, required):
    if not props:
        return '<div class="params"><span class="mut">无参数</span></div>'
    rows = []
    for name in sorted(props, key=lambda k: (k not in required, k)):
        p = props[name] or {}
        typ = p.get("type") or "any"
        need = name in required
        desc = p.get("description") or ""
        badge = '<span class="req">必填</span>' if need else '<span class="opt">可选</span>'
        rows.append(
            '<tr><td class="pname"><code>%s</code></td><td class="ptype">%s</td>'
            '<td>%s</td><td class="pdesc">%s</td></tr>'
            % (esc(name), esc(typ), badge, esc(short(desc, 120)))
        )
    return (
        '<div class="params"><table><thead><tr><th>参数</th><th>类型</th><th></th><th>说明</th></tr></thead><tbody>'
        + "".join(rows)
        + "</tbody></table></div>"
    )


def tool_card(t):
    return (
        '<div class="tool" id="t-%s" data-name="%s">'
        '<div class="tool-head"><code class="tool-name">%s</code>%s</div>'
        '<p class="tool-desc">%s</p>%s</div>'
        % (
            esc(t["name"]),
            esc(t["name"]),
            esc(t["name"]),
            "" if t["required"] else '<span class="tag">免 device_id</span>',
            esc(short(t["desc"], 300)),
            params_html(t["props"], t["required"]),
        )
    )


def main():
    tools = json.load(open(TOOLS_JSON, encoding="utf-8"))
    by_name = {t["name"]: t for t in tools}
    used = set()
    groups_html = []
    nav_html = []

    for title, intro, names in GROUPS:
        items = [by_name[n] for n in names if n in by_name]
        if not items:
            continue
        used.update(t["name"] for t in items)
        gid = re.sub(r"[^a-z0-9]+", "-", title.lower())[:24] or "g"
        nav_html.append('<a href="#g-%s">%s <span class="cnt">%d</span></a>' % (gid, esc(title), len(items)))
        groups_html.append(
            '<section id="g-%s"><h3>%s</h3><p class="intro">%s</p>%s</section>'
            % (gid, esc(title), esc(intro), "".join(tool_card(t) for t in items))
        )

    rest = [t for t in tools if t["name"] not in used]
    if rest:
        nav_html.append('<a href="#g-rest">其它 <span class="cnt">%d</span></a>' % len(rest))
        groups_html.append(
            '<section id="g-rest"><h3>其它</h3><p class="intro">当前版本里尚未归类的工具。</p>%s</section>'
            % "".join(tool_card(t) for t in rest)
        )

    perf_rows = "".join(
        "<tr><td><code>%s</code></td><td>%s</td><td>%s</td></tr>" % (esc(a), esc(b), esc(c))
        for a, b, c in PERF
    )

    # 占位符替换（不用 str.format：模板里全是 JSON/代码示例，花括号转义极易出错）
    page = TEMPLATE.replace("{{", "{").replace("}}", "}")
    page = page.replace("__N_TOOLS__", str(len(tools)))
    page = page.replace("__GROUPS__", "\n".join(groups_html))
    page = page.replace("__NAV__", "\n".join(nav_html))
    page = page.replace("__PERF__", perf_rows)
    open(OUT, "w", encoding="utf-8").write(page)
    print("生成:", OUT, len(page), "字节，", len(tools), "个工具")


TEMPLATE = """<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<title>MCP 文档 · AutoAgent 自动化接口</title>
<meta name="description" content="AutoAgent MCP 接口文档：把手机操作能力（截图/OCR/找图/点击/输入/控件树/文件/应用管理）暴露给任意支持 MCP 的 AI 客户端。" />
<style>
  :root{{
    --bg:#0a0e14; --bg2:#0d1219; --card:#0f151e; --card2:#121a24;
    --line:#1e2734; --line2:#2a3648;
    --tx:#e6edf3; --mut:#8b98a9; --dim:#5c6b7d;
    --acc:#3ecf8e; --acc2:#38bdf8; --warn:#f5b942; --bad:#f87171;
    --mono:ui-monospace,"JetBrains Mono","SF Mono",Consolas,"Cascadia Code",monospace;
    --sans:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
    --wrap:1180px;
  }}
  *{{box-sizing:border-box;margin:0;padding:0}}
  html{{scroll-behavior:smooth;scroll-padding-top:80px}}
  body{{background:var(--bg);color:var(--tx);font-family:var(--sans);line-height:1.65;
    -webkit-font-smoothing:antialiased}}
  a{{color:var(--acc2);text-decoration:none}}
  a:hover{{text-decoration:underline}}
  code{{font-family:var(--mono);font-size:.92em}}
  .wrap{{max-width:var(--wrap);margin:0 auto;padding:0 24px}}

  header{{position:sticky;top:0;z-index:50;background:rgba(10,14,20,.82);
    backdrop-filter:blur(12px);border-bottom:1px solid var(--line)}}
  .nav{{display:flex;align-items:center;gap:22px;height:64px}}
  .brand{{display:flex;align-items:center;gap:10px;font-weight:700;font-size:18px}}
  .logo{{width:30px;height:30px;border-radius:8px;display:grid;place-items:center;
    background:linear-gradient(135deg,var(--acc),var(--acc2));color:#05130d;font-family:var(--mono);font-weight:800}}
  .nav .links{{display:flex;gap:20px;margin-left:6px}}
  .nav .links a{{color:var(--mut);font-size:14.5px}}
  .nav .links a:hover{{color:var(--tx);text-decoration:none}}
  .nav .right{{margin-left:auto;display:flex;gap:12px;align-items:center}}
  .btn{{display:inline-flex;align-items:center;gap:8px;font-weight:600;font-size:14px;
    padding:8px 16px;border-radius:9px;background:linear-gradient(135deg,var(--acc),var(--acc2));color:#05130d}}
  .btn:hover{{text-decoration:none;filter:brightness(1.06)}}

  .hero{{padding:52px 0 30px;border-bottom:1px solid var(--line)}}
  .hero h1{{font-size:38px;line-height:1.25;letter-spacing:-.5px}}
  .hero .grad{{background:linear-gradient(100deg,var(--acc),var(--acc2));
    -webkit-background-clip:text;background-clip:text;color:transparent}}
  .hero p{{color:var(--mut);margin-top:14px;max-width:760px;font-size:16px}}
  .pills{{display:flex;gap:10px;flex-wrap:wrap;margin-top:20px}}
  .pill{{background:var(--card2);border:1px solid var(--line2);color:var(--mut);
    font-size:13px;padding:6px 12px;border-radius:999px;font-family:var(--mono)}}

  .layout{{display:grid;grid-template-columns:250px 1fr;gap:40px;padding:34px 0 80px;align-items:start}}
  aside{{position:sticky;top:84px;max-height:calc(100vh - 100px);overflow:auto}}
  aside .stitle{{font-size:12px;letter-spacing:.12em;color:var(--dim);text-transform:uppercase;margin-bottom:10px}}
  aside a{{display:flex;justify-content:space-between;gap:8px;color:var(--mut);font-size:14px;
    padding:6px 10px;border-radius:8px}}
  aside a:hover{{background:var(--card2);color:var(--tx);text-decoration:none}}
  .cnt{{color:var(--dim);font-family:var(--mono);font-size:12px}}
  #q{{width:100%;margin:14px 0 4px;background:#0b1017;border:1px solid var(--line2);
    border-radius:9px;color:var(--tx);padding:9px 11px;font-size:14px;outline:none}}
  #q:focus{{border-color:var(--acc)}}

  section{{margin-bottom:46px}}
  h2{{font-size:24px;margin-bottom:6px;letter-spacing:-.2px}}
  h3{{font-size:19px;margin-bottom:6px}}
  .intro{{color:var(--mut);font-size:14.5px;margin-bottom:16px}}
  h2 .sub{{font-size:13px;color:var(--dim);font-weight:400;margin-left:8px}}

  .card{{background:var(--card);border:1px solid var(--line);border-radius:14px;padding:18px 20px}}
  .card + .card{{margin-top:14px}}
  .card h4{{font-size:15px;margin-bottom:10px;color:var(--tx)}}
  .card p{{color:var(--mut);font-size:14.5px}}
  .card p + p{{margin-top:8px}}
  .kv{{display:grid;grid-template-columns:120px 1fr;gap:8px 16px;font-size:14.5px}}
  .kv b{{color:var(--mut);font-weight:500}}

  pre{{background:#0b1017;border:1px solid var(--line2);border-radius:12px;
    padding:16px 18px;overflow:auto;margin:12px 0;font-size:13.5px;line-height:1.6}}
  pre code{{color:#cfe3f2}}
  .cmt{{color:var(--dim)}}
  .str{{color:#9ae6b4}}
  .kw{{color:#7dd3fc}}

  .tool{{background:var(--card);border:1px solid var(--line);border-radius:12px;
    padding:14px 16px;margin-top:10px}}
  .tool:target{{border-color:var(--acc);box-shadow:0 0 0 1px var(--acc)}}
  .tool-head{{display:flex;align-items:center;gap:10px;flex-wrap:wrap}}
  .tool-name{{color:var(--acc);font-size:15px;font-weight:600}}
  .tag{{font-size:11.5px;color:var(--dim);border:1px solid var(--line2);border-radius:6px;padding:1px 7px}}
  .tool-desc{{color:var(--mut);font-size:14px;margin-top:6px}}
  .params{{margin-top:10px;overflow:auto}}
  .params table{{width:100%;border-collapse:collapse;font-size:13.5px}}
  .params th{{text-align:left;color:var(--dim);font-weight:500;font-size:12px;
    letter-spacing:.06em;padding:4px 8px;border-bottom:1px solid var(--line)}}
  .params td{{padding:5px 8px;border-bottom:1px solid #161d27;vertical-align:top}}
  .params tr:last-child td{{border-bottom:0}}
  .pname code{{color:var(--acc2)}}
  .ptype{{color:var(--dim);font-family:var(--mono);font-size:12.5px}}
  .pdesc{{color:var(--mut)}}
  .req{{color:var(--warn);font-size:11.5px;border:1px solid #3a2f16;background:#1d1809;
    border-radius:5px;padding:1px 6px}}
  .opt{{color:var(--dim);font-size:11.5px;border:1px solid var(--line2);border-radius:5px;padding:1px 6px}}
  .mut{{color:var(--dim);font-size:13px}}

  table.perf{{width:100%;border-collapse:collapse;font-size:14px;margin-top:8px}}
  table.perf th{{text-align:left;color:var(--dim);font-weight:500;font-size:12.5px;
    padding:6px 8px;border-bottom:1px solid var(--line)}}
  table.perf td{{padding:7px 8px;border-bottom:1px solid #161d27;color:var(--mut)}}
  table.perf td:first-child{{color:var(--tx)}}

  .note{{border-left:3px solid var(--warn);background:#161207;border-radius:8px;
    padding:12px 16px;color:#e8d8b0;font-size:14px;margin:12px 0}}
  .note b{{color:var(--warn)}}
  .ok{{border-left-color:var(--acc);background:#0b1712;color:#bfe8d3}}
  .ok b{{color:var(--acc)}}

  footer{{border-top:1px solid var(--line);padding:26px 0 40px;color:var(--dim);font-size:13.5px}}
  footer .wrap{{display:flex;justify-content:space-between;gap:16px;flex-wrap:wrap}}

  @media (max-width:900px){{
    .layout{{grid-template-columns:1fr}}
    aside{{position:static;max-height:none;order:-1}}
    .hero h1{{font-size:29px}}
  }}
</style>
</head>
<body>

<header>
  <div class="wrap nav">
    <a class="brand" href="/"><span class="logo">AG</span> AutoAgent</a>
    <div class="links">
      <a href="/">首页</a>
      <a href="/mcp.html">MCP 文档</a>
      <a href="/console/">控制台</a>
      <a href="/#download">下载</a>
    </div>
    <div class="right">
      <a class="btn" href="/console/">进入控制台</a>
    </div>
  </div>
</header>

<div class="hero">
  <div class="wrap">
    <h1>把手机操作能力<br>暴露成 <span class="grad">MCP 工具</span></h1>
    <p>AutoAgent 的自动化接口遵循 Model Context Protocol（JSON-RPC 2.0 over HTTP）。
       任何支持 MCP 的客户端 —— Claude Desktop、自研 Agent、脚本 —— 接上就能让 AI
       直接截屏、识别、点击、输入、读控件树、传文件。</p>
    <div class="pills">
      <span class="pill">POST https://frpc.api-y.cn/mcp</span>
      <span class="pill">Bearer 卡密鉴权</span>
      <span class="pill">__N_TOOLS__ 个工具</span>
      <span class="pill">归一化坐标 0..1</span>
    </div>
  </div>
</div>

<div class="wrap layout">
  <aside>
    <div class="stitle">目录</div>
    <a href="#quick">快速开始</a>
    <a href="#concept">核心概念</a>
    <a href="#cookbook">常用配方</a>
    <a href="#perf">性能参考</a>
    <a href="#errors">错误与幂等</a>
    <a href="#faq">常见问题</a>
    <div class="stitle" style="margin-top:18px">工具目录</div>
    <input id="q" placeholder="搜索工具名…" autocomplete="off" />
    __NAV__
  </aside>

  <main>
    <section id="quick">
      <h2>快速开始 <span class="sub">三步跑通</span></h2>

      <div class="card">
        <h4>1. 拿到卡密</h4>
        <p>在 <a href="/console/">控制台</a> 里创建卡密。卡密就是 Bearer Token，同时决定了你能看到哪些设备、能调用哪些工具。
           请求头固定：<code>Authorization: Bearer &lt;卡密&gt;</code>。</p>
      </div>

      <div class="card">
        <h4>2. 握手并列出工具</h4>
        <p>MCP 是 JSON-RPC 2.0。<code>initialize</code> 拿服务信息，<code>tools/list</code> 拿工具清单（含参数 schema）。</p>
<pre><code><span class="cmt"># 初始化</span>
curl -s https://frpc.api-y.cn/mcp \\
  -H <span class="str">"Authorization: Bearer $AGOV_TOKEN"</span> \\
  -H <span class="str">"Content-Type: application/json"</span> \\
  -H <span class="str">"Accept: application/json, text/event-stream"</span> \\
  -d <span class="str">'{{"jsonrpc":"2.0","id":1,"method":"initialize","params":{{
        "protocolVersion":"2024-11-05","capabilities":{{}},
        "clientInfo":{{"name":"my-agent","version":"1.0"}}}}}}'</span>

<span class="cmt"># 返回</span>
{{"result":{{"protocolVersion":"2024-11-05",
  "capabilities":{{"tools":{{"listChanged":true}}}},
  "serverInfo":{{"name":"autogov-mcp","version":"0.1.0"}}}}}}
</code></pre>
      </div>

      <div class="card">
        <h4>3. 调用工具</h4>
        <p>统一走 <code>tools/call</code>：<code>params.name</code> 是工具名，<code>params.arguments</code> 是参数对象。</p>
<pre><code>curl -s https://frpc.api-y.cn/mcp \\
  -H <span class="str">"Authorization: Bearer $AGOV_TOKEN"</span> \\
  -H <span class="str">"Content-Type: application/json"</span> \\
  -d <span class="str">'{{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{{
        "name":"list_devices","arguments":{{}}}}}}'</span>
</code></pre>
        <p>Python 最小客户端（只用标准库，不装任何依赖）：</p>
<pre><code><span class="kw">import</span> json, urllib.request

URL  = <span class="str">"https://frpc.api-y.cn/mcp"</span>
TOKEN = <span class="str">"你的卡密"</span>
_dev  = <span class="kw">None</span>

<span class="kw">def</span> call(method, params=<span class="kw">None</span>, rid=1):
    body = {{<span class="str">"jsonrpc"</span>:<span class="str">"2.0"</span>, <span class="str">"id"</span>:rid, <span class="str">"method"</span>:method}}
    <span class="kw">if</span> params <span class="kw">is not</span> <span class="kw">None</span>: body[<span class="str">"params"</span>] = params
    req = urllib.request.Request(URL, data=json.dumps(body).encode(), method=<span class="str">"POST"</span>)
    req.add_header(<span class="str">"Authorization"</span>, <span class="str">"Bearer "</span> + TOKEN)
    req.add_header(<span class="str">"Content-Type"</span>, <span class="str">"application/json"</span>)
    req.add_header(<span class="str">"Accept"</span>, <span class="str">"application/json, text/event-stream"</span>)
    raw = urllib.request.urlopen(req, timeout=30).read().decode()
    <span class="kw">for</span> line <span class="kw">in</span> raw.splitlines():        <span class="cmt"># 服务端可能以 SSE 返回</span>
        <span class="kw">if</span> line.startswith(<span class="str">"data: "</span>):
            raw = line[6:]; <span class="kw">break</span>
    <span class="kw">return</span> json.loads(raw)

<span class="kw">def</span> tool(name, **kw):
    <span class="kw">global</span> _dev
    <span class="kw">if</span> <span class="str">"device_id"</span> <span class="kw">not in</span> kw <span class="kw">and</span> name != <span class="str">"list_devices"</span>:
        kw[<span class="str">"device_id"</span>] = _dev <span class="kw">or</span> dev()
    <span class="kw">return</span> call(<span class="str">"tools/call"</span>, {{<span class="str">"name"</span>:name, <span class="str">"arguments"</span>:kw}})

<span class="kw">def</span> dev():
    <span class="kw">global</span> _dev
    ds = call(<span class="str">"tools/call"</span>, {{<span class="str">"name"</span>:<span class="str">"list_devices"</span>, <span class="str">"arguments"</span>:{{}}}})[<span class="str">"result"</span>]
    _dev = ds[<span class="str">"content"</span>][0][<span class="str">"text"</span>] <span class="kw">if</span> <span class="kw">isinstance</span>(ds, dict) <span class="kw">else</span> <span class="kw">None</span>
    <span class="kw">return</span> _dev
</code></pre>
      </div>
    </section>

    <section id="concept">
      <h2>核心概念 <span class="sub">看懂这四条，剩下都是查表</span></h2>

      <div class="card">
        <h4>device_id</h4>
        <p>除 <code>list_devices</code> / <code>list_capabilities</code> 外，所有工具都要传 <code>device_id</code>。
           它来自 <code>list_devices</code> 返回的 <code>id</code>（形如 <code>mgk-2b93586</code>，前缀是接入方式）。
           一台机器同一时刻只允许一路写入，避免两个 AI 抢同一个屏幕。</p>
      </div>

      <div class="card">
        <h4>归一化坐标</h4>
        <p>所有坐标都是 <b>0..1 的比例</b>，不是像素：<code>x=0.5, y=0.5</code> 是屏幕正中。</p>
        <div class="kv">
          <b>点击屏幕正上方</b><span><code>tap</code> x=0.5, y=0.1</span>
          <b>OCR 结果直接用</b><span><code>ocr</code> 返回的 <code>cx/cy</code> 已经是归一化中心，喂给 <code>tap</code> 即可</span>
          <b>区域限定</b><span><code>x1/y1/x2/y2</code> 也是 0..1，用来把找图/找色限制在局部，快一个数量级</span>
        </div>
      </div>

      <div class="card">
        <h4>结果语义：unknown ≠ 没执行</h4>
        <p>网络中断、设备重连时，服务端可能无法确认某条写命令是否落地，此时会返回
           <code>execution_unknown</code> 并把这台设备标记为「待核对」，后续写命令会被拒绝。
           这不是故障，而是防止同一个副作用被执行两次。</p>
        <div class="note"><b>处理方式：</b>用 <code>get_operation</code> 查该操作的状态；
           确认现场后走控制台的「解除隔离」。只读类命令（截图/OCR/找图/盯图）不会触发隔离。</div>
      </div>

      <div class="card">
        <h4>两种定位路线</h4>
        <div class="kv">
          <b>控件树（首选）</b><span><code>observe</code> / <code>ui_dump</code> 拿结构化元素，再用 <code>tap_element</code> 或 <code>ui_tap</code>。确定性最高、不受分辨率影响。</span>
          <b>视觉（兜底）</b><span><code>ocr</code> 找文字、<code>find_image</code> 找图标、<code>yolo</code> 找物体。控件树拿不到时用。</span>
        </div>
      </div>
    </section>

    <section id="cookbook">
      <h2>常用配方 <span class="sub">复制就能跑</span></h2>

      <div class="card">
        <h4>点屏幕上写着某个字的按钮</h4>
<pre><code><span class="cmt"># find_text：OCR 找到文字并直接点击（找不到返回 found=false，不会瞎点）</span>
tool(<span class="str">"find_text"</span>, val=<span class="str">"立即购买"</span>, tap=<span class="kw">True</span>)
</code></pre>
      </div>

      <div class="card">
        <h4>盯某个图标出现，一出现就点</h4>
        <p>关键点：<b>循环放在设备端</b>。<code>watch</code> 一次请求，设备自己按 <code>every_ms</code> 反复截图找图，
           命中即点，直到 <code>max_hits</code> 或超时。比「客户端 while 循环 + 每次截图」快一个数量级 ——
           实测每轮 220~240 ms（截图 209 ms + 匹配 16 ms），且不受公网往返影响。</p>
<pre><code>r = tool(<span class="str">"watch"</span>,
         templates=[tpl_b64],      <span class="cmt"># ⚠️ 字符串数组（JSON 编码），不是对象</span>
         x1=0.0, y1=0.08, x2=0.30, y2=0.22,
         thresh=0.8, every_ms=200, timeout_ms=20000,
         tap=<span class="kw">True</span>, cooldown_ms=1500, max_hits=1)
<span class="cmt"># 返回：{{hit, x, y, score, tpl, ms, tries, best, capMs, matchMs, src}}</span>
</code></pre>
        <div class="note"><b>模板要只截图标本体。</b>把倒计时/背景截进模板里，分数会永远差一截；
           同一活动不同直播间的图标样式也会有差异，建议每个房间各存一张。</div>
      </div>

      <div class="card">
        <h4>输入中文</h4>
        <p>设备端按 <code>ADBKeyBoard 输入法 → 系统桥 → shell</code> 三级兜底。整段自动化开头调一次
           <code>ime_on</code>，结束调 <code>ime_off</code>，之后 <code>input_text</code> 就能稳定输入中文。</p>
<pre><code>tool(<span class="str">"ime_on"</span>)
tool(<span class="str">"input_text"</span>, text=<span class="str">"主播加油"</span>)
tool(<span class="str">"ime_off"</span>)   <span class="cmt"># 任务结束/中止/异常都要调，否则输入法停在 ADBKeyBoard</span>
</code></pre>
      </div>

      <div class="card">
        <h4>判断「现在在哪个 App」</h4>
<pre><code>fg = tool(<span class="str">"current_app"</span>)[<span class="str">"package"</span>]
<span class="kw">if</span> fg != <span class="str">"com.ss.android.ugc.aweme"</span>:
    tool(<span class="str">"launch_app"</span>, name=<span class="str">"抖音"</span>)
</code></pre>
      </div>

      <div class="card">
        <h4>等一个控件出现（不要盲 sleep）</h4>
<pre><code><span class="cmt"># 轮询到出现为止；比 sleep(3) 稳定得多，也比 sleep 快</span>
tool(<span class="str">"wait_for"</span>, by=<span class="str">"textContains"</span>, val=<span class="str">"订单"</span>, timeout_ms=8000)
</code></pre>
      </div>
    </section>

    <section id="perf">
      <h2>性能参考 <span class="sub">Xiaomi 12 / 公网实测</span></h2>
      <div class="card">
        <table class="perf">
          <thead><tr><th>调用</th><th>耗时</th><th>说明</th></tr></thead>
          <tbody>__PERF__</tbody>
        </table>
        <div class="note ok"><b>想快就把循环放到设备端。</b>两次公网往返 ≈ 两次截图的时间，
          所以「设备端一次请求跑 N 轮」比「客户端跑 N 次请求」快得多（watch 就是为此设计的）。</div>
      </div>
    </section>

    <section id="errors">
      <h2>错误与幂等</h2>
      <div class="card">
        <div class="kv">
          <b>设备不在线</b><span>设备掉线/重连中。等 3~5 秒重试；持续失败用 <code>list_devices</code> 确认在线状态。</span>
          <b>execution_unknown</b><span>写命令结果不确定，设备进入待核对。用 <code>get_operation</code> 查询，核对后在控制台解除隔离。</span>
          <b>设备正在被其他控制会话使用</b><span>同一台设备已有写入会话。等对方结束，或换设备。</span>
          <b>限流</b><span>单卡密有调用频率上限，高频场景请用 <code>watch</code> 这类设备端循环，而不是高频轮询。</span>
        </div>
      </div>
      <div class="card">
        <h4>幂等键</h4>
        <p><code>invoke_tool</code> 支持 <code>idempotency_key</code>：同一次业务重试复用同一个键，服务端不会重复执行。
           自己写循环时，<b>不要在重试时生成新的键</b>，否则可能点两次。</p>
      </div>
    </section>

    <section id="tools">
      <h2>工具目录 <span class="sub">共 __N_TOOLS__ 个，参数为服务端真实 schema</span></h2>
      <p class="intro">下面每个工具都可以直接用 <code>tools/call</code> 调，参数名区分大小写；
        标「必填」的必须传。<code>device_id</code> 从 <code>list_devices</code> 取。</p>
      __GROUPS__
    </section>

    <section id="faq">
      <h2>常见问题</h2>
      <div class="card">
        <h4>为什么坐标是 0..1 而不是像素？</h4>
        <p>同一套脚本要跨机型（1080×2400 / 1440×3200 / 平板）。归一化后脚本不用改；像素换算由设备端完成。</p>
      </div>
      <div class="card">
        <h4>Claude Desktop 能直接用吗？</h4>
        <p>可以。MCP 是标准协议，把上面这个 HTTP 端点配成远程 MCP server、请求头带 Bearer 卡密即可。
           注意部分客户端只支持 SSE 传输，服务端两种都返回。</p>
      </div>
      <div class="card">
        <h4>截图为什么是 JPEG？</h4>
        <p>给视觉模型看，体积比 PNG 小一个数量级，往返更快；像素级取色请用 <code>pixel</code> / <code>cmp_color</code>，
           它们走原始帧，不受压缩影响。</p>
      </div>
      <div class="card">
        <h4>一次调用能控制多台设备吗？</h4>
        <p>一个 <code>tools/call</code> 只针对一个 <code>device_id</code>。批量操作在客户端并发发起，
           注意每台设备同一时刻只允许一路写入。</p>
      </div>
    </section>
  </main>
</div>

<footer>
  <div class="wrap">
    <span>AutoAgent · 让 AI 替你操作手机</span>
    <span>MCP 端点：POST https://frpc.api-y.cn/mcp</span>
  </div>
</footer>

<script>
  // 工具搜索：只过滤工具卡片，不动分组标题
  const q = document.getElementById('q');
  const cards = Array.from(document.querySelectorAll('.tool'));
  q.addEventListener('input', () => {
    const v = q.value.trim().toLowerCase();
    cards.forEach(c => {
      const hit = !v || (c.dataset.name || '').toLowerCase().includes(v)
                    || c.textContent.toLowerCase().includes(v);
      c.style.display = hit ? '' : 'none';
    });
    document.querySelectorAll('main section[id^="g-"]').forEach(sec => {
      const any = Array.from(sec.querySelectorAll('.tool')).some(c => c.style.display !== 'none');
      sec.style.display = any ? '' : 'none';
    });
  });
</script>
</body>
</html>
"""

if __name__ == "__main__":
    main()
