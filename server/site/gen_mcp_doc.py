#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""生成按功能查阅的 MCP 手机操作手册，只处理文档，不调用服务或设备。

默认使用已核对的 mcp/reference.json；也可传 --tools-json <完整 tools/list 快照>。
中文用途、示例和返回说明维护在 reference.json，每次同时生成分类 Markdown 和 HTML。
"""
import argparse
import html
import json
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
MANUAL = ROOT / "v2/docs/contracts/mcp"
REFERENCE = MANUAL / "reference.json"
DEFAULT_OUTPUT = ROOT / "v2/server/site/mcp.html"

STYLE = """
  :root{
    --bg:#0a0e14; --bg2:#0d1219; --card:#0f151e; --card2:#121a24;
    --line:#1e2734; --line2:#2a3648;
    --tx:#e6edf3; --mut:#8b98a9; --dim:#5c6b7d;
    --acc:#3ecf8e; --acc2:#38bdf8; --warn:#f5b942; --bad:#f87171;
    --mono:ui-monospace,"JetBrains Mono","SF Mono",Consolas,"Cascadia Code",monospace;
    --sans:-apple-system,BlinkMacSystemFont,"Segoe UI","PingFang SC","Microsoft YaHei",sans-serif;
    --wrap:1180px;
  }
  *{box-sizing:border-box;margin:0;padding:0}
  html{scroll-behavior:smooth;scroll-padding-top:80px}
  body{background:var(--bg);color:var(--tx);font-family:var(--sans);line-height:1.65;
    -webkit-font-smoothing:antialiased}
  a{color:var(--acc2);text-decoration:none}
  a:hover{text-decoration:underline}
  code{font-family:var(--mono);font-size:.92em}
  .wrap{max-width:var(--wrap);margin:0 auto;padding:0 24px}

  header{position:sticky;top:0;z-index:50;background:rgba(10,14,20,.82);
    backdrop-filter:blur(12px);border-bottom:1px solid var(--line)}
  .nav{display:flex;align-items:center;gap:22px;height:64px}
  .brand{display:flex;align-items:center;gap:10px;font-weight:700;font-size:18px}
  .logo{width:30px;height:30px;border-radius:8px;display:grid;place-items:center;
    background:linear-gradient(135deg,var(--acc),var(--acc2));color:#05130d;font-family:var(--mono);font-weight:800}
  .nav .links{display:flex;gap:20px;margin-left:6px}
  .nav .links a{color:var(--mut);font-size:14.5px}
  .nav .links a:hover{color:var(--tx);text-decoration:none}
  .nav .right{margin-left:auto;display:flex;gap:12px;align-items:center}
  .btn{display:inline-flex;align-items:center;gap:8px;font-weight:600;font-size:14px;
    padding:8px 16px;border-radius:9px;background:linear-gradient(135deg,var(--acc),var(--acc2));color:#05130d}
  .btn:hover{text-decoration:none;filter:brightness(1.06)}

  .hero{padding:52px 0 30px;border-bottom:1px solid var(--line)}
  .hero h1{font-size:38px;line-height:1.25;letter-spacing:-.5px}
  .hero .grad{background:linear-gradient(100deg,var(--acc),var(--acc2));
    -webkit-background-clip:text;background-clip:text;color:transparent}
  .hero p{color:var(--mut);margin-top:14px;max-width:760px;font-size:16px}
  .pills{display:flex;gap:10px;flex-wrap:wrap;margin-top:20px}
  .pill{background:var(--card2);border:1px solid var(--line2);color:var(--mut);
    font-size:13px;padding:6px 12px;border-radius:999px;font-family:var(--mono)}

  .layout{display:grid;grid-template-columns:250px 1fr;gap:40px;padding:34px 0 80px;align-items:start}
  aside{position:sticky;top:84px;max-height:calc(100vh - 100px);overflow:auto}
  aside .stitle{font-size:12px;letter-spacing:.12em;color:var(--dim);text-transform:uppercase;margin-bottom:10px}
  aside a{display:flex;justify-content:space-between;gap:8px;color:var(--mut);font-size:14px;
    padding:6px 10px;border-radius:8px}
  aside a:hover{background:var(--card2);color:var(--tx);text-decoration:none}
  .cnt{color:var(--dim);font-family:var(--mono);font-size:12px}
  #q{width:100%;margin:14px 0 4px;background:#0b1017;border:1px solid var(--line2);
    border-radius:9px;color:var(--tx);padding:9px 11px;font-size:14px;outline:none}
  #q:focus{border-color:var(--acc)}

  section{margin-bottom:46px}
  h2{font-size:24px;margin-bottom:6px;letter-spacing:-.2px}
  h3{font-size:19px;margin-bottom:6px}
  .intro{color:var(--mut);font-size:14.5px;margin-bottom:16px}
  h2 .sub{font-size:13px;color:var(--dim);font-weight:400;margin-left:8px}

  .card{background:var(--card);border:1px solid var(--line);border-radius:14px;padding:18px 20px}
  .card + .card{margin-top:14px}
  .card h4{font-size:15px;margin-bottom:10px;color:var(--tx)}
  .card p{color:var(--mut);font-size:14.5px}
  .card p + p{margin-top:8px}
  .kv{display:grid;grid-template-columns:120px 1fr;gap:8px 16px;font-size:14.5px}
  .kv b{color:var(--mut);font-weight:500}

  pre{background:#0b1017;border:1px solid var(--line2);border-radius:12px;
    padding:16px 18px;overflow:auto;margin:12px 0;font-size:13.5px;line-height:1.6}
  pre code{color:#cfe3f2}
  .cmt{color:var(--dim)}
  .str{color:#9ae6b4}
  .kw{color:#7dd3fc}

  .tool{background:var(--card);border:1px solid var(--line);border-radius:12px;
    padding:14px 16px;margin-top:10px}
  .tool:target{border-color:var(--acc);box-shadow:0 0 0 1px var(--acc)}
  .tool-head{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
  .tool-name{color:var(--acc);font-size:15px;font-weight:600}
  .tag{font-size:11.5px;color:var(--dim);border:1px solid var(--line2);border-radius:6px;padding:1px 7px}
  .tool-desc{color:var(--mut);font-size:14px;margin-top:6px}
  .params{margin-top:10px;overflow:auto}
  .params table{width:100%;border-collapse:collapse;font-size:13.5px}
  .params th{text-align:left;color:var(--dim);font-weight:500;font-size:12px;
    letter-spacing:.06em;padding:4px 8px;border-bottom:1px solid var(--line)}
  .params td{padding:5px 8px;border-bottom:1px solid #161d27;vertical-align:top}
  .params tr:last-child td{border-bottom:0}
  .pname code{color:var(--acc2)}
  .ptype{color:var(--dim);font-family:var(--mono);font-size:12.5px}
  .pdesc{color:var(--mut)}
  .req{color:var(--warn);font-size:11.5px;border:1px solid #3a2f16;background:#1d1809;
    border-radius:5px;padding:1px 6px}
  .opt{color:var(--dim);font-size:11.5px;border:1px solid var(--line2);border-radius:5px;padding:1px 6px}
  .mut{color:var(--dim);font-size:13px}

  table.perf{width:100%;border-collapse:collapse;font-size:14px;margin-top:8px}
  table.perf th{text-align:left;color:var(--dim);font-weight:500;font-size:12.5px;
    padding:6px 8px;border-bottom:1px solid var(--line)}
  table.perf td{padding:7px 8px;border-bottom:1px solid #161d27;color:var(--mut)}
  table.perf td:first-child{color:var(--tx)}

  .note{border-left:3px solid var(--warn);background:#161207;border-radius:8px;
    padding:12px 16px;color:#e8d8b0;font-size:14px;margin:12px 0}
  .note b{color:var(--warn)}
  .ok{border-left-color:var(--acc);background:#0b1712;color:#bfe8d3}
  .ok b{color:var(--acc)}

  footer{border-top:1px solid var(--line);padding:26px 0 40px;color:var(--dim);font-size:13.5px}
  footer .wrap{display:flex;justify-content:space-between;gap:16px;flex-wrap:wrap}

  @media (max-width:900px){
    .layout{grid-template-columns:1fr}
    aside{position:static;max-height:none;order:-1}
    .hero h1{font-size:29px}
  }

  .guide p{margin:12px 0;color:var(--mut)}
  .guide h2{margin-top:14px}
  .guide ul,.guide ol{padding-left:24px;margin:12px 0;color:var(--mut)}
  .guide li{margin:6px 0}
  .guide strong{color:var(--tx)}
  .table-wrap{overflow:auto;margin:14px 0}
  .schema{margin-top:12px}
  .schema summary{cursor:pointer;color:var(--acc2);font-size:13px}
"""

EXTRA_STYLE = """
  .layout{max-width:1380px;grid-template-columns:260px minmax(0,1fr);gap:44px;padding:24px 24px 80px}
  html{scrollbar-width:thin;scrollbar-color:var(--line2) var(--bg)}
  aside{scrollbar-width:thin;scrollbar-color:var(--line2) var(--bg)}
  body{font-size:15px}
  main{min-width:0}
  .doc-page{display:none;min-width:0}
  .doc-page.is-active{display:block}
  .doc-page>h1{font-size:30px;line-height:1.4;margin:4px 0 18px}
  .doc-page h2{margin:32px 0 12px}
  .doc-page h3{margin:26px 0 10px}
  .doc-page h4{font-size:15px;margin:20px 0 8px}
  .doc-page p{color:var(--mut);margin:12px 0}
  .doc-page strong{color:var(--tx)}
  .doc-page ul,.doc-page ol{padding-left:23px;color:var(--mut);margin:12px 0}
  .doc-page li{margin:7px 0}
  .doc-page code{overflow-wrap:anywhere}
  .doc-page pre code{overflow-wrap:normal}
  .tool{margin:0 0 32px;padding:22px;border-radius:12px}
  .tool h2{font-size:22px;margin-top:0}
  .tool-name{font-size:16px}
  .tool .params table{font-size:14px}
  aside .stitle{margin:18px 0 8px}
  aside details{margin:3px 0}
  aside summary{cursor:pointer;color:var(--tx);padding:7px 10px;font-size:14px;border-radius:8px}
  aside summary:hover{background:var(--card2)}
  aside details>a{padding-left:24px;font-size:13px}
  aside a.is-current{background:#123026;color:var(--acc)}
  #q{margin:0 0 12px}
  .doc-meta{font-size:12px;color:var(--dim);padding:8px 10px 12px}
  .doc-page .intro{margin-bottom:24px}
  .tool details{margin:12px 0}
  .tool details>summary{cursor:pointer;color:var(--acc2);font-size:13px}
  pre{position:relative;padding-top:42px}
  .copy-button{position:absolute;right:8px;top:7px;border:1px solid var(--line2);border-radius:6px;
    background:var(--card2);color:var(--mut);padding:3px 10px;font-size:12px;cursor:pointer}
  .copy-button:hover{color:var(--acc);border-color:var(--acc)}
  .language-tabs{display:flex;gap:4px;border-bottom:1px solid var(--line2);margin:12px 0 0}
  .language-tabs button{border:0;border-bottom:2px solid transparent;padding:9px 15px;
    background:transparent;color:var(--mut);font:inherit;font-size:13px;cursor:pointer}
  .language-tabs button[aria-selected="true"]{border-bottom-color:var(--acc);color:var(--acc)}
  .language-tabs button:focus-visible{outline:2px solid var(--acc);outline-offset:2px}
  .language-panel[hidden]{display:none!important}
  .language-panel>pre{margin-top:10px}
  #search-results{display:none}
  #search-results.is-active{display:block}
  .search-item{display:block;padding:15px 18px;border:1px solid var(--line);border-radius:10px;margin:10px 0}
  .search-item small{display:block;color:var(--mut);margin-top:7px}
  .tool[hidden]{display:none!important}
  .note{overflow-wrap:anywhere}
  @media(max-width:900px){.layout{grid-template-columns:1fr;gap:20px}aside{position:static;max-height:330px}
    .doc-page>h1{font-size:25px}.tool{padding:16px}.nav{gap:12px}.nav .links{gap:10px}}
"""

CATEGORIES = [
    ("devices", "设备与状态", "查手机、电量、屏幕、音量和设备运行情况。",
     "list_devices device_info set_screen set_brightness set_volume vibrate cancel_vibration notifications proc_info cpu_usage reboot_device restart_agent"),
    ("apps", "设备上的应用", "查应用、打开应用，维护测试应用的安装与数据。",
     "list_apps launch_app current_app app_info open_url stop_app install_app uninstall_app clear_app set_app_enabled ignore_batt_opt"),
    ("motion", "点击与滑动", "点击、长按、翻页、按键、缩放和多指操作。",
     "tap long_press swipe press_key pinch gesture input_info input_reset"),
    ("input", "文字输入", "聚焦输入框后输入文字，管理输入法与剪贴板。",
     "input_text ime_on ime_off get_ime_list set_ime get_clipboard set_clipboard ui_paste"),
    ("ui", "页面控件", "读取页面结构、按文字定位、等待页面并操作控件。",
     "observe ui_dump tap_element long_press_element ui_tap ui_long_click ui_scroll wait_for ui_expand ui_collapse ui_set_selection ui_copy ui_cut"),
    ("screen", "截图", "获取整屏或局部图片，并保存到电脑。",
     "screenshot screenshot_region"),
    ("vision", "图像与文字识别", "通过文字、图片、颜色或视觉模型寻找目标。",
     "ocr find_text find_image find_color find_multi_colors cmp_color pixel color_count yolo tap_by_vision watch"),
    ("files", "文件与媒体", "读写手机文件、下载媒体、加入相册或打开文件。",
     "read_file write_file append_file list_dir file_info copy_file move_file delete_file download_file scan_media view_file"),
    ("network", "手机网络请求", "通过手机自身网络请求文本接口。",
     "http_get http_post"),
    ("storage", "手机本地存储", "在当前手机保存、读取和清理少量字符串数据。",
     "kv_put kv_get kv_list kv_delete kv_clear"),
    ("tools", "扩展工具调用", "发现已注册能力、执行能力并查询持久状态。",
     "list_capabilities invoke_tool get_operation"),
]
PAGES = [
    ("home", "操作手册", ROOT / "v2/docs/contracts/mcp.md"),
    ("start", "开始使用", MANUAL / "getting-started.md"),
    ("results", "返回值怎么读", MANUAL / "results.md"),
    ("help", "常见问题", MANUAL / "troubleshooting.md"),
    ("advanced", "进阶参考", MANUAL / "advanced.md"),
]

def esc(value):
    return html.escape(str(value if value is not None else ""))

def inline(value):
    parts = []
    def hold(content):
        parts.append(content)
        return "\x00" + str(len(parts) - 1) + "\x00"
    tick = chr(96)
    value = re.sub(tick + "([^" + tick + "]+)" + tick,
                   lambda match: hold("<code>" + esc(match.group(1)) + "</code>"), value)
    def link(match):
        label, href = match.group(1), match.group(2)
        filename = Path(href.split("#")[0]).name
        targets = {"mcp.md": "home", "getting-started.md": "start", "results.md": "results",
                   "troubleshooting.md": "help", "advanced.md": "advanced"}
        targets.update({slug + ".md": slug for slug, _, _, _ in CATEGORIES})
        if filename in targets:
            href = "#" + targets[filename]
        # 本地 Markdown 链接与 HTTPS 引用即可，不执行文档传入的脚本链接。
        if not (href.startswith("#") or href.startswith("https://")):
            return esc(label)
        return hold('<a href="' + esc(href) + '">' + esc(label) + "</a>")
    value = re.sub(r"\[([^\]]+)\]\(([^)]+)\)", link, value)
    value = esc(value.replace(r"\|", "|"))
    value = re.sub(r"\*\*(.+?)\*\*", r"<strong>\1</strong>", value)
    for index, part in enumerate(parts):
        value = value.replace("\x00" + str(index) + "\x00", part)
    return value

def render_markdown(source, prefix):
    lines = source.splitlines()
    output, index, headings = [], 0, 0
    while index < len(lines):
        line = lines[index]
        if not line.strip() or line.startswith("# "):
            index += 1
            continue
        if line == "<!-- mcp-language -->":
            # Markdown 保留两种代码供仓库阅读，官网将同一段内容渲染成语言标签页。
            variants = {"python": [], "javascript": []}
            language = None
            index += 1
            while index < len(lines) and lines[index] != "<!-- /mcp-language -->":
                marker = lines[index]
                if marker in {"<!-- python -->", "<!-- javascript -->"}:
                    language = "python" if marker == "<!-- python -->" else "javascript"
                elif language:
                    variants[language].append(marker)
                elif marker.strip():
                    raise ValueError("语言区块缺少分组标记：" + prefix)
                index += 1
            if index == len(lines) or not all(variants.values()):
                raise ValueError("语言区块未闭合或缺少示例：" + prefix)
            key = prefix + "-language-" + str(index)
            output.append(language_switch(
                render_markdown("\n".join(variants["python"]), key + "-py"),
                render_markdown("\n".join(variants["javascript"]), key + "-js"), key,
            ))
            index += 1
        elif re.match(r"^#{2,4} ", line):
            level = len(line) - len(line.lstrip("#"))
            headings += 1
            output.append("<h" + str(level) + ' id="' + prefix + "-heading-" + str(headings) +
                          '">' + inline(line[level + 1:]) + "</h" + str(level) + ">")
            index += 1
        elif line.startswith(chr(96) * 3):
            language = line[3:].strip()
            index += 1
            code = []
            while index < len(lines) and not lines[index].startswith(chr(96) * 3):
                code.append(lines[index])
                index += 1
            if index == len(lines):
                raise ValueError("未闭合代码围栏：" + prefix)
            output.append(pre("\n".join(code), language))
            index += 1
        elif line.startswith("|"):
            rows = []
            while index < len(lines) and lines[index].startswith("|"):
                row = [cell.strip() for cell in re.split(r"(?<!\\)\|", lines[index].strip().strip("|"))]
                if not all(re.fullmatch(r":?-+:?", cell) for cell in row):
                    rows.append(row)
                index += 1
            output.append('<div class="table-wrap"><table class="perf"><thead><tr>' +
                          "".join("<th>" + inline(cell) + "</th>" for cell in rows[0]) +
                          "</tr></thead><tbody>")
            for row in rows[1:]:
                output.append("<tr>" + "".join("<td>" + inline(cell) + "</td>" for cell in row) + "</tr>")
            output.append("</tbody></table></div>")
        elif re.match(r"^(- |\d+\. )", line):
            ordered = not line.startswith("- ")
            tag, pattern = ("ol", r"^\d+\. ") if ordered else ("ul", r"^- ")
            output.append("<" + tag + ">")
            while index < len(lines) and re.match(pattern, lines[index]):
                output.append("<li>" + inline(re.sub(pattern, "", lines[index])) + "</li>")
                index += 1
            output.append("</" + tag + ">")
        else:
            paragraph = []
            while index < len(lines) and lines[index].strip():
                if re.match(r"^#{2,4} |^- |^\d+\. ", lines[index]) or lines[index].startswith(("|", chr(96) * 3, "<!-- mcp-language -->")):
                    break
                paragraph.append(lines[index])
                index += 1
            output.append("<p>" + inline(" ".join(paragraph)) + "</p>")
    return "\n".join(output)

def pre(code, language="json"):
    return '<pre><code class="language-' + esc(language) + '">' + esc(code) + "</code></pre>"

def language_switch(python_html, javascript_html, key):
    tabs, panels = [], []
    for language, title, content in [
        ("python", "Python", python_html), ("javascript", "JavaScript", javascript_html),
    ]:
        tab_id, panel_id = key + "-" + language + "-tab", key + "-" + language + "-panel"
        active = language == "python"
        tabs.append('<button type="button" role="tab" id="' + esc(tab_id) +
                    '" data-example-language="' + language + '" aria-controls="' + esc(panel_id) +
                    '" aria-selected="' + ("true" if active else "false") +
                    '" tabindex="' + ("0" if active else "-1") + '">' + title + '</button>')
        panels.append('<div class="language-panel" role="tabpanel" id="' + esc(panel_id) +
                      '" aria-labelledby="' + esc(tab_id) + '" data-example-panel="' + language +
                      '"' + ("" if active else " hidden") + '>' + content + '</div>')
    return ('<div class="language-switch"><div class="language-tabs" role="tablist" aria-label="调用语言">' +
            "".join(tabs) + '</div>' + "".join(panels) + '</div>')

def load_tools(path):
    reference = json.loads(REFERENCE.read_text(encoding="utf-8-sig"))
    manuals = {tool["name"]: tool["manual"] for tool in reference["tools"]}
    data = json.loads(path.read_text(encoding="utf-8-sig"))
    if isinstance(data, dict):
        if "error" in data:
            raise ValueError("输入是错误响应，不是工具清单")
        data = data.get("result", data)
        if not isinstance(data, dict) or data.get("nextCursor"):
            raise ValueError("请先合并全部工具分页")
        data = data.get("tools")
    if not isinstance(data, list) or not data:
        raise ValueError("输入必须包含非空工具数组")
    tools, seen = [], set()
    for item in data:
        name = item["name"]
        if name in seen:
            raise ValueError("重复工具：" + name)
        seen.add(name)
        manual = item.get("manual", manuals.get(name))
        if not manual:
            raise ValueError("请先补全此工具的中文使用说明：" + name)
        schema = item.get("inputSchema") or {
            "type": "object", "properties": item.get("props", {}), "required": item.get("required", []),
        }
        arguments = manual["arguments"]
        properties = schema.get("properties", {})
        required = set(schema.get("required", []))
        if "device_id" in properties:
            required.add("device_id")  # gesture 的设备处理器实际要求。
        if required - arguments.keys() or arguments.keys() - properties.keys():
            raise ValueError("示例参数和 Schema 不一致：" + name)
        tools.append({"name": name, "description": item.get("description", item.get("desc", "")),
                      "schema": schema, "manual": manual})
    classified = [name for _, _, _, names in CATEGORIES for name in names.split()]
    if len(classified) != len(set(classified)):
        raise ValueError("一个工具不能重复进入多个手册分类")
    if set(seen) - set(classified):
        raise ValueError("新工具需补充目录分类：" + ", ".join(set(seen) - set(classified)))
    return tools, reference

PARAM_HELP = {
    "device_id": "目标手机 ID，从 list_devices 取得，不是型号或账号。",
    "input": "能力输入对象，字段按 list_capabilities 返回的输入 Schema 填写。",
    "capability": "已注册能力名称，先用 list_capabilities 查询。",
    "target_kind": "能力定义要求的目标种类，例如 device；不能自行猜测。",
    "target_id": "具体目标 ID；设备能力使用设备 ID，其他目标按能力定义。",
    "idempotency_key": "同一业务提交重试复用的键，最长 96 字符；改变参数不要复用。",
    "operation_id": "invoke_tool 返回 JSON 中的 operation.id，不是 JSON-RPC id。",
    "frames": "完整多指轨迹，详见下方嵌套参数；每帧是全部活动触点。",
    "force": "false 释放本次输入；true 清除设备全部触点，不是解除任务隔离。",
    "sim": "颜色相似度，通常 0.1～1。",
    "dir": "找色搜索方向，0～3。",
    "tap": "是否命中后点击。查找文字和 watch 默认可能为 true，纯查询请明确传 false。",
}
TYPE_NAMES = {"string": "字符串", "number": "数字", "integer": "整数", "boolean": "布尔值", "object": "对象", "array": "数组"}

def parameters(tool):
    schema, manual = tool["schema"], tool["manual"]
    props, required = schema.get("properties", {}), schema.get("required", [])
    defaults = manual.get("defaults", {})
    rows = []
    order = list(dict.fromkeys([*manual["arguments"], *props]))
    for name in order:
        prop = props[name]
        need = name in required or name == "device_id"
        description = prop.get("description") or PARAM_HELP.get(name) or "按下方示例及目标部署 inputSchema 填写。"
        if name == "device_id":
            description = PARAM_HELP[name]
        default = json.dumps(defaults[name], ensure_ascii=False) if name in defaults else "—"
        rows.append((name, TYPE_NAMES.get(prop.get("type"), prop.get("type", "任意")),
                     "是" if need else "否", default, description))
    return rows

def python_example(tool):
    import pprint
    args = pprint.pformat(tool["manual"]["arguments"], width=76, sort_dicts=False)
    call = 'result = client.call(\n    \"' + tool["name"] + '\",\n    ' + args.replace('\n', '\n    ') + '\n)'
    prefix = "from mcp_client import MCPClient\n\nclient = MCPClient.from_env()\nclient.initialize()\n"
    if tool["name"] in {"screenshot", "screenshot_region"}:
        return prefix + call + '\n\nimport base64\nfrom pathlib import Path\nimage = next(item for item in result["content"] if item.get("type") == "image")\nif image["mimeType"] != "image/jpeg":\n    raise RuntimeError("请按实际 MIME 类型选择文件后缀")\nPath("screen.jpg").write_bytes(base64.b64decode(image["data"], validate=True))'
    return prefix + call + "\nprint(client.text(result))"

def javascript_example(tool):
    args = json.dumps(tool["manual"]["arguments"], ensure_ascii=False, indent=2)
    prefix = ('import { MCPClient } from "./mcp_client.mjs";\n\n'
              'const client = MCPClient.fromEnv();\nawait client.initialize();\n')
    call = 'const result = await client.call("' + tool["name"] + '", ' + args + ');'
    if tool["name"] in {"screenshot", "screenshot_region"}:
        return (prefix + call + '\n\nimport { writeFile } from "node:fs/promises";\n'
                'const image = result.content.find(item => item.type === "image");\n'
                'if (!image || image.mimeType !== "image/jpeg") {\n'
                '  throw new Error("请按实际 MIME 类型选择文件后缀");\n}\n'
                'await writeFile("screen.jpg", Buffer.from(image.data, "base64"));')
    return prefix + call + '\nconsole.log(client.text(result));'

def request_example(tool):
    return {"jsonrpc": "2.0", "id": 1, "method": "tools/call",
            "params": {"name": tool["name"], "arguments": tool["manual"]["arguments"]}}

def response_example(tool):
    if tool["name"] in {"screenshot", "screenshot_region"}:
        return {"content": [{"type": "text", "text": "截图说明（示意）"},
                            {"type": "image", "mimeType": "image/jpeg", "data": "图片Base64（非真实数据）"}]}
    response = tool["manual"].get("response")
    if response is None:
        text = "这里是设备返回的成功说明，具体文字以实际回执为准"
    else:
        text = response if isinstance(response, str) else json.dumps(response, ensure_ascii=False)
    return {"content": [{"type": "text", "text": text}]}

def tool_card(tool):
    manual = tool["manual"]
    rows = parameters(tool)
    table = ('<div class="params"><table><thead><tr><th>参数</th><th>类型</th><th>必填</th><th>默认</th><th>说明</th>' +
             "</tr></thead><tbody>" + "".join("<tr>" + "".join("<td>" + esc(cell) + "</td>" for cell in row) + "</tr>" for row in rows) +
             "</tbody></table></div>") if rows else "<p>无参数。</p>"
    nested = any(prop.get("type") in {"array", "object"} for prop in tool["schema"].get("properties", {}).values())
    schema = ('<details><summary>展开嵌套参数 Schema</summary>' +
              pre(json.dumps(tool["schema"], ensure_ascii=False, indent=2)) + "</details>") if nested else ""
    notes = "<ul>" + "".join("<li>" + esc(note) + "</li>" for note in manual.get("notes", [])) + "</ul>" if manual.get("notes") else ""
    return ('<article class="tool" id="t-' + esc(tool["name"]) + '" data-name="' + esc(tool["name"]) +
            '" data-title="' + esc(manual["title"]) + '"><h2>' + esc(manual["title"]) +
            ' <code class="tool-name">' + esc(tool["name"]) + "</code></h2><p>" + esc(manual["purpose"]) +
            "</p><h4>参数</h4>" + table + schema + "<h4>调用示例</h4>" +
            language_switch(pre(python_example(tool), "python"), pre(javascript_example(tool), "javascript"),
                            "example-" + tool["name"]) +
            '<details><summary>展开完整 MCP 请求</summary>' +
            pre(json.dumps(request_example(tool), ensure_ascii=False, indent=2)) + "</details>" +
            "<h4>返回结果</h4><p>" + esc(manual["expected"]) +
            "</p><p class=\"mut\">以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。</p>" +
            pre(json.dumps(response_example(tool), ensure_ascii=False, indent=2)) +
            "<h4>怎么确认成功</h4><p>" + esc(manual["verify"]) +
            "</p><h4>常见问题</h4><p>" + esc(manual["problems"]) + "</p>" + notes + "</article>")

def md_cell(value):
    return str(value).replace("|", r"\|").replace("\n", " ")

def write_category_markdown(tools):
    by_name = {tool["name"]: tool for tool in tools}
    for slug, title, intro, names in CATEGORIES:
        parts = ["# " + title, "", intro, "", "先按 [开始使用](getting-started.md) 配置 Token 和示例客户端。Python 使用 mcp_client.py，JavaScript 使用 Node.js 和 mcp_client.mjs；请替换占位符并确认设备。", "",
                 "本页由 reference.json 生成，修改用途或示例请编辑对应工具的 manual 字段。", ""]
        for name in names.split():
            if name not in by_name:
                continue
            tool, tick = by_name[name], chr(96)
            manual = tool["manual"]
            parts += ["## " + manual["title"] + " " + tick + name + tick, "", manual["purpose"], "", "### 参数", ""]
            rows = parameters(tool)
            if rows:
                parts += ["| 参数 | 类型 | 必填 | 默认 | 说明 |", "| --- | --- | --- | --- | --- |"]
                parts += ["| " + " | ".join(md_cell(cell) for cell in row) + " |" for row in rows]
            else:
                parts += ["无参数。"]
            parts += ["", "### Python 调用", "", tick * 3 + "python", python_example(tool), tick * 3, "",
                      "### JavaScript 调用（Node.js）", "", tick * 3 + "javascript", javascript_example(tool), tick * 3, "",
                      "### 完整 MCP 请求", "", "把以下 JSON 发到 /mcp，认证和初始化见开始使用及进阶参考。", "",
                      tick * 3 + "json", json.dumps(request_example(tool), ensure_ascii=False, indent=2), tick * 3, "",
                      "### 返回结果", "", manual["expected"], "",
                      "以下仅为 result 的格式示例，可能只列部分字段，不是真机执行记录。", "",
                      tick * 3 + "json", json.dumps(response_example(tool), ensure_ascii=False, indent=2), tick * 3, "",
                      "### 怎么确认成功", "", manual["verify"], "", "### 常见问题", "", manual["problems"], ""]
            for note in manual.get("notes", []):
                parts += ["- " + note]
            parts += [""]
        (MANUAL / (slug + ".md")).write_text("\n".join(parts).rstrip() + "\n", encoding="utf-8")

def build_pages(tools):
    by_name = {tool["name"]: tool for tool in tools}
    pages, navigation = [], []
    navigation.append('<div class="stitle">开始使用</div>')
    for slug, title, path in PAGES:
        source = path.read_text(encoding="utf-8-sig")
        for marker, filename, language in [
            ("<!-- mcp-client -->", "mcp_client.py", "python"),
            ("<!-- mcp-client-js -->", "mcp_client.mjs", "javascript"),
        ]:
            if marker in source:
                code = (MANUAL / "examples" / filename).read_text(encoding="utf-8")
                source = source.replace(marker, chr(96) * 3 + language + "\n" + code + chr(96) * 3)
        pages.append('<section class="doc-page" id="' + slug + '"><h1>' + esc(title) + "</h1>" +
                     render_markdown(source, slug) + "</section>")
        if slug in {"home", "start", "results"}:
            navigation.append('<a href="#' + slug + '">' + esc(title) + "</a>")
    navigation.append('<div class="stitle">按功能查找</div>')
    for slug, title, intro, names in CATEGORIES:
        selected = [by_name[name] for name in names.split() if name in by_name]
        navigation.append('<details data-category="' + slug + '"><summary>' + esc(title) +
                          ' <span class="cnt">' + str(len(selected)) + '</span></summary><a href="#' + slug +
                          '">查看本类全部工具</a>' + "".join(
                              '<a href="#t-' + esc(tool["name"]) + '">' + esc(tool["manual"]["title"]) + "</a>" for tool in selected) + "</details>")
        pages.append('<section class="doc-page" id="' + slug + '"><h1>' + esc(title) + '</h1><p class="intro">' +
                     esc(intro) + ' 可切换 Python / JavaScript（Node.js），客户端代码见“开始使用”。请先替换设备、文件或接口占位符。</p>' +
                     "".join(tool_card(tool) for tool in selected) + "</section>")
    navigation.append('<div class="stitle">帮助与进阶</div><a href="#help">常见问题</a><a href="#advanced">协议、权限与幂等</a>')
    return "\n".join(pages), "\n".join(navigation)

PAGE_SCRIPT = """
const pages = Array.from(document.querySelectorAll('.doc-page'));
const field = document.getElementById('q');
const results = document.getElementById('search-results');
const tools = Array.from(document.querySelectorAll('.tool'));
// 只保存文档语言偏好，不保存连接地址、Token 或设备信息。
const exampleLanguageKey = 'autogo.mcp-doc.example-language';
function setExampleLanguage(language, trigger) {
  if (!['python', 'javascript'].includes(language)) language = 'python';
  const anchor = trigger && trigger.closest('.language-switch');
  const before = anchor ? anchor.getBoundingClientRect().top : 0;
  document.querySelectorAll('[data-example-language]').forEach(button => {
    const active = button.dataset.exampleLanguage === language;
    button.setAttribute('aria-selected', String(active));
    button.tabIndex = active ? 0 : -1;
  });
  document.querySelectorAll('[data-example-panel]').forEach(panel => {
    panel.hidden = panel.dataset.examplePanel !== language;
  });
  // 上方示例切换时高度可能变化，保持用户刚点击的标签位置稳定。
  if (anchor) window.scrollBy(0, anchor.getBoundingClientRect().top - before);
  try { localStorage.setItem(exampleLanguageKey, language); } catch { /* 不支持存储时仍可切换。 */ }
}
document.querySelectorAll('.language-tabs').forEach(tabs => {
  tabs.addEventListener('click', event => {
    const button = event.target.closest('[data-example-language]');
    if (button) setExampleLanguage(button.dataset.exampleLanguage, button);
  });
  tabs.addEventListener('keydown', event => {
    if (!['ArrowLeft', 'ArrowRight', 'Home', 'End'].includes(event.key)) return;
    const button = event.target.closest('[data-example-language]');
    if (!button) return;
    event.preventDefault();
    const language = event.key === 'Home' ? 'python' : event.key === 'End' ? 'javascript'
      : button.dataset.exampleLanguage === 'python' ? 'javascript' : 'python';
    setExampleLanguage(language, button);
    tabs.querySelector('[data-example-language="' + language + '"]').focus();
  });
});
let savedLanguage = 'python';
try { savedLanguage = localStorage.getItem(exampleLanguageKey) || 'python'; } catch { /* 使用默认语言。 */ }
setExampleLanguage(savedLanguage);
function showPage() {
  field.value = '';
  results.classList.remove('is-active');
  let id;
  try { id = decodeURIComponent(location.hash.slice(1)) || 'home'; } catch { id = 'home'; }
  let target = document.getElementById(id);
  let page = target && (target.classList.contains('doc-page') ? target : target.closest('.doc-page'));
  if (!page) { page = document.getElementById('home'); target = page; }
  pages.forEach(item => item.classList.toggle('is-active', item === page));
  document.querySelectorAll('aside a').forEach(link => {
    const active = link.getAttribute('href') === '#' + id;
    link.classList.toggle('is-current', active);
    if (active) {
      const category = link.closest('details');
      if (category) category.open = true;
    }
  });
  document.title = (target.dataset.title || page.querySelector('h1').textContent) + ' · MCP 操作手册';
  requestAnimationFrame(() => {
    if (target !== page) target.scrollIntoView({block:'start'});
    else window.scrollTo(0,0);
  });
}
window.addEventListener('hashchange', showPage);
document.querySelectorAll('a[href^="#"]').forEach(link => link.addEventListener('click', () => {
  if (link.getAttribute('href') === location.hash) showPage();
}));
field.addEventListener('input', () => {
  const value = field.value.trim().toLowerCase();
  if (!value) { showPage(); return; }
  pages.forEach(page => page.classList.remove('is-active'));
  results.classList.add('is-active');
  results.replaceChildren();
  const heading = document.createElement('h1');
  heading.textContent = '搜索工具';
  results.append(heading);
  const hits = tools.filter(tool => tool.textContent.toLowerCase().includes(value));
  const count = document.createElement('p');
  count.textContent = '找到 ' + hits.length + ' 个工具，点击查看参数和示例。';
  results.append(count);
  hits.forEach(tool => {
    const link = document.createElement('a');
    link.className = 'search-item';
    link.href = '#' + tool.id;
    link.textContent = tool.dataset.title + ' · ' + tool.dataset.name;
    const detail = document.createElement('small');
    detail.textContent = tool.querySelector('p').textContent;
    link.append(detail);
    link.addEventListener('click', () => {
      if (location.hash === link.getAttribute('href')) showPage();
    });
    results.append(link);
  });
});
document.querySelectorAll('pre').forEach(block => {
  const button = document.createElement('button');
  button.type = 'button';
  button.className = 'copy-button';
  button.textContent = '复制代码';
  button.addEventListener('click', async () => {
    const text = block.querySelector('code').textContent;
    try {
      if (navigator.clipboard && window.isSecureContext) await navigator.clipboard.writeText(text);
      else {
        const area = document.createElement('textarea');
        area.value = text;
        area.style.position = 'fixed';
        area.style.opacity = '0';
        document.body.append(area);
        area.select();
        let copied = false;
        try { copied = document.execCommand('copy'); } finally { area.remove(); }
        if (!copied) throw new Error('copy failed');
      }
      button.textContent = '已复制';
    } catch { button.textContent = '请手动选择复制'; }
    setTimeout(() => { button.textContent = '复制代码'; }, 1800);
  });
  block.append(button);
});
showPage();
"""

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools-json", type=Path, default=REFERENCE)
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    args = parser.parse_args()
    tools, reference = load_tools(args.tools_json)
    write_category_markdown(tools)
    content, navigation = build_pages(tools)
    page = """<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>MCP 手机操作手册 · AutoAgent</title>
<meta name="description" content="按功能查找 MCP 用法：连接手机、截图、点击滑动、输入文字、识别页面、文件与工具调用。">
<style>""" + STYLE + EXTRA_STYLE + """</style></head><body>
<header><div class="wrap nav"><a class="brand" href="/"><span class="logo">AG</span> AutoAgent</a>
<div class="links"><a href="/mcp.html#home">MCP 操作手册</a><a href="/console/">控制台</a></div></div></header>
<div class="wrap layout"><aside><input id="q" aria-label="搜索工具" placeholder="搜索：点击、截图、swipe…">
<div class="doc-meta">""" + str(len(tools)) + " 个工具 · " + esc(reference["asOf"]) + """ 核对</div>
""" + navigation + """</aside><main><section id="search-results" aria-live="polite"></section>""" + content + """</main></div>
<footer><div class="wrap"><span>AutoAgent · 外部 MCP 操作手册</span><span>示例未实机执行 · 工具以目标部署 tools/list 为准</span></div></footer>
<script>""" + PAGE_SCRIPT + """</script></body></html>
"""
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(page, encoding="utf-8")
    print(str(args.output), "tools=" + str(len(tools)), "categories=" + str(len(CATEGORIES)))

if __name__ == "__main__":
    main()
