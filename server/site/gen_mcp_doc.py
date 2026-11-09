#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""根据 MCP 对接指南和工具快照生成官网文档，不启动服务或调用设备。

用法：
  python server/site/gen_mcp_doc.py --tools-json <完整工具快照.json>
  python server/site/gen_mcp_doc.py --tools-json <快照.json> --output server/site/mcp.html
输入支持 tools/list 的 JSON-RPC 响应、{tools:[...]} 或工具数组。
分页必须先合并；原来的 name/desc/props/required 格式仍可读取。
"""
import argparse
import html
import json
import os
import re
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
GUIDE = ROOT / "v2/docs/contracts/mcp.md"
DEFAULT_OUTPUT = ROOT / "v2/server/site/mcp.html"

GROUPS = [
    ("设备与状态", ["list_devices", "device_info", "current_app", "app_info",
     "list_apps", "notifications", "get_clipboard", "get_ime_list", "cpu_usage", "proc_info"]),
    ("屏幕与视觉", ["screenshot", "screenshot_region", "ocr", "find_text", "find_image",
     "find_color", "find_multi_colors", "color_count", "cmp_color", "pixel", "yolo", "tap_by_vision", "watch"]),
    ("点击与输入", ["tap", "long_press", "swipe", "pinch", "gesture", "input_info",
     "input_reset", "press_key", "input_text", "ime_on", "ime_off", "set_ime",
     "set_clipboard", "ui_paste", "launch_app", "stop_app", "open_url"]),
    ("设备控制", ["set_screen", "set_brightness", "set_volume", "vibrate",
     "cancel_vibration", "reboot_device", "restart_agent"]),
    ("控件树", ["observe", "ui_dump", "tap_element", "long_press_element", "ui_tap",
     "ui_long_click", "ui_scroll", "ui_expand", "ui_collapse", "ui_copy", "ui_cut",
     "ui_set_selection", "wait_for"]),
    ("文件与网络", ["read_file", "write_file", "append_file", "delete_file", "copy_file",
     "move_file", "list_dir", "file_info", "download_file", "http_get", "http_post",
     "scan_media", "view_file"]),
    ("键值存储", ["kv_get", "kv_put", "kv_delete", "kv_list", "kv_clear"]),
    ("应用管理", ["install_app", "uninstall_app", "clear_app", "set_app_enabled", "ignore_batt_opt"]),
    ("通用能力", ["list_capabilities", "invoke_tool", "get_operation"]),
]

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

def esc(value):
    return html.escape(str(value if value is not None else ""))

def inline(value):
    # 只处理本仓库指南使用的行内语法；代码片段先占位，避免其中的星号被改写。
    parts = []
    def code(match):
        parts.append("<code>" + esc(match.group(1)) + "</code>")
        return "\x00" + str(len(parts) - 1) + "\x00"
    tick = chr(96)
    value = re.sub(tick + "([^" + tick + "]+)" + tick, code, value)
    value = esc(value)
    value = re.sub(r"\*\*(.+?)\*\*", r"<strong>\1</strong>", value)
    for index, part in enumerate(parts):
        value = value.replace("\x00" + str(index) + "\x00", part)
    return value

def render_guide(source):
    # 限定支持标题、段落、列表、表格、围栏代码；全部正文先转义，不执行文档中的 HTML。
    lines = source.splitlines()
    output, nav = [], []
    opened = False
    index = 0
    while index < len(lines):
        line = lines[index]
        if not line.strip() or line.startswith("# "):
            index += 1
            continue
        if line.startswith("## "):
            if opened:
                output.append("</section>")
            anchor = "guide-" + str(len(nav) + 1)
            title = line[3:]
            nav.append('<a href="#' + anchor + '">' + esc(title) + "</a>")
            output.append('<section class="guide" id="' + anchor + '"><h2>' + inline(title) + "</h2>")
            opened = True
            index += 1
        elif line.startswith(chr(96) * 3):
            language = line[3:].strip()
            index += 1
            code = []
            while index < len(lines) and not lines[index].startswith(chr(96) * 3):
                code.append(lines[index])
                index += 1
            if index == len(lines):
                raise ValueError("指南中有未闭合的代码围栏")
            output.append('<pre><code class="language-' + esc(language) + '">' + esc("\n".join(code)) + "</code></pre>")
            index += 1
        elif line.startswith("|"):
            rows = []
            while index < len(lines) and lines[index].startswith("|"):
                row = [cell.strip() for cell in lines[index].strip().strip("|").split("|")]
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
            tag = "ol" if ordered else "ul"
            output.append("<" + tag + ">")
            pattern = r"^\d+\. " if ordered else r"^- "
            while index < len(lines) and re.match(pattern, lines[index]):
                output.append("<li>" + inline(re.sub(pattern, "", lines[index])) + "</li>")
                index += 1
            output.append("</" + tag + ">")
        else:
            paragraph = []
            while index < len(lines) and lines[index].strip():
                if lines[index].startswith(("## ", "|", chr(96) * 3)) or re.match(r"^(- |\d+\. )", lines[index]):
                    break
                paragraph.append(lines[index])
                index += 1
            output.append("<p>" + inline(" ".join(paragraph)) + "</p>")
    if opened:
        output.append("</section>")
    return "\n".join(output), "\n".join(nav)

def load_tools(path):
    data = json.loads(path.read_text(encoding="utf-8-sig"))
    if isinstance(data, dict):
        if "error" in data:
            raise ValueError("输入是 JSON-RPC 错误，不是工具清单")
        data = data.get("result", data)
        if data.get("nextCursor"):
            raise ValueError("工具列表尚未读取完整，请合并分页后生成")
        data = data.get("tools")
    if not isinstance(data, list) or not data:
        raise ValueError("输入必须包含非空工具数组")
    tools = []
    seen = set()
    for item in data:
        name = item["name"]
        if name in seen:
            raise ValueError("工具重复：" + name)
        seen.add(name)
        schema = item.get("inputSchema") or {
            "type": "object", "properties": item.get("props", {}),
            "required": item.get("required", []),
        }
        tools.append({"name": name, "description": item.get("description", item.get("desc", "")),
                      "schema": schema})
    return tools

def tool_card(tool):
    schema = tool["schema"]
    properties = schema.get("properties", {})
    required = schema.get("required", [])
    rows = []
    for name in sorted(properties, key=lambda value: (value not in required, value)):
        prop = properties[name]
        badge = '<span class="req">必填</span>' if name in required else '<span class="opt">可选</span>'
        rows.append('<tr><td class="pname"><code>' + esc(name) + '</code></td><td class="ptype">' +
                    esc(prop.get("type", "any")) + "</td><td>" + badge + '</td><td class="pdesc">' +
                    esc(prop.get("description", "")) + "</td></tr>")
    params = ('<div class="params"><table><thead><tr><th>参数</th><th>类型</th><th>要求</th><th>说明</th>' +
              "</tr></thead><tbody>" + "".join(rows) + "</tbody></table></div>") if rows else '<p class="mut">无参数</p>'
    # gesture 的 device_id 未列入 required，但处理器要求传入，不能误标为免设备参数。
    badge = '<span class="tag">免 device_id</span>' if "device_id" not in properties else ""
    nested = any(prop.get("type") == "array" or prop.get("properties") for prop in properties.values())
    details = ('<details class="schema"><summary>查看嵌套参数 Schema</summary><pre><code>' +
               esc(json.dumps(schema, ensure_ascii=False, indent=2)) + "</code></pre></details>") if nested else ""
    return ('<div class="tool" id="t-' + esc(tool["name"]) + '" data-name="' + esc(tool["name"]) +
            '"><div class="tool-head"><code class="tool-name">' + esc(tool["name"]) + "</code>" +
            badge + '</div><p class="tool-desc">' + esc(tool["description"]) + "</p>" + params + details + "</div>")

def render_tools(tools):
    by_name = {tool["name"]: tool for tool in tools}
    used, sections, nav = set(), [], []
    groups = GROUPS + [("其它", [tool["name"] for tool in tools if not any(tool["name"] in names for _, names in GROUPS)])]
    for index, (title, names) in enumerate(groups, 1):
        names = [name for name in names if name in by_name and name not in used]
        if not names:
            continue
        used.update(names)
        anchor = "tools-group-" + str(index)
        nav.append('<a href="#' + anchor + '">' + esc(title) + '<span class="cnt">' + str(len(names)) + "</span></a>")
        sections.append('<section id="' + anchor + '"><h3>' + esc(title) + "</h3>" +
                        "".join(tool_card(by_name[name]) for name in names) + "</section>")
    return "\n".join(sections), "\n".join(nav)

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--tools-json", type=Path, default=Path(os.environ.get("TEMP", ".")) / "mcp_tools.json")
    parser.add_argument("--output", type=Path, default=DEFAULT_OUTPUT)
    args = parser.parse_args()
    tools = load_tools(args.tools_json)
    guide_source = GUIDE.read_text(encoding="utf-8")
    guide, guide_nav = render_guide(guide_source)
    metadata = esc(guide_source.splitlines()[2].replace(chr(96), ""))
    cards, tools_nav = render_tools(tools)
    count = str(len(tools))
    page = """<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>MCP 对接文档 · AutoAgent</title>
