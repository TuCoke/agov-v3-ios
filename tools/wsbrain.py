#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""wsbrain.py —— 用纯标准库给控制台发一条「模型执行」指令，并把它说的话打出来。

为什么要自己写 WebSocket：本机没有 websocket-client / node；而"模型执行"只有控制台
WS（/client 的 brain 消息）一个入口，REST 没有。这里实现最小 RFC6455 客户端：
握手 + 掩码文本帧 + 读帧（含 ping/pong/分片），够用即可。

用法：
    python wsbrain.py "点亮屏幕并解锁，打开天气搜索杭州天气" [设备id] [秒数]
"""

import base64
import json
import os
import socket
import ssl
import struct
import sys
import time

HOST = "frpc.api-y.cn"
PATH = "/client"
TOKEN = os.environ.get("AGOV_TOKEN", "")
DEVICE = os.environ.get("AGOV_DEVICE", "mgk-2b93586")


def handshake(sock, host, path, token):
    key = base64.b64encode(os.urandom(16)).decode()
    req = (
        f"GET {path}?token={token} HTTP/1.1\r\n"
        f"Host: {host}\r\n"
        "Upgrade: websocket\r\n"
        "Connection: Upgrade\r\n"
        f"Sec-WebSocket-Key: {key}\r\n"
        "Sec-WebSocket-Version: 13\r\n"
        "Origin: https://frpc.api-y.cn\r\n"
        "\r\n"
    )
    sock.sendall(req.encode())
    buf = b""
    while b"\r\n\r\n" not in buf:
        chunk = sock.recv(4096)
        if not chunk:
            raise RuntimeError("握手时连接关闭")
        buf += chunk
    head, rest = buf.split(b"\r\n\r\n", 1)
    first = head.split(b"\r\n")[0].decode("latin-1")
    if "101" not in first:
        raise RuntimeError("握手失败: " + first + " | " + head.decode("latin-1")[:300])
    return rest


def send_text(sock, text):
    payload = text.encode()
    mask = os.urandom(4)
    n = len(payload)
    header = b"\x81"
    if n < 126:
        header += bytes([0x80 | n])
    elif n < 65536:
        header += bytes([0x80 | 126]) + struct.pack(">H", n)
    else:
        header += bytes([0x80 | 127]) + struct.pack(">Q", n)
    masked = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
    sock.sendall(header + mask + masked)


class Reader:
    def __init__(self, sock, rest=b""):
        self.sock = sock
        self.buf = rest

    def _need(self, n):
        while len(self.buf) < n:
            chunk = self.sock.recv(65536)
            if not chunk:
                raise EOFError("连接关闭")
            self.buf += chunk

    def read_message(self):
        """读一条完整消息（自动拼分片、自动回 pong）。返回 str 或 None(ping/close)。"""
        parts = []
        while True:
            self._need(2)
            b1, b2 = self.buf[0], self.buf[1]
            fin = b1 & 0x80
            opcode = b1 & 0x0F
            masked = b2 & 0x80
            ln = b2 & 0x7F
            off = 2
            if ln == 126:
                self._need(off + 2)
                ln = struct.unpack(">H", self.buf[off:off + 2])[0]
                off += 2
            elif ln == 127:
                self._need(off + 8)
                ln = struct.unpack(">Q", self.buf[off:off + 8])[0]
                off += 8
            if masked:
                mask = self.buf[off:off + 4]
                off += 4
            self._need(off + ln)
            data = self.buf[off:off + ln]
            self.buf = self.buf[off + ln:]
            if masked:
                data = bytes(b ^ mask[i % 4] for i, b in enumerate(data))

            if opcode == 0x9:           # ping → pong
                send_control(self.sock, 0xA, data)
                continue
            if opcode == 0xA:           # pong
                continue
            if opcode == 0x8:           # close
                return None
            if opcode == 0x2:           # 二进制帧（控制台推的截图/视频），这里不关心
                continue
            parts.append(data)
            if fin:
                try:
                    return b"".join(parts).decode("utf-8", "replace")
                except Exception:
                    return None


def send_control(sock, opcode, data):
    mask = os.urandom(4)
    header = bytes([0x80 | opcode, 0x80 | len(data)])
    sock.sendall(header + mask + bytes(b ^ mask[i % 4] for i, b in enumerate(data)))


def main():
    instruction = sys.argv[1] if len(sys.argv) > 1 else "点亮屏幕并解锁，然后打开天气搜索杭州天气"
    device = sys.argv[2] if len(sys.argv) > 2 else DEVICE
    seconds = int(sys.argv[3]) if len(sys.argv) > 3 else 90

    ctx = ssl.create_default_context()
    raw = socket.create_connection((HOST, 443), timeout=20)
    sock = ctx.wrap_socket(raw, server_hostname=HOST)
    sock.settimeout(5)
    rest = handshake(sock, HOST, PATH, TOKEN)
    print("  WS 已连上，发送指令: %r" % instruction)
    send_text(sock, json.dumps({"type": "brain", "deviceId": device, "instruction": instruction}, ensure_ascii=False))

    rd = Reader(sock, rest)
    t0 = time.time()
    seen = 0
    while time.time() - t0 < seconds:
        try:
            msg = rd.read_message()
        except socket.timeout:
            continue
        except EOFError:
            print("  [连接已关闭]")
            break
        if msg is None:
            print("  [服务端关闭]")
            break
        try:
            d = json.loads(msg)
        except Exception:
            continue
        t = d.get("type") or ""
        if t == "log":
            lg = d.get("log") or {}
            if lg.get("deviceId") in ("", None, device):
                seen += 1
                print("  %5.1fs %-5s %s" % (time.time() - t0, lg.get("level", ""), str(lg.get("text", ""))[:240]))
        elif t == "brain_state":
            print("  %5.1fs [state] %s" % (time.time() - t0, d.get("msg")))
        elif t == "brain_result":
            seen += 1
            print("  %5.1fs [结果] ok=%s outcome=%s  %s" % (
                time.time() - t0, d.get("ok"), d.get("outcome"), str(d.get("msg"))[:300]))
            break
    print("  收到相关消息 %d 条" % seen)


if __name__ == "__main__":
    main()
