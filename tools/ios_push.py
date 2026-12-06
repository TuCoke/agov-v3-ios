"""把 Go 源码推送到我们自己的 iOS 宿主（AGScript）里解释执行。

用法:
    python tools/ios_push.py <host:port> <main.go>

协议（与 ios/runtime/app/script_service.m 对应）:
    帧 = [4 字节大端长度][UTF-8 JSON]
    请求: {"cmd": "run", "src": "..."} / {"cmd": "ping"}
    事件: {"event": "log", "msg": "..."} / {"event": "done", "code": 0} / {"event": "pong"}
"""

import json
import socket
import struct
import sys


def send_frame(sock, obj):
    body = json.dumps(obj).encode("utf-8")
    sock.sendall(struct.pack(">I", len(body)) + body)


def recv_exact(sock, length):
    data = b""
    while len(data) < length:
        chunk = sock.recv(length - len(data))
        if not chunk:
            return None
        data += chunk
    return data


def main():
    if len(sys.argv) != 3:
        print(__doc__)
        return 2
    host, port = sys.argv[1].rsplit(":", 1)
    source = open(sys.argv[2], "r", encoding="utf-8").read()

    sock = socket.create_connection((host, int(port)), timeout=10)
    sock.settimeout(None)
    print(f"已连接 {host}:{port}，源码 {len(source)} 字节")
    send_frame(sock, {"cmd": "run", "src": source})

    code = 0
    while True:
        header = recv_exact(sock, 4)
        if header is None:
            print("连接被关闭")
            code = 1
            break
        (length,) = struct.unpack(">I", header)
        body = recv_exact(sock, length)
        if body is None:
            print("读取中断")
            code = 1
            break
        event = json.loads(body.decode("utf-8"))
        kind = event.get("event")
        if kind == "log":
            print(event.get("msg", ""), flush=True)
        elif kind == "done":
            code = int(event.get("code", 0))
            print(f"[done] code={code}")
            break
        elif kind == "error":
            print("错误:", event.get("msg"))
            code = 1
            break
        else:
            print("事件:", event)
    sock.close()
    return code


if __name__ == "__main__":
    sys.exit(main())
