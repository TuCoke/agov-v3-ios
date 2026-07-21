# -*- coding: utf-8 -*-
# LLM 视觉定位适配器 /locate
# 契约(对上 server/automation.go 的 LLMRecognizer):
#   收 POST {"instruction","image_b64"(JPEG的base64),"width","height"}
#   返回     {"found":bool,"x":0..1,"y":0..1,"label":str}   坐标归一化
# 模型无关:默认接通义千问 Qwen-VL(DashScope,OpenAI 兼容),改 env 即可换别的。
#
# 运行:
#   pip install -r requirements.txt
#   set LLM_API_KEY=你的key   (Windows: set;Linux/mac: export)
#   python app.py             # 监听 :8010
# 服务端启用:
#   set AUTOGO_LLM_URL=http://127.0.0.1:8010/locate   然后重启 server,任务用 recognizer=llm

import base64
import json
import os
import re

from flask import Flask, jsonify, request
from openai import OpenAI

# ---- 模型配置(默认 Qwen-VL / DashScope;换模型只改这三个 env)----
API_KEY = os.environ.get("LLM_API_KEY", "")
BASE_URL = os.environ.get("LLM_BASE_URL", "https://dashscope.aliyuncs.com/compatible-mode/v1")
MODEL = os.environ.get("LLM_MODEL", "qwen3-vl-plus")  # 实测 GUI 定位最准(x 精确、坐标归一化规范)
# 备选示例:
#   DeepSeek-VL(自建 vLLM):  LLM_BASE_URL=http://你的机器:8000/v1  LLM_MODEL=deepseek-vl2
#   OpenAI:                    LLM_BASE_URL=https://api.openai.com/v1  LLM_MODEL=gpt-4o
#   智谱 GLM-4V:               LLM_BASE_URL=https://open.bigmodel.cn/api/paas/v4  LLM_MODEL=glm-4v-plus

client = OpenAI(api_key=API_KEY, base_url=BASE_URL)
app = Flask(__name__)

# ---- 提示词:GUI 定位 → 归一化坐标 → 严格 JSON ----
PROMPT = """你是手机屏幕 GUI 自动化的视觉定位助手。
给你一张手机截图和一个操作指令,请在截图中找到该指令所指的**可点击目标**
(按钮/图标/输入框/文字/开关等),判断它的中心点位置。

截图实际尺寸: {w}x{h} 像素。
操作指令: "{ins}"

严格要求:
- 只输出一行 JSON,不要任何解释、不要 markdown 代码块、不要多余文字。
- 坐标用**归一化 0~1**: x = 目标中心像素X / {w}, y = 目标中心像素Y / {h}。
- 找到目标: {{"found": true, "x": 0.xx, "y": 0.xx, "label": "目标的简短描述"}}
- 找不到 / 指令与画面无关: {{"found": false}}
- 只定位一个最匹配的目标;若有多个同类,选最符合指令语义的那个。
"""


def parse_result(text, w, h):
    """从模型输出里抠出 JSON,并把像素坐标归一化(若模型返回的是像素)。"""
    if not text:
        return {"found": False}
    # 去掉可能的 markdown 围栏
    text = text.strip().strip("`")
    text = re.sub(r"^json", "", text, flags=re.IGNORECASE).strip()
    # 取第一个 {...}
    m = re.search(r"\{.*\}", text, flags=re.DOTALL)
    if not m:
        return {"found": False}
    try:
        obj = json.loads(m.group(0))
    except Exception:
        return {"found": False}
    if not obj.get("found"):
        return {"found": False}
    x = float(obj.get("x", 0))
    y = float(obj.get("y", 0))
    # 兼容模型返回像素坐标:>1 视为像素,除以宽高
    if x > 1.0 and w > 0:
        x = x / w
    if y > 1.0 and h > 0:
        y = y / h
    x = min(max(x, 0.0), 1.0)
    y = min(max(y, 0.0), 1.0)
    return {"found": True, "x": x, "y": y, "label": str(obj.get("label", ""))}


@app.post("/locate")
def locate():
    d = request.get_json(force=True, silent=True) or {}
    ins = d.get("instruction", "")
    img_b64 = d.get("image_b64", "")
    w = int(d.get("width", 0) or 0)
    h = int(d.get("height", 0) or 0)
    if not img_b64 or not ins:
        return jsonify({"found": False}), 200

    prompt = PROMPT.format(w=w, h=h, ins=ins)
    try:
        resp = client.chat.completions.create(
            model=MODEL,
            temperature=0,
            messages=[{
                "role": "user",
                "content": [
                    {"type": "image_url",
                     "image_url": {"url": "data:image/jpeg;base64," + img_b64}},
                    {"type": "text", "text": prompt},
                ],
            }],
        )
        text = resp.choices[0].message.content
    except Exception as e:
        return jsonify({"found": False, "label": "模型调用失败: %s" % e}), 200

    return jsonify(parse_result(text, w, h)), 200


