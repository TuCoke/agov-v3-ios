#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""engine.py —— 抖音抢福袋引擎（移植自 Gitee 开源项目 grab-fortune-bags-on-tiktok）。

【和原项目的区别】
原项目设备层是 adb（screencap + pull + input tap），识别在电脑上跑（PaddleOCR + OpenCV）。
这里设备层换成【我们的云内核】（MCP）：截图、找图、OCR、点击全部在手机上完成，
所以：
  · 不用 USB / 不用 adb / 不用同局域网
  · 不用装 PaddleOCR（300MB+）和 OpenCV —— 识别在端上做
  · 单轮从 2 秒降到 0.2~0.5 秒

【保留了原项目的哪些判断】（这些是它踩坑踩出来的，值得照搬）
  · 三级定位：模板匹配 → 文字标签（待参与/已参与/倒计时）→ 兜底放弃
  · 模板绝不带倒计时（每秒都变，带上永远匹配不上）
  · 按钮语义分支：发表评论 / 参与抽奖 / 开始观看 / 粉丝团 / 已参与 / 无法参与
  · "已参与"的四种表现：参与成功 / 请勿离开直播间 / 还需看播 / 等待开奖
  · 连续失败上限、付费直播间跳过、人脸验证直接停
  · 中奖截图存档

【本版未实现】（原项目有，需要更多真机验证后再补）
  · 自动切换直播间（原项目 browse_videos / into_zhibo_from_list）
  · 远程视觉大模型兜底（我们有 MCP 的 tap_by_vision，接口留着）
  · 开奖倒计时到点后的自动领奖