<meta name="description" content="外部 MCP 对接：认证、工具分组、Python 调用、截图、多指轨迹与结果核对。">
<style>""" + STYLE + """</style></head><body>
<header><div class="wrap nav"><a class="brand" href="/"><span class="logo">AG</span> AutoAgent</a>
<div class="links"><a href="/">首页</a><a href="/mcp.html">MCP 文档</a><a href="/console/">控制台</a></div></div></header>
<div class="hero"><div class="wrap"><h1>MCP <span class="grad">对接文档</span></h1>
<p>面向外部客户端的设备操作接口。认证、发现工具、解析结果和故障处理均以当前 v2 实现为依据。</p>
<div class="pills"><span class="pill">Streamable HTTP</span><span class="pill">Bearer 认证</span>
<span class="pill">""" + count + """ 个工具快照</span><span class="pill">""" + metadata + """</span></div>
<div class="note">页面根据本地代码和工具快照核对；线上能力请查询目标部署的 tools/list，不代表已更新线上服务。</div>
</div></div><div class="wrap layout"><aside><div class="stitle">接入指南</div>""" + guide_nav + """
<a href="#tools">完整工具目录</a><input id="q" aria-label="搜索工具" placeholder="搜索工具名或参数…">
""" + tools_nav + """</aside><main>""" + guide + """
<section id="tools"><h2>完整工具目录 <span class="sub">""" + count + """ 个工具</span></h2>
<p class="intro">以下为全量工具快照，页面分类不等于 URL 的工具组。参数以目标部署 tools/list 为准。</p>
""" + cards + """</section></main></div>
<footer><div class="wrap"><span>AutoAgent · MCP 外部对接</span><span>POST /mcp · Streamable HTTP</span></div></footer>
<script>
const q = document.getElementById('q');
q.addEventListener('input', () => {
  const value = q.value.trim().toLowerCase();
  document.querySelectorAll('.tool').forEach(card => {
    card.hidden = !!value && !card.textContent.toLowerCase().includes(value);
  });
  document.querySelectorAll('section[id^="tools-group-"]').forEach(section => {
    section.hidden = !Array.from(section.querySelectorAll('.tool')).some(card => !card.hidden);
  });
});
</script></body></html>
"""
    args.output.parent.mkdir(parents=True, exist_ok=True)
    args.output.write_text(page, encoding="utf-8")
    print(str(args.output), "tools=" + count)

if __name__ == "__main__":
    main()