# ---- Agent 决策提示词:根据目标 + 当前截图 + 历史,给"下一步单个动作" ----
ACT_PROMPT = """你是安卓手机 GUI 自动化 agent,一步步操作手机完成用户目标。

最终目标: "{ins}"
当前屏幕尺寸: {w}x{h} 像素。
已执行动作(从旧到新,最后一条是你上一步做的):
{history}

先仔细观察当前截图上**已经可见**的图标和控件,再决定**下一步的单个动作**。

【输出格式——必须严格照此,只输出一个 JSON 对象】
不要 markdown、不要解释文字、**不要用 coordinate 数组、不要用像素坐标**。字段固定:
  "action": 只能是 tap / text / key / swipe / done 之一
  "x","y" : 归一化小数 0~1(= 目标中心像素 ÷ 屏幕宽或高),只有 tap、swipe 用
  "x2","y2": 归一化小数 0~1,只有 swipe 用(终点)
  "text"  : 要输入的字符串,只有 text 用
  "key"   : enter / back / home / search / del 之一,只有 key 用
  "reason": 一句话说明你为什么这么做
示例(严格照这个形状):
  {{"action":"tap","x":0.62,"y":0.84,"reason":"点击底部 Dock 的浏览器图标"}}
  {{"action":"text","text":"今天天气","reason":"在地址栏输入搜索词"}}
  {{"action":"key","key":"enter","reason":"提交搜索"}}
  {{"action":"done","reason":"搜索结果页已显示"}}

【第一件事:先判断是否已完成】
- 每一步都先判断目标是否已达成。对"打开/点击某应用"这类目标:**只要那个应用已经打开、当前界面已经是它,就立刻输出 done**,不要再做任何多余点击。

【操作规则】
- 一次只输出一个动作;做完我会给你新截图,你再决定下一步。
- **优先直接点击当前屏幕上能看到的目标图标**。国产 ROM(小米 MIUI/华为等)应用都平铺在桌面页和底部 Dock,**没有"应用抽屉",不要靠上滑找应用列表**。
- 浏览器图标常见是**地球 / 星球 / 罗盘**样式,多在底部 Dock。
- 目标点名了要用某应用(如"用浏览器")就用它,别用别的 App(如天气)走捷径代替。
- 要在搜索/地址栏输入:先 tap 选中,下一步 text,再 key=enter 提交。

【硬性:禁止死循环】
- 看"已执行动作"列表里的坐标:**如果你已经点过某个位置,而现在屏幕相比那之前没有实质变化,说明那次点击无效、或目标其实早已达成。**
- 这种情况**严禁再点同一个地方**,只能二选一:
  1) 目标其实已达成 → 输出 done;
  2) 确实没达成 → 换一个**明显不同**的位置或动作(只微调 1~2% 坐标不算不同,禁止)。
- 同一位置最多点一次;连续重复点击会被系统判定为卡死并直接终止任务。
"""

# 键名 -> Android keycode
KEYMAP = {"enter": 66, "back": 4, "home": 3, "search": 84, "del": 67, "tab": 61, "space": 62}


def parse_action(text, w, h):
    if not text:
        return {"action": "done", "reason": "空响应"}
    text = text.strip().strip("`")
    text = re.sub(r"^json", "", text, flags=re.IGNORECASE).strip()
    m = re.search(r"\{.*\}", text, flags=re.DOTALL)
    if not m:
        return {"action": "done", "reason": "无法解析: " + text[:100]}
    try:
        o = json.loads(m.group(0))
    except Exception:
        return {"action": "done", "reason": "JSON解析失败"}
    a = str(o.get("action", "")).lower()
    out = {"action": a, "reason": str(o.get("reason", ""))}

    def norm(v, span):
        v = float(v or 0)
        return min(max(v / span if v > 1.0 else v, 0.0), 1.0)  # 万一给了像素也兜底归一化

    if a in ("tap", "swipe"):
        out["x"], out["y"] = norm(o.get("x", 0), w), norm(o.get("y", 0), h)
    if a == "swipe":
        out["x2"], out["y2"] = norm(o.get("x2", 0), w), norm(o.get("y2", 0), h)
    if a == "text":
        out["text"] = str(o.get("text", ""))
    if a == "key":
        k = o.get("key", 0)
        out["key"] = int(k) if isinstance(k, (int, float)) else KEYMAP.get(str(k).lower(), 0)
    return out


@app.post("/act")
def act():
    d = request.get_json(force=True, silent=True) or {}
    ins = d.get("instruction", "")
    img_b64 = d.get("image_b64", "")
    w = int(d.get("width", 0) or 0)
    h = int(d.get("height", 0) or 0)
    history = d.get("history", []) or []
    if not img_b64 or not ins:
        return jsonify({"action": "done", "reason": "缺少参数"}), 200
    hist_txt = "\n".join("%d. %s" % (i + 1, s) for i, s in enumerate(history)) or "(暂无)"
    prompt = ACT_PROMPT.format(w=w, h=h, ins=ins, history=hist_txt)
    try:
        resp = client.chat.completions.create(
            model=MODEL, temperature=0,
            response_format={"type": "json_object"},  # 强制返回合法 JSON
            messages=[{"role": "user", "content": [
                {"type": "image_url", "image_url": {"url": "data:image/jpeg;base64," + img_b64}},
                {"type": "text", "text": prompt},
            ]}])
        text = resp.choices[0].message.content
    except Exception as e:
        return jsonify({"action": "done", "reason": "模型调用失败: %s" % e}), 200
    return jsonify(parse_action(text, w, h)), 200


@app.get("/health")
def health():
    return jsonify({"ok": True, "model": MODEL, "base_url": BASE_URL})


if __name__ == "__main__":
    port = int(os.environ.get("PORT", "8010"))
    if not API_KEY:
        print("警告: 未设置 LLM_API_KEY,模型调用会失败。set LLM_API_KEY=你的key")
    print("locate 适配器启动 :%d  模型=%s" % (port, MODEL))
    app.run(host="0.0.0.0", port=port)