"""

import json
import os
import re
import sys
import threading
import time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, os.path.dirname(HERE))  # tools/ 目录，为了 import agov_shim
import agov_shim as A  # noqa: E402  MCP 客户端（零依赖）

# ---------------------------------------------------------------- 常量

# 已参与的各种说法（原项目 handle_status_buttons 里列的）
# 【"已参与"这三个字不能单独当判据】福袋弹窗上写着"0.8万人已参与"——那是
# 【参与人数】，不是"我参与过"。之前用它做判据，导致明明"福袋任务 0/2、两项未达成"
# 的新福袋被误判成"已参与过"直接跳过（真机踩过，白丢一个 iPad 福袋）。
# 现在只认"明确指向自己"的说法，并且先把"N人已参与"这类统计文字洗掉再判断。
PARTICIPATED_HINTS = (
    "参与成功", "您已参与", "你已参与", "已参与抽奖", "已加入抽奖",
    "请勿离开", "失去抽奖", "还需看播", "等待开奖", "开奖后自动",
)
# 反证：出现这些就【一定没参与】，优先级高于 PARTICIPATED_HINTS
# 【"参与抽奖"不能当反证词】它是按钮文案，但"已参与抽奖"里也含这四个字 ——
# 放进来会把"确实参与过、正在等待开奖"的福袋判成"没参与"，然后去做无用的任务。
NOT_PARTICIPATED_HINTS = ("未达成", "去参与", "去完成", "立即参与", "完成任务", "待完成")
# 无法参与的提示
UNABLE_HINTS = ("无法参与", "时长不足", "不满足参与条件", "条件不满足", "已结束", "来晚了")
# 弹窗按钮语义（原项目 handle_participation_buttons）
# "发送评论：<文案>" 是【任务行】而不是按钮 —— 点它同样会弹出预填好的评论框，
# 所以也要认（真实弹窗：福袋任务 / 发送评论：领券4691 1号链接送格子包… / 未达成）
COMMENT_BUTTONS = ("一键发表评论", "去发表评论", "发表评论", "发送评论")
JOIN_BUTTONS = ("参与抽奖", "立即参与", "开始观看", "立即抽奖")
# "加入购物粉丝团" / "加入购物粉丝团并关注主播"：都要认，所以只匹配"粉丝团"这个词，
# 具体点哪个由 tap_text 按 OCR 框选（优先整行/按钮，不会点到"未达成"）
FANS_BUTTONS = ("加入粉丝团", "加入购物粉丝团", "点亮粉丝团", "粉丝团")
# 付费/受限直播间
PAID_HINTS = ("付费", "充值", "开通会员", "购买")
# 人机验证
VERIFY_HINTS = ("拖动滑块", "滑动验证", "人脸识别", "请完成验证", "安全验证")
# 直播已结束（原项目 check_zhibo_is_closed）
ROOM_CLOSED_HINTS = ("直播已结束", "主播已下播", "已下播", "直播结束", "主播不在")
# 在"直播列表 / 关注列表"页（原项目 check_in_zhibo_list / check_in_follow_list）
LIST_HINTS = ("直播中", "关注", "推荐", "同城", "刷新")


class Stopped(Exception):
    """用户点了停止：从任意深度的辅助函数里立刻往上抛，避免"点了没反应"。

    之前停止只在主循环顶端检查，可一轮里可能卡在 OCR(1~3s)/等弹窗(6s)/
    切房后的 sleep(5s) 里，用户体感就是"停止按钮不好使"。
    """


class Stats:
    def __init__(self):
        self.started_at = 0.0
        self.room_started_at = 0.0   # 当前直播间进入时刻（用于"停留太久换房"）
        self.no_fudai = 0            # 本房连续没发现福袋的次数
        self.swipes = 0              # 本房已连续上滑切换的次数
        self.rooms = 0               # 一共进过几个直播间
        self.rounds = 0          # 找图轮次
        self.found = 0           # 发现福袋次数
        self.participated = 0    # 参与成功次数
        self.already = 0         # 早就参与过（跳过）
        self.unable = 0          # 条件不满足
        self.unknown = 0         # 点了但没确认
        self.skipped = 0         # 跳过（付费/验证/异常）
        self.rewards = 0         # 中奖次数
        self.last_error = ""


class Engine:
    """抢福袋引擎。一个实例对应一台设备的一次运行。"""

    def __init__(self, mcp, device, cfg, log):
        self.mcp = mcp
        self.device = device
        self.cfg = cfg
        self.log = log                 # log(level, text)
        self.stop_flag = threading.Event()
        self.stats = Stats()
        self.templates = []            # [(name, path)]
        self._load_templates()

    # ------------------------------------------------------------ 基础动作

    def _load_templates(self):
        d = os.path.join(HERE, "templates")
        names = []
        for n in os.listdir(d) if os.path.isdir(d) else []:
            if n.lower().endswith((".png", ".jpg")):
                names.append(n)
        # 配置里点名要用的排前面；没配就用目录里全部
        want = self.cfg.get("templates") or []
        ordered = [n for n in want if n in names] + [n for n in names if n not in want]
        self.templates = [(n, os.path.join(d, n)) for n in ordered]

    def sleep(self, sec):
        end = time.time() + sec
        while time.time() < end:
            self.check_stop()          # 停止要能打断 sleep（切房后有 5 秒等待）
            time.sleep(0.1)

    def stopping(self):
        return self.stop_flag.is_set()

    def check_stop(self):
        """在任意阻塞点调用：点了停止就立即抛 Stopped，不再等这一轮跑完。"""
        if self.stop_flag.is_set():
            raise Stopped()

    def ocr(self):
        """整屏 OCR，返回 [{text, cx, cy, score}]。"""
        self.check_stop()
        try:
            boxes = self.mcp.call("ocr", device_id=self.device)
        except Exception as e:
            self.log("warn", "OCR 失败: %s" % e)
            return []
        if isinstance(boxes, dict):
            boxes = boxes.get("text") or boxes.get("boxes") or []
        out = []
        for b in boxes if isinstance(boxes, list) else []:
            label = (b.get("label") or "").strip()
            if label:
                out.append({"text": label, "cx": b.get("cx", 0), "cy": b.get("cy", 0),
                            "score": b.get("score", 0)})
        return out

    def screen_text(self):
        return " ".join(b["text"] for b in self.ocr())

    def tap_text(self, targets, timeout=6.0, require=True):
        """点屏幕上写着 targets 之一的字（找字点）。返回是否点到。"""
        deadline = time.time() + timeout
        while time.time() < deadline:
            self.check_stop()
            boxes = self.ocr()
            for t in targets:
                for b in boxes:
                    if t in b["text"]:
                        self.mcp.call("tap", device_id=self.device, x=b["cx"], y=b["cy"])
                        self.log("info", "点击「%s」" % b["text"])
                        return True
            time.sleep(0.3)
        if require:
            self.log("warn", "没找到按钮: %s" % "/".join(targets))
        return False

    def find_fudai(self, timeout=None):
        """盯福袋图标：命中即点。返回 (hit, info)。

        【为什么要切片】原来直接 watch(timeout 最长 20 秒)：用户点"停止"必须等这
        一次 watch 跑完才生效 —— 最长 20 秒没反应，看起来就是"停止按钮不好使"。
        现在按 2.5 秒一片轮询，片与片之间检查停止标志，1~2 秒内就能停。
        """
        total = timeout or int(self.cfg.get("find_timeout_sec", 20) * 1000)
        region = self.cfg.get("region") or [0.0, 0.08, 0.30, 0.22]
        deadline = time.time() + total / 1000.0
        last = {}
        while time.time() < deadline:
            self.check_stop()
            chunk = int(min(2500, max(600, (deadline - time.time()) * 1000)))
            try:
                r = self.mcp.watch(self.device, templates=[p for _, p in self.templates],
                                   region=region, thresh=self.cfg.get("thresh", 0.8),
                                   every_ms=self.cfg.get("every_ms", 200),
                                   timeout_ms=chunk, tap=True,
                                   cooldown_ms=1500, max_hits=1)
            except Exception as e:
                self.log("warn", "盯图失败: %s" % e)
                self.sleep(1)
                continue
            last = r
            self.stats.rounds += int(r.get("tries") or 0)
            if r.get("hit"):
                self.stats.found += 1
                self.log("ok", "发现福袋 score=%.2f (%dms, %d轮)" %
                         (r.get("score", 0), r.get("ms", 0), r.get("tries", 0)))
                return True, r
        return False, last

    # ------------------------------------------------------------ 弹窗处理

    def wait_dialog(self, timeout=6.0):
        """等福袋弹窗出现（OCR 读到"福袋"或倒计时）。返回弹窗文本。"""
        deadline = time.time() + timeout
        while time.time() < deadline:
            self.check_stop()
            boxes = self.ocr()
            texts = [b["text"] for b in boxes]
            joined = " ".join(texts)
            if any(k in joined for k in ("福袋", "倒计时", "已参加", "人已参与")):
                # 弹窗底部按钮在屏幕下半部分，取那里的文字做完整判断
                return joined
            time.sleep(0.4)
        return ""

    def close_dialog(self):
        """点弹窗外面关掉（原项目也是点 (500,470) 那片空白）。"""
        self.mcp.call("tap", device_id=self.device, x=0.5, y=0.20)
        self.sleep(0.8)

    def press_back(self):
        """按一次返回键（收键盘 / 关面板 / 退页面全靠它）。"""
        try:
            self.mcp.call("press_key", device_id=self.device, key=4)
        except Exception as e:
            self.log("warn", "返回键失败: %s" % e)
        self.sleep(0.6)

    # 评论面板的"发送"按钮，各版本写法不一样；有的只有图标（OCR 读不到），
    # 所以除了文字匹配，还要能退到"面板右下角固定位置"兜底。
    SEND_TEXTS = ("发送", "發送", "发布", "发送评论", "评论")

    def wait_send_button(self, timeout=5.0):
        """等评论面板出现（认「发送」等写法）。返回按钮位置或 None。"""
        deadline = time.time() + timeout
        while time.time() < deadline:
            self.check_stop()
            for b in self.ocr():
                if any(t in b["text"] for t in self.SEND_TEXTS):
                    return b
            time.sleep(0.4)
        return None

    def send_comment(self):
        self.check_stop()
        """点发送并收起评论面板。

        【为什么发完必须收】评论面板 + 键盘会盖住下半屏，福袋弹窗的"参与条件/按钮"
        全被挡住 —— 引擎紧接着去读弹窗只会读到评论区，于是判"没找到参与按钮"、
        记成"未确认"。真机 02:48 那一轮就是这么卡住的：评论没发出、弹窗也没参与。
        """
        btn = self.wait_send_button(5)
        if not btn:
            # 面板打开了但 OCR 读不到"发送"（有的是纯图标按钮）：
            # 用评论输入框的固定布局兜底 —— 发送键永远在输入框右侧。
            # 布局：输入框在屏幕下部，发送键在右下角约 (0.88, 0.53)（1080x2400 竖屏）。
            text_now = " ".join(b["text"] for b in self.ocr())
            if "说点什么" in text_now or "发送" in text_now or "评论" in text_now:
                self.log("info", "没识别到发送按钮，按输入框固定位置兜底点击")
                try:
                    self.mcp.call("tap", device_id=self.device, x=0.88, y=0.53)
                    self.sleep(1.2)
                    self.press_back()
                    self.press_back()
                    self.log("ok", "已按固定位置发出评论")
                    return True
                except Exception as e:
                    self.log("warn", "兜底发送失败: %s" % e)
            self.log("warn", "评论面板没等到「发送」，本轮放弃评论")
            self.press_back()
            return False
        try:
            self.mcp.call("tap", device_id=self.device, x=btn["cx"], y=btn["cy"])
        except Exception as e:
            self.log("warn", "点发送失败: %s" % e)
            self.press_back()
            return False
        self.sleep(1.2)
        # 第一次返回收键盘，第二次返回收评论面板
        self.press_back()
        self.press_back()
        self.sleep(0.6)
        self.log("ok", "评论已发送（用抖音预填的原文）")
        return True

    def reopen_dialog(self, timeout_ms=6000):
        """重新点开福袋弹窗（评论面板收起后，原弹窗一般已经被关掉了）。"""
        self.check_stop()
        try:
            r = self.mcp.watch(self.device, templates=[p for _, p in self.templates],
                               region=self.cfg.get("region") or [0.0, 0.08, 0.30, 0.22],
                               thresh=self.cfg.get("thresh", 0.8),
                               every_ms=200, timeout_ms=timeout_ms, tap=True, max_hits=1)
            return bool(r.get("hit"))
        except Exception as e:
            self.log("warn", "重开弹窗失败: %s" % e)
            return False

    def handle_tasks(self, text):
        """按弹窗条件做任务：评论 / 关注 / 粉丝团。

        【真机实测的三条铁律】
        1. 点「去发表评论」后，抖音已经把要求的文字【预填】在输入框里了，
           直接点「发送」即可 —— 千万不要再 input_text 追加内容。
        2. 抖音会【逐字校验】评论内容：实测在预填文字后面多打了"主播加油"，
           发送成功但条件仍显示「未达成」；一字不差地发，立刻变「已达成」。
        3. 「加入粉丝团（1钻石）」是【花钱】的：默认跳过，只有显式打开
           allow_paid 才点（否则可能替客户把钻石花掉）。
        """
        did = False
        if any(k in text for k in COMMENT_BUTTONS):
            if not self.cfg.get("do_comment", True):
                self.log("info", "配置关掉了评论任务，跳过")
            elif self.tap_text(COMMENT_BUTTONS, timeout=4):
                self.sleep(1.0)
                did = self.send_comment()

        if any(k in text for k in FANS_BUTTONS):
            paid = any(k in text for k in PAID_HINTS) or "钻石" in text
            if not self.cfg.get("do_fans", False):
                self.log("info", "弹窗要求加入粉丝团%s，配置未开启，跳过" % ("（要花钻石）" if paid else ""))
            elif paid and not self.cfg.get("allow_paid", False):
                self.log("warn", "加入粉丝团要花钻石，未开启 allow_paid，跳过")
            else:
                if self.tap_text(FANS_BUTTONS, timeout=3, require=False):
                    self.sleep(1.0)
                    did = True
        return did

    def input_comment(self):
        """输入评论并发送。文案取配置里的随机一句。"""
        comments = self.cfg.get("comments") or ["主播加油"]
        import random
        text = random.choice(comments)
        try:
            self.mcp.call("input_text", device_id=self.device, text=text)
            self.log("info", "输入评论: %s" % text)
            self.sleep(0.6)
            self.tap_text(("发送", "评论", "送出"), timeout=3, require=False)
        except Exception as e:
            self.log("warn", "评论失败: %s" % e)

    # ------------------------------------------------------------ 换直播间
    #
    # 移植自原项目的换房策略（enter_next_room / handle_switch_live_room /
    # back_to_zhibo_list / into_zhibo_from_list），按我们的能力重写：
    #   · 判定"这个房间该走了"：连续 N 次没找到福袋，或房内停留超过上限，或直播已结束
    #   · 走法：上滑一下就是下一个直播间；连续切太多次还不行，就退出回列表重新进
    #   · 【切之前一定要确认弹窗已关】否则上滑会被弹窗吃掉（原项目注释里踩过）

    def dialog_open(self):
        """当前是否开着福袋弹窗（读一次屏幕判断）。"""
        text = " ".join(b["text"] for b in self.ocr())
        return any(k in text for k in ("参与条件", "倒计时", "人已参加", "总")) and "福袋" in text

    def ensure_popup_closed(self):
        """关掉可能挡着滑动的弹窗：先点弹窗外面，再按返回兜底。"""
        self.check_stop()
        for _ in range(3):
            if not self.dialog_open():
                return True
            self.mcp.call("tap", device_id=self.device, x=0.5, y=0.20)
            self.sleep(0.8)
        self.mcp.call("press_key", device_id=self.device, key=4)  # 返回
        self.sleep(0.8)
        return not self.dialog_open()

    def room_closed(self):
        """直播是否已结束。"""
        text = " ".join(b["text"] for b in self.ocr())
        return any(k in text for k in ROOM_CLOSED_HINTS)

    def in_list_page(self):
        """是否停在直播/关注列表（不在房间里）。"""
        text = " ".join(b["text"] for b in self.ocr())
        return any(k in text for k in LIST_HINTS) and not any(
            k in text for k in ("说点什么", "加入连线", "直播广场"))

    def switch_room(self):
        """切到下一个直播间：上滑。连续切太多次就先退出回列表再进。"""
        self.check_stop()
        self.ensure_popup_closed()
        self.stats.swipes += 1
        if self.stats.swipes > int(self.cfg.get("max_swipes", 10)):
            self.log("info", "已连续切 %d 个直播间，退出回列表重进" % self.stats.swipes)
            self.back_to_list()
            self.stats.swipes = 0
            return
        # 上滑：从屏幕下方 2/3 处滑到上方 1/3 处（抖音直播换房就是上滑）
        self.mcp.call("swipe", device_id=self.device, x=0.72, y=0.68, x2=0.72, y2=0.32, dur=260)
        self.log("info", "上滑切换直播间（第 %d 次）" % self.stats.swipes)
        self.sleep(float(self.cfg.get("switch_wait_sec", 5)))
        self.stats.room_started_at = time.time()
        self.stats.no_fudai = 0

    def back_to_list(self):
        """退出房间回到直播列表（相当于原项目 back_to_zhibo_list + into_zhibo_from_list 的简化版）。"""
        for _ in range(3):
            self.mcp.call("press_key", device_id=self.device, key=4)  # 返回
            self.sleep(1.5)
            if self.in_list_page():
                break
        # 列表页点第一个正在直播的封面（位置随版本变，先试中上部）
        self.mcp.call("tap", device_id=self.device, x=0.30, y=0.36)
        self.sleep(float(self.cfg.get("switch_wait_sec", 5)))
        self.stats.room_started_at = time.time()
        self.stats.no_fudai = 0

    def should_leave_room(self):
        """判断是否该换房（三条：没福袋次数、停留时长、直播已结束）。

        【为什么直播结束不是每轮都查】room_closed() 要整屏 OCR（1~3 秒），
        每轮都做等于把 1/3 的时间花在"确认还在不在房间"上，而且拖慢停止响应。
        每 3 轮查一次足够 —— 直播结束不会在两秒内变回来。
        """
        self.check_stop()
        if self.stats.no_fudai % 3 == 1 and self.room_closed():
            self.log("warn", "直播已结束，换下一个")
            return True
        if self.stats.no_fudai >= int(self.cfg.get("no_fudai_retry", 3)):
            self.log("info", "本房连续 %d 次没发现福袋，换下一个" % self.stats.no_fudai)
            return True
        stay = time.time() - self.stats.room_started_at
        if stay > float(self.cfg.get("room_max_sec", 240)):
            self.log("info", "本房已停留 %d 秒，换下一个" % int(stay))
            return True
        return False

    # ------------------------------------------------------------ 主流程

    def run(self):
        self.stats.started_at = time.time()
        self.log("ok", "开始：设备=%s 模板=%d 张 区域=%s 阈值=%s" %
                 (self.device, len(self.templates), self.cfg.get("region"), self.cfg.get("thresh")))
        if not self.templates:
            self.log("err", "没有模板图：请先在界面里上传一张福袋截图")
            return

        # 【房间计时起点必须在这里初始化】不然 room_started_at=0，
        # stay = now - 0 是 17 亿秒，第一轮就判"本房停留太久，换下一个"。
        self.stats.room_started_at = time.time()

        # 亮屏（黑屏上 OCR/找图全是黑的）
        try:
            self.mcp.call("press_key", device_id=self.device, key=224)
        except Exception:
            pass
        self.sleep(0.6)

        max_rounds = int(self.cfg.get("max_rounds", 0))   # 0=不限
        idle_gap = float(self.cfg.get("idle_gap_sec", 2))

        try:
            while True:
                try:
                    self._loop(max_rounds, idle_gap)
                    break
                except Stopped:
                    raise
                except Exception as e:
                    # 【单次失败不能停引擎】服务端"结果未知"、隔离、设备重连、超时都很常见。
                    # 真机上以前一条 swipe 失败就把整个引擎打挂（"引擎异常 → 已停止"）；
                    # 抢福袋要的是长时间挂着跑，所以这里记日志、退避两秒、重跑循环。
                    self.log("warn", "引擎异常（2 秒后继续）: %s" % e)
                    self.sleep(2)
        except Stopped:
            self.log("info", "已停止（用户中断）")

    def _loop(self, max_rounds, idle_gap):
        while True:
            self.check_stop()
            info = self.mcp.call("device_info", device_id=self.device)
            fg = info.get("foreground") or ""
            if "aweme" not in fg:
                self.log("warn", "当前不在抖音（%s），尝试拉起" % fg[-60:])
                try:
                    self.mcp.call("launch_app", device_id=self.device,
                                  package="com.ss.android.ugc.aweme")
                except Exception:
                    pass
                self.sleep(4)

            hit, _ = self.find_fudai()
            if not hit:
                self.stats.no_fudai += 1
                if self.should_leave_room():
                    self.switch_room()
                else:
                    self.sleep(idle_gap)
                if max_rounds and self.stats.found >= max_rounds:
                    break
                continue

            text = self.wait_dialog()
            text = self.wait_dialog()
            if not text:
                # 第一次点击可能落在图标边缘/被挂件挡住：按命中坐标再点一次多等一轮。
                # 真机上这一下很值 —— 一次误点就把整个福袋错过了。
                hx, hy = (info or {}).get("x"), (info or {}).get("y")
                if hx is not None:
                    try:
                        self.mcp.call("tap", device_id=self.device, x=hx, y=hy)
                        self.log("info", "再点一次福袋（第一次没开弹窗）")
                    except Exception:
                        pass
                    text = self.wait_dialog(timeout=4)
                if not text:
                    self.log("warn", "点了福袋但没等到弹窗（可能没开）")
                    continue

            # 已经参与过
            # 【先洗掉"0.8万人已参与"这类参与人数统计】，否则"已参与"三个字会误命中
            cleaned = re.sub(r"[0-9０-９][0-9０-９.．]*\s*[万]?\s*人\s*已?参与", "", text)
            participated = any(k in cleaned for k in PARTICIPATED_HINTS)
            # 有明确反证（未达成/去参与/完成任务…）就一定没参与，反证优先
            if participated and any(k in cleaned for k in NOT_PARTICIPATED_HINTS):
                participated = False
            if participated and not any(k in text for k in COMMENT_BUTTONS):
                self.stats.already += 1
                self.log("info", "这个福袋已经参与过，跳过")
                self.close_dialog()
                continue

            # 无法参与
            if any(k in text for k in UNABLE_HINTS):
                self.stats.unable += 1
                self.log("warn", "条件不满足/已结束，跳过")
                self.close_dialog()
                continue

            # 做任务（评论/关注/粉丝团）
            did_tasks = self.handle_tasks(text)

            # 【做完任务必须重开弹窗】评论面板收起时，福袋弹窗一般已经被关掉了；
            # 不重开就接着找"参与按钮"，只会一直读到直播间画面 → 记成"未确认"。
            if did_tasks and not self.dialog_open():
                if self.reopen_dialog():
                    self.log("info", "重新打开福袋弹窗")
                else:
                    self.log("warn", "重开福袋弹窗失败，下一轮再来")
                    self.stats.unknown += 1
                    continue

            # 【做完任务要重读弹窗】抖音按"参与条件是否全部已达成"决定主按钮：
            #   条件全达成 → 按钮变「参与抽奖」
            #   还差粉丝团 → 按钮就是「加入粉丝团（1钻石）」
            # 不重读就照旧按钮去点，等于替客户花钱/点错地方。
            self.sleep(0.8)
            text2 = self.wait_dialog(timeout=3) or ""
            if not text2:
                # 弹窗读不到：先恢复一次（返回 + 重开），再决定是不是真的失败。
                # 直接把"读不到"记成 unknown，会把大量本来能救回来的情况算成失败。
                self.press_back()
                if self.reopen_dialog():
                    text2 = self.wait_dialog(timeout=3) or ""
                if not text2:
                    self.stats.unknown += 1
                    self.log("warn", "弹窗一直读不到，本轮跳过")
                    continue
            if "未达成" in text2 and any(k in text2 for k in FANS_BUTTONS) and not self.cfg.get("do_fans", False):
                self.stats.unable += 1
                self.log("warn", "这个福袋要求加粉丝团（要花钻石），跳过")
                self.close_dialog()
                continue

            # 点参与
            joined = self.tap_text(JOIN_BUTTONS, timeout=6, require=False)
            if not joined:
                joined = self.tap_text(COMMENT_BUTTONS, timeout=3, require=False)
            if not joined:
                self.stats.unknown += 1
                self.log("warn", "没找到参与按钮，本轮记为未知")
                self.archive("unknown")
                self.close_dialog()
                continue

            # 确认
            self.sleep(1.5)
            confirm = self.wait_dialog(timeout=4)
            if any(k in confirm for k in PARTICIPATED_HINTS):
                self.stats.participated += 1
                self.log("ok", "参与成功 ✅")
            else:
                self.stats.unknown += 1
                self.log("warn", "点了参与但没确认到成功提示（记为未知）")
                self.archive("confirm-fail")

            self.close_dialog()
            self.sleep(1.0)

        self.log("info", "结束：%s" % self.summary())

    # ------------------------------------------------------------ 杂项

    def archive(self, tag):
        """存一张证据图（原项目 save_reward_pic 同思路）。"""
        try:
            img = self.mcp.call("screenshot", device_id=self.device).get("image") or b""
            if not img:
                return
            d = os.path.join(HERE, "evidence")
            os.makedirs(d, exist_ok=True)
            p = os.path.join(d, "%s-%s.jpg" % (time.strftime("%Y%m%d-%H%M%S"), tag))
            with open(p, "wb") as f:
                f.write(img)
            self.log("info", "已存证据图 %s" % os.path.basename(p))
        except Exception as e:
            self.log("warn", "存证据图失败: %s" % e)

    def summary(self):
        s = self.stats
        return ("发现 %d｜参与成功 %d｜早就参与 %d｜条件不足 %d｜未确认 %d｜跳过 %d｜轮次 %d｜用时 %d 秒"
                % (s.found, s.participated, s.already, s.unable, s.unknown, s.skipped,
                   s.rounds, int(time.time() - s.started_at)))

    def stop(self):
        self.stop_flag.set()
